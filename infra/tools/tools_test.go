package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestHelperProcess e usado pelos testes de ExecRunner para simular binarios
// reais sem depender de nenhuma ferramenta externa instalada no servidor.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_TOOLS_HELPER") != "1" {
		return
	}
	mode := os.Getenv("TOOLS_HELPER_MODE")
	switch mode {
	case "ok":
		fmt.Fprint(os.Stdout, "hello stdout")
		fmt.Fprint(os.Stderr, "hello stderr")
		os.Exit(0)
	case "exit":
		fmt.Fprint(os.Stderr, "boom")
		os.Exit(42)
	case "sleep":
		time.Sleep(2 * time.Second)
		os.Exit(0)
	case "idle":
		fmt.Fprint(os.Stdout, "start")
		time.Sleep(2 * time.Second)
		os.Exit(0)
	case "flood":
		chunk := strings.Repeat("A", 1024)
		for i := 0; i < 64; i++ {
			fmt.Fprint(os.Stdout, chunk)
		}
		os.Exit(0)
	default:
		os.Exit(0)
	}
}

func helperRunRequest(mode string) RunRequest {
	return RunRequest{
		Binary: os.Args[0],
		Args:   []string{"-test.run=TestHelperProcess", "--"},
		Env: append(os.Environ(),
			"GO_WANT_TOOLS_HELPER=1",
			"TOOLS_HELPER_MODE="+mode,
		),
	}
}

func TestExecRunnerSuccessAndExitCode(t *testing.T) {
	runner := NewExecRunner()

	res, err := runner.Run(context.Background(), helperRunRequest("ok"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", res.ExitCode)
	}
	if string(res.Stdout) != "hello stdout" {
		t.Fatalf("unexpected stdout: %q", string(res.Stdout))
	}
	if string(res.Stderr) != "hello stderr" {
		t.Fatalf("unexpected stderr: %q", string(res.Stderr))
	}
	if res.Truncated {
		t.Fatalf("expected Truncated=false")
	}

	res, err = runner.Run(context.Background(), helperRunRequest("exit"))
	if err == nil {
		t.Fatalf("expected error for non-zero exit code")
	}
	if res.ExitCode != 42 {
		t.Fatalf("expected exit code 42, got %d", res.ExitCode)
	}
}

func TestExecRunnerTimeoutIdleOutputAndContext(t *testing.T) {
	runner := NewExecRunner()

	t.Run("timeout", func(t *testing.T) {
		req := helperRunRequest("sleep")
		req.Timeout = 80 * time.Millisecond
		_, err := runner.Run(context.Background(), req)
		if !errors.Is(err, ErrTimeout) {
			t.Fatalf("expected ErrTimeout, got %v", err)
		}
	})

	t.Run("idle timeout", func(t *testing.T) {
		req := helperRunRequest("idle")
		req.IdleTimeout = 80 * time.Millisecond
		_, err := runner.Run(context.Background(), req)
		if !errors.Is(err, ErrIdleTimeout) {
			t.Fatalf("expected ErrIdleTimeout, got %v", err)
		}
	})

	t.Run("output limit exceeded", func(t *testing.T) {
		req := helperRunRequest("flood")
		req.MaxOutputBytes = 256
		res, err := runner.Run(context.Background(), req)
		if !errors.Is(err, ErrOutputLimitExceeded) {
			t.Fatalf("expected ErrOutputLimitExceeded, got %v", err)
		}
		if !res.Truncated {
			t.Fatalf("expected Truncated=true")
		}
		if int64(len(res.Stdout)+len(res.Stderr)) > 256 {
			t.Fatalf("expected output <= 256 bytes, got %d", len(res.Stdout)+len(res.Stderr))
		}
	})

	t.Run("context canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := runner.Run(ctx, helperRunRequest("sleep"))
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("binary not found", func(t *testing.T) {
		_, err := runner.Run(context.Background(), RunRequest{Binary: "nonexistent-binary-xyz-99999"})
		if !errors.Is(err, ErrBinaryNotFound) {
			t.Fatalf("expected ErrBinaryNotFound, got %v", err)
		}
	})
}

func TestRegistryAndCheckAll(t *testing.T) {
	reg := DefaultRegistry()
	specs := reg.List()
	if len(specs) != 8 {
		t.Fatalf("expected 8 default specs, got %d", len(specs))
	}

	if _, err := reg.Get("missing"); !errors.Is(err, ErrToolNotRegistered) {
		t.Fatalf("expected ErrToolNotRegistered, got %v", err)
	}

	if err := reg.Register(ToolSpec{Name: "", Binary: "x"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	fake := NewFakeRunner()
	fake.SetPath("pandoc", "/usr/bin/pandoc")
	fake.SetResult("pandoc", RunResult{Stdout: []byte("pandoc 3.1.12\nFeatures: +server\n")}, nil)
	fake.SetPath("gs", "/usr/bin/gs")
	fake.SetResult("gs", RunResult{Stdout: []byte("10.02.1\n")}, nil)

	statuses := reg.CheckAll(context.Background(), fake)
	if len(statuses) != 8 {
		t.Fatalf("expected 8 statuses, got %d", len(statuses))
	}

	byName := make(map[string]CheckStatus, len(statuses))
	for _, st := range statuses {
		byName[st.Name] = st
	}

	if !byName["pandoc"].Available || byName["pandoc"].Version != "pandoc 3.1.12" || byName["pandoc"].Path != "/usr/bin/pandoc" {
		t.Fatalf("unexpected pandoc status: %+v", byName["pandoc"])
	}
	if !byName["gs"].Available || byName["gs"].Version != "10.02.1" {
		t.Fatalf("unexpected gs status: %+v", byName["gs"])
	}
	if byName["whisper"].Available {
		t.Fatalf("expected whisper unavailable")
	}
	if byName["whisper"].InstallHints["apt"] == "" || byName["whisper"].InstallHints["apk"] == "" || byName["whisper"].InstallHints["brew"] == "" {
		t.Fatalf("expected apt/apk/brew install hints for whisper: %+v", byName["whisper"].InstallHints)
	}
}

func TestWrappersOffline(t *testing.T) {
	ctx := context.Background()

	t.Run("WhisperTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("whisper", "/usr/local/bin/whisper")
		w := NewWhisperTool(fake)

		if _, err := w.Transcribe(ctx, "/tmp/a.mp3", "small", "pt", "srt"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		calls := fake.Calls()
		want := []string{"/tmp/a.mp3", "--output_format", "srt", "--model", "small", "--language", "pt"}
		if len(calls) != 1 || !slices.Equal(calls[0].Args, want) {
			t.Fatalf("got args %v, want %v", calls[0].Args, want)
		}

		if _, err := w.Transcribe(ctx, "/tmp/a.mp3", "", "", "xml"); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("LibreOfficeTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("soffice", "/usr/bin/soffice")
		lo := NewLibreOfficeTool(fake)

		if _, err := lo.ConvertTo(ctx, "/tmp/doc.odt", "pdf", "/tmp/out"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		calls := fake.Calls()
		want := []string{"--headless", "--convert-to", "pdf", "--outdir", "/tmp/out", "/tmp/doc.odt"}
		if len(calls) != 1 || !slices.Equal(calls[0].Args, want) {
			t.Fatalf("got args %v, want %v", calls[0].Args, want)
		}
	})

	t.Run("PandocTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("pandoc", "/usr/bin/pandoc")
		p := NewPandocTool(fake)

		if _, err := p.Convert(ctx, "in.md", "markdown", "html", "out.html"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		calls := fake.Calls()
		want := []string{"in.md", "-f", "markdown", "-t", "html", "-o", "out.html"}
		if len(calls) != 1 || !slices.Equal(calls[0].Args, want) {
			t.Fatalf("got args %v, want %v", calls[0].Args, want)
		}
	})

	t.Run("GhostscriptTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("gs", "/usr/bin/gs")
		gs := NewGhostscriptTool(fake)

		if _, err := gs.CompressPDF(ctx, "in.pdf", "out.pdf", "ebook"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, err := gs.MergePDFs(ctx, []string{"a.pdf", "b.pdf"}, "merged.pdf"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		calls := fake.Calls()
		if len(calls) != 2 {
			t.Fatalf("expected 2 calls, got %d", len(calls))
		}
		if !slices.Contains(calls[0].Args, "-dPDFSETTINGS=/ebook") || !slices.Contains(calls[0].Args, "-sOutputFile=out.pdf") {
			t.Fatalf("unexpected CompressPDF args: %v", calls[0].Args)
		}
		wantMerge := []string{"-dBATCH", "-dNOPAUSE", "-q", "-sDEVICE=pdfwrite", "-sOutputFile=merged.pdf", "a.pdf", "b.pdf"}
		if !slices.Equal(calls[1].Args, wantMerge) {
			t.Fatalf("got MergePDFs args %v, want %v", calls[1].Args, wantMerge)
		}
	})

	t.Run("PopplerTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("pdftotext", "/usr/bin/pdftotext")
		fake.SetPath("pdfinfo", "/usr/bin/pdfinfo")
		fake.SetResult("pdftotext", RunResult{Stdout: []byte("Texto extraido")}, nil)
		fake.SetResult("pdfinfo", RunResult{Stdout: []byte("Title: Relatorio\nPages: 12\n")}, nil)

		pop := NewPopplerTool(fake)
		txt, err := pop.ExtractText(ctx, "doc.pdf")
		if err != nil || txt != "Texto extraido" {
			t.Fatalf("unexpected ExtractText result: %q, err=%v", txt, err)
		}
		info, err := pop.Info(ctx, "doc.pdf")
		if err != nil || info["Title"] != "Relatorio" || info["Pages"] != "12" {
			t.Fatalf("unexpected Info result: %+v, err=%v", info, err)
		}
	})

	t.Run("ImageOptTool", func(t *testing.T) {
		fake := NewFakeRunner()
		fake.SetPath("cwebp", "/usr/bin/cwebp")
		fake.SetPath("avifenc", "/usr/bin/avifenc")
		img := NewImageOptTool(fake)

		if _, err := img.ToWebP(ctx, "in.png", "out.webp", 85); err != nil {
			t.Fatalf("unexpected ToWebP error: %v", err)
		}
		if _, err := img.ToAVIF(ctx, "in.png", "out.avif", 55); err != nil {
			t.Fatalf("unexpected ToAVIF error: %v", err)
		}
		calls := fake.Calls()
		if !slices.Equal(calls[0].Args, []string{"-q", "85", "in.png", "-o", "out.webp"}) {
			t.Fatalf("unexpected cwebp args: %v", calls[0].Args)
		}
		if !slices.Equal(calls[1].Args, []string{"-q", "55", "in.png", "out.avif"}) {
			t.Fatalf("unexpected avifenc args: %v", calls[1].Args)
		}
	})

	t.Run("MissingBinaryWithInstallHints", func(t *testing.T) {
		fake := NewFakeRunner()
		_, err := NewPandocTool(fake).Convert(ctx, "in.md", "", "pdf", "out.pdf")
		if !errors.Is(err, ErrBinaryNotFound) {
			t.Fatalf("expected ErrBinaryNotFound, got %v", err)
		}
		var bnf *BinaryNotFoundError
		if !errors.As(err, &bnf) {
			t.Fatalf("expected *BinaryNotFoundError, got %T", err)
		}
		if bnf.InstallHints["apt"] == "" || bnf.InstallHints["apk"] == "" || bnf.InstallHints["brew"] == "" {
			t.Fatalf("expected install hints in error, got %+v", bnf.InstallHints)
		}
	})
}

func TestConcurrencyUnderRace(t *testing.T) {
	reg := DefaultRegistry()
	fake := NewFakeRunner()
	for _, spec := range reg.List() {
		fake.SetPath(spec.Binary, "/usr/bin/"+spec.Binary)
		fake.SetResult(spec.Binary, RunResult{Stdout: []byte("1.0.0\n")}, nil)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()
			_ = reg.CheckAll(ctx, fake)
			_, _ = NewWhisperTool(fake).Transcribe(ctx, "a.mp3", "base", "pt", "txt")
			_, _ = NewLibreOfficeTool(fake).ConvertTo(ctx, "a.docx", "pdf", "/tmp")
			_, _ = NewPandocTool(fake).Convert(ctx, "a.md", "markdown", "html", "a.html")
			_, _ = NewGhostscriptTool(fake).CompressPDF(ctx, "a.pdf", "b.pdf", "screen")
			_, _ = NewPopplerTool(fake).ExtractText(ctx, "a.pdf")
			_, _ = NewImageOptTool(fake).ToWebP(ctx, "a.png", "a.webp", 80)
		}()
	}
	wg.Wait()

	if len(fake.Calls()) == 0 {
		t.Fatalf("expected recorded calls")
	}
}
