package slug

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

func TestSlugifyPTBRAndOptions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		opts  []Option
		want  string
	}{
		{
			name:  "pt-br acentos e cedilha",
			input: "Programação em Go: Ação, Coração & Soluções!",
			want:  "programacao-em-go-acao-coracao-solucoes",
		},
		{
			name:  "todos os acentos latinos comuns",
			input: "ÁÀÂÃ ÉÊ Í ÓÔÕ ÚÜ Ç Ñ ß Æ Œ",
			want:  "aaaa-ee-i-ooo-uu-c-n-ss-ae-oe",
		},
		{
			name:  "separador underscore",
			input: "Olá Mundo Go!",
			opts:  []Option{WithSeparator('_')},
			want:  "ola_mundo_go",
		},
		{
			name:  "preservar maiusculas",
			input: "Café Com Leite",
			opts:  []Option{WithLowercase(false)},
			want:  "Cafe-Com-Leite",
		},
		{
			name:  "max length inteligente em fronteira de palavra",
			input: "guia completo de desenvolvimento em go",
			opts:  []Option{WithMaxLength(20)},
			want:  "guia-completo-de",
		},
		{
			name:  "max length sem separador",
			input: "supercalifragilistico",
			opts:  []Option{WithMaxLength(10)},
			want:  "supercalif",
		},
		{
			name:  "apenas simbolos retorna vazio",
			input: "!!!@@@###",
			want:  "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Slugify(tc.input, tc.opts...)
			if got != tc.want {
				t.Fatalf("Slugify(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestRandomCode(t *testing.T) {
	code, err := RandomCode(8, "")
	if err != nil {
		t.Fatalf("RandomCode error: %v", err)
	}
	if len(code) != 8 {
		t.Fatalf("len = %d, want 8", len(code))
	}
	for _, r := range code {
		if !strings.ContainsRune(DefaultAlphabet, r) {
			t.Fatalf("unexpected char %q in %q", r, code)
		}
	}

	if _, err := RandomCode(0, ""); !errors.Is(err, ErrInvalidSlug) {
		t.Fatalf("expected ErrInvalidSlug for length 0, got %v", err)
	}
}

func TestGeneratorModes(t *testing.T) {
	t.Run("ModeText", func(t *testing.T) {
		g := NewGenerator(WithMode(ModeText))
		got, err := g.Generate("Configuração Avançada")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "configuracao-avancada" {
			t.Fatalf("got %q, want %q", got, "configuracao-avancada")
		}
		if _, err := g.Generate("!!!"); !errors.Is(err, ErrEmptySlug) {
			t.Fatalf("expected ErrEmptySlug, got %v", err)
		}
		if _, err := g.Generate("admin"); !errors.Is(err, ErrReservedSlug) {
			t.Fatalf("expected ErrReservedSlug, got %v", err)
		}
	})

	t.Run("ModeTextWithSuffix", func(t *testing.T) {
		g := NewGenerator(
			WithMode(ModeTextWithSuffix),
			WithSuffixLength(6),
			WithPrefix("art_"),
		)
		got, err := g.Generate("Título do Artigo")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.HasPrefix(got, "art_titulo-do-artigo-") {
			t.Fatalf("unexpected prefix in %q", got)
		}
		parts := strings.Split(got, "-")
		if len(parts[len(parts)-1]) != 6 {
			t.Fatalf("expected 6-char suffix in %q", got)
		}
	})

	t.Run("ModeRandom", func(t *testing.T) {
		g := NewGenerator(
			WithMode(ModeRandom),
			WithPrefix("usr_"),
			WithRandomLength(8),
		)
		got, err := g.Generate("ignorado")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.HasPrefix(got, "usr_") || len(got) != 12 {
			t.Fatalf("unexpected random id %q", got)
		}
	})
}

func TestValidateAndReserved(t *testing.T) {
	reserved := DefaultReserved()
	if len(reserved) != 26 {
		t.Fatalf("expected 26 default reserved words, got %d", len(reserved))
	}
	// Mutar a cópia retornada não deve afetar o pacote.
	reserved[0] = "mutated"
	if DefaultReserved()[0] != "admin" {
		t.Fatalf("DefaultReserved returned shared backing slice")
	}

	if err := Validate(""); !errors.Is(err, ErrEmptySlug) {
		t.Fatalf("expected ErrEmptySlug, got %v", err)
	}
	if err := Validate("admin"); !errors.Is(err, ErrReservedSlug) {
		t.Fatalf("expected ErrReservedSlug for admin, got %v", err)
	}
	if err := Validate("interno", WithReserved("interno")); !errors.Is(err, ErrReservedSlug) {
		t.Fatalf("expected ErrReservedSlug for custom word, got %v", err)
	}
	if !IsValid("admin", WithoutDefaultReserved()) {
		t.Fatalf("expected admin to be valid when default reserved disabled")
	}
	if err := Validate("-invalido"); !errors.Is(err, ErrInvalidSlug) {
		t.Fatalf("expected ErrInvalidSlug for leading sep, got %v", err)
	}
	if err := Validate("a--b"); !errors.Is(err, ErrInvalidSlug) {
		t.Fatalf("expected ErrInvalidSlug for double sep, got %v", err)
	}
	if err := Validate("ab", WithMinLength(3)); !errors.Is(err, ErrInvalidSlug) {
		t.Fatalf("expected ErrInvalidSlug for minLength, got %v", err)
	}
	if err := Validate("abcdef", WithMaxLength(5)); !errors.Is(err, ErrInvalidSlug) {
		t.Fatalf("expected ErrInvalidSlug for maxLength, got %v", err)
	}
	if !IsValid("meu-slug-valido-123") {
		t.Fatalf("expected valid slug")
	}
}

func TestGenerateUnique(t *testing.T) {
	ctx := context.Background()

	t.Run("CollisionSequential", func(t *testing.T) {
		taken := map[string]bool{
			"meu-post":   true,
			"meu-post-2": true,
		}
		checker := CheckerFunc(func(_ context.Context, s string) (bool, error) {
			return taken[s], nil
		})

		g := NewGenerator(WithCollisionStrategy(CollisionSequential))
		got, err := g.GenerateUnique(ctx, "Meu Post", checker)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "meu-post-3" {
			t.Fatalf("got %q, want %q", got, "meu-post-3")
		}
	})

	t.Run("CollisionRandomSuffix", func(t *testing.T) {
		taken := map[string]bool{"meu-post": true}
		checker := CheckerFunc(func(_ context.Context, s string) (bool, error) {
			return taken[s], nil
		})

		g := NewGenerator(
			WithCollisionStrategy(CollisionRandomSuffix),
			WithSuffixLength(4),
		)
		got, err := g.GenerateUnique(ctx, "Meu Post", checker)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.HasPrefix(got, "meu-post-") || len(got) != len("meu-post-")+4 {
			t.Fatalf("unexpected slug %q", got)
		}
	})

	t.Run("ErrMaxAttemptsExceeded", func(t *testing.T) {
		alwaysTaken := CheckerFunc(func(_ context.Context, _ string) (bool, error) {
			return true, nil
		})
		g := NewGenerator(WithMaxAttempts(3))
		_, err := g.GenerateUnique(ctx, "Post", alwaysTaken)
		if !errors.Is(err, ErrMaxAttemptsExceeded) {
			t.Fatalf("expected ErrMaxAttemptsExceeded, got %v", err)
		}
	})
}

// Driver database/sql/driver em memória apenas para testes offline do SQLChecker.
type memSlugDriver struct {
	mu       sync.RWMutex
	existing map[string]bool
	lastSQL  string
	lastArgs []driver.NamedValue
}

func (d *memSlugDriver) Open(_ string) (driver.Conn, error) {
	return &memSlugConn{drv: d}, nil
}

type memSlugConn struct {
	drv *memSlugDriver
}

func (c *memSlugConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *memSlugConn) Close() error                        { return nil }
func (c *memSlugConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *memSlugConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.drv.mu.Lock()
	c.drv.lastSQL = query
	c.drv.lastArgs = append([]driver.NamedValue(nil), args...)
	var slugVal string
	if len(args) > 0 {
		slugVal, _ = args[0].Value.(string)
	}
	found := c.drv.existing[slugVal]
	c.drv.mu.Unlock()

	if !found {
		return &memSlugRows{done: true}, nil
	}
	return &memSlugRows{done: false}, nil
}

type memSlugRows struct {
	done bool
}

func (r *memSlugRows) Columns() []string { return []string{"exists"} }
func (r *memSlugRows) Close() error      { return nil }
func (r *memSlugRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = int64(1)
	return nil
}

func TestSQLChecker(t *testing.T) {
	drv := &memSlugDriver{
		existing: map[string]bool{
			"artigo-existente": true,
		},
	}
	sql.Register("slug_mem_test_driver", drv)
	db, err := sql.Open("slug_mem_test_driver", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	t.Run("anti-SQLi validacao de identificadores", func(t *testing.T) {
		badIDs := []string{
			"",
			"123abc",
			"posts; DROP TABLE users;--",
			"posts WHERE 1=1",
			"my-table",
		}
		for _, bad := range badIDs {
			if _, err := NewSQLChecker(db, bad, "slug"); !errors.Is(err, ErrInvalidIdentifier) {
				t.Fatalf("table %q: expected ErrInvalidIdentifier, got %v", bad, err)
			}
			if _, err := NewSQLChecker(db, "posts", bad); !errors.Is(err, ErrInvalidIdentifier) {
				t.Fatalf("column %q: expected ErrInvalidIdentifier, got %v", bad, err)
			}
			if _, err := NewSQLChecker(db, "posts", "slug", WithTenantFilter(bad, "t1")); !errors.Is(err, ErrInvalidIdentifier) {
				t.Fatalf("tenantCol %q: expected ErrInvalidIdentifier, got %v", bad, err)
			}
			if _, err := NewSQLChecker(db, "posts", "slug", WithExcludeID(bad, 10)); !errors.Is(err, ErrInvalidIdentifier) {
				t.Fatalf("idCol %q: expected ErrInvalidIdentifier, got %v", bad, err)
			}
		}
	})

	t.Run("query com PlaceholderQuestion e PlaceholderDollar", func(t *testing.T) {
		cQ, err := NewSQLChecker(db, "posts", "slug",
			WithTenantFilter("tenant_id", "t-1"),
			WithExcludeID("id", 42),
			WithPlaceholderStyle(PlaceholderQuestion),
		)
		if err != nil {
			t.Fatalf("NewSQLChecker: %v", err)
		}
		q, args := cQ.BuildQuery("meu-slug")
		wantQ := "SELECT 1 FROM posts WHERE slug = ? AND tenant_id = ? AND id <> ? LIMIT 1"
		if q != wantQ || len(args) != 3 {
			t.Fatalf("got query=%q args=%v", q, args)
		}

		cD, err := NewSQLChecker(db, "posts", "slug",
			WithTenantFilter("tenant_id", "t-1"),
			WithExcludeID("id", 42),
			WithPlaceholderStyle(PlaceholderDollar),
		)
		if err != nil {
			t.Fatalf("NewSQLChecker dollar: %v", err)
		}
		qD, argsD := cD.BuildQuery("meu-slug")
		wantQD := "SELECT 1 FROM posts WHERE slug = $1 AND tenant_id = $2 AND id <> $3 LIMIT 1"
		if qD != wantQD || len(argsD) != 3 {
			t.Fatalf("got query=%q args=%v", qD, argsD)
		}
	})

	t.Run("execucao real com driver em memoria", func(t *testing.T) {
		checker, err := NewSQLChecker(db, "posts", "slug", WithTenantFilter("tenant_id", "t1"))
		if err != nil {
			t.Fatalf("NewSQLChecker: %v", err)
		}
		ctx := context.Background()

		exists, err := checker.Exists(ctx, "artigo-existente")
		if err != nil || !exists {
			t.Fatalf("expected exists=true, err=nil; got exists=%v err=%v", exists, err)
		}
		exists, err = checker.Exists(ctx, "artigo-novo")
		if err != nil || exists {
			t.Fatalf("expected exists=false, err=nil; got exists=%v err=%v", exists, err)
		}

		g := NewGenerator()
		unique, err := g.GenerateUnique(ctx, "Artigo Existente", checker)
		if err != nil {
			t.Fatalf("GenerateUnique: %v", err)
		}
		if unique != "artigo-existente-2" {
			t.Fatalf("got %q, want artigo-existente-2", unique)
		}
	})
}

func TestMemoryHistoryStore(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryHistoryStore()

	// Cadeia de renomeações: A -> B -> C
	if err := store.RecordChange(ctx, HistoryEntry{
		TenantID:    "tenant-1",
		EntityType:  "post",
		EntityID:    "post-1",
		OldSlug:     "slug-a",
		CurrentSlug: "slug-b",
	}); err != nil {
		t.Fatalf("RecordChange A->B: %v", err)
	}
	if err := store.RecordChange(ctx, HistoryEntry{
		TenantID:    "tenant-1",
		EntityType:  "post",
		EntityID:    "post-1",
		OldSlug:     "slug-b",
		CurrentSlug: "slug-c",
	}); err != nil {
		t.Fatalf("RecordChange B->C: %v", err)
	}

	// Resolver A deve retornar C com redirected=true
	cur, redirected, err := store.ResolveCurrent(ctx, "tenant-1", "post", "slug-a")
	if err != nil {
		t.Fatalf("ResolveCurrent A: %v", err)
	}
	if cur != "slug-c" || !redirected {
		t.Fatalf("got (%q, %v), want (%q, true)", cur, redirected, "slug-c")
	}

	// Resolver C deve retornar C com redirected=false
	cur, redirected, err = store.ResolveCurrent(ctx, "tenant-1", "post", "slug-c")
	if err != nil {
		t.Fatalf("ResolveCurrent C: %v", err)
	}
	if cur != "slug-c" || redirected {
		t.Fatalf("got (%q, %v), want (%q, false)", cur, redirected, "slug-c")
	}

	// Listar por entidade
	entries, err := store.ListByEntity(ctx, "tenant-1", "post", "post-1")
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
}

func TestConcurrencyRace(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryHistoryStore()
	gen := NewGenerator(WithMode(ModeRandom), WithPrefix("id_"))

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				s1, err := gen.Generate("")
				if err != nil {
					t.Errorf("Generate: %v", err)
					return
				}
				s2, err := gen.Generate("")
				if err != nil {
					t.Errorf("Generate: %v", err)
					return
				}
				_ = store.RecordChange(ctx, HistoryEntry{
					TenantID:    "t1",
					EntityType:  "item",
					EntityID:    "e1",
					OldSlug:     s1,
					CurrentSlug: s2,
				})
				_, _, _ = store.ResolveCurrent(ctx, "t1", "item", s1)
				_, _ = store.ListByEntity(ctx, "t1", "item", "e1")
			}
		}(i)
	}
	wg.Wait()
}
