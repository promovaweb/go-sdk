package tmpl_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	tmpl "github.com/promovaweb/go-sdk/core/template"
)

type customer struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

type order struct {
	Total   int64    `json:"total"`
	Cliente customer `json:"cliente"`
}

func TestRenderTextAndDotNotation(t *testing.T) {
	eng := tmpl.New()

	t.Run("map", func(t *testing.T) {
		src := "Olá {{cliente.nome}}, pedido {{pedido.total | money_brl}}!"
		got, err := eng.RenderText(src, map[string]any{
			"cliente": map[string]string{"nome": "Ana"},
			"pedido":  map[string]any{"total": int64(123456)},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "Olá Ana, pedido R$ 1.234,56!"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("struct_field_and_json_tag", func(t *testing.T) {
		src := "{{cliente.nome}} <{{cliente.email}}> - {{total | money_brl}}"
		data := order{
			Total: 5000,
			Cliente: customer{
				Nome:  "Bruno",
				Email: "bruno@example.com",
			},
		}
		got, err := eng.RenderText(src, data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "Bruno <bruno@example.com> - R$ 50,00"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestRenderHTMLAntiXSS(t *testing.T) {
	eng := tmpl.New()
	src := `<p>{{msg}}</p><div class="a">{{{raw1}}}</div><div class="b">{{&raw2}}</div>`
	data := map[string]any{
		"msg":  `<script>alert("xss")</script>`,
		"raw1": `<strong>ok</strong>`,
		"raw2": `<em>raw</em>`,
	}
	got, err := eng.RenderHTML(src, data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(got, "<script>") {
		t.Fatalf("expected script tag to be escaped, got %q", got)
	}
	if !strings.Contains(got, `&lt;script&gt;alert(&#34;xss&#34;)&lt;/script&gt;`) {
		t.Fatalf("expected HTML-escaped msg, got %q", got)
	}
	if !strings.Contains(got, `<strong>ok</strong>`) || !strings.Contains(got, `<em>raw</em>`) {
		t.Fatalf("expected raw sections to remain unescaped, got %q", got)
	}
}

func TestSectionsLoopsAndInverted(t *testing.T) {
	eng := tmpl.New()
	src := `{{! comentario ignorado }}{{#itens}}[{{.}}]{{/itens}}{{^itens}}Vazio{{/itens}}`

	got, err := eng.RenderText(src, map[string]any{"itens": []string{"a", "b", "c"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "[a][b][c]" {
		t.Fatalf("got %q, want %q", got, "[a][b][c]")
	}

	gotEmpty, err := eng.RenderText(src, map[string]any{"itens": []string{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotEmpty != "Vazio" {
		t.Fatalf("got %q, want %q", gotEmpty, "Vazio")
	}

	gotCond, err := eng.RenderText(`{{#ativo}}ON{{/ativo}}{{^ativo}}OFF{{/ativo}}`, map[string]any{"ativo": true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotCond != "ON" {
		t.Fatalf("got %q, want ON", gotCond)
	}
}

func TestPartialsAndCycleDetection(t *testing.T) {
	t.Run("fs_loader", func(t *testing.T) {
		fsys := fstest.MapFS{
			"rodape.mustache": &fstest.MapFile{Data: []byte("Equipe {{empresa}}")},
		}
		eng := tmpl.New(tmpl.WithPartialsFS(fsys))
		got, err := eng.RenderText("Oi! {{> rodape}}", map[string]any{"empresa": "Promovaweb"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "Oi! Equipe Promovaweb" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("cycle_max_depth", func(t *testing.T) {
		eng := tmpl.New(
			tmpl.WithMaxDepth(4),
			tmpl.WithPartials(func(name string) (string, error) {
				if name == "loop" {
					return "{{> loop}}", nil
				}
				return "", tmpl.ErrPartialNotFound
			}),
		)
		_, err := eng.RenderText("{{> loop}}", nil)
		if !errors.Is(err, tmpl.ErrMaxDepthExceeded) {
			t.Fatalf("expected ErrMaxDepthExceeded, got %v", err)
		}
	})

	t.Run("missing_partial", func(t *testing.T) {
		eng := tmpl.New(tmpl.WithPartialsFS(fstest.MapFS{}))
		_, err := eng.RenderText("{{> nao_existe}}", nil)
		if !errors.Is(err, tmpl.ErrPartialNotFound) {
			t.Fatalf("expected ErrPartialNotFound, got %v", err)
		}
	})
}

func TestMaxOutputBytes(t *testing.T) {
	eng := tmpl.New(tmpl.WithMaxOutputBytes(16))
	_, err := eng.RenderText("{{texto}}", map[string]any{"texto": strings.Repeat("x", 32)})
	if !errors.Is(err, tmpl.ErrMaxOutputExceeded) {
		t.Fatalf("expected ErrMaxOutputExceeded, got %v", err)
	}
}

func TestFiltersBuiltinAndCustom(t *testing.T) {
	eng := tmpl.New()
	eng.RegisterFilter("exclaim", func(val any, arg string) (any, error) {
		return fmt.Sprint(val) + "!" + arg, nil
	})

	dt := time.Date(2027, 1, 15, 10, 30, 0, 0, time.UTC)
	cases := []struct {
		src  string
		data map[string]any
		want string
	}{
		{`{{nome | trim | upper}}`, map[string]any{"nome": "  ana  "}, "ANA"},
		{`{{slug | lower}}`, map[string]any{"slug": "FOO-BAR"}, "foo-bar"},
		{`{{titulo | title}}`, map[string]any{"titulo": "ola mundo go"}, "Ola Mundo Go"},
		{`{{texto | truncate:5}}`, map[string]any{"texto": "abcdefgh"}, "abcde"},
		{`{{apelido | default:"Cliente"}}`, map[string]any{}, "Cliente"},
		{`{{valor | money_brl}}`, map[string]any{"valor": int64(123456)}, "R$ 1.234,56"},
		{`{{valor | money_brl}}`, map[string]any{"valor": int64(-99)}, "-R$ 0,99"},
		{`{{data | date_br}}`, map[string]any{"data": dt}, "15/01/2027"},
		{`{{data | date_br}}`, map[string]any{"data": "2027-02-28T12:00:00Z"}, "28/02/2027"},
		{`{{msg | exclaim:"!"}}`, map[string]any{"msg": "oi"}, "oi!!"},
	}

	for _, tc := range cases {
		got, err := eng.RenderText(tc.src, tc.data)
		if err != nil {
			t.Fatalf("src=%q unexpected error: %v", tc.src, err)
		}
		if got != tc.want {
			t.Fatalf("src=%q got %q, want %q", tc.src, got, tc.want)
		}
	}

	_, err := eng.RenderText(`{{x | nao_existe}}`, map[string]any{"x": 1})
	if !errors.Is(err, tmpl.ErrUnknownFilter) {
		t.Fatalf("expected ErrUnknownFilter, got %v", err)
	}
}

func TestExtractVariablesAndStrictMissing(t *testing.T) {
	src := `{{! ignore }}Olá {{cliente.nome | upper}}, {{pedido.total}}, {{cliente.nome}}, {{#itens}}{{.}}{{/itens}}`
	vars := tmpl.ExtractVariables(src)
	want := []string{"cliente.nome", "itens", "pedido.total"}
	if !slices.Equal(vars, want) {
		t.Fatalf("got %v, want %v", vars, want)
	}

	err := tmpl.ValidateVars(src, map[string]any{
		"cliente": map[string]any{"nome": "Ana"},
	})
	if !errors.Is(err, tmpl.ErrMissingVariable) {
		t.Fatalf("expected ErrMissingVariable, got %v", err)
	}

	eng := tmpl.New(tmpl.WithStrictMissing(true))
	_, err = eng.RenderText("Olá {{nome}}", map[string]any{})
	if !errors.Is(err, tmpl.ErrMissingVariable) {
		t.Fatalf("expected ErrMissingVariable, got %v", err)
	}
}

func TestConcurrency(t *testing.T) {
	eng := tmpl.New(tmpl.WithStrictMissing(true))
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			got, err := eng.RenderHTML("<b>{{nome | upper}}</b> #{{id}}", map[string]any{
				"nome": "user",
				"id":   id,
			})
			if err != nil {
				t.Errorf("goroutine %d error: %v", id, err)
				return
			}
			want := fmt.Sprintf("<b>USER</b> #%d", id)
			if got != want {
				t.Errorf("goroutine %d got %q, want %q", id, got, want)
			}
		}(i)
	}
	wg.Wait()
}
