package shortlinks

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
)

// QRLevel define o nível de correção de erro Reed-Solomon do QR Code (ISO/IEC 18004).
type QRLevel int

const (
	// QRLevelL recupera até ~7% de módulos danificados.
	QRLevelL QRLevel = iota
	// QRLevelM recupera até ~15% de módulos danificados (padrão).
	QRLevelM
	// QRLevelQ recupera até ~25% de módulos danificados.
	QRLevelQ
	// QRLevelH recupera até ~30% de módulos danificados.
	QRLevelH
)

// Valid informa se o nível de correção de erro é válido.
func (l QRLevel) Valid() bool {
	return l >= QRLevelL && l <= QRLevelH
}

// QROptions configura a renderização vetorial (SVG) ou rasterizada (PNG) de um QR Code.
type QROptions struct {
	// Size define a largura e altura desejadas em pixels (padrão 256).
	Size int `json:"size,omitempty"`
	// Margin define a quiet zone em número de módulos ao redor do símbolo (padrão 4).
	Margin int `json:"margin,omitempty"`
	// Level define o nível de correção de erro (padrão QRLevelM quando não especificado;
	// para usar QRLevelL explicitamente, passe Level: QRLevelL com UseLevelL ou apenas QRLevelL).
	Level QRLevel `json:"level,omitempty"`
	// FgColor define a cor dos módulos escuros em hexadecimal (#RRGGBB ou #RGB, padrão "#000000").
	FgColor string `json:"fg_color,omitempty"`
	// BgColor define a cor do fundo em hexadecimal (#RRGGBB ou #RGB, padrão "#FFFFFF").
	BgColor string `json:"bg_color,omitempty"`
}

// Erros específicos de geração de QR Code.
var (
	ErrQRContentEmpty   = errors.New("shortlinks: conteúdo do QR Code está vazio")
	ErrQRContentTooLong = errors.New("shortlinks: conteúdo excede a capacidade máxima do QR Code (versões 1..10)")
	ErrQRInvalidColor   = errors.New("shortlinks: cor hexadecimal inválida para o QR Code")
)

type qrECSpec struct {
	ecPerBlock int
	g1Blocks   int
	g1Data     int
	g2Blocks   int
	g2Data     int
}

func (s qrECSpec) totalDataBytes() int {
	return s.g1Blocks*s.g1Data + s.g2Blocks*s.g2Data
}

// Tabela oficial ISO/IEC 18004 de blocos e codewords para versões 1..10 e níveis L, M, Q, H.
var qrVersionSpecs = [11][4]qrECSpec{
	1: {
		QRLevelL: {7, 1, 19, 0, 0},
		QRLevelM: {10, 1, 16, 0, 0},
		QRLevelQ: {13, 1, 13, 0, 0},
		QRLevelH: {17, 1, 9, 0, 0},
	},
	2: {
		QRLevelL: {10, 1, 34, 0, 0},
		QRLevelM: {16, 1, 28, 0, 0},
		QRLevelQ: {22, 1, 22, 0, 0},
		QRLevelH: {28, 1, 16, 0, 0},
	},
	3: {
		QRLevelL: {15, 1, 55, 0, 0},
		QRLevelM: {26, 1, 44, 0, 0},
		QRLevelQ: {18, 2, 17, 0, 0},
		QRLevelH: {22, 2, 13, 0, 0},
	},
	4: {
		QRLevelL: {20, 1, 80, 0, 0},
		QRLevelM: {18, 2, 32, 0, 0},
		QRLevelQ: {26, 2, 24, 0, 0},
		QRLevelH: {16, 4, 9, 0, 0},
	},
	5: {
		QRLevelL: {26, 1, 108, 0, 0},
		QRLevelM: {24, 2, 43, 0, 0},
		QRLevelQ: {18, 2, 15, 2, 16},
		QRLevelH: {22, 2, 11, 2, 12},
	},
	6: {
		QRLevelL: {18, 2, 68, 0, 0},
		QRLevelM: {16, 4, 27, 0, 0},
		QRLevelQ: {24, 4, 19, 0, 0},
		QRLevelH: {28, 4, 15, 0, 0},
	},
	7: {
		QRLevelL: {20, 2, 78, 0, 0},
		QRLevelM: {18, 4, 31, 0, 0},
		QRLevelQ: {18, 2, 14, 4, 15},
		QRLevelH: {26, 4, 13, 1, 14},
	},
	8: {
		QRLevelL: {24, 2, 97, 0, 0},
		QRLevelM: {22, 2, 38, 2, 39},
		QRLevelQ: {22, 4, 18, 2, 19},
		QRLevelH: {26, 4, 14, 2, 15},
	},
	9: {
		QRLevelL: {30, 2, 116, 0, 0},
		QRLevelM: {22, 3, 36, 2, 37},
		QRLevelQ: {20, 4, 16, 4, 17},
		QRLevelH: {24, 4, 12, 4, 13},
	},
	10: {
		QRLevelL: {18, 2, 68, 2, 69},
		QRLevelM: {26, 4, 43, 1, 44},
		QRLevelQ: {24, 6, 19, 2, 20},
		QRLevelH: {28, 6, 15, 2, 16},
	},
}

// Centros dos padrões de alinhamento para versões 1..10 (ISO/IEC 18004 Annex E).
var qrAlignmentCenters = [11][]int{
	1:  nil,
	2:  {6, 18},
	3:  {6, 22},
	4:  {6, 26},
	5:  {6, 30},
	6:  {6, 34},
	7:  {6, 22, 38},
	8:  {6, 24, 42},
	9:  {6, 26, 46},
	10: {6, 28, 50},
}

// RenderQRCodeSVG codifica content em um QR Code padrão ISO/IEC 18004 (Byte mode,
// versões 1..10) e devolve um documento SVG vetorial limpo e compacto.
func RenderQRCodeSVG(content string, opts QROptions) (string, error) {
	norm, fgRGBA, bgRGBA, err := normalizeQROptions(opts)
	if err != nil {
		return "", err
	}
	_, _ = fgRGBA, bgRGBA

	matrix, err := encodeQRMatrix([]byte(content), norm.Level)
	if err != nil {
		return "", err
	}

	modCount := len(matrix)
	totalModules := modCount + 2*norm.Margin

	var sb strings.Builder
	sb.Grow(modCount*modCount*14 + 256)
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" shape-rendering="crispEdges">`,
		norm.Size, norm.Size, totalModules, totalModules)
	fmt.Fprintf(&sb, `<rect width="%d" height="%d" fill="%s"/>`, totalModules, totalModules, norm.BgColor)
	fmt.Fprintf(&sb, `<path fill="%s" d="`, norm.FgColor)

	for y := 0; y < modCount; y++ {
		x := 0
		for x < modCount {
			if !matrix[y][x] {
				x++
				continue
			}
			runStart := x
			for x < modCount && matrix[y][x] {
				x++
			}
			runLen := x - runStart
			fmt.Fprintf(&sb, "M%d %dh%dv1H%dZ", runStart+norm.Margin, y+norm.Margin, runLen, runStart+norm.Margin)
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String(), nil
}

// RenderQRCodePNG codifica content em um QR Code padrão ISO/IEC 18004 (Byte mode,
// versões 1..10) e devolve os bytes de uma imagem PNG válida.
func RenderQRCodePNG(content string, opts QROptions) ([]byte, error) {
	norm, fgRGBA, bgRGBA, err := normalizeQROptions(opts)
	if err != nil {
		return nil, err
	}

	matrix, err := encodeQRMatrix([]byte(content), norm.Level)
	if err != nil {
		return nil, err
	}

	modCount := len(matrix)
	totalModules := modCount + 2*norm.Margin

	scale := norm.Size / totalModules
	if scale < 1 {
		scale = 1
	}
	imgSize := norm.Size
	if imgSize < totalModules {
		imgSize = totalModules
	}
	offset := (imgSize - totalModules*scale) / 2

	pal := color.Palette{bgRGBA, fgRGBA}
	img := image.NewPaletted(image.Rect(0, 0, imgSize, imgSize), pal)
	// Índice 0 da paleta já é bgRGBA em todos os pixels recém-alocados.

	for my := 0; my < modCount; my++ {
		for mx := 0; mx < modCount; mx++ {
			if !matrix[my][mx] {
				continue
			}
			px0 := offset + (mx+norm.Margin)*scale
			py0 := offset + (my+norm.Margin)*scale
			for dy := 0; dy < scale; dy++ {
				rowStart := (py0+dy)*img.Stride + px0
				for dx := 0; dx < scale; dx++ {
					img.Pix[rowStart+dx] = 1
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func normalizeQROptions(opts QROptions) (QROptions, color.RGBA, color.RGBA, error) {
	out := opts
	if out.Size <= 0 {
		out.Size = 256
	}
	if out.Margin < 0 {
		out.Margin = 0
	} else if out.Margin == 0 {
		out.Margin = 4
	}
	if !out.Level.Valid() {
		return QROptions{}, color.RGBA{}, color.RGBA{}, fmt.Errorf("%w: nível QR inválido", ErrInvalidInput)
	}
	if strings.TrimSpace(out.FgColor) == "" {
		out.FgColor = "#000000"
	}
	if strings.TrimSpace(out.BgColor) == "" {
		out.BgColor = "#FFFFFF"
	}
	fgHex, fgRGBA, err := parseHexColor(out.FgColor)
	if err != nil {
		return QROptions{}, color.RGBA{}, color.RGBA{}, err
	}
	bgHex, bgRGBA, err := parseHexColor(out.BgColor)
	if err != nil {
		return QROptions{}, color.RGBA{}, color.RGBA{}, err
	}
	out.FgColor = fgHex
	out.BgColor = bgHex
	return out, fgRGBA, bgRGBA, nil
}

func parseHexColor(raw string) (string, color.RGBA, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return "", color.RGBA{}, ErrQRInvalidColor
	}
	val, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return "", color.RGBA{}, ErrQRInvalidColor
	}
	c := color.RGBA{
		R: uint8((val >> 16) & 0xFF),
		G: uint8((val >> 8) & 0xFF),
		B: uint8(val & 0xFF),
		A: 0xFF,
	}
	return "#" + strings.ToUpper(s), c, nil
}

// encodeQRMatrix seleciona a menor versão (1..10) capaz de armazenar data em Byte mode
// no nível level, aplica Reed-Solomon GF(256), avalia as 8 máscaras oficiais e devolve
// a matriz booleana final (true = módulo escuro).
func encodeQRMatrix(data []byte, level QRLevel) ([][]bool, error) {
	if len(data) == 0 {
		return nil, ErrQRContentEmpty
	}

	version := 0
	var spec qrECSpec
	for v := 1; v <= 10; v++ {
		sp := qrVersionSpecs[v][level]
		// Byte mode overhead: 4 bits mode (0100) + 8 bits (v1..9) ou 16 bits (v10)
		headerBits := 4 + byteCountBits(v)
		maxPayloadBytes := (sp.totalDataBytes()*8 - headerBits) / 8
		if len(data) <= maxPayloadBytes {
			version = v
			spec = sp
			break
		}
	}
	if version == 0 {
		return nil, ErrQRContentTooLong
	}

	dataCodewords := buildByteModeDataCodewords(data, version, spec.totalDataBytes())
	finalCodewords := interleaveBlocksAndEC(dataCodewords, spec)

	size := 17 + 4*version
	baseMods, isFunc := buildFunctionPatterns(version, size)
	placeDataBits(baseMods, isFunc, finalCodewords)

	bestMask := 0
	bestPenalty := int(^uint(0) >> 1)
	var bestMatrix [][]bool

	for mask := 0; mask < 8; mask++ {
		candidate := cloneBoolMatrix(baseMods)
		applyMask(candidate, isFunc, mask)
		writeFormatBits(candidate, level, mask)
		if version >= 7 {
			writeVersionBits(candidate, version)
		}
		pen := evaluateMaskPenalty(candidate)
		if pen < bestPenalty {
			bestPenalty = pen
			bestMask = mask
			bestMatrix = candidate
		}
	}
	_ = bestMask
	return bestMatrix, nil
}

func byteCountBits(version int) int {
	if version <= 9 {
		return 8
	}
	return 16
}

type bitBuffer struct {
	bytes []byte
	bitLn int
}

func (b *bitBuffer) appendBits(val uint32, count int) {
	for i := count - 1; i >= 0; i-- {
		bit := (val >> uint(i)) & 1
		byteIdx := b.bitLn >> 3
		if byteIdx >= len(b.bytes) {
			b.bytes = append(b.bytes, 0)
		}
		if bit == 1 {
			b.bytes[byteIdx] |= 1 << uint(7-(b.bitLn&7))
		}
		b.bitLn++
	}
}

func buildByteModeDataCodewords(data []byte, version, capacityBytes int) []byte {
	var bb bitBuffer
	// Mode indicator for Byte mode: 0100
	bb.appendBits(0b0100, 4)
	bb.appendBits(uint32(len(data)), byteCountBits(version))
	for _, ch := range data {
		bb.appendBits(uint32(ch), 8)
	}

	capacityBits := capacityBytes * 8
	// Terminator: até 4 bits zero
	rem := capacityBits - bb.bitLn
	if rem > 4 {
		rem = 4
	}
	if rem > 0 {
		bb.appendBits(0, rem)
	}
	// Alinhamento em múltiplo de 8 bits
	if mod := bb.bitLn % 8; mod != 0 {
		bb.appendBits(0, 8-mod)
	}
	// Pad bytes alternados 0xEC e 0x11
	pads := []uint32{0xEC, 0x11}
	padIdx := 0
	for len(bb.bytes) < capacityBytes {
		bb.appendBits(pads[padIdx%2], 8)
		padIdx++
	}
	return bb.bytes[:capacityBytes]
}

// --- Aritmética GF(256) com polinômio primitivo 0x11D (x^8 + x^4 + x^3 + x^2 + 1) ---

var (
	gfExp [512]byte
	gfLog [256]byte
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func rsGeneratorPoly(degree int) []byte {
	// Representa os coeficientes após o termo líder x^degree (que vale sempre 1).
	poly := []byte{1}
	for i := 0; i < degree; i++ {
		root := gfExp[i]
		next := make([]byte, len(poly)+1)
		for j, c := range poly {
			next[j] ^= c
			next[j+1] ^= gfMul(c, root)
		}
		poly = next
	}
	return poly[1:] // remove o coeficiente líder 1
}

func rsComputeRemainder(data []byte, degree int) []byte {
	gen := rsGeneratorPoly(degree)
	rem := make([]byte, degree)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[degree-1] = 0
		for i := 0; i < degree; i++ {
			rem[i] ^= gfMul(gen[i], factor)
		}
	}
	return rem
}

func interleaveBlocksAndEC(data []byte, spec qrECSpec) []byte {
	totalBlocks := spec.g1Blocks + spec.g2Blocks
	dataBlocks := make([][]byte, 0, totalBlocks)
	ecBlocks := make([][]byte, 0, totalBlocks)

	offset := 0
	maxDataLen := spec.g1Data
	if spec.g2Data > maxDataLen {
		maxDataLen = spec.g2Data
	}

	for i := 0; i < spec.g1Blocks; i++ {
		blk := data[offset : offset+spec.g1Data]
		offset += spec.g1Data
		dataBlocks = append(dataBlocks, blk)
		ecBlocks = append(ecBlocks, rsComputeRemainder(blk, spec.ecPerBlock))
	}
	for i := 0; i < spec.g2Blocks; i++ {
		blk := data[offset : offset+spec.g2Data]
		offset += spec.g2Data
		dataBlocks = append(dataBlocks, blk)
		ecBlocks = append(ecBlocks, rsComputeRemainder(blk, spec.ecPerBlock))
	}

	out := make([]byte, 0, len(data)+totalBlocks*spec.ecPerBlock)
	for col := 0; col < maxDataLen; col++ {
		for b := 0; b < totalBlocks; b++ {
			if col < len(dataBlocks[b]) {
				out = append(out, dataBlocks[b][col])
			}
		}
	}
	for col := 0; col < spec.ecPerBlock; col++ {
		for b := 0; b < totalBlocks; b++ {
			out = append(out, ecBlocks[b][col])
		}
	}
	return out
}

func buildFunctionPatterns(version, size int) ([][]bool, [][]bool) {
	mods := make([][]bool, size)
	isFunc := make([][]bool, size)
	for y := 0; y < size; y++ {
		mods[y] = make([]bool, size)
		isFunc[y] = make([]bool, size)
	}

	setFunc := func(x, y int, dark bool) {
		if x >= 0 && x < size && y >= 0 && y < size {
			mods[y][x] = dark
			isFunc[y][x] = true
		}
	}

	// Finder patterns (7x7) + separadores brancos nos 3 cantos
	drawFinder := func(cx, cy int) {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				dist := maxAbs(dx, dy)
				dark := dist != 2 && dist != 4
				setFunc(cx+dx, cy+dy, dark)
			}
		}
	}
	drawFinder(3, 3)
	drawFinder(size-4, 3)
	drawFinder(3, size-4)

	// Timing patterns na linha 6 e coluna 6
	for i := 0; i < size; i++ {
		if !isFunc[6][i] {
			setFunc(i, 6, i%2 == 0)
		}
		if !isFunc[i][6] {
			setFunc(6, i, i%2 == 0)
		}
	}

	// Alignment patterns (5x5) sem sobrepor os finder patterns
	centers := qrAlignmentCenters[version]
	for _, cy := range centers {
		for _, cx := range centers {
			// Ignora os 3 cantos dos finder patterns
			if (cx == 6 && cy == 6) || (cx == 6 && cy == size-7) || (cx == size-7 && cy == 6) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					setFunc(cx+dx, cy+dy, maxAbs(dx, dy) != 1)
				}
			}
		}
	}

	// Dark module fixo
	setFunc(8, 4*version+9, true)

	// Reserva áreas de Format Information (15 bits em duas cópias)
	for i := 0; i <= 8; i++ {
		if i != 6 {
			isFunc[8][i] = true
			isFunc[i][8] = true
		}
	}
	for i := 0; i < 8; i++ {
		isFunc[8][size-1-i] = true
	}
	for i := 0; i < 7; i++ {
		isFunc[size-1-i][8] = true
	}

	// Reserva áreas de Version Information para versões >= 7 (blocos 6x3)
	if version >= 7 {
		for i := 0; i < 6; i++ {
			for j := 0; j < 3; j++ {
				isFunc[size-11+j][i] = true
				isFunc[i][size-11+j] = true
			}
		}
	}

	return mods, isFunc
}

func placeDataBits(mods, isFunc [][]bool, codewords []byte) {
	size := len(mods)
	bitIdx := 0
	totalBits := len(codewords) * 8

	upward := true
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5 // pula a coluna do timing pattern vertical
		}
		for step := 0; step < size; step++ {
			y := step
			if upward {
				y = size - 1 - step
			}
			for dx := 0; dx < 2; dx++ {
				x := right - dx
				if isFunc[y][x] {
					continue
				}
				dark := false
				if bitIdx < totalBits {
					dark = ((codewords[bitIdx>>3] >> uint(7-(bitIdx&7))) & 1) == 1
					bitIdx++
				}
				mods[y][x] = dark
			}
		}
		upward = !upward
	}
}

func applyMask(mods, isFunc [][]bool, mask int) {
	size := len(mods)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if isFunc[y][x] {
				continue
			}
			var invert bool
			switch mask {
			case 0:
				invert = (y+x)%2 == 0
			case 1:
				invert = y%2 == 0
			case 2:
				invert = x%3 == 0
			case 3:
				invert = (y+x)%3 == 0
			case 4:
				invert = (y/2+x/3)%2 == 0
			case 5:
				invert = (y*x)%2+(y*x)%3 == 0
			case 6:
				invert = ((y*x)%2+(y*x)%3)%2 == 0
			case 7:
				invert = ((y+x)%2+(y*x)%3)%2 == 0
			}
			if invert {
				mods[y][x] = !mods[y][x]
			}
		}
	}
}

func writeFormatBits(mods [][]bool, level QRLevel, mask int) {
	// Indicadores de formato ISO/IEC 18004: L=01, M=00, Q=11, H=10
	var ecBits int
	switch level {
	case QRLevelL:
		ecBits = 0b01
	case QRLevelM:
		ecBits = 0b00
	case QRLevelQ:
		ecBits = 0b11
	case QRLevelH:
		ecBits = 0b10
	}
	data := (ecBits << 3) | mask
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ (((rem >> 9) & 1) * 0x537)
	}
	bits := ((data<<10 | rem) ^ 0x5412) & 0x7FFF

	getBit := func(i int) bool {
		return ((bits >> uint(i)) & 1) == 1
	}

	size := len(mods)
	// Primeira cópia ao redor do finder superior esquerdo
	for i := 0; i <= 5; i++ {
		mods[i][8] = getBit(i)
	}
	mods[7][8] = getBit(6)
	mods[8][8] = getBit(7)
	mods[8][7] = getBit(8)
	for i := 9; i < 15; i++ {
		mods[8][14-i] = getBit(i)
	}

	// Segunda cópia dividida entre superior direito e inferior esquerdo
	for i := 0; i < 8; i++ {
		mods[8][size-1-i] = getBit(i)
	}
	for i := 8; i < 15; i++ {
		mods[size-15+i][8] = getBit(i)
	}
	mods[size-8][8] = true // Dark module garantido
}

func writeVersionBits(mods [][]bool, version int) {
	rem := version
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ (((rem >> 11) & 1) * 0x1F25)
	}
	bits := (version << 12) | rem
	size := len(mods)
	for i := 0; i < 18; i++ {
		dark := ((bits >> uint(i)) & 1) == 1
		a := size - 11 + (i % 3)
		b := i / 3
		mods[a][b] = dark
		mods[b][a] = dark
	}
}

func evaluateMaskPenalty(mods [][]bool) int {
	size := len(mods)
	penalty := 0

	// Regra N1: sequências >= 5 da mesma cor em linhas e colunas
	for y := 0; y < size; y++ {
		runColor := mods[y][0]
		runLen := 1
		for x := 1; x < size; x++ {
			if mods[y][x] == runColor {
				runLen++
			} else {
				if runLen >= 5 {
					penalty += 3 + (runLen - 5)
				}
				runColor = mods[y][x]
				runLen = 1
			}
		}
		if runLen >= 5 {
			penalty += 3 + (runLen - 5)
		}
	}
	for x := 0; x < size; x++ {
		runColor := mods[0][x]
		runLen := 1
		for y := 1; y < size; y++ {
			if mods[y][x] == runColor {
				runLen++
			} else {
				if runLen >= 5 {
					penalty += 3 + (runLen - 5)
				}
				runColor = mods[y][x]
				runLen = 1
			}
		}
		if runLen >= 5 {
			penalty += 3 + (runLen - 5)
		}
	}

	// Regra N2: blocos 2x2 da mesma cor
	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			c := mods[y][x]
			if mods[y][x+1] == c && mods[y+1][x] == c && mods[y+1][x+1] == c {
				penalty += 3
			}
		}
	}

	// Regra N3: padrões falsos semelhantes a finder (1:1:3:1:1 precedido ou seguido por 4 brancos)
	for y := 0; y < size; y++ {
		bits := 0
		for x := 0; x < size; x++ {
			bits = ((bits << 1) & 0x7FF)
			if mods[y][x] {
				bits |= 1
			}
			if x >= 10 && (bits == 0b10111010000 || bits == 0b00001011101) {
				penalty += 40
			}
		}
	}
	for x := 0; x < size; x++ {
		bits := 0
		for y := 0; y < size; y++ {
			bits = ((bits << 1) & 0x7FF)
			if mods[y][x] {
				bits |= 1
			}
			if y >= 10 && (bits == 0b10111010000 || bits == 0b00001011101) {
				penalty += 40
			}
		}
	}

	// Regra N4: proporção de módulos escuros vs claros
	darkCount := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if mods[y][x] {
				darkCount++
			}
		}
	}
	total := size * size
	// k = ceil(|dark/total*20 - 10|) - 1 => usando aritmética inteira exata:
	diff := darkCount*20 - total*10
	if diff < 0 {
		diff = -diff
	}
	k := (diff+total-1)/total - 1
	if k > 0 {
		penalty += k * 10
	}

	return penalty
}

func cloneBoolMatrix(src [][]bool) [][]bool {
	dst := make([][]bool, len(src))
	for i := range src {
		row := make([]bool, len(src[i]))
		copy(row, src[i])
		dst[i] = row
	}
	return dst
}

func maxAbs(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	if a > b {
		return a
	}
	return b
}
