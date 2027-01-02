package brand

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"
)

func TestParseHexColor(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    RGB
		wantErr bool
	}{
		{name: "black 6 digits", input: "#000000", want: RGB{0, 0, 0}},
		{name: "white 6 digits", input: "#FFFFFF", want: RGB{255, 255, 255}},
		{name: "lowercase 6 digits", input: "#1a2b3c", want: RGB{0x1a, 0x2b, 0x3c}},
		{name: "shorthand 3 digits", input: "#f0a", want: RGB{0xff, 0x00, 0xaa}},
		{name: "shorthand with spaces", input: "  #0F8  ", want: RGB{0x00, 0xff, 0x88}},
		{name: "missing hash", input: "FFFFFF", wantErr: true},
		{name: "wrong length", input: "#1234", wantErr: true},
		{name: "invalid char 3", input: "#ggg", wantErr: true},
		{name: "invalid char 6", input: "#12345z", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseHexColor(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("esperava erro para %q, mas obteve %+v", tc.input, got)
				}
				if !errors.Is(err, ErrInvalidHexColor) {
					t.Fatalf("esperava ErrInvalidHexColor, obteve %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado para %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParseHexColor(%q) = %+v, esperado %+v", tc.input, got, tc.want)
			}
		})
	}
}

func TestContrastRatioAndWCAG(t *testing.T) {
	black := RGB{0, 0, 0}
	white := RGB{255, 255, 255}

	if got := RelativeLuminance(black); got != 0 {
		t.Fatalf("RelativeLuminance(black) = %v, esperado 0", got)
	}
	if got := RelativeLuminance(white); math.Abs(got-1.0) > 1e-9 {
		t.Fatalf("RelativeLuminance(white) = %v, esperado 1", got)
	}

	ratio := ContrastRatio(black, white)
	if math.Abs(ratio-21.0) > 1e-9 {
		t.Fatalf("ContrastRatio(black, white) = %v, esperado 21.0", ratio)
	}

	// Ordem dos argumentos não deve alterar o resultado.
	if rev := ContrastRatio(white, black); math.Abs(rev-21.0) > 1e-9 {
		t.Fatalf("ContrastRatio(white, black) = %v, esperado 21.0", rev)
	}

	// Mesma cor deve ter contraste 1.0.
	if same := ContrastRatio(black, black); math.Abs(same-1.0) > 1e-9 {
		t.Fatalf("ContrastRatio(black, black) = %v, esperado 1.0", same)
	}

	if !MeetsAA(black, white, false) || !MeetsAA(black, white, true) {
		t.Fatal("preto/branco deveria atender WCAG AA")
	}
	if !MeetsAAA(black, white, false) || !MeetsAAA(black, white, true) {
		t.Fatal("preto/branco deveria atender WCAG AAA")
	}

	// Cinza médio sobre branco (~3.95:1): passa AA largeText (>=3.0), falha AA normal (<4.5) e falha AAA.
	midGray, err := ParseHexColor("#808080")
	if err != nil {
		t.Fatal(err)
	}
	if !MeetsAA(midGray, white, true) {
		t.Fatal("#808080 sobre #FFFFFF deveria atender AA largeText")
	}
	if MeetsAA(midGray, white, false) {
		t.Fatal("#808080 sobre #FFFFFF não deveria atender AA texto normal")
	}
	if MeetsAAA(midGray, white, true) || MeetsAAA(midGray, white, false) {
		t.Fatal("#808080 sobre #FFFFFF não deveria atender AAA")
	}

	// Cinza escuro sobre branco (~5.74:1): passa AA normal e AAA largeText, falha AAA normal.
	darkGray, err := ParseHexColor("#666666")
	if err != nil {
		t.Fatal(err)
	}
	if !MeetsAA(darkGray, white, false) {
		t.Fatal("#666666 sobre #FFFFFF deveria atender AA normal")
	}
	if !MeetsAAA(darkGray, white, true) {
		t.Fatal("#666666 sobre #FFFFFF deveria atender AAA largeText")
	}
	if MeetsAAA(darkGray, white, false) {
		t.Fatal("#666666 sobre #FFFFFF não deveria atender AAA normal")
	}
}

func TestValidate(t *testing.T) {
	valid := Brand{
		Name:    "Promovaweb",
		Tagline: "Engenharia de software",
		Palette: Palette{
			Primary:    "#0F62FE",
			Secondary:  "#393939",
			Background: "#FFFFFF",
			Surface:    "#F4F4F4",
			Text:       "#161616",
			Custom: map[string]string{
				"highlight": "#FFD700",
			},
		},
	}
	if errs := valid.Validate(); len(errs) != 0 {
		t.Fatalf("marca válida retornou erros: %+v", errs)
	}

	invalid := Brand{
		Name: "",
		Palette: Palette{
			Primary:    "not-a-color",
			Background: "#FFFFFF",
			Surface:    "#222222",
			Text:       "#CCCCCC", // baixo contraste com #FFFFFF e com #222222? (#CCC vs #FFF ~1.6:1)
			Accent:     "#ZZZ",
			Custom: map[string]string{
				"bad": "123456",
			},
		},
	}
	errs := invalid.Validate()
	if len(errs) < 4 {
		t.Fatalf("esperava ao menos 4 erros de validação, obteve %d: %+v", len(errs), errs)
	}

	fields := make(map[string]bool)
	for _, e := range errs {
		if e.Error() == "" {
			t.Fatal("ValidationError.Error() não deveria ser vazio")
		}
		fields[e.Field] = true
	}
	for _, expected := range []string{"name", "palette.primary", "palette.accent", "palette.custom.bad", "palette.text"} {
		if !fields[expected] {
			t.Errorf("esperava erro no campo %q, erros: %+v", expected, errs)
		}
	}
}

func TestExportCSSDeterministic(t *testing.T) {
	b := Brand{
		Name: "Acme",
		Palette: Palette{
			Primary:    "#0F62FE",
			Background: "#FFFFFF",
			Text:       "#111111",
			Custom: map[string]string{
				"zeta":  "#123456",
				"alpha": "#654321",
			},
		},
		Typography: Typography{
			HeadingFont: "Inter, sans-serif",
			BodyFont:    "Inter, sans-serif",
			MonoFont:    "JetBrains Mono, monospace",
			BaseSize:    "16px",
			Scale:       1.25,
		},
	}

	first := b.ExportCSS()
	for i := 0; i < 20; i++ {
		if got := b.ExportCSS(); got != first {
			t.Fatalf("ExportCSS não determinístico na iteração %d:\n%s\nvs\n%s", i, got, first)
		}
	}

	expectedLines := []string{
		":root {",
		"  --brand-color-alpha: #654321;",
		"  --brand-color-background: #FFFFFF;",
		"  --brand-color-primary: #0F62FE;",
		"  --brand-color-text: #111111;",
		"  --brand-color-zeta: #123456;",
		"  --brand-font-body: Inter, sans-serif;",
		"  --brand-font-heading: Inter, sans-serif;",
		"  --brand-font-mono: JetBrains Mono, monospace;",
		"  --brand-font-scale: 1.25;",
		"  --brand-font-size-base: 16px;",
		"}",
	}
	want := strings.Join(expectedLines, "\n") + "\n"
	if first != want {
		t.Fatalf("ExportCSS() divergente.\nObtido:\n%s\nEsperado:\n%s", first, want)
	}
}

func TestExportJSONAndConcurrentRead(t *testing.T) {
	b := Brand{
		Name:    "Acme",
		Tagline: "Build fast",
		Palette: Palette{
			Primary:    "#0F62FE",
			Background: "#FFFFFF",
			Text:       "#111111",
		},
		Logos: Logos{
			Light:  "https://cdn.example.com/logo-light.svg",
			Dark:   "https://cdn.example.com/logo-dark.svg",
			Icon:   "https://cdn.example.com/icon.svg",
			Social: "https://cdn.example.com/og.png",
		},
		Voice: Voice{
			Tone:       "Direto e técnico",
			Guidelines: []string{"Usar frases curtas", "Evitar jargões desnecessários"},
		},
	}

	data, err := b.ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON falhou: %v", err)
	}

	var decoded Brand
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal falhou: %v", err)
	}
	if decoded.Name != b.Name || decoded.Logos.Social != b.Logos.Social || len(decoded.Voice.Guidelines) != 2 {
		t.Fatalf("round-trip JSON divergente: %+v", decoded)
	}

	// Exercita chamadas concorrentes para validação com -race.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = b.Validate()
			_ = b.ExportCSS()
			_, _ = b.ExportJSON()
		}()
	}
	wg.Wait()
}
