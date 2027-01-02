package csv_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/csv"
)

func TestDetectDelimiter(t *testing.T) {
	tests := []struct {
		name   string
		sample string
		want   rune
	}{
		{
			name:   "virgula padrao",
			sample: "nome,email,telefone\nAna,ana@exemplo.com,11999999999\n",
			want:   ',',
		},
		{
			name:   "ponto e virgula",
			sample: "nome;email;telefone\nAna;ana@exemplo.com;11999999999\n",
			want:   ';',
		},
		{
			name:   "ponto e virgula com BOM UTF-8",
			sample: "\xef\xbb\xbfnome;email;cidade\nJoão;joao@exemplo.com;São Paulo\n",
			want:   ';',
		},
		{
			name:   "ignora delimitador dentro de aspas",
			sample: "\"nome;completo\",\"email;principal\",telefone\n\"Silva;Ana\",\"ana@exemplo.com\",123\n",
			want:   ',',
		},
		{
			name:   "amostra vazia retorna virgula",
			sample: "",
			want:   ',',
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := csv.DetectDelimiter([]byte(tc.sample))
			if got != tc.want {
				t.Fatalf("DetectDelimiter() = %q, esperado %q", got, tc.want)
			}
		})
	}
}

func TestRowGetAndGetAny(t *testing.T) {
	row := csv.Row{
		Line: 2,
		Values: map[string]string{
			"E-mail": "ana@exemplo.com",
			"Nome":   "Ana Silva",
		},
	}

	if got := row.Get("E-mail"); got != "ana@exemplo.com" {
		t.Fatalf("Get exato = %q, esperado ana@exemplo.com", got)
	}
	if got := row.Get("e-mail"); got != "ana@exemplo.com" {
		t.Fatalf("Get case-insensitive = %q, esperado ana@exemplo.com", got)
	}
	if got := row.GetAny("email", "mail", "E-mail"); got != "ana@exemplo.com" {
		t.Fatalf("GetAny = %q, esperado ana@exemplo.com", got)
	}
	if got := row.GetAny("inexistente", "outro"); got != "" {
		t.Fatalf("GetAny sem match = %q, esperado vazio", got)
	}
}

type contact struct {
	Name  string
	Email string
}

func TestImportStreamingWithErrorsAndBOM(t *testing.T) {
	input := "\xef\xbb\xbfNome;E-mail\n" +
		"Ana Silva;ana@exemplo.com\n" +
		"Sem Email;\n" +
		"Bruno Costa;bruno@exemplo.com\n"

	var imported []contact
	mapper := func(r csv.Row) (contact, error) {
		email := r.GetAny("email", "E-mail")
		if email == "" {
			return contact{}, csv.RowError{
				Field:   "email",
				Message: "email obrigatório",
			}
		}
		return contact{
			Name:  r.GetAny("name", "Nome"),
			Email: email,
		}, nil
	}
	sink := func(_ context.Context, c contact) error {
		imported = append(imported, c)
		return nil
	}

	report, err := csv.Import(context.Background(), strings.NewReader(input), csv.ReadOptions{
		TrimSpace: true,
	}, mapper, sink)
	if err != nil {
		t.Fatalf("Import() retornou erro inesperado: %v", err)
	}

	if report.TotalRows != 3 {
		t.Fatalf("TotalRows = %d, esperado 3", report.TotalRows)
	}
	if report.Imported != 2 {
		t.Fatalf("Imported = %d, esperado 2", report.Imported)
	}
	if report.Skipped != 1 {
		t.Fatalf("Skipped = %d, esperado 1", report.Skipped)
	}
	if len(report.Errors) != 1 {
		t.Fatalf("len(Errors) = %d, esperado 1", len(report.Errors))
	}
	if report.Errors[0].Line != 3 || report.Errors[0].Field != "email" {
		t.Fatalf("RowError inesperado: %+v", report.Errors[0])
	}
	if len(imported) != 2 || imported[0].Name != "Ana Silva" || imported[1].Email != "bruno@exemplo.com" {
		t.Fatalf("itens importados inesperados: %+v", imported)
	}
}

func TestImportStopOnError(t *testing.T) {
	input := "nome,email\nAna,ana@exemplo.com\nInvalido,\nBruno,bruno@exemplo.com\n"

	sentinel := errors.New("email ausente")
	report, err := csv.Import(context.Background(), strings.NewReader(input), csv.ReadOptions{
		StopOnError: true,
	}, func(r csv.Row) (contact, error) {
		if r.Get("email") == "" {
			return contact{}, sentinel
		}
		return contact{Name: r.Get("nome"), Email: r.Get("email")}, nil
	}, nil)

	if !errors.Is(err, sentinel) {
		t.Fatalf("esperado erro %v, obtido %v", sentinel, err)
	}
	if report.Imported != 1 || report.Skipped != 1 || report.TotalRows != 2 {
		t.Fatalf("report inesperado com StopOnError: %+v", report)
	}
}

func TestImportMaxRows(t *testing.T) {
	input := "nome,email\nA,a@x.com\nB,b@x.com\nC,c@x.com\nD,d@x.com\n"

	report, err := csv.Import(context.Background(), strings.NewReader(input), csv.ReadOptions{
		MaxRows: 2,
	}, func(r csv.Row) (contact, error) {
		return contact{Name: r.Get("nome"), Email: r.Get("email")}, nil
	}, nil)
	if err != nil {
		t.Fatalf("Import() erro inesperado: %v", err)
	}
	if report.TotalRows != 2 || report.Imported != 2 {
		t.Fatalf("MaxRows não respeitado: %+v", report)
	}
}

func TestImportContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	input := "nome,email\nA,a@x.com\nB,b@x.com\nC,c@x.com\n"

	report, err := csv.Import(ctx, strings.NewReader(input), csv.ReadOptions{}, func(r csv.Row) (contact, error) {
		return contact{Name: r.Get("nome"), Email: r.Get("email")}, nil
	}, func(_ context.Context, _ contact) error {
		cancel()
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("esperado context.Canceled, obtido %v", err)
	}
	if report.Imported != 1 {
		t.Fatalf("esperado 1 item importado antes do cancelamento, obtido %d", report.Imported)
	}
}

func TestSanitizeCell(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"=SUM(A1:A2)", "'=SUM(A1:A2)"},
		{"+1+1", "'+1+1"},
		{"-2+3", "'-2+3"},
		{"@SUM(1,2)", "'@SUM(1,2)"},
		{"\tcmd", "'\tcmd"},
		{"\rcmd", "'\rcmd"},
		{"normal", "normal"},
		{"", ""},
	}

	for _, tc := range tests {
		if got := csv.SanitizeCell(tc.in); got != tc.want {
			t.Errorf("SanitizeCell(%q) = %q, esperado %q", tc.in, got, tc.want)
		}
	}
}

func TestExportWithBOMAndFormulaSanitization(t *testing.T) {
	items := []contact{
		{Name: "=HYPERLINK(\"http://evil\")", Email: "ana@exemplo.com"},
		{Name: "Bruno", Email: "+5511999999999"},
	}

	var buf bytes.Buffer
	err := csv.Export(
		context.Background(),
		&buf,
		[]string{"Nome", "Contato"},
		items,
		func(c contact) []string {
			return []string{c.Name, c.Email}
		},
		csv.WriteOptions{
			Delimiter:        ';',
			IncludeBOM:       true,
			SanitizeFormulas: true,
		},
	)
	if err != nil {
		t.Fatalf("Export() erro inesperado: %v", err)
	}

	out := buf.String()
	if !strings.HasPrefix(out, "\xef\xbb\xbf") {
		t.Fatalf("esperado BOM UTF-8 no início da saída")
	}
	if !strings.Contains(out, "'=HYPERLINK") {
		t.Fatalf("fórmula com '=' não foi sanitizada: %s", out)
	}
	if !strings.Contains(out, "'+5511999999999") {
		t.Fatalf("fórmula com '+' não foi sanitizada: %s", out)
	}
	if !strings.Contains(out, "Nome;Contato\n") {
		t.Fatalf("cabeçalho com delimitador ';' não encontrado: %s", out)
	}
}

func TestConcurrentImportExportRace(t *testing.T) {
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			items := []contact{
				{Name: "Ana", Email: "ana@exemplo.com"},
				{Name: "=1+1", Email: "teste@exemplo.com"},
			}
			var buf bytes.Buffer
			if err := csv.Export(context.Background(), &buf, []string{"nome", "email"}, items, func(c contact) []string {
				return []string{c.Name, c.Email}
			}, csv.WriteOptions{
				Delimiter:        ';',
				IncludeBOM:       true,
				SanitizeFormulas: true,
			}); err != nil {
				t.Errorf("Export concorrente falhou: %v", err)
				return
			}

			report, err := csv.Import(context.Background(), bytes.NewReader(buf.Bytes()), csv.ReadOptions{
				TrimSpace: true,
			}, func(r csv.Row) (contact, error) {
				return contact{Name: r.Get("nome"), Email: r.Get("email")}, nil
			}, nil)
			if err != nil {
				t.Errorf("Import concorrente falhou: %v", err)
				return
			}
			if report.Imported != 2 {
				t.Errorf("esperado 2 linhas importadas, obtido %d", report.Imported)
			}
		}()
	}

	wg.Wait()
}
