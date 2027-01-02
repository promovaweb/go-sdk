package tools

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// ToolSpec descreve uma ferramenta CLI suportada e como instala-la.
type ToolSpec struct {
	Name         string
	Binary       string
	Description  string
	VersionArgs  []string
	InstallHints map[string]string
}

// CheckStatus representa o resultado da verificacao de disponibilidade de uma ferramenta.
type CheckStatus struct {
	Name         string
	Binary       string
	Path         string
	Version      string
	Available    bool
	InstallHints map[string]string
	Error        string
}

// Registry mantem o catalogo thread-safe de ferramentas CLI conhecidas.
type Registry struct {
	mu    sync.RWMutex
	specs map[string]ToolSpec
}

// NewRegistry cria um Registry vazio.
func NewRegistry() *Registry {
	return &Registry{
		specs: make(map[string]ToolSpec),
	}
}

// Register adiciona ou atualiza uma especificacao de ferramenta no Registry.
func (r *Registry) Register(spec ToolSpec) error {
	if strings.TrimSpace(spec.Name) == "" || strings.TrimSpace(spec.Binary) == "" {
		return fmt.Errorf("%w: tool name and binary are required", ErrInvalidInput)
	}
	cloned := cloneSpec(spec)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.specs[cloned.Name] = cloned
	return nil
}

// Get retorna a especificacao registrada pelo nome.
func (r *Registry) Get(name string) (ToolSpec, error) {
	r.mu.RLock()
	spec, ok := r.specs[name]
	r.mu.RUnlock()
	if !ok {
		return ToolSpec{}, fmt.Errorf("%w: %s", ErrToolNotRegistered, name)
	}
	return cloneSpec(spec), nil
}

// List retorna todas as ferramentas registradas ordenadas por nome.
func (r *Registry) List() []ToolSpec {
	r.mu.RLock()
	names := make([]string, 0, len(r.specs))
	for name := range r.specs {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]ToolSpec, 0, len(names))
	for _, name := range names {
		out = append(out, cloneSpec(r.specs[name]))
	}
	r.mu.RUnlock()
	return out
}

// Check verifica se a ferramenta esta disponivel no servidor e tenta obter sua versao.
func (r *Registry) Check(ctx context.Context, runner CommandRunner, name string) (CheckStatus, error) {
	spec, err := r.Get(name)
	if err != nil {
		return CheckStatus{}, err
	}
	if runner == nil {
		runner = NewExecRunner()
	}
	if ctx == nil {
		ctx = context.Background()
	}

	status := CheckStatus{
		Name:         spec.Name,
		Binary:       spec.Binary,
		InstallHints: maps.Clone(spec.InstallHints),
	}

	path, err := runner.LookPath(spec.Binary)
	if err != nil {
		status.Available = false
		status.Error = err.Error()
		return status, nil
	}

	status.Path = path
	status.Available = true

	if len(spec.VersionArgs) > 0 {
		res, runErr := runner.Run(ctx, RunRequest{
			Binary:         spec.Binary,
			Args:           spec.VersionArgs,
			Timeout:        5 * time.Second,
			MaxOutputBytes: 64 * 1024,
		})
		if runErr != nil {
			status.Error = runErr.Error()
		}
		versionText := strings.TrimSpace(string(res.Stdout))
		if versionText == "" {
			versionText = strings.TrimSpace(string(res.Stderr))
		}
		if versionText != "" {
			line, _, _ := strings.Cut(versionText, "\n")
			status.Version = strings.TrimSpace(line)
		}
	}

	return status, nil
}

// CheckAll verifica todas as ferramentas registradas em ordem alfabetica.
func (r *Registry) CheckAll(ctx context.Context, runner CommandRunner) []CheckStatus {
	specs := r.List()
	results := make([]CheckStatus, 0, len(specs))
	for _, spec := range specs {
		status, _ := r.Check(ctx, runner, spec.Name)
		results = append(results, status)
	}
	return results
}

// DefaultRegistry retorna um Registry pre-populado com as 8 ferramentas CLI padrao.
func DefaultRegistry() *Registry {
	reg := NewRegistry()
	for _, spec := range defaultSpecs() {
		_ = reg.Register(spec)
	}
	return reg
}

func defaultSpecs() []ToolSpec {
	return []ToolSpec{
		{
			Name:        "whisper",
			Binary:      "whisper",
			Description: "Transcricao de audio para texto, legendas SRT e JSON",
			VersionArgs: []string{"--help"},
			InstallHints: map[string]string{
				"apt":  "pipx install openai-whisper",
				"apk":  "pip install --no-cache-dir openai-whisper",
				"brew": "brew install openai-whisper",
			},
		},
		{
			Name:        "soffice",
			Binary:      "soffice",
			Description: "Conversao headless de documentos Office via LibreOffice",
			VersionArgs: []string{"--version"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y libreoffice-core libreoffice-writer libreoffice-calc",
				"apk":  "apk add --no-cache libreoffice",
				"brew": "brew install --cask libreoffice",
			},
		},
		{
			Name:        "pandoc",
			Binary:      "pandoc",
			Description: "Conversor universal de documentos (Markdown, HTML, DOCX, PDF)",
			VersionArgs: []string{"--version"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y pandoc",
				"apk":  "apk add --no-cache pandoc",
				"brew": "brew install pandoc",
			},
		},
		{
			Name:        "gs",
			Binary:      "gs",
			Description: "Ghostscript para compressao e mesclagem de arquivos PDF",
			VersionArgs: []string{"--version"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y ghostscript",
				"apk":  "apk add --no-cache ghostscript",
				"brew": "brew install ghostscript",
			},
		},
		{
			Name:        "pdftotext",
			Binary:      "pdftotext",
			Description: "Extracao de texto de arquivos PDF (Poppler)",
			VersionArgs: []string{"-v"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y poppler-utils",
				"apk":  "apk add --no-cache poppler-utils",
				"brew": "brew install poppler",
			},
		},
		{
			Name:        "pdfinfo",
			Binary:      "pdfinfo",
			Description: "Extracao de metadados de arquivos PDF (Poppler)",
			VersionArgs: []string{"-v"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y poppler-utils",
				"apk":  "apk add --no-cache poppler-utils",
				"brew": "brew install poppler",
			},
		},
		{
			Name:        "cwebp",
			Binary:      "cwebp",
			Description: "Conversao e otimizacao de imagens para WebP",
			VersionArgs: []string{"-version"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y webp",
				"apk":  "apk add --no-cache libwebp-tools",
				"brew": "brew install webp",
			},
		},
		{
			Name:        "avifenc",
			Binary:      "avifenc",
			Description: "Conversao e otimizacao de imagens para AVIF",
			VersionArgs: []string{"--version"},
			InstallHints: map[string]string{
				"apt":  "sudo apt-get install -y libavif-bin",
				"apk":  "apk add --no-cache libavif-apps",
				"brew": "brew install libavif",
			},
		},
	}
}

func cloneSpec(spec ToolSpec) ToolSpec {
	return ToolSpec{
		Name:         spec.Name,
		Binary:       spec.Binary,
		Description:  spec.Description,
		VersionArgs:  slices.Clone(spec.VersionArgs),
		InstallHints: maps.Clone(spec.InstallHints),
	}
}
