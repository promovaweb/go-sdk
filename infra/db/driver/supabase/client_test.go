package supabase_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

type testItem struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score,omitempty"`
}

func TestNewClient_Validation(t *testing.T) {
	if _, err := supabase.NewClient(supabase.APIConfig{APIKey: "k"}); !errors.Is(err, supabase.ErrMissingProjectURL) {
		t.Errorf("expected ErrMissingProjectURL, got %v", err)
	}
	if _, err := supabase.NewClient(supabase.APIConfig{ProjectURL: "://bad", APIKey: "k"}); !errors.Is(err, supabase.ErrInvalidProjectURL) {
		t.Errorf("expected ErrInvalidProjectURL, got %v", err)
	}
	if _, err := supabase.NewClient(supabase.APIConfig{ProjectRef: "myproj"}); !errors.Is(err, supabase.ErrMissingAPIKey) {
		t.Errorf("expected ErrMissingAPIKey, got %v", err)
	}

	client, err := supabase.NewClient(
		supabase.APIConfig{ProjectRef: "myproj", APIKey: "anon-key"},
		supabase.WithSchema("app"),
		supabase.WithBearerToken("user-jwt"),
		supabase.WithTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
	if client == nil {
		t.Fatal("NewClient() returned nil client")
	}
}

func TestClient_FromQueryBuilder(t *testing.T) {
	var gotPath, gotQuery, gotAPIKey, gotAuth, gotProfile string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotAPIKey = r.Header.Get("apikey")
		gotAuth = r.Header.Get("Authorization")
		gotProfile = r.Header.Get("Accept-Profile")

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]testItem{{ID: 1, Name: "Alpha", Score: 90}})
	}))
	defer srv.Close()

	client, err := supabase.NewClient(
		supabase.APIConfig{
			ProjectURL: srv.URL,
			APIKey:     "anon-key-123",
			Schema:     "custom",
		},
		supabase.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	var items []testItem
	err = client.From("items").
		Select("id,name,score").
		Eq("status", "active").
		Neq("kind", "archived").
		Gt("score", "50").
		Gte("rank", "1").
		Lt("age", "30").
		Lte("tier", "3").
		Order("score", true).
		Order("id", false).
		Limit(10).
		Offset(20).
		Execute(context.Background(), &items)
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}

	if gotPath != "/rest/v1/items" {
		t.Errorf("path = %q, want /rest/v1/items", gotPath)
	}
	if gotAPIKey != "anon-key-123" {
		t.Errorf("apikey = %q, want anon-key-123", gotAPIKey)
	}
	if gotAuth != "Bearer anon-key-123" {
		t.Errorf("Authorization = %q, want Bearer anon-key-123", gotAuth)
	}
	if gotProfile != "custom" {
		t.Errorf("Accept-Profile = %q, want custom", gotProfile)
	}

	q, _ := http.NewRequest(http.MethodGet, "http://example.com?"+gotQuery, nil)
	params := q.URL.Query()
	checks := map[string]string{
		"select": "id,name,score",
		"status": "eq.active",
		"kind":   "neq.archived",
		"score":  "gt.50",
		"rank":   "gte.1",
		"age":    "lt.30",
		"tier":   "lte.3",
		"order":  "score.desc,id.asc",
		"limit":  "10",
		"offset": "20",
	}
	for k, want := range checks {
		if got := params.Get(k); got != want {
			t.Errorf("query[%q] = %q, want %q", k, got, want)
		}
	}

	if len(items) != 1 || items[0].Name != "Alpha" {
		t.Errorf("decoded items = %+v, want [{ID:1 Name:Alpha Score:90}]", items)
	}
}

func TestClient_InsertUpdateDeleteRPC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/items":
			if r.Header.Get("Prefer") != "return=representation" {
				t.Errorf("Insert Prefer = %q, want return=representation", r.Header.Get("Prefer"))
			}
			if r.Header.Get("Content-Profile") != "public" {
				t.Errorf("Insert Content-Profile = %q, want public", r.Header.Get("Content-Profile"))
			}
			var in testItem
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Errorf("decode insert body: %v", err)
			}
			in.ID = 42
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode([]testItem{in})

		case r.Method == http.MethodPatch && r.URL.Path == "/rest/v1/items":
			if r.URL.Query().Get("id") != "eq.42" {
				t.Errorf("Update id filter = %q, want eq.42", r.URL.Query().Get("id"))
			}
			if r.URL.Query().Get("score") != "gte.10" {
				t.Errorf("Update score filter = %q, want gte.10", r.URL.Query().Get("score"))
			}
			if r.Header.Get("Prefer") != "return=representation" {
				t.Errorf("Update Prefer = %q, want return=representation", r.Header.Get("Prefer"))
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode([]testItem{{ID: 42, Name: "Updated"}})

		case r.Method == http.MethodDelete && r.URL.Path == "/rest/v1/items":
			if r.URL.Query().Get("id") != "eq.42" {
				t.Errorf("Delete id filter = %q, want eq.42", r.URL.Query().Get("id"))
			}
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/rpc/calc_total":
			var params map[string]int
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
				t.Errorf("decode rpc body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]int{"total": params["a"] + params["b"]})

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := supabase.NewClient(supabase.APIConfig{
		ProjectURL: srv.URL,
		APIKey:     "service-key",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	ctx := context.Background()

	// Insert
	var inserted []testItem
	if err := client.Insert(ctx, "items", testItem{Name: "Created"}, &inserted); err != nil {
		t.Fatalf("Insert error: %v", err)
	}
	if len(inserted) != 1 || inserted[0].ID != 42 {
		t.Errorf("inserted = %+v, want ID 42", inserted)
	}

	// Update
	var updated []testItem
	err = client.Update(ctx, "items", map[string]string{"id": "42", "score": "gte.10"}, map[string]any{"name": "Updated"}, &updated)
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}
	if len(updated) != 1 || updated[0].Name != "Updated" {
		t.Errorf("updated = %+v, want Name Updated", updated)
	}

	// Update without filters must fail-closed
	if err := client.Update(ctx, "items", nil, map[string]any{"name": "X"}, nil); !errors.Is(err, supabase.ErrMissingFilters) {
		t.Errorf("Update without filters = %v, want ErrMissingFilters", err)
	}

	// Delete
	if err := client.Delete(ctx, "items", map[string]string{"id": "42"}); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	// Delete without filters must fail-closed
	if err := client.Delete(ctx, "items", map[string]string{}); !errors.Is(err, supabase.ErrMissingFilters) {
		t.Errorf("Delete without filters = %v, want ErrMissingFilters", err)
	}

	// RPC
	var rpcOut map[string]int
	if err := client.RPC(ctx, "calc_total", map[string]int{"a": 15, "b": 27}, &rpcOut); err != nil {
		t.Fatalf("RPC error: %v", err)
	}
	if rpcOut["total"] != 42 {
		t.Errorf("RPC total = %d, want 42", rpcOut["total"])
	}

	// Empty table / function validation
	if err := client.Insert(ctx, "", testItem{}, nil); !errors.Is(err, supabase.ErrMissingTable) {
		t.Errorf("Insert empty table = %v, want ErrMissingTable", err)
	}
	if err := client.RPC(ctx, "", nil, nil); !errors.Is(err, supabase.ErrMissingFunction) {
		t.Errorf("RPC empty fn = %v, want ErrMissingFunction", err)
	}
}

func TestClient_WithUserJWT(t *testing.T) {
	var seenAuths []string
	var mu sync.Mutex

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seenAuths = append(seenAuths, r.Header.Get("Authorization"))
		mu.Unlock()
		if r.Header.Get("apikey") != "anon-key" {
			t.Errorf("apikey = %q, want anon-key", r.Header.Get("apikey"))
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	base, err := supabase.NewClient(supabase.APIConfig{
		ProjectURL: srv.URL,
		APIKey:     "anon-key",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	userClient := base.WithUserJWT("eyJhbGciOiJIUzI1NiJ9.user1.sig")
	fallbackClient := userClient.WithUserJWT("")

	var out []testItem
	if err := base.From("orders").Select("*").Execute(context.Background(), &out); err != nil {
		t.Fatalf("base Execute error: %v", err)
	}
	if err := userClient.From("orders").Select("*").Execute(context.Background(), &out); err != nil {
		t.Fatalf("userClient Execute error: %v", err)
	}
	if err := fallbackClient.From("orders").Select("*").Execute(context.Background(), &out); err != nil {
		t.Fatalf("fallbackClient Execute error: %v", err)
	}

	want := []string{
		"Bearer anon-key",
		"Bearer eyJhbGciOiJIUzI1NiJ9.user1.sig",
		"Bearer anon-key",
	}
	if len(seenAuths) != len(want) {
		t.Fatalf("seenAuths = %v, want %v", seenAuths, want)
	}
	for i := range want {
		if seenAuths[i] != want[i] {
			t.Errorf("seenAuths[%d] = %q, want %q", i, seenAuths[i], want[i])
		}
	}
}

func TestClient_APIErrorRedactsSecrets(t *testing.T) {
	const (
		secretAPIKey = "sb_secret_apikey_987654321"
		secretJWT    = "eyJhbGciOiJIUzI1NiJ9.secret_user_jwt.xyz"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code":    "PGRST301",
			"message": "JWT invalid for token " + secretJWT,
			"details": "apikey used: " + secretAPIKey,
			"hint":    "check " + secretAPIKey + " and " + secretJWT,
		})
	}))
	defer srv.Close()

	client, err := supabase.NewClient(supabase.APIConfig{
		ProjectURL:  srv.URL,
		APIKey:      secretAPIKey,
		BearerToken: secretJWT,
		HTTPClient:  srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	var out []testItem
	err = client.From("private_data").Select("*").Execute(context.Background(), &out)
	if err == nil {
		t.Fatal("expected APIError, got nil")
	}

	var apiErr *supabase.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *supabase.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
	if apiErr.Code != "PGRST301" {
		t.Errorf("Code = %q, want PGRST301", apiErr.Code)
	}

	for _, text := range []string{apiErr.Error(), apiErr.Message, apiErr.Details, apiErr.Hint, apiErr.Body} {
		if strings.Contains(text, secretAPIKey) {
			t.Errorf("APIError leaked APIKey in %q", text)
		}
		if strings.Contains(text, secretJWT) {
			t.Errorf("APIError leaked BearerToken in %q", text)
		}
	}
	if !strings.Contains(apiErr.Message, "REDACTED") || !strings.Contains(apiErr.Details, "REDACTED") {
		t.Errorf("expected REDACTED marker in APIError fields: %+v", apiErr)
	}
}

func TestClient_ConcurrentRace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode([]testItem{{ID: 1, Name: r.Header.Get("Authorization")}})
		case http.MethodPost:
			_ = json.NewEncoder(w).Encode([]testItem{{ID: 2, Name: "ok"}})
		case http.MethodPatch:
			_ = json.NewEncoder(w).Encode([]testItem{{ID: 2, Name: "patched"}})
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()

	base, err := supabase.NewClient(supabase.APIConfig{
		ProjectURL: srv.URL,
		APIKey:     "anon-concurrent",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			c := base.WithUserJWT("jwt-user-" + string(rune('a'+(idx%26))))
			ctx := context.Background()

			var rows []testItem
			if err := c.From("items").Select("id,name").Eq("tenant_id", "acme").Limit(5).Execute(ctx, &rows); err != nil {
				t.Errorf("worker %d Select error: %v", idx, err)
			}
			var ins []testItem
			if err := c.Insert(ctx, "items", testItem{Name: "x"}, &ins); err != nil {
				t.Errorf("worker %d Insert error: %v", idx, err)
			}
			var upd []testItem
			if err := c.Update(ctx, "items", map[string]string{"id": "2"}, map[string]string{"name": "y"}, &upd); err != nil {
				t.Errorf("worker %d Update error: %v", idx, err)
			}
			if err := c.Delete(ctx, "items", map[string]string{"id": "2"}); err != nil {
				t.Errorf("worker %d Delete error: %v", idx, err)
			}
			var rpcRes []testItem
			if err := c.RPC(ctx, "ping_fn", nil, &rpcRes); err != nil {
				t.Errorf("worker %d RPC error: %v", idx, err)
			}
		}(i)
	}

	wg.Wait()
}
