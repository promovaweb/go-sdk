package orkesio

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestHardeningNoRetryOnWritesAndNoRedirectsOnWrites verifies writes never retry or follow redirects.
func TestHardeningNoRetryOnWritesAndNoRedirectsOnWrites(t *testing.T) {
	var postCount atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/messages":
			postCount.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"disconnected","message":"inbox disconnected"}`))
		case "/campaigns":
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("tok-secret-value")),
		WithInboxID("inb_1"),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 1, MaxDelay: 2}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// POST /messages must NOT retry on 503.
	_, _, err = c.Messages.Send(context.Background(), SendMessageParams{To: "5511999990001", Type: "text", Text: "hi"})
	if !errors.Is(err, ErrDisconnected) {
		t.Fatalf("Send 503 = %v, want ErrDisconnected", err)
	}
	if postCount.Load() != 1 {
		t.Fatalf("POST /messages attempts = %d, want 1", postCount.Load())
	}
	if strings.Contains(err.Error(), "tok-secret-value") {
		t.Fatalf("secret leaked into error: %v", err)
	}

	// POST /campaigns must NOT follow redirect.
	_, _, err = c.Campaigns.Create(context.Background(), CampaignCreateParams{Name: "Test"})
	if !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST redirect = %v, want errRedirectBlocked", err)
	}
}

// TestHardeningOneChangePerRequestLocalValidation verifies local validation of one_change_per_request routes.
func TestHardeningOneChangePerRequestLocalValidation(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret("tok")), WithInboxID("inb_1"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// 0 fields and 2 fields rejected locally before HTTP on all 3 routes.
	if _, _, err := c.Groups.Update(context.Background(), GroupUpdateParams{GroupID: "g1"}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Groups.Update 0 fields = %v", err)
	}
	if _, _, err := c.Groups.Update(context.Background(), GroupUpdateParams{GroupID: "g1", Name: new("A"), Description: new("B")}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Groups.Update 2 fields = %v", err)
	}
	if _, _, err := c.Newsletters.Update(context.Background(), NewsletterUpdateParams{NewsletterID: "n1"}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Newsletters.Update 0 fields = %v", err)
	}
	if _, _, err := c.Newsletters.Update(context.Background(), NewsletterUpdateParams{NewsletterID: "n1", Name: new("A"), Muted: new(true)}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Newsletters.Update 2 fields = %v", err)
	}
	if _, _, err := c.Business.UpdateProfile(context.Background(), BusinessProfileUpdateParams{}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Business.UpdateProfile 0 fields = %v", err)
	}
	if _, _, err := c.Business.UpdateProfile(context.Background(), BusinessProfileUpdateParams{Description: new("A"), Email: new("a@example.com")}); !errors.Is(err, ErrOneChangePerRequest) {
		t.Fatalf("Business.UpdateProfile 2 fields = %v", err)
	}

	// Cover every single-field branch of validate() helpers.
	if err := (GroupUpdateParams{GroupID: "g1", Picture: new("p")}).validate(); err != nil {
		t.Fatalf("Picture: %v", err)
	}
	if err := (GroupUpdateParams{GroupID: "g1", Announce: new(true)}).validate(); err != nil {
		t.Fatalf("Announce: %v", err)
	}
	if err := (GroupUpdateParams{GroupID: "g1", Locked: new(true)}).validate(); err != nil {
		t.Fatalf("Locked: %v", err)
	}
	if err := (GroupUpdateParams{GroupID: "g1", JoinApproval: new(true)}).validate(); err != nil {
		t.Fatalf("JoinApproval: %v", err)
	}
	if err := (GroupUpdateParams{GroupID: "g1", MemberAddMode: new("admin_add")}).validate(); err != nil {
		t.Fatalf("MemberAddMode: %v", err)
	}
	if err := (GroupUpdateParams{GroupID: "g1", EphemeralSeconds: new(86400)}).validate(); err != nil {
		t.Fatalf("EphemeralSeconds: %v", err)
	}
	if err := (NewsletterUpdateParams{NewsletterID: "n1", Description: new("d")}).validate(); err != nil {
		t.Fatalf("Newsletter Description: %v", err)
	}
	if err := (NewsletterUpdateParams{NewsletterID: "n1", Picture: &NewsletterPicture{URL: "https://example.com/p.jpg"}}).validate(); err != nil {
		t.Fatalf("Newsletter Picture: %v", err)
	}
	if err := (NewsletterUpdateParams{NewsletterID: "n1", ReactionMode: new("all")}).validate(); err != nil {
		t.Fatalf("Newsletter ReactionMode: %v", err)
	}
	if err := (BusinessProfileUpdateParams{Address: new("Rua 1")}).validate(); err != nil {
		t.Fatalf("Business Address: %v", err)
	}

	if hits.Load() != 0 {
		t.Fatalf("server received %d requests, want 0", hits.Load())
	}
}
