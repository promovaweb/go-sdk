// Package agentrun fornece um executor seguro de processos e agentes CLI
// com streaming linha a linha, controle de timeout, idle timeout, limite de
// memória para saída, cancelamento via context e execução paralela limitada.
package agentrun

import (
	"bytes"
	"context"
	"errors"
	"runtime"
	"sync"
	"time"
)

// DefaultMaxOutputBytes é o limite padrão (10 MiB) de bytes retidos em memória
// por fluxo (stdout e stderr) quando Spec.MaxOutputBytes não é informado.
const DefaultMaxOutputBytes int64 = 10 << 20

var (
	// ErrEmptyCommand indica que Spec.Command foi informado vazio.
	ErrEmptyCommand = errors.New("agentrun: comando vazio")
	// ErrTimeout indica que a execução excedeu Spec.Timeout ou o deadline do contexto.
	ErrTimeout = errors.New("agentrun: tempo limite excedido")
	// ErrIdleTimeout indica que o processo ficou sem emitir saída além de Spec.IdleTimeout.
	ErrIdleTimeout = errors.New("agentrun: tempo limite de inatividade excedido")
	// ErrCanceled indica que a execução foi cancelada pelo contexto chamador.
	ErrCanceled = errors.New("agentrun: execução cancelada")
)

// Spec descreve um processo ou agente CLI a ser executado.
type Spec struct {
	// Command é o executável ou caminho do binário.
	Command string
	// Args são os argumentos passados ao comando.
	Args []string
	// Dir define o diretório de trabalho do processo.
	Dir string
	// Env contém variáveis extras no formato "CHAVE=VALOR" adicionadas ao ambiente.
	Env []string
	// Timeout limita a duração total da execução. Zero desabilita.
	Timeout time.Duration
	// IdleTimeout limita o tempo máximo sem novas linhas em stdout ou stderr. Zero desabilita.
	IdleTimeout time.Duration
	// OnStdout é chamado em tempo real para cada linha recebida em stdout.
	OnStdout func(line string)
	// OnStderr é chamado em tempo real para cada linha recebida em stderr.
	OnStderr func(line string)
	// MaxOutputBytes limita quantos bytes são retidos em Result.Stdout e Result.Stderr
	// (por fluxo). Se <= 0, usa DefaultMaxOutputBytes.
	MaxOutputBytes int64
}

// Result consolida o resultado da execução de um processo.
type Result struct {
	// ExitCode é o código de saída do processo (-1 quando interrompido antes de concluir).
	ExitCode int
	// Stdout contém a saída padrão retida (limitada a MaxOutputBytes).
	Stdout string
	// Stderr contém a saída de erro retida (limitada a MaxOutputBytes).
	Stderr string
	// StdoutTruncated indica que stdout ultrapassou MaxOutputBytes e foi truncado.
	StdoutTruncated bool
	// StderrTruncated indica que stderr ultrapassou MaxOutputBytes e foi truncado.
	StderrTruncated bool
	// Duration é a duração total da execução.
	Duration time.Duration
	// TimedOut indica se a execução foi encerrada por timeout total.
	TimedOut bool
	// IdleTimedOut indica se a execução foi encerrada por inatividade.
	IdleTimedOut bool
	// Canceled indica se a execução foi cancelada pelo contexto.
	Canceled bool
	// StartedAt marca o instante de início da execução.
	StartedAt time.Time
	// FinishedAt marca o instante de término da execução.
	FinishedAt time.Time
}

// Backend define o contrato injetável para executar um Spec.
type Backend interface {
	Run(ctx context.Context, spec Spec) (Result, error)
}

// RunnerOption configura uma instância de Runner.
type RunnerOption func(*Runner)

// WithBackend injeta um Backend customizado (por exemplo, FakeBackend em testes).
func WithBackend(b Backend) RunnerOption {
	return func(r *Runner) {
		if b != nil {
			r.backend = b
		}
	}
}

// WithMaxConcurrency define o limite máximo de execuções simultâneas em RunParallel.
func WithMaxConcurrency(n int) RunnerOption {
	return func(r *Runner) {
		if n > 0 {
			r.maxConcurrency = n
		}
	}
}

// Runner coordena execuções sequenciais e paralelas sobre um Backend.
type Runner struct {
	backend        Backend
	maxConcurrency int
}

// NewRunner cria um Runner com ExecBackend padrão e limite de concorrência seguro.
func NewRunner(opts ...RunnerOption) *Runner {
	defaultConc := runtime.GOMAXPROCS(0)
	if defaultConc < 1 {
		defaultConc = 1
	}
	r := &Runner{
		backend:        NewExecBackend(),
		maxConcurrency: defaultConc,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// Run executa um único Spec utilizando o Backend configurado.
func (r *Runner) Run(ctx context.Context, spec Spec) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if spec.Command == "" {
		now := time.Now()
		return Result{
			ExitCode:   -1,
			StartedAt:  now,
			FinishedAt: now,
		}, ErrEmptyCommand
	}
	return r.backend.Run(ctx, spec)
}

// RunParallel executa múltiplos Specs respeitando o limite MaxConcurrency do Runner.
// Os resultados são retornados na mesma ordem dos Specs de entrada. Caso uma ou mais
// execuções falhem com erro, eles são agregados via errors.Join.
func (r *Runner) RunParallel(ctx context.Context, specs []Spec) ([]Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if len(specs) == 0 {
		return nil, nil
	}

	results := make([]Result, len(specs))
	errs := make([]error, len(specs))

	limit := r.maxConcurrency
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for i, spec := range specs {
		wg.Add(1)
		go func(idx int, sp Spec) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				now := time.Now()
				res := Result{
					ExitCode:   -1,
					StartedAt:  now,
					FinishedAt: now,
				}
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					res.TimedOut = true
					errs[idx] = ErrTimeout
				} else {
					res.Canceled = true
					errs[idx] = ErrCanceled
				}
				results[idx] = res
				return
			}

			res, err := r.Run(ctx, sp)
			results[idx] = res
			errs[idx] = err
		}(i, spec)
	}

	wg.Wait()
	return results, errors.Join(errs...)
}

func resolveMaxOutputBytes(limit int64) int64 {
	if limit <= 0 {
		return DefaultMaxOutputBytes
	}
	return limit
}

// limitedBuffer acumula bytes até um limite máximo sem crescer indefinidamente.
type limitedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int64
	written   int64
	truncated bool
}

func newLimitedBuffer(limit int64) *limitedBuffer {
	return &limitedBuffer{limit: resolveMaxOutputBytes(limit)}
}

func (b *limitedBuffer) WriteBytes(p []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()

	remaining := b.limit - b.written
	if remaining <= 0 {
		if len(p) > 0 {
			b.truncated = true
		}
		return
	}
	if int64(len(p)) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.written += remaining
		b.truncated = true
		return
	}
	_, _ = b.buf.Write(p)
	b.written += int64(len(p))
}

func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *limitedBuffer) Truncated() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.truncated
}
