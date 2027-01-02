package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Status representa o resultado de um check individual ou do relatório geral.
type Status string

const (
	// StatusOK indica que a verificação passou sem problemas.
	StatusOK Status = "ok"
	// StatusWarn indica que a verificação encontrou um alerta não bloqueante.
	StatusWarn Status = "warn"
	// StatusFail indica que a verificação falhou.
	StatusFail Status = "fail"
)

// Result armazena o resultado de uma única verificação de diagnóstico.
type Result struct {
	Name     string            `json:"name"`
	Status   Status            `json:"status"`
	Message  string            `json:"message,omitempty"`
	Hint     string            `json:"hint,omitempty"`
	Duration time.Duration     `json:"duration"`
	Details  map[string]string `json:"details,omitempty"`
}

// Check define a interface implementada por qualquer verificação de diagnóstico.
type Check interface {
	Name() string
	Run(ctx context.Context) Result
}

// CheckFunc adapta uma função simples para a interface Check.
type CheckFunc func(ctx context.Context) Result

// Name retorna o nome padrão vazio; use NamedCheck para associar um nome fixo.
func (f CheckFunc) Name() string { return "" }

// Run executa a função de verificação.
func (f CheckFunc) Run(ctx context.Context) Result {
	if f == nil {
		return Result{
			Status:  StatusFail,
			Message: "check function is nil",
		}
	}
	return f(ctx)
}

type namedCheck struct {
	name string
	fn   CheckFunc
}

func (c namedCheck) Name() string                    { return c.name }
func (c namedCheck) Run(ctx context.Context) Result { return c.fn.Run(ctx) }

// NamedCheck cria um Check com nome explícito a partir de uma função.
func NamedCheck(name string, fn CheckFunc) Check {
	return namedCheck{name: name, fn: fn}
}

// Report consolida todos os resultados executados pelo Runner.
type Report struct {
	Status    Status        `json:"status"`
	Results   []Result      `json:"results"`
	Passed    int           `json:"passed"`
	Warnings  int           `json:"warnings"`
	Failed    int           `json:"failed"`
	Duration  time.Duration `json:"duration"`
	Timestamp time.Time     `json:"timestamp"`
}

// OK retorna true quando nenhuma verificação falhou (StatusFail == 0).
func (r Report) OK() bool {
	return r.Failed == 0
}

// ExitCode retorna 0 quando não há falhas e 1 quando há pelo menos uma falha.
func (r Report) ExitCode() int {
	if r.OK() {
		return 0
	}
	return 1
}

// JSON serializa o relatório em JSON formatado.
func (r Report) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// Text formata o relatório em texto limpo para exibição em terminal.
func (r Report) Text() string {
	var b strings.Builder

	fmt.Fprintf(&b, "Doctor Report [%s] (%d ok, %d warn, %d fail) em %s\n",
		strings.ToUpper(string(r.Status)),
		r.Passed,
		r.Warnings,
		r.Failed,
		r.Duration.Round(time.Millisecond),
	)

	for _, res := range r.Results {
		tag := statusTag(res.Status)
		name := res.Name
		if name == "" {
			name = "unnamed"
		}
		fmt.Fprintf(&b, "  %s %s", tag, name)
		if res.Message != "" {
			fmt.Fprintf(&b, ": %s", res.Message)
		}
		fmt.Fprintf(&b, " (%s)\n", res.Duration.Round(time.Millisecond))

		if res.Hint != "" {
			fmt.Fprintf(&b, "      hint: %s\n", res.Hint)
		}
		if len(res.Details) > 0 {
			keys := make([]string, 0, len(res.Details))
			for k := range res.Details {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(&b, "      %s: %s\n", k, res.Details[k])
			}
		}
	}

	return b.String()
}

func statusTag(s Status) string {
	switch s {
	case StatusOK:
		return "[OK]  "
	case StatusWarn:
		return "[WARN]"
	case StatusFail:
		return "[FAIL]"
	default:
		return "[????]"
	}
}

// RunnerOption configura o comportamento do Runner.
type RunnerOption func(*Runner)

// WithParallel define se os checks são executados em paralelo (padrão: true).
func WithParallel(parallel bool) RunnerOption {
	return func(r *Runner) {
		r.parallel = parallel
	}
}

// WithTimeout define o timeout máximo por check individual (padrão: 10s).
// Valores <= 0 desabilitam o timeout por check.
func WithTimeout(d time.Duration) RunnerOption {
	return func(r *Runner) {
		r.timeout = d
	}
}

// Runner gerencia e executa um conjunto de checks de diagnóstico.
type Runner struct {
	mu       sync.RWMutex
	checks   []Check
	parallel bool
	timeout  time.Duration
}

// NewRunner cria um novo Runner com as opções informadas.
func NewRunner(opts ...RunnerOption) *Runner {
	r := &Runner{
		parallel: true,
		timeout:  10 * time.Second,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// Register adiciona um ou mais checks ao Runner, ignorando entradas nulas.
func (r *Runner) Register(checks ...Check) *Runner {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range checks {
		if c != nil {
			r.checks = append(r.checks, c)
		}
	}
	return r
}

// Run executa todos os checks registrados e retorna um Report consolidado.
func (r *Runner) Run(ctx context.Context) Report {
	if ctx == nil {
		ctx = context.Background()
	}

	r.mu.RLock()
	checks := make([]Check, len(r.checks))
	copy(checks, r.checks)
	parallel := r.parallel
	timeout := r.timeout
	r.mu.RUnlock()

	start := time.Now()
	results := make([]Result, len(checks))

	if parallel && len(checks) > 1 {
		var wg sync.WaitGroup
		wg.Add(len(checks))
		for i, c := range checks {
			go func(idx int, chk Check) {
				defer wg.Done()
				results[idx] = executeCheck(ctx, chk, timeout)
			}(i, c)
		}
		wg.Wait()
	} else {
		for i, c := range checks {
			results[i] = executeCheck(ctx, c, timeout)
		}
	}

	report := Report{
		Status:    StatusOK,
		Results:   results,
		Duration:  time.Since(start),
		Timestamp: start.UTC(),
	}

	for _, res := range results {
		switch res.Status {
		case StatusOK:
			report.Passed++
		case StatusWarn:
			report.Warnings++
			if report.Status == StatusOK {
				report.Status = StatusWarn
			}
		default:
			report.Failed++
			report.Status = StatusFail
		}
	}

	return report
}

func executeCheck(parent context.Context, chk Check, timeout time.Duration) (res Result) {
	start := time.Now()
	checkName := chk.Name()

	ctx := parent
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(parent, timeout)
		defer cancel()
	}

	defer func() {
		if rec := recover(); rec != nil {
			res = Result{
				Name:     checkName,
				Status:   StatusFail,
				Message:  fmt.Sprintf("panic recuperado: %v", rec),
				Duration: time.Since(start),
				Details: map[string]string{
					"panic": fmt.Sprint(rec),
				},
			}
		}
		if res.Name == "" {
			res.Name = checkName
		}
		if res.Duration == 0 {
			res.Duration = time.Since(start)
		}
		if res.Status == "" {
			res.Status = StatusFail
		}
	}()

	res = chk.Run(ctx)
	return res
}
