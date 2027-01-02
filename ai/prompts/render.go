package prompts

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"
)

var placeholderRE = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)

// renderBody valida as variáveis declaradas, aplica valores padrão para as
// opcionais e substitui placeholders {{var}} (com trim de espaços internos).
func renderBody(body string, specs []VariableSpec, vars map[string]string) (string, error) {
	resolved := make(map[string]string, len(vars)+len(specs))
	for k, v := range vars {
		resolved[k] = v
	}

	for _, spec := range specs {
		name := strings.TrimSpace(spec.Name)
		if name == "" {
			continue
		}
		val, ok := resolved[name]
		if !ok || val == "" {
			if spec.DefaultValue != "" {
				resolved[name] = spec.DefaultValue
				continue
			}
			if spec.Required {
				return "", fmt.Errorf("%w: %s", ErrMissingVariable, name)
			}
			resolved[name] = ""
		}
	}

	rendered := placeholderRE.ReplaceAllStringFunc(body, func(match string) string {
		sub := placeholderRE.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		if val, ok := resolved[sub[1]]; ok {
			return val
		}
		return ""
	})

	return rendered, nil
}

// selectVariant seleciona uma variante de Experiment de forma determinística
// usando hash FNV-1a de ExperimentID + ":" + SubjectKey quando subjectKey é
// informado. Quando subjectKey está vazio, usa a primeira variante com peso > 0.
func selectVariant(exp Experiment, subjectKey string) (ExperimentVariant, bool) {
	totalWeight := 0
	for _, v := range exp.Variants {
		if v.Weight > 0 {
			totalWeight += v.Weight
		}
	}
	if totalWeight <= 0 {
		return ExperimentVariant{}, false
	}

	if subjectKey == "" {
		for _, v := range exp.Variants {
			if v.Weight > 0 {
				return v, true
			}
		}
		return ExperimentVariant{}, false
	}

	h := fnv.New64a()
	_, _ = h.Write([]byte(exp.ID + ":" + subjectKey))
	bucket := int(h.Sum64() % uint64(totalWeight))

	cumulative := 0
	for _, v := range exp.Variants {
		if v.Weight <= 0 {
			continue
		}
		cumulative += v.Weight
		if bucket < cumulative {
			return v, true
		}
	}
	return ExperimentVariant{}, false
}
