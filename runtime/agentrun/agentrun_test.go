package agentrun

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunner_StreamingStdoutStderr(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("agent-cli", FakeResponse{
		ExitCode:    0,
		StdoutLines: []string{"iniciando", "processando", "concluido"},
		StderrLines: []string{"aviso-1", "aviso-2"},
	})

	runner := NewRunner(WithBackend(fake))

	var mu sync.Mutex
	var gotOut, gotErr []string

	res, err := runner.Run(context.Background(), Spec{
		Command: "agent-cli",
		Args:    []string{"--run"},
		OnStdout: func(line string) {
			mu.Lock()
			gotOut = append(gotOut, line)
			mu.Unlock()
		},
		OnStderr: func(line string) {
			mu.Lock()
			gotErr = append(gotErr, line)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("esperado ExitCode 0, obtido %d", res.ExitCode)
	}
	if res.TimedOut || res.IdleTimedOut || res.Canceled {
		t.Fatalf("flags inesperadas: %+v", res)
	}
	if res.StartedAt.IsZero() || res.FinishedAt.IsZero() || res.FinishedAt.Before(res.StartedAt) {
		t.Fatalf("timestamps invalidos: start=%v finish=%v", res.StartedAt, res.FinishedAt)
	}

	wantOut := []string{"iniciando", "processando", "concluido"}
	if !slices.Equal(gotOut, wantOut) {
		t.Fatalf("stdout stream incorreto: got=%v want=%v", gotOut, wantOut)
	}
	wantErr := []string{"aviso-1", "aviso-2"}
	if !slices.Equal(gotErr, wantErr) {
		t.Fatalf("stderr stream incorreto: got=%v want=%v", gotErr, wantErr)
	}
	if res.Stdout != "iniciando\nprocessando\nconcluido\n" {
		t.Fatalf("res.Stdout incorreto: %q", res.Stdout)
	}
	if res.Stderr != "aviso-1\naviso-2\n" {
		t.Fatalf("res.Stderr incorreto: %q", res.Stderr)
	}
	if len(fake.Calls()) != 1 {
		t.Fatalf("esperado 1 chamada registrada, obtido %d", len(fake.Calls()))
	}
}

func TestRunner_NonZeroExitCode(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("linter", FakeResponse{
		ExitCode:    2,
		StderrLines: []string{"erro de sintaxe na linha 10"},
	})

	runner := NewRunner(WithBackend(fake))
	res, err := runner.Run(context.Background(), Spec{Command: "linter"})
	if err != nil {
		t.Fatalf("erro inesperado para exit code nao-zero: %v", err)
	}
	if res.ExitCode != 2 {
		t.Fatalf("esperado ExitCode 2, obtido %d", res.ExitCode)
	}
	if !strings.Contains(res.Stderr, "erro de sintaxe") {
		t.Fatalf("stderr inesperado: %q", res.Stderr)
	}
}

func TestRunner_EmptyCommand(t *testing.T) {
	runner := NewRunner(WithBackend(NewFakeBackend()))
	res, err := runner.Run(context.Background(), Spec{})
	if !errors.Is(err, ErrEmptyCommand) {
		t.Fatalf("esperado ErrEmptyCommand, obtido %v", err)
	}
	if res.ExitCode != -1 {
		t.Fatalf("esperado ExitCode -1, obtido %d", res.ExitCode)
	}
}

func TestRunner_Timeout(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("slow-agent", FakeResponse{
		StdoutLines: []string{"linha-1", "linha-2", "linha-3"},
		LineDelay:   40 * time.Millisecond,
	})

	runner := NewRunner(WithBackend(fake))
	res, err := runner.Run(context.Background(), Spec{
		Command: "slow-agent",
		Timeout: 60 * time.Millisecond,
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("esperado ErrTimeout, obtido %v", err)
	}
	if !res.TimedOut {
		t.Fatalf("esperado res.TimedOut=true")
	}
	if res.IdleTimedOut || res.Canceled {
		t.Fatalf("flags inesperadas: idle=%v canceled=%v", res.IdleTimedOut, res.Canceled)
	}
	if res.ExitCode != -1 {
		t.Fatalf("esperado ExitCode -1, obtido %d", res.ExitCode)
	}
}

func TestRunner_IdleTimeout(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("stalled-agent", FakeResponse{
		StartDelay:  150 * time.Millisecond,
		StdoutLines: []string{"nunca-chega"},
	})

	runner := NewRunner(WithBackend(fake))
	res, err := runner.Run(context.Background(), Spec{
		Command:     "stalled-agent",
		Timeout:     500 * time.Millisecond,
		IdleTimeout: 30 * time.Millisecond,
	})
	if !errors.Is(err, ErrIdleTimeout) {
		t.Fatalf("esperado ErrIdleTimeout, obtido %v", err)
	}
	if !res.IdleTimedOut {
		t.Fatalf("esperado res.IdleTimedOut=true")
	}
	if res.TimedOut || res.Canceled {
		t.Fatalf("flags inesperadas: timedOut=%v canceled=%v", res.TimedOut, res.Canceled)
	}
}

func TestRunner_ContextCancel(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("long-agent", FakeResponse{
		StartDelay:  500 * time.Millisecond,
		StdoutLines: []string{"fim"},
	})

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	runner := NewRunner(WithBackend(fake))
	res, err := runner.Run(ctx, Spec{Command: "long-agent"})
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("esperado ErrCanceled, obtido %v", err)
	}
	if !res.Canceled {
		t.Fatalf("esperado res.Canceled=true")
	}
	if res.TimedOut || res.IdleTimedOut {
		t.Fatalf("flags inesperadas: timedOut=%v idle=%v", res.TimedOut, res.IdleTimedOut)
	}
}

func TestRunner_MaxOutputBytes(t *testing.T) {
	fake := NewFakeBackend()
	fake.Register("noisy-agent", FakeResponse{
		StdoutLines: []string{"1234567890", "abcdefghij", "klmnopqrst"},
		StderrLines: []string{"err-1234567890", "err-abcdefghij"},
	})

	var streamedCount atomic.Int32
	runner := NewRunner(WithBackend(fake))
	res, err := runner.Run(context.Background(), Spec{
		Command:        "noisy-agent",
		MaxOutputBytes: 12,
		OnStdout: func(string) {
			streamedCount.Add(1)
		},
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if int64(len(res.Stdout)) != 12 {
		t.Fatalf("esperado stdout truncado em 12 bytes, obtido %d (%q)", len(res.Stdout), res.Stdout)
	}
	if !res.StdoutTruncated {
		t.Fatalf("esperado StdoutTruncated=true")
	}
	if int64(len(res.Stderr)) != 12 {
		t.Fatalf("esperado stderr truncado em 12 bytes, obtido %d (%q)", len(res.Stderr), res.Stderr)
	}
	if !res.StderrTruncated {
		t.Fatalf("esperado StderrTruncated=true")
	}
	if streamedCount.Load() != 3 {
		t.Fatalf("esperado 3 linhas no callback OnStdout mesmo com truncamento de buffer, obtido %d", streamedCount.Load())
	}
}

func TestRunner_RunParallel_MaxConcurrency(t *testing.T) {
	const (
		totalTasks     = 8
		maxConcurrency = 3
	)

	var active atomic.Int32
	var peak atomic.Int32

	fake := NewFakeBackend()
	fake.SetDefault(func(_ context.Context, spec Spec) (FakeResponse, error) {
		cur := active.Add(1)
		for {
			prev := peak.Load()
			if cur <= prev || peak.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(25 * time.Millisecond)
		active.Add(-1)

		return FakeResponse{
			ExitCode:    0,
			StdoutLines: []string{"ok:" + spec.Command},
		}, nil
	})

	specs := make([]Spec, totalTasks)
	for i := range totalTasks {
		specs[i] = Spec{Command: fmt.Sprintf("worker-%d", i)}
	}

	runner := NewRunner(
		WithBackend(fake),
		WithMaxConcurrency(maxConcurrency),
	)

	results, err := runner.RunParallel(context.Background(), specs)
	if err != nil {
		t.Fatalf("erro inesperado em RunParallel: %v", err)
	}
	if len(results) != totalTasks {
		t.Fatalf("esperado %d resultados, obtido %d", totalTasks, len(results))
	}
	if peak.Load() > maxConcurrency {
		t.Fatalf("concorrencia excedeu limite: peak=%d max=%d", peak.Load(), maxConcurrency)
	}
	if peak.Load() < 2 {
		t.Fatalf("esperado execucao paralela real, peak=%d", peak.Load())
	}
	for i, res := range results {
		want := fmt.Sprintf("ok:worker-%d\n", i)
		if res.Stdout != want {
			t.Fatalf("resultado[%d] fora de ordem: got=%q want=%q", i, res.Stdout, want)
		}
	}
}
