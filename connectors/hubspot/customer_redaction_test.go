package hubspot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCustomerDataRedactionByLocation proves that customer values are redacted
// based on request location (not property name) across Properties, Search
// filters/query, IDProperty identifiers (including logs), Owners.List email,
// and Files names/paths, in full-body echoes, inline phrases, and HTTP 207
// responses, including escaped quotes/accents/newlines and short values.
func TestCustomerDataRedactionByLocation(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-HubSpot-Correlation-Id", "corr-redaction-1")

		switch r.Header.Get("X-Echo-Mode") {
		case "207":
			w.WriteHeader(http.StatusMultiStatus)
			_, _ = w.Write([]byte(`{
				"status": "COMPLETE",
				"results": [{"id": "1"}],
				"numErrors": 1,
				"errors": [{
					"status": "error",
					"category": "VALIDATION_ERROR",
					"message": "Duplicate value: ` + strings.ReplaceAll(strings.ReplaceAll(string(body), `\`, `\\`), `"`, `\"`) + `",
					"context": {"cpf_do_cliente": ["12345678909"], "flag": ["true"]},
					"errors": [{"code": "DUPLICATE", "in": "cpf_do_cliente", "message": "already used 12345678909"}]
				}]
			}`))
			return
		case "phrase":
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status":   "error",
				"category": "VALIDATION_ERROR",
				"code":     "INVALID_VALUE",
				"message":  `value Observação "vip"` + "\n" + `linha 2 and 1 and true rejected for property cpf_do_cliente`,
				"errors": []map[string]any{
					{
						"code":    "INVALID_VALUE",
						"in":      "cpf_do_cliente",
						"message": `bad value true for cpf_do_cliente`,
						"context": map[string][]string{"cpf_do_cliente": {"1", `Observação "vip"` + "\n" + `linha 2`}},
					},
				},
			})
			return
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status":   "error",
				"category": "VALIDATION_ERROR",
				"code":     "BAD_INPUT",
				"message":  "echo " + string(body) + " uri=" + r.URL.RequestURI(),
			})
		}
	}))
	defer srv.Close()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	newClient := func(mode string) *Client {
		opts := []Option{
			WithBaseURL(srv.URL),
			WithAccessToken(NewSecret("pat-na1-secret-token-99")),
			WithLogger(logger),
			WithRetry(NoRetry()),
		}
		if mode != "" {
			opts = append(opts, WithHeader("X-Echo-Mode", mode))
		}
		c, err := NewClient(opts...)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		return c
	}

	assertRedacted := func(name string, err error, mustHide []string, mustKeep []string) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: expected error, got nil", name)
		}
		dump := fmt.Sprintf("%v %+v", err, err)
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			dump += " " + string(apiErr.Body) + " " + apiErr.Message
		}
		for _, secret := range mustHide {
			if strings.Contains(dump, secret) {
				t.Fatalf("%s: leaked %q in %s", name, secret, dump)
			}
		}
		for _, keep := range mustKeep {
			if !strings.Contains(dump, keep) {
				t.Fatalf("%s: lost diagnostic token %q in %s", name, keep, dump)
			}
		}
	}

	ctx := context.Background()
	c := newClient("")

	// 1. Custom properties in Create (text, number, date, quotes, accents, newlines).
	specialNote := "Observação \"vip\"\nlinha 2"
	_, _, err := c.Contacts.Create(ctx, CreateObjectParams{
		Properties: NewProperties(map[string]string{
			"cpf_do_cliente": "12345678909",
			"renda_mensal":   "8765,43",
			"hs_note_body":   specialNote,
			"filhos":         "1",
			"ativo":          "true",
		}),
	})
	assertRedacted("Create", err,
		[]string{"12345678909", "8765,43", "Observação", "linha 2"},
		[]string{"VALIDATION_ERROR", "cpf_do_cliente", "renda_mensal", "hs_note_body", "filhos", "ativo"},
	)

	// 2. Inline phrase with quotes/accents/newlines and short values ("1", "true") preserves error structure.
	cPhrase := newClient("phrase")
	_, _, err = cPhrase.Contacts.Create(ctx, CreateObjectParams{
		Properties: NewProperties(map[string]string{
			"cpf_do_cliente": specialNote,
			"filhos":         "1",
			"ativo":          "true",
		}),
	})
	assertRedacted("Phrase", err,
		[]string{"Observação", "linha 2", "and 1 and", "and true rejected"},
		[]string{"VALIDATION_ERROR", "INVALID_VALUE", "cpf_do_cliente", "http 400", "corr-redaction-1"},
	)

	// 3. HTTP 207 Multi-Status batch response redacts custom properties and short values.
	c207 := newClient("207")
	_, _, err = c207.Contacts.BatchCreate(ctx, BatchCreateObjectsParams{
		Inputs: []BatchCreateObjectInput{
			{Properties: NewProperties(map[string]string{"cpf_do_cliente": "12345678909", "flag": "true"})},
		},
	})
	assertRedacted("Batch207", err,
		[]string{"12345678909", `"true"`},
		[]string{"207", "cpf_do_cliente"},
	)

	// 4. Search Query, Value, HighValue, Values keep propertyName & operator visible.
	_, _, err = c.Contacts.Search(ctx, SearchObjectsParams{
		Query: "Diego Lima",
		FilterGroups: []SearchFilterGroup{{
			Filters: []SearchFilter{{
				PropertyName: "renda_mensal",
				Operator:     "BETWEEN",
				Value:        "10000,00",
				HighValue:    "25000,00",
				Values:       []string{"vip-tier-999", "gold-tier-888"},
			}},
		}},
	})
	assertRedacted("Search", err,
		[]string{"Diego Lima", "10000,00", "25000,00", "vip-tier-999", "gold-tier-888"},
		[]string{"renda_mensal", "BETWEEN", "VALIDATION_ERROR"},
	)

	// 5. IDProperty in Get, Update, GDPRDelete, BatchRead, BatchUpdate, BatchUpsert (plus logPath).
	_, _, err = c.Contacts.Get(ctx, "carla@exemplo.com", ObjectGetParams{IDProperty: "email"})
	assertRedacted("Get-IDProperty", err, []string{"carla@exemplo.com", "carla%40"}, []string{"idProperty=email"})

	_, _, err = c.Contacts.Update(ctx, "carla.upd@exemplo.com", UpdateObjectParams{
		IDProperty: "email",
		Properties: NewProperties(map[string]string{"custom_tag": "cliente-especial-77"}),
	})
	assertRedacted("Update-IDProperty", err, []string{"carla.upd@exemplo.com", "carla.upd%40", "cliente-especial-77"}, []string{"idProperty=email"})

	_, err = c.Contacts.GDPRDelete(ctx, GDPRDeleteParams{ObjectID: "fabio@exemplo.com", IDProperty: "email"})
	assertRedacted("GDPRDelete-IDProperty", err, []string{"fabio@exemplo.com"}, []string{"VALIDATION_ERROR"})

	_, _, err = c.Contacts.BatchRead(ctx, BatchReadObjectsParams{
		IDProperty: "email",
		Inputs:     []ObjectIDRef{{ID: "lote.read@exemplo.com"}},
	})
	assertRedacted("BatchRead-IDProperty", err, []string{"lote.read@exemplo.com"}, []string{"VALIDATION_ERROR"})

	_, _, err = c.Contacts.BatchUpdate(ctx, BatchUpdateObjectsParams{
		Inputs: []BatchUpdateObjectInput{{
			ID:         "lote.upd@exemplo.com",
			IDProperty: "email",
			Properties: NewProperties(map[string]string{"custom_a": "valor-lote-upd-11"}),
		}},
	})
	assertRedacted("BatchUpdate-IDProperty", err, []string{"lote.upd@exemplo.com", "valor-lote-upd-11"}, []string{"VALIDATION_ERROR"})

	_, _, err = c.Contacts.BatchUpsert(ctx, BatchUpsertObjectsParams{
		Inputs: []BatchUpdateObjectInput{{
			ID:         "lote.ups@exemplo.com",
			IDProperty: "email",
			Properties: NewProperties(map[string]string{"custom_b": "valor-lote-ups-22"}),
		}},
	})
	assertRedacted("BatchUpsert-IDProperty", err, []string{"lote.ups@exemplo.com", "valor-lote-ups-22"}, []string{"VALIDATION_ERROR"})

	// 6. Owners.List email filter + Files Upload/Search/Update names and paths.
	_, _, err = c.Owners.List(ctx, OwnerListParams{Email: "vendedor.privado@exemplo.com"})
	assertRedacted("Owners.List", err, []string{"vendedor.privado@exemplo.com", "vendedor.privado%40"}, []string{"VALIDATION_ERROR"})

	_, _, err = c.Files.Upload(ctx, UploadFileParams{
		Reader:     strings.NewReader("pdf"),
		FileName:   "contrato-joao-silva.pdf",
		FolderPath: "/clients/joao-silva",
	})
	assertRedacted("Files.Upload", err, []string{"contrato-joao-silva.pdf", "/clients/joao-silva"}, []string{"VALIDATION_ERROR"})

	_, _, err = c.Files.Search(ctx, FileSearchParams{
		Name: "extrato-maria.pdf",
		Path: "/privado/maria",
		URL:  "https://files.example.test/maria-doc",
	})
	assertRedacted("Files.Search", err, []string{"extrato-maria.pdf", "/privado/maria", "maria-doc"}, []string{"VALIDATION_ERROR"})

	newFileName := "rg-carlos-oliveira.pdf"
	newFolderPath := "/docs/carlos-oliveira"
	_, _, err = c.Files.Update(ctx, "9001", UpdateFileParams{
		Name:             &newFileName,
		ParentFolderPath: &newFolderPath,
	})
	assertRedacted("Files.Update", err, []string{newFileName, newFolderPath}, []string{"VALIDATION_ERROR"})

	// 7. Debug logs must NEVER contain IDProperty identifiers from Get/Update paths.
	logged := logBuf.String()
	for _, forbidden := range []string{"carla@exemplo.com", "carla.upd@exemplo.com", "pat-na1-secret-token-99"} {
		if strings.Contains(logged, forbidden) {
			t.Fatalf("debug log leaked %q: %s", forbidden, logged)
		}
	}

	// 8. Helper edge branches: empty string in scrubCustomerText, duplicate short values.
	if scrubCustomerText("", nil, []string{"1"}) != "" {
		t.Fatal("scrubCustomerText empty failed")
	}
	if got := uniqueNonEmpty("", "a", "a", "b"); len(got) != 2 {
		t.Fatalf("uniqueNonEmpty = %v", got)
	}
	_, shorts := splitCustomerValues([]string{"", "bb", "a", "aa", "bb"})
	if len(shorts) != 3 || shorts[0] != "aa" || shorts[1] != "bb" || shorts[2] != "a" {
		t.Fatalf("splitCustomerValues short sort = %v", shorts)
	}
	if got := replaceWholeWord("item123 1", "1"); got != "item123 [REDACTED]" {
		t.Fatalf("replaceWholeWord = %q", got)
	}
	batchErrs := []BatchError{{
		Category: "cat-secret-123",
		Message:  "msg-secret-123",
		Errors:   []ErrorItem{{Field: "fld-secret-123", Description: "desc-secret-123"}},
	}}
	redactBatchErrors(batchErrs, []string{"secret-123"}, nil)
	if strings.Contains(batchErrs[0].Message, "secret-123") || strings.Contains(batchErrs[0].Category, "secret-123") {
		t.Fatalf("redactBatchErrors leaked secret: %+v", batchErrs)
	}
	type secretBody struct {
		// Token is a test secret sent in a JSON body.
		Token Secret `json:"token"`
	}
	_, _ = c.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"crm", "v3", "objects", "contacts"},
		body:         secretBody{Token: NewSecret("body-secret-999")},
	}, nil)
}
