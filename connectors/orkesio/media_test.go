package orkesio

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestDownloadMediaURLNoCredentialsAndSizeLimit verifies credential-free bounded media downloads.
func TestDownloadMediaURLNoCredentialsAndSizeLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("token") != "" || r.Header.Get("inboxid") != "" || r.Header.Get("admintoken") != "" || r.Header.Get("Authorization") != "" {
			t.Errorf("credentials leaked to media URL: %v", r.Header)
		}
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png-data"))
		case "/big":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte("0123456789abcdef"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("secret-tok")),
		WithInboxID("inb-1"),
		WithAdminToken(NewSecret("secret-adm")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	data, ct, err := c.DownloadMediaURL(context.Background(), srv.URL+"/ok?sig=abc", 0)
	if err != nil {
		t.Fatalf("DownloadMediaURL ok: %v", err)
	}
	if string(data) != "png-data" || ct != "image/png" {
		t.Fatalf("got (%q, %q)", data, ct)
	}

	if _, _, err := c.DownloadMediaURL(context.Background(), srv.URL+"/big", 8); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("DownloadMediaURL big = %v, want ErrResponseTooLarge", err)
	}

	if _, _, err := c.DownloadMediaURL(context.Background(), srv.URL+"/missing", 1024); err == nil {
		t.Fatal("DownloadMediaURL 404 succeeded, want error")
	}

	if _, _, err := c.DownloadMediaURL(nil, srv.URL+"/ok", 1024); err == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("DownloadMediaURL nil ctx succeeded, want error")
	}

	for _, bad := range []string{"", "://bad", "ftp://example.com/a", "https:///nohost", "http://example.com/a", "https://u:p@example.com/a", "https://example.com/a#frag"} {
		if _, _, err := c.DownloadMediaURL(context.Background(), bad, 1024); err == nil {
			t.Fatalf("DownloadMediaURL(%q) succeeded, want error", bad)
		}
	}
}
