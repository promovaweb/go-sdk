package asaasmcp

import (
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// ptBRUnits holds Portuguese cardinal names for 0..19.
var ptBRUnits = [...]string{
	"", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove",
	"dez", "onze", "doze", "treze", "quatorze", "quinze", "dezesseis", "dezessete", "dezoito", "dezenove",
}

// ptBRTens holds Portuguese cardinal names for 20..90.
var ptBRTens = [...]string{
	"", "", "vinte", "trinta", "quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa",
}

// ptBRHundreds holds Portuguese cardinal names for 100..900.
var ptBRHundreds = [...]string{
	"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos", "seiscentos", "setecentos", "oitocentos", "novecentos",
}

// moneyInWordsPTBR spells a BRL asaas.Money amount in Brazilian Portuguese
// words for confirmation previews (for example: "cento e cinquenta reais e
// vinte e cinco centavos").
func moneyInWordsPTBR(m asaas.Money) string {
	minor := m.Minor()
	negative := minor < 0
	if negative {
		minor = -minor
	}
	reais := minor / 100
	centavos := minor % 100

	if reais == 0 && centavos == 0 {
		return "zero reais"
	}

	var parts []string
	if reais > 0 {
		reaisWords := integerInWordsPTBR(reais)
		switch {
		case reais == 1:
			parts = append(parts, reaisWords+" real")
		case reais >= 1_000_000 && reais%1_000_000 == 0:
			parts = append(parts, reaisWords+" de reais")
		default:
			parts = append(parts, reaisWords+" reais")
		}
	}
	if centavos > 0 {
		centWords := integerInWordsPTBR(centavos)
		if centavos == 1 {
			parts = append(parts, centWords+" centavo")
		} else {
			parts = append(parts, centWords+" centavos")
		}
	}

	result := strings.Join(parts, " e ")
	if negative {
		return "menos " + result
	}
	return result
}

// integerInWordsPTBR spells a positive integer up to 999,999,999,999 in
// Brazilian Portuguese.
func integerInWordsPTBR(n int64) string {
	type scale struct {
		divisor  int64
		singular string
		plural   string
	}
	scales := []scale{
		{1_000_000_000, "bilhão", "bilhões"},
		{1_000_000, "milhão", "milhões"},
		{1_000, "mil", "mil"},
	}

	var groups []string
	rem := n
	for _, sc := range scales {
		if rem >= sc.divisor {
			q := rem / sc.divisor
			rem %= sc.divisor
			w := threeDigitsPTBR(int(q))
			if q == 1 {
				groups = append(groups, w+" "+sc.singular)
			} else {
				groups = append(groups, w+" "+sc.plural)
			}
		}
	}
	if rem > 0 {
		groups = append(groups, threeDigitsPTBR(int(rem)))
	}
	if len(groups) == 1 {
		return groups[0]
	}
	last := groups[len(groups)-1]
	head := strings.Join(groups[:len(groups)-1], ", ")
	if rem > 0 && (rem < 100 || rem%100 == 0) {
		return head + " e " + last
	}
	return head + " " + last
}

// threeDigitsPTBR spells an integer from 1 to 999 in Brazilian Portuguese.
func threeDigitsPTBR(n int) string {
	if n == 100 {
		return "cem"
	}
	var parts []string
	if h := n / 100; h > 0 {
		parts = append(parts, ptBRHundreds[h])
		n %= 100
	}
	if n >= 20 {
		parts = append(parts, ptBRTens[n/10])
		if u := n % 10; u > 0 {
			parts = append(parts, ptBRUnits[u])
		}
	} else if n > 0 {
		parts = append(parts, ptBRUnits[n])
	}
	return strings.Join(parts, " e ")
}
