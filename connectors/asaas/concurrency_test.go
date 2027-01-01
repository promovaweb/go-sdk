package asaas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

// TestConcurrencyTransportLimitsGETs verifies that WithMaxConcurrentGETs caps
// simultaneous in-flight GET requests while letting non-GET requests bypass
// the GET semaphore.
func TestConcurrencyTransportLimitsGETs(t *testing.T) {
	t.Parallel()

	var inFlight atomic.Int32
	var maxSeen atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			cur := inFlight.Add(1)
			for {
				prev := maxSeen.Load()
				if cur <= prev || maxSeen.CompareAndSwap(prev, cur) {
					break
				}
			}
			select {
			case started <- struct{}{}:
			default:
			}
			<-gate
			inFlight.Add(-1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909"}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithRetry(NoRetry()),
		WithMaxConcurrentGETs(2),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := c.Customers.Get(context.Background(), "cus_1")
			errs <- err
		}()
	}

	// Wait until both GET slots are occupied.
	<-started
	<-started

	// A POST request must not block behind occupied GET slots.
	if _, _, err := c.Customers.Create(context.Background(), CustomerCreate{
		Name:    "Maria",
		CPFCNPJ: "12345678909",
	}); err != nil {
		t.Fatalf("POST blocked behind GET slots: %v", err)
	}

	close(gate)
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("GET failed: %v", err)
		}
	}
	if got := maxSeen.Load(); got > 2 {
		t.Fatalf("max concurrent GETs = %d, want <= 2", got)
	}
}

// TestConcurrencyTransportContextCancel verifies that a GET waiting for a
// concurrency slot returns promptly when its context is canceled.
func TestConcurrencyTransportContextCancel(t *testing.T) {
	t.Parallel()

	started := make(chan struct{}, 1)
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cus_1"}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL+"/v3"),
		WithRetry(NoRetry()),
		WithMaxConcurrentGETs(1),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, _, getErr := c.Customers.Get(context.Background(), "cus_1")
		done <- getErr
	}()
	<-started

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = c.Customers.Get(ctx, "cus_1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}

	close(release)
	if err := <-done; err != nil {
		t.Fatalf("first GET failed: %v", err)
	}
}

// TestNewConcurrencyTransportValidation verifies invalid limits and nil
// requests are rejected cleanly.
func TestNewConcurrencyTransportValidation(t *testing.T) {
	t.Parallel()

	if _, err := newConcurrencyTransport(nil, 0); err == nil {
		t.Fatal("expected error for limit=0")
	}
	tr, err := newConcurrencyTransport(nil, 1)
	if err != nil {
		t.Fatalf("newConcurrencyTransport: %v", err)
	}
	if resp, rtErr := tr.RoundTrip(nil); rtErr == nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		t.Fatal("expected error for nil request")
	}
	tr.CloseIdleConnections()
}
