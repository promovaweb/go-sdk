package openapi_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func sampleDocument() *openapi.Document {
	return openapi.NewDocument("Billing API", "1.2.0").
		AddServer("https://api.exemplo.com/v1", "Produção").
		AddSchema("Invoice", &openapi.Schema{
			Type: "object",
			Properties: map[string]*openapi.Schema{
				"id":     {Type: "string"},
				"amount": {Type: "integer", Format: "int64"},
			},
			Required: []string{"id", "amount"},
		}).
		AddOperation(http.MethodPost, "/invoices", &openapi.Operation{
			OperationID: "createInvoice",
			Summary:     "Cria uma fatura",
			Tags:        []string{"billing"},
			RequestBody: &openapi.RequestBody{
				Required: true,
				Content: map[string]*openapi.MediaType{
					"application/json": {
						Schema: &openapi.Schema{Ref: "#/components/schemas/Invoice"},
					},
				},
			},
			Responses: map[string]*openapi.Response{
				"201": {Description: "Fatura criada"},
			},
		}).
		AddOperation(http.MethodGet, "/invoices/{id}", &openapi.Operation{
			OperationID: "getInvoice",
			Summary:     "Obtém uma fatura",
			Tags:        []string{"billing"},
			Parameters: []openapi.Parameter{
				{
					Name:     "id",
					In:       "path",
					Required: true,
					Schema:   &openapi.Schema{Type: "string"},
				},
			},
			Responses: map[string]*openapi.Response{
				"200": {Description: "Fatura encontrada"},
			},
		}).
		AddOperation(http.MethodGet, "/invoices", &openapi.Operation{
			OperationID: "listInvoices",
			Summary:     "Lista faturas",
			Tags:        []string{"billing", "read"},
			Responses: map[string]*openapi.Response{
				"200": {Description: "Lista de faturas"},
			},
		})
}

func TestBuilderAndParseJSON(t *testing.T) {
	doc := sampleDocument()

	if doc.OpenAPI != openapi.DefaultVersion {
		t.Fatalf("OpenAPI = %q, esperado %q", doc.OpenAPI, openapi.DefaultVersion)
	}
	if len(doc.Servers) != 1 || doc.Servers[0].URL != "https://api.exemplo.com/v1" {
		t.Fatalf("Servers inesperados: %+v", doc.Servers)
	}
	if doc.Components == nil || doc.Components.Schemas["Invoice"] == nil {
		t.Fatalf("Schema Invoice não registrado")
	}

	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("json.Marshal falhou: %v", err)
	}

	parsed, err := openapi.ParseJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ParseJSON falhou: %v", err)
	}
	if parsed.Info.Title != "Billing API" || parsed.Info.Version != "1.2.0" {
		t.Fatalf("Info divergente após ParseJSON: %+v", parsed.Info)
	}
	if errs := openapi.Validate(parsed); len(errs) != 0 {
		t.Fatalf("Validate retornou erros inesperados: %v", errs)
	}
}

func TestParseJSONErrors(t *testing.T) {
	if _, err := openapi.ParseJSON(nil); !errors.Is(err, openapi.ErrNilReader) {
		t.Fatalf("esperado ErrNilReader, obtido: %v", err)
	}
	if _, err := openapi.ParseJSON(strings.NewReader("{invalido")); err == nil {
		t.Fatalf("esperado erro para JSON inválido")
	}
}

func TestValidate(t *testing.T) {
	t.Run("documento nulo", func(t *testing.T) {
		errs := openapi.Validate(nil)
		if len(errs) != 1 || errs[0].Path != "document" {
			t.Fatalf("erros inesperados: %+v", errs)
		}
	})

	t.Run("documento valido", func(t *testing.T) {
		if errs := openapi.Validate(sampleDocument()); len(errs) != 0 {
			t.Fatalf("esperado 0 erros, obtido: %+v", errs)
		}
	})

	t.Run("multiplas inconsistencias", func(t *testing.T) {
		doc := &openapi.Document{
			OpenAPI: "3.0.3",
			Info:    openapi.Info{},
			Servers: []openapi.Server{{URL: ""}},
			Paths: map[string]*openapi.PathItem{
				"sem-barra": {
					Get: &openapi.Operation{
						OperationID: "dupOp",
						Parameters: []openapi.Parameter{
							{Name: "", In: "invalido"},
							{Name: "id", In: "path", Required: false},
						},
					},
				},
				"/dup": {
					Post: &openapi.Operation{
						OperationID: "dupOp",
						Responses:   map[string]*openapi.Response{"200": {Description: "ok"}},
					},
				},
			},
		}

		errs := openapi.Validate(doc)
		if len(errs) < 7 {
			t.Fatalf("esperado ao menos 7 erros de validação, obtido %d: %+v", len(errs), errs)
		}
		for _, e := range errs {
			if e.Error() == "" {
				t.Fatalf("ValidationError.Error() vazio: %+v", e)
			}
		}
	})
}

func TestOperationsAndFindOperation(t *testing.T) {
	doc := sampleDocument()

	ops := doc.Operations()
	if len(ops) != 3 {
		t.Fatalf("len(Operations) = %d, esperado 3", len(ops))
	}

	// Ordem esperada: (/invoices GET), (/invoices POST), (/invoices/{id} GET)
	expected := []struct {
		method string
		path   string
		id     string
	}{
		{http.MethodGet, "/invoices", "listInvoices"},
		{http.MethodPost, "/invoices", "createInvoice"},
		{http.MethodGet, "/invoices/{id}", "getInvoice"},
	}
	for i, want := range expected {
		got := ops[i]
		if got.Method != want.method || got.Path != want.path || got.OperationID != want.id {
			t.Fatalf("ops[%d] = %+v, esperado %+v", i, got, want)
		}
	}

	// Cópia defensiva de Tags
	ops[0].Tags[0] = "mutado"
	if doc.Paths["/invoices"].Get.Tags[0] != "billing" {
		t.Fatalf("mutação em OperationSummary.Tags vazou para o Document")
	}

	summary, op, ok := doc.FindOperation("getInvoice")
	if !ok || op == nil {
		t.Fatalf("FindOperation(getInvoice) não encontrou operação")
	}
	if summary.Method != http.MethodGet || summary.Path != "/invoices/{id}" || summary.Summary != "Obtém uma fatura" {
		t.Fatalf("summary inesperado: %+v", summary)
	}

	if _, _, found := doc.FindOperation("inexistente"); found {
		t.Fatalf("FindOperation(inexistente) não deveria encontrar operação")
	}
}

func TestHandlerETagAndConcurrency(t *testing.T) {
	doc := sampleDocument()
	h := openapi.Handler(doc)

	// GET inicial
	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, esperado application/json", ct)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("ETag ausente na resposta")
	}

	parsed, err := openapi.ParseJSON(rec.Body)
	if err != nil {
		t.Fatalf("resposta do Handler não é JSON válido: %v", err)
	}
	if parsed.Info.Title != "Billing API" {
		t.Fatalf("título inesperado na resposta: %q", parsed.Info.Title)
	}

	// If-None-Match -> 304 Not Modified
	req304 := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)

	if rec304.Code != http.StatusNotModified {
		t.Fatalf("status com If-None-Match = %d, esperado 304", rec304.Code)
	}
	if rec304.Body.Len() != 0 {
		t.Fatalf("corpo em 304 deveria ser vazio, obtido %d bytes", rec304.Body.Len())
	}

	// HEAD -> 200 sem corpo
	reqHead := httptest.NewRequest(http.MethodHead, "/openapi.json", nil)
	recHead := httptest.NewRecorder()
	h.ServeHTTP(recHead, reqHead)
	if recHead.Code != http.StatusOK || recHead.Body.Len() != 0 {
		t.Fatalf("HEAD inesperado: status=%d body=%d", recHead.Code, recHead.Body.Len())
	}

	// POST -> 405 Method Not Allowed
	reqPost := httptest.NewRequest(http.MethodPost, "/openapi.json", nil)
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, esperado 405", recPost.Code)
	}

	// Concorrência sob -race
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusOK || w.Header().Get("ETag") != etag {
				t.Errorf("resposta concorrente inesperada: status=%d etag=%q", w.Code, w.Header().Get("ETag"))
			}

			r304 := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
			r304.Header.Set("If-None-Match", etag)
			w304 := httptest.NewRecorder()
			h.ServeHTTP(w304, r304)
			if w304.Code != http.StatusNotModified {
				t.Errorf("resposta concorrente 304 inesperada: status=%d", w304.Code)
			}
		}()
	}
	wg.Wait()
}
