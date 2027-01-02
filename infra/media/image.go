package media

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
)

// Position define o posicionamento de uma marca d'água em Overlay.
type Position string

const (
	PositionTopLeft     Position = "top-left"
	PositionTopRight    Position = "top-right"
	PositionBottomLeft  Position = "bottom-left"
	PositionBottomRight Position = "bottom-right"
	PositionCenter      Position = "center"
)

// DecodeImage decodifica uma imagem a partir de um io.Reader usando os codecs nativos do Go (PNG, JPEG, GIF).
func DecodeImage(r io.Reader) (image.Image, string, error) {
	if r == nil {
		return nil, "", ErrInvalidInput
	}
	return image.Decode(r)
}

// EncodePNG codifica a imagem em formato PNG.
func EncodePNG(img image.Image) ([]byte, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodeJPEG codifica a imagem em formato JPEG com qualidade entre 1 e 100 (padrão 85 se <= 0).
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	if quality <= 0 {
		quality = 85
	}
	if quality > 100 {
		quality = 100
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Resize redimensiona a imagem para exatamente w x h pixels usando interpolação bilinear.
func Resize(img image.Image, w, h int) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	if w <= 0 || h <= 0 {
		return nil, ErrInvalidDimensions
	}

	srcBounds := img.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, ErrInvalidDimensions
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xRatio := float64(srcW) / float64(w)
	yRatio := float64(srcH) / float64(h)

	for y := range h {
		sy := (float64(y)+0.5)*yRatio - 0.5
		if sy < 0 {
			sy = 0
		}
		y0 := int(math.Floor(sy))
		y1 := min(y0+1, srcH-1)
		fy := sy - float64(y0)

		for x := range w {
			sx := (float64(x)+0.5)*xRatio - 0.5
			if sx < 0 {
				sx = 0
			}
			x0 := int(math.Floor(sx))
			x1 := min(x0+1, srcW-1)
			fx := sx - float64(x0)

			c00 := color.RGBAModel.Convert(img.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y0)).(color.RGBA)
			c10 := color.RGBAModel.Convert(img.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y0)).(color.RGBA)
			c01 := color.RGBAModel.Convert(img.At(srcBounds.Min.X+x0, srcBounds.Min.Y+y1)).(color.RGBA)
			c11 := color.RGBAModel.Convert(img.At(srcBounds.Min.X+x1, srcBounds.Min.Y+y1)).(color.RGBA)

			dst.SetRGBA(x, y, color.RGBA{
				R: bilerp(c00.R, c10.R, c01.R, c11.R, fx, fy),
				G: bilerp(c00.G, c10.G, c01.G, c11.G, fx, fy),
				B: bilerp(c00.B, c10.B, c01.B, c11.B, fx, fy),
				A: bilerp(c00.A, c10.A, c01.A, c11.A, fx, fy),
			})
		}
	}

	return dst, nil
}

func bilerp(c00, c10, c01, c11 uint8, fx, fy float64) uint8 {
	top := float64(c00)*(1-fx) + float64(c10)*fx
	bottom := float64(c01)*(1-fx) + float64(c11)*fx
	val := math.Round(top*(1-fy) + bottom*fy)
	if val < 0 {
		return 0
	}
	if val > 255 {
		return 255
	}
	return uint8(val)
}

// Fit redimensiona a imagem proporcionalmente para caber dentro de maxW x maxH sem distorção.
// Se a imagem já couber nos limites, retorna uma cópia com as dimensões originais.
func Fit(img image.Image, maxW, maxH int) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	if maxW <= 0 || maxH <= 0 {
		return nil, ErrInvalidDimensions
	}

	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, ErrInvalidDimensions
	}

	if srcW <= maxW && srcH <= maxH {
		return cloneRGBA(img), nil
	}

	scaleW := float64(maxW) / float64(srcW)
	scaleH := float64(maxH) / float64(srcH)
	scale := math.Min(scaleW, scaleH)

	newW := max(1, int(math.Round(float64(srcW)*scale)))
	newH := max(1, int(math.Round(float64(srcH)*scale)))
	return Resize(img, newW, newH)
}

// Thumbnail gera uma miniatura quadrada de size x size recortando o centro da imagem.
func Thumbnail(img image.Image, size int) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	if size <= 0 {
		return nil, ErrInvalidDimensions
	}

	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, ErrInvalidDimensions
	}

	side := min(srcW, srcH)
	x0 := b.Min.X + (srcW-side)/2
	y0 := b.Min.Y + (srcH-side)/2
	cropped, err := Crop(img, image.Rect(x0, y0, x0+side, y0+side))
	if err != nil {
		return nil, err
	}
	return Resize(cropped, size, size)
}

// Crop recorta a imagem segundo o retângulo rect, normalizando a origem para (0, 0).
func Crop(img image.Image, rect image.Rectangle) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	inter := rect.Intersect(img.Bounds())
	if inter.Empty() {
		return nil, ErrInvalidDimensions
	}

	dst := image.NewRGBA(image.Rect(0, 0, inter.Dx(), inter.Dy()))
	draw.Draw(dst, dst.Bounds(), img, inter.Min, draw.Src)
	return dst, nil
}

// Rotate90 rotaciona a imagem em 90 graus no sentido horário.
func Rotate90(img image.Image) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, ErrInvalidDimensions
	}

	dst := image.NewRGBA(image.Rect(0, 0, srcH, srcW))
	for y := range srcH {
		for x := range srcW {
			dst.Set(srcH-1-y, x, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst, nil
}

// FlipHorizontal espelha a imagem horizontalmente.
func FlipHorizontal(img image.Image) (image.Image, error) {
	if img == nil {
		return nil, ErrInvalidInput
	}
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return nil, ErrInvalidDimensions
	}

	dst := image.NewRGBA(image.Rect(0, 0, srcW, srcH))
	for y := range srcH {
		for x := range srcW {
			dst.Set(srcW-1-x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst, nil
}

// Overlay aplica watermark sobre base respeitando transparência alfa na posição indicada.
func Overlay(base, watermark image.Image, pos Position) (image.Image, error) {
	if base == nil || watermark == nil {
		return nil, ErrInvalidInput
	}

	dst := cloneRGBA(base)
	baseW, baseH := dst.Bounds().Dx(), dst.Bounds().Dy()
	wmBounds := watermark.Bounds()
	wmW, wmH := wmBounds.Dx(), wmBounds.Dy()

	var offset image.Point
	switch pos {
	case PositionTopLeft, "":
		offset = image.Pt(0, 0)
	case PositionTopRight:
		offset = image.Pt(baseW-wmW, 0)
	case PositionBottomLeft:
		offset = image.Pt(0, baseH-wmH)
	case PositionBottomRight:
		offset = image.Pt(baseW-wmW, baseH-wmH)
	case PositionCenter:
		offset = image.Pt((baseW-wmW)/2, (baseH-wmH)/2)
	default:
		return nil, ErrInvalidInput
	}

	target := image.Rect(offset.X, offset.Y, offset.X+wmW, offset.Y+wmH)
	draw.Draw(dst, target, watermark, wmBounds.Min, draw.Over)
	return dst, nil
}

func cloneRGBA(img image.Image) *image.RGBA {
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}
