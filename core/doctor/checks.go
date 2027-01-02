package doctor

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// EnvCheck verifica se variáveis de ambiente obrigatórias estão definidas e não vazias,
// sem jamais expor seus valores no relatório.
type EnvCheck struct {
	CheckName string
	Vars      []string
	Hint      string
	LookupEnv func(key string) (string, bool)
}

// NewEnvCheck cria um EnvCheck para as variáveis informadas.
func NewEnvCheck(name string, vars ...string) *EnvCheck {
	if name == "" {
		name = "env"
	}
	return &EnvCheck{
		CheckName: name,
		Vars:      vars,
	}
}

// Name retorna o nome do check.
func (c *EnvCheck) Name() string {
	if c.CheckName != "" {
		return c.CheckName
	}
	return "env"
}

// Run verifica todas as variáveis configuradas sem expor seus valores.
func (c *EnvCheck) Run(_ context.Context) Result {
	lookup := c.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}

	details := make(map[string]string, len(c.Vars))
	var missing []string

	for _, key := range c.Vars {
		val, ok := lookup(key)
		if !ok || strings.TrimSpace(val) == "" {
			missing = append(missing, key)
			details[key] = "missing"
		} else {
			details[key] = "set"
		}
	}

	if len(missing) > 0 {
		hint := c.Hint
		if hint == "" {
			hint = fmt.Sprintf("Defina as variáveis de ambiente: %s", strings.Join(missing, ", "))
		}
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("variáveis ausentes ou vazias: %s", strings.Join(missing, ", ")),
			Hint:    hint,
			Details: details,
		}
	}

	return Result{
		Name:    c.Name(),
		Status:  StatusOK,
		Message: fmt.Sprintf("%d variável(is) configurada(s)", len(c.Vars)),
		Details: details,
	}
}

// BinaryCheck verifica se um executável está disponível no PATH.
type BinaryCheck struct {
	CheckName string
	Binary    string
	Hint      string
	LookPath  func(file string) (string, error)
}

// NewBinaryCheck cria um BinaryCheck para o binário e dica de instalação informados.
func NewBinaryCheck(binary, hint string) *BinaryCheck {
	return &BinaryCheck{
		CheckName: "binary:" + binary,
		Binary:    binary,
		Hint:      hint,
	}
}

// Name retorna o nome do check.
func (c *BinaryCheck) Name() string {
	if c.CheckName != "" {
		return c.CheckName
	}
	if c.Binary != "" {
		return "binary:" + c.Binary
	}
	return "binary"
}

// Run verifica a disponibilidade do binário usando LookPath.
func (c *BinaryCheck) Run(_ context.Context) Result {
	if strings.TrimSpace(c.Binary) == "" {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: "nome do binário não informado",
		}
	}

	lookPath := c.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}

	path, err := lookPath(c.Binary)
	if err != nil {
		hint := c.Hint
		if hint == "" {
			hint = fmt.Sprintf("Instale %q e garanta que esteja no PATH", c.Binary)
		}
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("binário %q não encontrado no PATH", c.Binary),
			Hint:    hint,
			Details: map[string]string{
				"binary": c.Binary,
			},
		}
	}

	return Result{
		Name:    c.Name(),
		Status:  StatusOK,
		Message: fmt.Sprintf("binário %q encontrado", c.Binary),
		Details: map[string]string{
			"binary": c.Binary,
			"path":   path,
		},
	}
}

// DirWritableCheck verifica se um diretório existe e aceita criação de arquivos.
type DirWritableCheck struct {
	CheckName string
	Dir       string
	Hint      string
}

// NewDirWritableCheck cria um DirWritableCheck para o diretório informado.
func NewDirWritableCheck(name, dir string) *DirWritableCheck {
	if name == "" {
		name = "dir:" + dir
	}
	return &DirWritableCheck{
		CheckName: name,
		Dir:       dir,
	}
}

// Name retorna o nome do check.
func (c *DirWritableCheck) Name() string {
	if c.CheckName != "" {
		return c.CheckName
	}
	return "dir:" + c.Dir
}

// Run testa se o diretório existe e permite escrita criando e removendo um arquivo temporário.
func (c *DirWritableCheck) Run(_ context.Context) Result {
	if strings.TrimSpace(c.Dir) == "" {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: "diretório não informado",
		}
	}

	info, err := os.Stat(c.Dir)
	if err != nil {
		hint := c.Hint
		if hint == "" {
			hint = fmt.Sprintf("Crie o diretório %q com permissão de escrita", c.Dir)
		}
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("diretório inacessível: %v", err),
			Hint:    hint,
			Details: map[string]string{"dir": c.Dir},
		}
	}
	if !info.IsDir() {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("caminho %q não é um diretório", c.Dir),
			Hint:    c.Hint,
			Details: map[string]string{"dir": c.Dir},
		}
	}

	f, err := os.CreateTemp(c.Dir, ".doctor-write-test-*")
	if err != nil {
		hint := c.Hint
		if hint == "" {
			hint = fmt.Sprintf("Verifique as permissões de escrita em %q", c.Dir)
		}
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("sem permissão de escrita em %q: %v", c.Dir, err),
			Hint:    hint,
			Details: map[string]string{"dir": c.Dir},
		}
	}
	tmpPath := f.Name()
	_ = f.Close()
	_ = os.Remove(tmpPath)

	return Result{
		Name:    c.Name(),
		Status:  StatusOK,
		Message: fmt.Sprintf("diretório %q acessível para escrita", c.Dir),
		Details: map[string]string{"dir": c.Dir},
	}
}

// HTTPCheck verifica a disponibilidade de um endpoint HTTP.
type HTTPCheck struct {
	CheckName      string
	URL            string
	Method         string
	ExpectedStatus int
	Hint           string
	Client         *http.Client
}

// NewHTTPCheck cria um HTTPCheck para a URL informada.
func NewHTTPCheck(name, url string) *HTTPCheck {
	if name == "" {
		name = "http"
	}
	return &HTTPCheck{
		CheckName: name,
		URL:       url,
		Method:    http.MethodGet,
	}
}

// Name retorna o nome do check.
func (c *HTTPCheck) Name() string {
	if c.CheckName != "" {
		return c.CheckName
	}
	return "http"
}

// Run executa a requisição HTTP respeitando o contexto recebido.
func (c *HTTPCheck) Run(ctx context.Context) Result {
	if strings.TrimSpace(c.URL) == "" {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: "URL não informada",
		}
	}

	method := c.Method
	if method == "" {
		method = http.MethodGet
	}

	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, method, c.URL, nil)
	if err != nil {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("erro ao criar requisição: %v", err),
			Hint:    c.Hint,
			Details: map[string]string{"url": c.URL},
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		hint := c.Hint
		if hint == "" {
			hint = fmt.Sprintf("Verifique se o serviço em %s está acessível", c.URL)
		}
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("falha na requisição HTTP: %v", err),
			Hint:    hint,
			Details: map[string]string{"url": c.URL},
		}
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	ok := resp.StatusCode >= 200 && resp.StatusCode < 300
	if c.ExpectedStatus > 0 {
		ok = resp.StatusCode == c.ExpectedStatus
	}

	details := map[string]string{
		"url":         c.URL,
		"status_code": fmt.Sprintf("%d", resp.StatusCode),
	}

	if !ok {
		return Result{
			Name:    c.Name(),
			Status:  StatusFail,
			Message: fmt.Sprintf("status HTTP inesperado: %d", resp.StatusCode),
			Hint:    c.Hint,
			Details: details,
		}
	}

	return Result{
		Name:    c.Name(),
		Status:  StatusOK,
		Message: fmt.Sprintf("endpoint respondeu %d", resp.StatusCode),
		Details: details,
	}
}
