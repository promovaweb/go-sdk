package hubspot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestRefreshTokenSourceSingleFlightAndStore proves single-flight OAuth 2.0
// refresh, TokenStore persistence, [REDACTED] rejection, and 401 invalidation
// without evicting a newer token.
func TestRefreshTokenSourceSingleFlightAndStore(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	gate := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			<-gate
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		if r.Form.Get("grant_type") != "refresh_token" {
			t.Errorf("grant_type = %q, want refresh_token", r.Form.Get("grant_type"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-token-num-" + string('0'+n),
			"refresh_token": "refresh-token-num-" + string('0'+n),
			"token_type":    "bearer",
			"expires_in":    1800,
		})
	}))
	defer srv.Close()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store := NewMemoryTokenStore(Token{})

	ts, err := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v1/token",
		ClientID:     "client-id-1",
		ClientSecret: NewSecret("client-secret-super-secret"),
		RefreshToken: NewSecret("initial-refresh-token-123"),
		Store:        store,
		Now:          func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource() error = %v", err)
	}

	// Launch 3 concurrent callers; cancel one while refresh is in flight.
	ctxCanceled, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	var tok1, tok2 Token
	var err1, err2, err3 error

	wg.Add(3)
	go func() {
		defer wg.Done()
		tok1, err1 = ts.Token(context.Background())
	}()
	go func() {
		defer wg.Done()
		tok2, err2 = ts.Token(context.Background())
	}()
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		cancel()
		_, err3 = ts.Token(ctxCanceled)
	}()

	time.Sleep(20 * time.Millisecond)
	close(gate)
	wg.Wait()

	if err1 != nil || err2 != nil {
		t.Fatalf("concurrent Token() errors: err1=%v err2=%v", err1, err2)
	}
	if err3 == nil {
		t.Fatal("canceled caller unexpectedly succeeded")
	}
	if tok1.AccessToken.Reveal() != "access-token-num-1" || tok2.AccessToken.Reveal() != "access-token-num-1" {
		t.Fatalf("unexpected tokens: %q %q", tok1.AccessToken.Reveal(), tok2.AccessToken.Reveal())
	}
	if calls.Load() != 1 {
		t.Fatalf("token endpoint calls = %d, want 1 (single-flight)", calls.Load())
	}

	// Verify store saved the refreshed token.
	saved, err := store.Load(context.Background())
	if err != nil || saved.AccessToken.Reveal() != "access-token-num-1" || saved.RefreshToken.Reveal() != "refresh-token-num-1" {
		t.Fatalf("store.Load() = %+v, %v", saved, err)
	}

	// Cached hit does not call server again.
	cached, err := ts.Token(context.Background())
	if err != nil || cached.AccessToken.Reveal() != "access-token-num-1" || calls.Load() != 1 {
		t.Fatalf("cached Token() = %q, calls=%d, err=%v", cached.AccessToken.Reveal(), calls.Load(), err)
	}

	// Delayed 401 with an old token does NOT evict the current token.
	inv := ts.(tokenInvalidator)
	inv.invalidateToken("stale-older-token")
	if _, tErr := ts.Token(context.Background()); tErr != nil || calls.Load() != 1 {
		t.Fatalf("stale invalidation triggered refresh: calls=%d err=%v", calls.Load(), tErr)
	}

	// Matching 401 invalidates current token and forces a fresh refresh.
	inv.invalidateToken("access-token-num-1")
	// Clear store access token too so store doesn't return the revoked token.
	_ = store.Save(context.Background(), Token{RefreshToken: saved.RefreshToken})
	fresh, err := ts.Token(context.Background())
	if err != nil || fresh.AccessToken.Reveal() != "access-token-num-2" || calls.Load() != 2 {
		t.Fatalf("refreshed Token() = %q, calls=%d, err=%v", fresh.AccessToken.Reveal(), calls.Load(), err)
	}
}

// TestRefreshTokenSourceRejectsRedactedStoreToken proves that loading a token
// whose Secret was accidentally serialized with json.Marshal ("[REDACTED]")
// returns ErrRedactedToken.
func TestRefreshTokenSourceRejectsRedactedStoreToken(t *testing.T) {
	t.Parallel()

	// Simulate what happens if someone mistakenly json.Marshals a Token struct.
	rawJSON, err := json.Marshal(Token{
		AccessToken:  NewSecret("real-access-123456"),
		RefreshToken: NewSecret("real-refresh-123456"),
		Expiry:       time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var badTok Token
	if uErr := json.Unmarshal(rawJSON, &badTok); uErr != nil {
		t.Fatalf("json.Unmarshal: %v", uErr)
	}

	store := NewMemoryTokenStore(badTok)
	ts, err := NewRefreshTokenSource(RefreshTokenConfig{
		ClientID:     "client-1",
		ClientSecret: NewSecret("secret-123456"),
		Store:        store,
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource() error = %v", err)
	}
	if _, err := ts.Token(context.Background()); !errors.Is(err, ErrRedactedToken) {
		t.Fatalf("Token() error = %v, want ErrRedactedToken", err)
	}
}

// TestRefreshTokenSourceErrorRedactionAndValidation proves that echoed
// client_secret and refresh_token are scrubbed from token endpoint errors and
// invalid configs are rejected.
func TestRefreshTokenSourceErrorRedactionAndValidation(t *testing.T) {
	t.Parallel()

	secret := "client-secret-echo-99999"
	refresh := "refresh-token-echo-88888"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"BAD_REFRESH_TOKEN","message":"invalid secret ` + secret + ` and refresh ` + refresh + `"}`))
	}))
	defer srv.Close()

	ts, err := NewRefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v1/token",
		ClientID:     "client-1",
		ClientSecret: NewSecret(secret),
		RefreshToken: NewSecret(refresh),
	})
	if err != nil {
		t.Fatalf("NewRefreshTokenSource() error = %v", err)
	}

	_, err = ts.Token(context.Background())
	if err == nil {
		t.Fatal("expected error from token endpoint")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	for _, field := range []string{apiErr.Error(), apiErr.Message, string(apiErr.Body)} {
		if strings.Contains(field, secret) || strings.Contains(field, refresh) {
			t.Fatalf("token error leaked secret: %q", field)
		}
	}

	// Config validation errors.
	for _, cfg := range []RefreshTokenConfig{
		{TokenURL: "http://example.com/token", ClientID: "c", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r")},
		{ClientID: "", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r")},
		{ClientID: "c", RefreshToken: NewSecret("r")},
		{ClientID: "c", ClientSecret: NewSecret("s")},
		{ClientID: "c", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r"), Timeout: -1},
		{ClientID: "c", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r"), ExpirySkew: -1},
		{ClientID: "c", ClientSecret: NewSecret("s"), RefreshToken: NewSecret("r"), MaxResponseBytes: -1},
	} {
		if _, err := NewRefreshTokenSource(cfg); err == nil {
			t.Fatalf("expected validation error for cfg %+v", cfg)
		}
	}
}
