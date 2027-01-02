package brand

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ErrInvalidHexColor indica que uma cor hexadecimal não segue o formato #RGB ou #RRGGBB.
var ErrInvalidHexColor = errors.New("brand: cor hexadecimal inválida")

// RGB representa uma cor no espaço sRGB com canais de 8 bits.
type RGB struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}

// Hex formata a cor RGB em notação hexadecimal maiúscula #RRGGBB.
func (c RGB) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// ParseHexColor converte uma cor hexadecimal (#RGB ou #RRGGBB) em RGB.
func ParseHexColor(hex string) (RGB, error) {
	s := strings.TrimSpace(hex)
	if !strings.HasPrefix(s, "#") {
		return RGB{}, fmt.Errorf("%w: %q (esperado #RGB ou #RRGGBB)", ErrInvalidHexColor, hex)
	}
	raw := s[1:]
	switch len(raw) {
	case 3:
		r, err := parseHexNibble(raw[0])
		if err != nil {
			return RGB{}, fmt.Errorf("%w: %q", ErrInvalidHexColor, hex)
		}
		g, err := parseHexNibble(raw[1])
		if err != nil {
			return RGB{}, fmt.Errorf("%w: %q", ErrInvalidHexColor, hex)
		}
		b, err := parseHexNibble(raw[2])
		if err != nil {
			return RGB{}, fmt.Errorf("%w: %q", ErrInvalidHexColor, hex)
		}
		return RGB{R: r*16 + r, G: g*16 + g, B: b*16 + b}, nil
	case 6:
		v, err := strconv.ParseUint(raw, 16, 32)
		if err != nil {
			return RGB{}, fmt.Errorf("%w: %q", ErrInvalidHexColor, hex)
		}
		return RGB{
			R: uint8((v >> 16) & 0xFF),
			G: uint8((v >> 8) & 0xFF),
			B: uint8(v & 0xFF),
		}, nil
	default:
		return RGB{}, fmt.Errorf("%w: %q (comprimento inválido)", ErrInvalidHexColor, hex)
	}
}

func parseHexNibble(ch byte) (uint8, error) {
	switch {
	case ch >= '0' && ch <= '9':
		return ch - '0', nil
	case ch >= 'a' && ch <= 'f':
		return ch - 'a' + 10, nil
	case ch >= 'A' && ch <= 'F':
		return ch - 'A' + 10, nil
	default:
		return 0, ErrInvalidHexColor
	}
}

func linearizeChannel(v uint8) float64 {
	s := float64(v) / 255.0
	if s <= 0.04045 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}

// RelativeLuminance calcula a luminância relativa WCAG 2.1 no intervalo [0, 1].
func RelativeLuminance(c RGB) float64 {
	return 0.2126*linearizeChannel(c.R) +
		0.7152*linearizeChannel(c.G) +
		0.0722*linearizeChannel(c.B)
}

// ContrastRatio calcula a razão de contraste WCAG 2.1 entre duas cores no intervalo [1, 21].
func ContrastRatio(fg, bg RGB) float64 {
	l1 := RelativeLuminance(fg)
	l2 := RelativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

// MeetsAA verifica se o par de cores atinge WCAG AA (4.5:1 normal, 3.0:1 texto grande).
func MeetsAA(fg, bg RGB, largeText bool) bool {
	threshold := 4.5
	if largeText {
		threshold = 3.0
	}
	return ContrastRatio(fg, bg) >= threshold
}

// MeetsAAA verifica se o par de cores atinge WCAG AAA (7.0:1 normal, 4.5:1 texto grande).
func MeetsAAA(fg, bg RGB, largeText bool) bool {
	threshold := 7.0
	if largeText {
		threshold = 4.5
	}
	return ContrastRatio(fg, bg) >= threshold
}
