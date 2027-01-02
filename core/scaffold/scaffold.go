package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
)

const (
	// DefaultLeftDelim é o delimitador esquerdo padrão dos templates.
	DefaultLeftDelim = "{{"
	// DefaultRightDelim é o delimitador direito padrão dos templates.
	DefaultRightDelim = "}}"
	// DefaultTemplateSuffix é o sufixo padrão removido dos arquivos renderizados.
	DefaultTemplateSuffix = ".tmpl"
)

var (
	// ErrPathTraversal indica tentativa de escrita fora do diretório alvo ou uso de "..".
	ErrPathTraversal = errors.New("scaffold: path traversal detectado")
	// ErrConflict indica existência de arquivo conflitante sob política FailOnConflict.
	ErrConflict = errors.New("scaffold: conflito de arquivo existente")
	// ErrInvalidPlan indica um plano nulo ou inválido.
	ErrInvalidPlan = errors.New("scaffold: plano inválido")
	// ErrTemplateRender indica erro ao analisar ou executar um template.
	ErrTemplateRender = errors.New("scaffold: erro ao renderizar template")
)

// ActionKind representa o tipo de operação planejada para um arquivo.
type ActionKind string

const (
	ActionCreate ActionKind = "create"
	ActionUpdate ActionKind = "update"
	ActionSkip   ActionKind = "skip"
)

// ConflictPolicy define como lidar com arquivos que já existem no diretório alvo.
type ConflictPolicy string

const (
	SkipExisting   ConflictPolicy = "skip"
	Overwrite      ConflictPolicy = "overwrite"
	FailOnConflict ConflictPolicy = "fail"
)

// Option configura uma instância de Engine.
type Option func(*Engine)

// WithDelims define os delimitadores esquerdo e direito de template.
func WithDelims(left, right string) Option {
	return func(e *Engine) {
		if left != "" {
			e.leftDelim = left
		}
		if right != "" {
			e.rightDelim = right
		}
	}
}

// WithFuncMap adiciona ou sobrescreve funções disponíveis nos templates.
func WithFuncMap(funcs template.FuncMap) Option {
	return func(e *Engine) {
		maps.Copy(e.funcs, funcs)
	}
}

// WithTemplateSuffix define o sufixo de arquivos tratados como templates.
func WithTemplateSuffix(suffix string) Option {
	return func(e *Engine) {
		if suffix != "" {
			e.templateSuffix = suffix
		}
	}
}

// Engine renderiza árvores de templates sobre fs.FS e aplica planos no disco.
type Engine struct {
	leftDelim      string
	rightDelim     string
	templateSuffix string
	funcs          template.FuncMap
}

// NewEngine cria um novo motor de scaffolding com helpers embutidos.
func NewEngine(opts ...Option) *Engine {
	e := &Engine{
		leftDelim:      DefaultLeftDelim,
		rightDelim:     DefaultRightDelim,
		templateSuffix: DefaultTemplateSuffix,
		funcs:          DefaultFuncMap(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	return e
}

// PlanOptions controla o cálculo e a aplicação do plano.
type PlanOptions struct {
	Conflict ConflictPolicy
	DryRun   bool
}

// Action descreve uma operação planejada sobre um arquivo destino.
type Action struct {
	Kind       ActionKind
	Source     string
	Path       string
	TargetPath string
	Content    []byte
	Mode       fs.FileMode
	Reason     string
}

// Plan contém a lista ordenada de ações calculadas sem modificar o disco.
type Plan struct {
	TargetDir string
	Conflict  ConflictPolicy
	DryRun    bool
	Actions   []Action
}

// Report resume o resultado da execução de Apply.
type Report struct {
	Created []string
	Updated []string
	Skipped []string
	DryRun  bool
}

// Total retorna o total de ações processadas no relatório.
func (r *Report) Total() int {
	if r == nil {
		return 0
	}
	return len(r.Created) + len(r.Updated) + len(r.Skipped)
}

// Plan percorre src, interpola caminhos e conteúdos e calcula as ações sem tocar no disco.
func (e *Engine) Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error) {
	if src == nil {
		return nil, fmt.Errorf("%w: fs de origem é nulo", ErrInvalidPlan)
	}
	if strings.TrimSpace(targetDir) == "" {
		return nil, fmt.Errorf("%w: targetDir vazio", ErrInvalidPlan)
	}

	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return nil, fmt.Errorf("%w: resolver targetDir: %v", ErrInvalidPlan, err)
	}

	policy := opts.Conflict
	if policy == "" {
		policy = SkipExisting
	}
	switch policy {
	case SkipExisting, Overwrite, FailOnConflict:
	default:
		return nil, fmt.Errorf("%w: política de conflito desconhecida %q", ErrInvalidPlan, policy)
	}

	var actions []Action
	seen := make(map[string]struct{})

	err = fs.WalkDir(src, ".", func(srcPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}

		renderedPath, err := e.renderText("path:"+srcPath, srcPath, vars)
		if err != nil {
			return err
		}

		isTemplate := strings.HasSuffix(renderedPath, e.templateSuffix)
		if isTemplate {
			renderedPath = strings.TrimSuffix(renderedPath, e.templateSuffix)
		}

		relPath, fullTarget, err := validateTargetPath(absTarget, renderedPath)
		if err != nil {
			return err
		}

		if _, dup := seen[relPath]; dup {
			return fmt.Errorf("%w: caminho destino duplicado %q", ErrInvalidPlan, relPath)
		}
		seen[relPath] = struct{}{}

		raw, err := fs.ReadFile(src, srcPath)
		if err != nil {
			return err
		}

		content := raw
		if isTemplate {
			rendered, err := e.renderBytes("content:"+srcPath, raw, vars)
			if err != nil {
				return err
			}
			content = rendered
		}

		mode := fs.FileMode(0o644)
		if info, infoErr := d.Info(); infoErr == nil && info.Mode().Perm() != 0 {
			mode = info.Mode().Perm()
		}

		kind, reason, err := classifyAction(fullTarget, content, policy)
		if err != nil {
			return err
		}

		actions = append(actions, Action{
			Kind:       kind,
			Source:     srcPath,
			Path:       relPath,
			TargetPath: fullTarget,
			Content:    content,
			Mode:       mode,
			Reason:     reason,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.SortFunc(actions, func(a, b Action) int {
		return strings.Compare(a.Path, b.Path)
	})

	return &Plan{
		TargetDir: absTarget,
		Conflict:  policy,
		DryRun:    opts.DryRun,
		Actions:   actions,
	}, nil
}

// Apply executa um plano validando path traversal, política de conflito e gravando de forma atômica.
func (e *Engine) Apply(plan *Plan) (*Report, error) {
	return Apply(plan)
}

// Apply executa um plano previamente calculado.
func Apply(plan *Plan) (*Report, error) {
	if plan == nil || strings.TrimSpace(plan.TargetDir) == "" {
		return nil, ErrInvalidPlan
	}

	absTarget, err := filepath.Abs(plan.TargetDir)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPlan, err)
	}

	policy := plan.Conflict
	if policy == "" {
		policy = SkipExisting
	}

	// Validação estrita de todos os caminhos e conflitos antes de escrever no disco.
	resolved := make([]string, len(plan.Actions))
	for i, act := range plan.Actions {
		_, fullTarget, err := validateTargetPath(absTarget, act.Path)
		if err != nil {
			return nil, err
		}
		if act.TargetPath != "" {
			cleanGiven := filepath.Clean(act.TargetPath)
			if cleanGiven != fullTarget {
				return nil, fmt.Errorf("%w: destino divergente %q", ErrPathTraversal, act.TargetPath)
			}
		}
		resolved[i] = fullTarget

		if !plan.DryRun && policy == FailOnConflict && act.Kind != ActionSkip {
			if _, statErr := os.Stat(fullTarget); statErr == nil {
				return nil, fmt.Errorf("%w: %s", ErrConflict, act.Path)
			} else if !errors.Is(statErr, os.ErrNotExist) {
				return nil, statErr
			}
		}
	}

	report := &Report{DryRun: plan.DryRun}

	for i, act := range plan.Actions {
		fullTarget := resolved[i]

		if act.Kind == ActionSkip {
			report.Skipped = append(report.Skipped, act.Path)
			continue
		}

		if plan.DryRun {
			switch act.Kind {
			case ActionCreate:
				report.Created = append(report.Created, act.Path)
			case ActionUpdate:
				report.Updated = append(report.Updated, act.Path)
			default:
				report.Skipped = append(report.Skipped, act.Path)
			}
			continue
		}

		_, statErr := os.Stat(fullTarget)
		exists := statErr == nil
		if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return nil, statErr
		}

		if exists {
			switch policy {
			case SkipExisting:
				report.Skipped = append(report.Skipped, act.Path)
				continue
			case FailOnConflict:
				return nil, fmt.Errorf("%w: %s", ErrConflict, act.Path)
			case Overwrite:
				if err := writeFileAtomic(fullTarget, act.Content, act.Mode); err != nil {
					return nil, err
				}
				report.Updated = append(report.Updated, act.Path)
			}
			continue
		}

		if err := writeFileAtomic(fullTarget, act.Content, act.Mode); err != nil {
			return nil, err
		}
		report.Created = append(report.Created, act.Path)
	}

	return report, nil
}

func (e *Engine) renderText(name, input string, vars map[string]any) (string, error) {
	b, err := e.renderBytes(name, []byte(input), vars)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (e *Engine) renderBytes(name string, input []byte, vars map[string]any) ([]byte, error) {
	tmpl, err := template.New(name).
		Delims(e.leftDelim, e.rightDelim).
		Funcs(e.funcs).
		Option("missingkey=error").
		Parse(string(input))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrTemplateRender, name, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrTemplateRender, name, err)
	}
	return buf.Bytes(), nil
}

func validateTargetPath(absTarget, rawRel string) (string, string, error) {
	if rawRel == "" || strings.ContainsRune(rawRel, '\x00') {
		return "", "", fmt.Errorf("%w: caminho vazio ou nulo", ErrPathTraversal)
	}

	normalized := strings.ReplaceAll(rawRel, "\\", "/")
	if strings.HasPrefix(normalized, "/") || filepath.IsAbs(rawRel) {
		return "", "", fmt.Errorf("%w: caminho absoluto %q", ErrPathTraversal, rawRel)
	}

	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." {
			return "", "", fmt.Errorf("%w: segmento '..' em %q", ErrPathTraversal, rawRel)
		}
	}

	cleaned := path.Clean(normalized)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", "", fmt.Errorf("%w: caminho inválido %q", ErrPathTraversal, rawRel)
	}

	fullTarget := filepath.Join(absTarget, filepath.FromSlash(cleaned))
	relCheck, err := filepath.Rel(absTarget, fullTarget)
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrPathTraversal, err)
	}
	if relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) || filepath.IsAbs(relCheck) {
		return "", "", fmt.Errorf("%w: %q escapa de %q", ErrPathTraversal, rawRel, absTarget)
	}

	return cleaned, fullTarget, nil
}

func classifyAction(fullTarget string, content []byte, policy ConflictPolicy) (ActionKind, string, error) {
	existing, err := os.ReadFile(fullTarget)
	if errors.Is(err, os.ErrNotExist) {
		return ActionCreate, "arquivo inexistente", nil
	}
	if err != nil {
		return "", "", err
	}

	switch policy {
	case SkipExisting:
		return ActionSkip, "arquivo já existe (skip)", nil
	case Overwrite:
		if bytes.Equal(existing, content) {
			return ActionSkip, "conteúdo idêntico", nil
		}
		return ActionUpdate, "sobrescrever arquivo existente", nil
	case FailOnConflict:
		return ActionUpdate, "conflito: arquivo já existe", nil
	default:
		return ActionSkip, "arquivo já existe", nil
	}
}

func writeFileAtomic(targetPath string, content []byte, mode fs.FileMode) error {
	if mode == 0 {
		mode = 0o644
	}
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".scaffold-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}
