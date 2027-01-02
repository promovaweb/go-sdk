package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunnerParallelAndSequential(t *testing.T) {
	t.Run("parallel preserves order and runs concurrently", func(t *testing.T) {
		var inFlight atomic.Int32
		var maxInFlight atomic.Int32

		makeCheck := func(name string, status Status) Check {
			return NamedCheck(name, func(ctx context.Context) Result {
				cur := inFlight.Add(1)
				for {
					prev := maxInFlight.Load()
					if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
						break
					}
				}
				time.Sleep(25 * time.Millisecond)
				inFlight.Add(-1)
				return Result{
					Status:  status,
					Message: "checked " + name,
				}
			})
		}

		r := NewRunner(WithParallel(true), WithTimeout(2*time.Second))
		r.Register(
			makeCheck("first", StatusOK),
			makeCheck("second", StatusWarn),
			makeCheck("third", StatusOK),
		)

		rep := r.Run(context.Background())
		if rep.Status != StatusWarn {
			t.Fatalf("expected StatusWarn, got %s", rep.Status)
		}
		if !rep.OK() || rep.ExitCode() != 0 {
			t.Fatalf("expected OK=true and ExitCode=0 for warn-only report, got OK=%v ExitCode=%d", rep.OK(), rep.ExitCode())
		}
		if rep.Passed != 2 || rep.Warnings != 1 || rep.Failed != 0 {
			t.Fatalf("unexpected counts: passed=%d warnings=%d failed=%d", rep.Passed, rep.Warnings, rep.Failed)
		}
		if len(rep.Results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(rep.Results))
		}
		if rep.Results[0].Name != "first" || rep.Results[1].Name != "second" || rep.Results[2].Name != "third" {
			t.Fatalf("order not preserved: %+v", rep.Results)
		}
		if maxInFlight.Load() < 2 {
			t.Fatalf("expected concurrent execution, maxInFlight=%d", maxInFlight.Load())
		}
	})

	t.Run("sequential runs one by one in order", func(t *testing.T) {
		var order []string
		var mu sync.Mutex

		makeCheck := func(name string) Check {
			return NamedCheck(name, func(ctx context.Context) Result {
				mu.Lock()
				order = append(order, name)
				mu.Unlock()
				return Result{Status: StatusOK, Message: "ok"}
			})
		}

		r := NewRunner(WithParallel(false), WithTimeout(time.Second))
		r.Register(makeCheck("a"), makeCheck("b"), makeCheck("c"))

		rep := r.Run(context.Background())
		if rep.Status != StatusOK || !rep.OK() || rep.ExitCode() != 0 {
			t.Fatalf("unexpected report status: %+v", rep)
		}
		if strings.Join(order, ",") != "a,b,c" {
			t.Fatalf("expected sequential order a,b,c, got %v", order)
		}
	})
}

func TestRunnerTimeout(t *testing.T) {
	r := NewRunner(WithParallel(true), WithTimeout(30*time.Millisecond))
	r.Register(NamedCheck("slow", func(ctx context.Context) Result {
		select {
		case <-ctx.Done():
			return Result{
				Status:  StatusFail,
				Message: "timeout: " + ctx.Err().Error(),
			}
		case <-time.After(500 * time.Millisecond):
			return Result{Status: StatusOK}
		}
	}))

	rep := r.Run(context.Background())
	if rep.Status != StatusFail || rep.OK() || rep.ExitCode() != 1 {
		t.Fatalf("expected failure on timeout, got status=%s ok=%v exit=%d", rep.Status, rep.OK(), rep.ExitCode())
	}
	if !strings.Contains(rep.Results[0].Message, "deadline exceeded") {
		t.Fatalf("expected deadline exceeded message, got %q", rep.Results[0].Message)
	}
}

func TestRunnerPanicRecovery(t *testing.T) {
	r := NewRunner(WithParallel(true))
	r.Register(
		NamedCheck("boom", func(ctx context.Context) Result {
			panic("explosao inesperada")
		}),
		NamedCheck("healthy", func(ctx context.Context) Result {
			return Result{Status: StatusOK, Message: "tudo certo"}
		}),
	)

	rep := r.Run(context.Background())
	if rep.Status != StatusFail {
		t.Fatalf("expected StatusFail, got %s", rep.Status)
	}
	if rep.OK() || rep.ExitCode() != 1 {
		t.Fatalf("expected OK=false and ExitCode=1, got OK=%v ExitCode=%d", rep.OK(), rep.ExitCode())
	}
	if rep.Failed != 1 || rep.Passed != 1 {
		t.Fatalf("expected 1 failed and 1 passed, got failed=%d passed=%d", rep.Failed, rep.Passed)
	}
	if !strings.Contains(rep.Results[0].Message, "explosao inesperada") {
		t.Fatalf("expected panic message in result, got %q", rep.Results[0].Message)
	}
	if rep.Results[0].Details["panic"] != "explosao inesperada" {
		t.Fatalf("expected panic detail, got %+v", rep.Results[0].Details)
	}
}

func TestEnvCheckNoSecretLeak(t *testing.T) {
	const secretVal = "sk_live_SUPER_SECRET_999"
	fakeEnv := map[string]string{
		"API_KEY":    secretVal,
		"EMPTY_VAR":  "   ",
		"APP_REGION": "sa-east-1",
	}

	lookup := func(k string) (string, bool) {
		v, ok := fakeEnv[k]
		return v, ok
	}

	t.Run("all set without leaking values", func(t *testing.T) {
		chk := NewEnvCheck("env-ok", "API_KEY", "APP_REGION")
		chk.LookupEnv = lookup

		r := NewRunner().Register(chk)
		rep := r.Run(context.Background())

		if !rep.OK() || rep.Status != StatusOK {
			t.Fatalf("expected OK, got %+v", rep)
		}

		jsonBytes, err := rep.JSON()
		if err != nil {
			t.Fatalf("JSON() error: %v", err)
		}
		text := rep.Text()

		if strings.Contains(string(jsonBytes), secretVal) || strings.Contains(text, secretVal) {
			t.Fatalf("secret value leaked in report output")
		}
		if rep.Results[0].Details["API_KEY"] != "set" {
			t.Fatalf("expected API_KEY=set, got %q", rep.Results[0].Details["API_KEY"])
		}
	})

	t.Run("missing and whitespace vars fail with hint", func(t *testing.T) {
		chk := NewEnvCheck("env-fail", "API_KEY", "EMPTY_VAR", "MISSING_VAR")
		chk.LookupEnv = lookup

		r := NewRunner().Register(chk)
		rep := r.Run(context.Background())

		if rep.OK() || rep.ExitCode() != 1 {
			t.Fatalf("expected failure, got %+v", rep)
		}
		res := rep.Results[0]
		if res.Details["EMPTY_VAR"] != "missing" || res.Details["MISSING_VAR"] != "missing" {
			t.Fatalf("unexpected details: %+v", res.Details)
		}
		if strings.Contains(res.Message, secretVal) || strings.Contains(res.Hint, secretVal) {
			t.Fatalf("secret value leaked in failure result")
		}
	})
}

func TestBinaryCheck(t *testing.T) {
	t.Run("binary found", func(t *testing.T) {
		chk := NewBinaryCheck("git", "instale o git")
		chk.LookPath = func(file string) (string, error) {
			return "/usr/bin/" + file, nil
		}

		res := chk.Run(context.Background())
		if res.Status != StatusOK {
			t.Fatalf("expected StatusOK, got %+v", res)
		}
		if res.Details["path"] != "/usr/bin/git" {
			t.Fatalf("expected path /usr/bin/git, got %q", res.Details["path"])
		}
	})

	t.Run("binary missing returns hint", func(t *testing.T) {
		chk := NewBinaryCheck("kubectl", "brew install kubectl")
		chk.LookPath = func(file string) (string, error) {
			return "", errors.New("not found")
		}

		res := chk.Run(context.Background())
		if res.Status != StatusFail {
			t.Fatalf("expected StatusFail, got %+v", res)
		}
		if res.Hint != "brew install kubectl" {
			t.Fatalf("expected hint, got %q", res.Hint)
		}
	})
}

func TestDirWritableCheck(t *testing.T) {
	t.Run("writable temp dir succeeds", func(t *testing.T) {
		dir := t.TempDir()
		chk := NewDirWritableCheck("data-dir", dir)
		res := chk.Run(context.Background())
		if res.Status != StatusOK {
			t.Fatalf("expected StatusOK, got %+v", res)
		}
	})

	t.Run("nonexistent dir fails", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "does-not-exist")
		chk := NewDirWritableCheck("missing-dir", dir)
		res := chk.Run(context.Background())
		if res.Status != StatusFail {
			t.Fatalf("expected StatusFail, got %+v", res)
		}
	})

	t.Run("file path instead of dir fails", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
			t.Fatalf("write file: %v", err)
		}
		chk := NewDirWritableCheck("not-a-dir", filePath)
		res := chk.Run(context.Background())
		if res.Status != StatusFail {
			t.Fatalf("expected StatusFail, got %+v", res)
		}
	})
}

func TestHTTPCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/created":
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()

	t.Run("200 OK passes", func(t *testing.T) {
		chk := NewHTTPCheck("api-health", srv.URL+"/health")
		chk.Client = srv.Client()

		res := chk.Run(context.Background())
		if res.Status != StatusOK {
			t.Fatalf("expected StatusOK, got %+v", res)
		}
		if res.Details["status_code"] != "200" {
			t.Fatalf("expected status_code=200, got %+v", res.Details)
		}
	})

	t.Run("expected status 201 passes", func(t *testing.T) {
		chk := NewHTTPCheck("api-created", srv.URL+"/created")
		chk.Client = srv.Client()
		chk.ExpectedStatus = http.StatusCreated

		res := chk.Run(context.Background())
		if res.Status != StatusOK {
			t.Fatalf("expected StatusOK, got %+v", res)
		}
	})

	t.Run("503 fails", func(t *testing.T) {
		chk := NewHTTPCheck("api-down", srv.URL+"/down")
		chk.Client = srv.Client()
		chk.Hint = "verifique o serviço upstream"

		res := chk.Run(context.Background())
		if res.Status != StatusFail {
			t.Fatalf("expected StatusFail, got %+v", res)
		}
		if res.Hint != "verifique o serviço upstream" {
			t.Fatalf("unexpected hint: %q", res.Hint)
		}
	})
}

func TestReportFormattersJSONAndText(t *testing.T) {
	r := NewRunner(WithParallel(false))
	r.Register(
		NamedCheck("db", func(ctx context.Context) Result {
			return Result{
				Status:  StatusOK,
				Message: "conectado",
				Details: map[string]string{"driver": "sqlite"},
			}
		}),
		NamedCheck("cache", func(ctx context.Context) Result {
			return Result{
				Status:  StatusWarn,
				Message: "latência elevada",
				Hint:    "verifique o Redis",
			}
		}),
	)

	rep := r.Run(context.Background())

	raw, err := rep.JSON()
	if err != nil {
		t.Fatalf("JSON() error: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}
	if decoded.Status != StatusWarn || len(decoded.Results) != 2 {
		t.Fatalf("unexpected decoded report: %+v", decoded)
	}

	txt := rep.Text()
	for _, want := range []string{"Doctor Report [WARN]", "[OK]", "db: conectado", "[WARN]", "cache: latência elevada", "hint: verifique o Redis"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("expected %q in text output:\n%s", want, txt)
		}
	}
}

func TestRunnerConcurrencyRace(t *testing.T) {
	r := NewRunner(WithParallel(true), WithTimeout(time.Second))
	r.Register(NamedCheck("base", func(ctx context.Context) Result {
		return Result{Status: StatusOK, Message: "ok"}
	}))

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			r.Register(NamedCheck("dynamic", func(ctx context.Context) Result {
				return Result{Status: StatusOK}
			}))
		}()
		go func() {
			defer wg.Done()
			rep := r.Run(context.Background())
			if !rep.OK() {
				t.Errorf("expected OK report, got %+v", rep)
			}
		}()
	}
	wg.Wait()
}
