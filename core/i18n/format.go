package i18n

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DateStyle define o formato de data/hora produzido por FormatDate.
type DateStyle string

const (
	// DateShort produz formato curto (ex.: pt-BR "02/01/2027", en-US "01/02/2027").
	DateShort DateStyle = "short"
	// DateMedium produz formato médio (ex.: pt-BR "02 jan 2027", en-US "Jan 2, 2027").
	DateMedium DateStyle = "medium"
	// DateLong produz formato longo por extenso (ex.: pt-BR "2 de janeiro de 2027").
	DateLong DateStyle = "long"
	// DateTimeShort produz data curta com hora e minuto (ex.: pt-BR "02/01/2027 14:30").
	DateTimeShort DateStyle = "datetime_short"
)

// FormatMoneyCents formata um valor monetário em centavos usando 100%
// aritmética inteira int64 (sem float64), evitando erros de ponto flutuante.
//
// Exemplos:
//   - FormatMoneyCents("pt-BR", 123456, "BRL") -> "R$ 1.234,56"
//   - FormatMoneyCents("pt-BR", -1234, "BRL")  -> "-R$ 12,34"
//   - FormatMoneyCents("en-US", 123456, "USD") -> "$1,234.56"
//   - FormatMoneyCents("es-ES", 123456, "EUR") -> "1.234,56 €"
func FormatMoneyCents(locale string, cents int64, currency string) string {
	norm := normalizeLocale(locale)
	cur := strings.ToUpper(strings.TrimSpace(currency))

	neg := cents < 0
	var abs uint64
	if neg {
		// Evita overflow em math.MinInt64.
		abs = uint64(-(cents + 1)) + 1
	} else {
		abs = uint64(cents)
	}

	whole := abs / 100
	frac := abs % 100

	lang := norm
	if idx := strings.IndexByte(norm, '-'); idx > 0 {
		lang = norm[:idx]
	}

	thousandSep := ","
	decimalSep := "."
	switch lang {
	case "pt", "es", "de", "it", "fr":
		thousandSep = "."
		decimalSep = ","
	}

	numStr := formatUintWithSep(whole, thousandSep) + decimalSep + fmt.Sprintf("%02d", frac)

	prefix := ""
	if neg {
		prefix = "-"
	}

	switch cur {
	case "BRL":
		return prefix + "R$ " + numStr
	case "USD":
		return prefix + "$" + numStr
	case "EUR":
		if lang == "en" {
			return prefix + "€" + numStr
		}
		return prefix + numStr + " €"
	case "GBP":
		return prefix + "£" + numStr
	default:
		if cur == "" {
			return prefix + numStr
		}
		return prefix + cur + " " + numStr
	}
}

func formatUintWithSep(n uint64, sep string) string {
	s := strconv.FormatUint(n, 10)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	out.Grow(len(s) + (len(s)-1)/3)
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteString(sep)
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteString(sep)
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

var monthsPTLong = [...]string{
	"", "janeiro", "fevereiro", "março", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
}

var monthsPTShort = [...]string{
	"", "jan", "fev", "mar", "abr", "mai", "jun",
	"jul", "ago", "set", "out", "nov", "dez",
}

var monthsESLong = [...]string{
	"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

var monthsESShort = [...]string{
	"", "ene", "feb", "mar", "abr", "may", "jun",
	"jul", "ago", "sep", "oct", "nov", "dic",
}

var monthsENLong = [...]string{
	"", "January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var monthsENShort = [...]string{
	"", "Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// FormatDate formata um time.Time no locale e estilo especificados.
func FormatDate(locale string, t time.Time, style DateStyle) string {
	norm := normalizeLocale(locale)
	lang := norm
	if idx := strings.IndexByte(norm, '-'); idx > 0 {
		lang = norm[:idx]
	}

	m := int(t.Month())
	switch lang {
	case "en":
		switch style {
		case DateShort:
			return t.Format("01/02/2006")
		case DateMedium:
			return fmt.Sprintf("%s %d, %d", monthsENShort[m], t.Day(), t.Year())
		case DateLong:
			return fmt.Sprintf("%s %d, %d", monthsENLong[m], t.Day(), t.Year())
		case DateTimeShort:
			return t.Format("01/02/2006 15:04")
		default:
			return t.Format("01/02/2006")
		}
	case "es":
		switch style {
		case DateShort:
			return t.Format("02/01/2006")
		case DateMedium:
			return fmt.Sprintf("%02d %s %d", t.Day(), monthsESShort[m], t.Year())
		case DateLong:
			return fmt.Sprintf("%d de %s de %d", t.Day(), monthsESLong[m], t.Year())
		case DateTimeShort:
			return t.Format("02/01/2006 15:04")
		default:
			return t.Format("02/01/2006")
		}
	default: // pt / fallback
		switch style {
		case DateShort:
			return t.Format("02/01/2006")
		case DateMedium:
			return fmt.Sprintf("%02d %s %d", t.Day(), monthsPTShort[m], t.Year())
		case DateLong:
			return fmt.Sprintf("%d de %s de %d", t.Day(), monthsPTLong[m], t.Year())
		case DateTimeShort:
			return t.Format("02/01/2006 15:04")
		default:
			return t.Format("02/01/2006")
		}
	}
}
