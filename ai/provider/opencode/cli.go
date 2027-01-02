package opencode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
)

// DefaultCLIBinary e o nome padrao do binario do OpenCode.
const DefaultCLIBinary = "opencode"

// Verificacoes em tempo de compilacao dos contratos do pacote ai.
var (
	_ ai.Provider       = (*CLIClient)(nil)
	_ ai.StreamProvider = (*CLIClient)(nil)
)

// CommandRunner abstrai a execucao de comandos externos para permitir testes
// 100% offline sem depender do binario opencode instalado.
type CommandRunner interface {
	Run(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) (stdout []byte, stderr []byte, err error)
}

// ExecRunner e a implementacao padrao de CommandRunner baseada em os/exec.
type ExecRunner struct{}

// Run executa o comando externo respeitando o cancelamento de contexto.
func (ExecRunner) Run(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if len(env) > 0 {
		cmd.Env = append(cmd.Environ(), env...)
	}
	if len(stdin) > 0 {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// CLIClient implementa ai.Provider e ai.StreamProvider acionando o binario
// opencode em modo headless (padrao: opencode run --format json).
type CLIClient struct {
	name         string
	binary       string
	defaultModel string
	sessionID    string
	agent        string
	dir          string
	extraArgs    []string
	env          []string
	secrets      []ai.Secret
	runner       CommandRunner
}

// CLIOption configura um CLIClient.
type CLIOption func(*CLIClient)

// WithCLIName define o nome reportado por Name().
func WithCLIName(name string) CLIOption {
	return func(c *CLIClient) {
		if strings.TrimSpace(name) != "" {
			c.name = strings.TrimSpace(name)
		}
	}
}

// WithBinary define o caminho ou nome do binario do OpenCode.
func WithBinary(binary string) CLIOption {
	return func(c *CLIClient) {
		if strings.TrimSpace(binary) != "" {
			c.binary = strings.TrimSpace(binary)
		}
	}
}

// WithCLIDefaultModel define o modelo padrao passado em --model quando req.Model estiver vazio.
func WithCLIDefaultModel(model string) CLIOption {
	return func(c *CLIClient) {
		c.defaultModel = strings.TrimSpace(model)
	}
}

// WithCLISessionID fixa o parametro --session nas execucoes CLI.
func WithCLISessionID(sessionID string) CLIOption {
	return func(c *CLIClient) {
		c.sessionID = strings.TrimSpace(sessionID)
	}
}

// WithCLIAgent define o parametro --agent nas execucoes CLI.
func WithCLIAgent(agent string) CLIOption {
	return func(c *CLIClient) {
		c.agent = strings.TrimSpace(agent)
	}
}

// WithCLIDir define o diretorio de trabalho do processo opencode.
func WithCLIDir(dir string) CLIOption {
	return func(c *CLIClient) {
		c.dir = strings.TrimSpace(dir)
	}
}

// WithCLIExtraArgs adiciona argumentos extras ao comando opencode run.
func WithCLIExtraArgs(args ...string) CLIOption {
	return func(c *CLIClient) {
		c.extraArgs = append(c.extraArgs, args...)
	}
}

// WithCLIEnv adiciona variaveis de ambiente (formato KEY=VALUE) ao processo.
func WithCLIEnv(env ...string) CLIOption {
	return func(c *CLIClient) {
		c.env = append(c.env, env...)
	}
}

// WithCLISecrets registra segredos que devem ser redigidos em mensagens de erro.
func WithCLISecrets(secrets ...ai.Secret) CLIOption {
	return func(c *CLIClient) {
		c.secrets = append(c.secrets, secrets...)
	}
}

// WithRunner injeta um CommandRunner customizado (ex: FakeRunner em testes).
func WithRunner(runner CommandRunner) CLIOption {
	return func(c *CLIClient) {
		if runner != nil {
			c.runner = runner
		}
	}
}

// NewCLIClient cria um provedor OpenCode baseado em CLI headless.
func NewCLIClient(opts ...CLIOption) *CLIClient {
	c := &CLIClient{
		name:   DefaultProviderName,
		binary: DefaultCLIBinary,
		runner: ExecRunner{},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Name retorna o nome do provedor.
func (c *CLIClient) Name() string {
	if c == nil || c.name == "" {
		return DefaultProviderName
	}
	return c.name
}

// Chat executa o binario opencode em modo headless e decodifica a saida JSON.
func (c *CLIClient) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	model := c.resolveModel(req.Model)
	if err := ctx.Err(); err != nil {
		return ai.ChatResponse{}, c.wrapError(model, "context_error", "cli execution canceled", err)
	}

	args := c.buildArgs(req, model)
	prompt := formatCLIPrompt(req)
	args = append(args, prompt)

	stdout, stderr, err := c.runner.Run(ctx, c.binary, args, nil, slices.Clone(c.env), c.dir)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ai.ChatResponse{}, c.wrapError(model, "context_error", "cli execution canceled", ctxErr)
		}
		code := "cli_error"
		if errors.Is(err, exec.ErrNotFound) {
			code = "binary_not_found"
		}
		msg := strings.TrimSpace(string(stderr))
		if msg == "" {
			msg = "opencode cli execution failed"
		}
		return ai.ChatResponse{}, c.wrapError(model, code, msg, err)
	}

	return c.parseOutput(stdout, model), nil
}

// Stream executa o binario opencode e emite os eventos textuais no canal de streaming.
func (c *CLIClient) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error) {
	model := c.resolveModel(req.Model)
	if err := ctx.Err(); err != nil {
		return nil, c.wrapError(model, "context_error", "cli stream canceled", err)
	}

	out := make(chan ai.StreamChunk, 16)
	go func() {
		defer close(out)

		resp, err := c.Chat(ctx, req)
		if err != nil {
			sendChunk(ctx, out, ai.StreamChunk{Err: err})
			return
		}
		if text := resp.Message.Text(); text != "" {
			if !sendChunk(ctx, out, ai.StreamChunk{Delta: text}) {
				return
			}
		}
		usage := resp.Usage
		sendChunk(ctx, out, ai.StreamChunk{
			FinishReason: resp.FinishReason,
			Usage:        &usage,
		})
	}()

	return out, nil
}

func (c *CLIClient) resolveModel(reqModel string) string {
	if strings.TrimSpace(reqModel) != "" {
		return strings.TrimSpace(reqModel)
	}
	return c.defaultModel
}

func (c *CLIClient) buildArgs(req ai.ChatRequest, model string) []string {
	args := []string{"run", "--format", "json"}
	if model != "" {
		args = append(args, "--model", model)
	}
	sessionID := c.sessionID
	if req.Metadata != nil {
		if sid := strings.TrimSpace(req.Metadata["session_id"]); sid != "" {
			sessionID = sid
		}
	}
	if sessionID != "" {
		args = append(args, "--session", sessionID)
	}
	if c.agent != "" {
		args = append(args, "--agent", c.agent)
	}
	if len(c.extraArgs) > 0 {
		args = append(args, c.extraArgs...)
	}
	return args
}

func (c *CLIClient) wrapError(model, code, msg string, err error) *ai.ProviderError {
	return ai.NewProviderError(c.Name(), model, 0, code, msg, err, c.secrets...)
}

func formatCLIPrompt(req ai.ChatRequest) string {
	var parts []string
	for _, m := range req.Messages {
		text := strings.TrimSpace(m.Text())
		if text == "" {
			continue
		}
		if len(req.Messages) == 1 && m.Role == ai.RoleUser {
			parts = append(parts, text)
		} else {
			parts = append(parts, fmt.Sprintf("[%s] %s", m.Role, text))
		}
	}
	if len(req.JSONSchema) > 0 {
		parts = append(parts, "[schema] Respond strictly with valid JSON matching: "+string(req.JSONSchema))
	}
	return strings.Join(parts, "\n\n")
}

type cliEvent struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionID"`
	Text      string `json:"text"`
	Content   string `json:"content"`
	Part      struct {
		ID     string        `json:"id"`
		Type   string        `json:"type"`
		Text   string        `json:"text"`
		Reason string        `json:"reason"`
		Tokens sessionTokens `json:"tokens"`
	} `json:"part"`
}

func (c *CLIClient) parseOutput(stdout []byte, model string) ai.ChatResponse {
	var (
		textBuilder strings.Builder
		usage       ai.Usage
		respID      string
		finish      = "stop"
		parsedAny   bool
	)

	scanner := bufio.NewScanner(bytes.NewReader(stdout))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var ev cliEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		parsedAny = true
		if ev.Part.ID != "" {
			respID = ev.Part.ID
		} else if respID == "" && ev.SessionID != "" {
			respID = ev.SessionID
		}

		switch ev.Type {
		case "text":
			if ev.Part.Text != "" {
				textBuilder.WriteString(ev.Part.Text)
			} else if ev.Text != "" {
				textBuilder.WriteString(ev.Text)
			}
		case "step_finish":
			if ev.Part.Reason != "" {
				finish = ev.Part.Reason
			}
			in := ev.Part.Tokens.Input
			out := ev.Part.Tokens.Output
			tot := ev.Part.Tokens.Total
			if tot == 0 {
				tot = in + out
			}
			usage = usage.Add(ai.Usage{
				InputTokens:  in,
				OutputTokens: out,
				TotalTokens:  tot,
			})
		default:
			switch {
			case ev.Part.Text != "":
				textBuilder.WriteString(ev.Part.Text)
			case ev.Text != "":
				textBuilder.WriteString(ev.Text)
			case ev.Content != "":
				textBuilder.WriteString(ev.Content)
			}
		}
	}

	content := textBuilder.String()
	if !parsedAny {
		content = strings.TrimSpace(string(stdout))
	}

	return ai.ChatResponse{
		ID:           respID,
		Model:        model,
		Provider:     c.Name(),
		Message:      ai.AssistantMessage(content),
		FinishReason: finish,
		Usage:        usage,
	}
}
