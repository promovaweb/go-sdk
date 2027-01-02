package guardrails

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/promovaweb/go-sdk/ai"
)

// PIIType identifica a categoria de dado pessoal sensivel detectado.
type PIIType string

const (
	PIICPF        PIIType = "CPF"
	PIICNPJ       PIIType = "CNPJ"
	PIIEmail      PIIType = "EMAIL"
	PIIPhone      PIIType = "PHONE"
	PIICreditCard PIIType = "CARD"
	PIIAPIKey     PIIType = "APIKEY"
)

// DefaultPIITypes retorna todos os tipos nativos de PII suportados.
func DefaultPIITypes() []PIIType {
	return []PIIType{
		PIICPF,
		PIICNPJ,
		PIIEmail,
		PIIPhone,
		PIICreditCard,
		PIIAPIKey,
	}
}

type customPIIPattern struct {
	name string
	re   *regexp.Regexp
}

// PIIRedactorOption configura um PIIRedactor.
type PIIRedactorOption func(*PIIRedactor)

// WithPIITypes define exatamente quais tipos nativos de PII serao redigidos.
func WithPIITypes(types ...PIIType) PIIRedactorOption {
	return func(r *PIIRedactor) {
		r.enabled = make(map[PIIType]bool, len(types))
		for _, t := range types {
			r.enabled[t] = true
		}
	}
}

// WithRestoreOnOutput ativa ou desativa a restauracao automatica de
// placeholders na resposta final devolvida pelo provedor.
func WithRestoreOnOutput(restore bool) PIIRedactorOption {
	return func(r *PIIRedactor) {
		r.restoreOnOutput = restore
	}
}

// WithCustomPattern adiciona uma expressao regular customizada de redacao.
func WithCustomPattern(name string, re *regexp.Regexp) PIIRedactorOption {
	return func(r *PIIRedactor) {
		if name == "" || re == nil {
			return
		}
		r.custom = append(r.custom, customPIIPattern{
			name: strings.ToUpper(strings.TrimSpace(name)),
			re:   re,
		})
	}
}

// RedactionMap armazena o mapeamento placeholder -> valor original para uma
// unica requisicao, permitindo restauracao segura sem estado compartilhado.
type RedactionMap struct {
	byPlaceholder map[string]string
	byValue       map[string]string
	counters      map[string]int
}

// NewRedactionMap cria um mapa de redacao vazio para uma requisicao.
func NewRedactionMap() *RedactionMap {
	return &RedactionMap{
		byPlaceholder: make(map[string]string),
		byValue:       make(map[string]string),
		counters:      make(map[string]int),
	}
}

// Placeholder retorna um placeholder deterministico para o valor original,
// reutilizando o mesmo token se o valor ja tiver sido redigido nesta requisicao.
func (m *RedactionMap) Placeholder(label, original string) string {
	if existing, ok := m.byValue[original]; ok {
		return existing
	}
	m.counters[label]++
	ph := fmt.Sprintf("[%s_%d]", label, m.counters[label])
	m.byValue[original] = ph
	m.byPlaceholder[ph] = original
	return ph
}

// Restore substitui todos os placeholders conhecidos pelos seus valores originais.
func (m *RedactionMap) Restore(text string) string {
	if m == nil || len(m.byPlaceholder) == 0 || text == "" {
		return text
	}
	out := text
	for ph, original := range m.byPlaceholder {
		out = strings.ReplaceAll(out, ph, original)
	}
	return out
}

// Count retorna o total de valores unicos redigidos nesta requisicao.
func (m *RedactionMap) Count() int {
	if m == nil {
		return 0
	}
	return len(m.byPlaceholder)
}

// PIIRedactor detecta e substitui dados pessoais sensiveis por placeholders
// antes do envio ao provedor externo.
type PIIRedactor struct {
	enabled         map[PIIType]bool
	restoreOnOutput bool
	custom          []customPIIPattern
}

// NewPIIRedactor cria um PIIRedactor com todos os detectores nativos ativos
// por padrao e restauracao de saida desativada ate ser explicitamente ativada.
func NewPIIRedactor(opts ...PIIRedactorOption) *PIIRedactor {
	r := &PIIRedactor{
		enabled: make(map[PIIType]bool, len(DefaultPIITypes())),
	}
	for _, t := range DefaultPIITypes() {
		r.enabled[t] = true
	}
	for _, opt := range opts {
		if opt != nil {
			opt(r)
		}
	}
	return r
}

// RestoreOnOutput informa se o redator deve restaurar placeholders na saida.
func (r *PIIRedactor) RestoreOnOutput() bool {
	if r == nil {
		return false
	}
	return r.restoreOnOutput
}

var (
	reAPIKey = regexp.MustCompile(`(?i)(?:bearer\s+[A-Za-z0-9._\-]{16,}|sk-[A-Za-z0-9_\-]{16,}|ghp_[A-Za-z0-9]{20,}|gho_[A-Za-z0-9]{20,}|AIza[0-9A-Za-z\-_]{20,}|AKIA[0-9A-Z]{16})`)
	reEmail  = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	reCNPJ   = regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b|\b\d{14}\b`)
	reCPF    = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b|\b\d{11}\b`)
	reCard   = regexp.MustCompile(`\b(?:\d[ \-]?){13,19}\b`)
	rePhone  = regexp.MustCompile(`(?:\+\d{1,3}[\s\-]?)?(?:\(\d{2}\)[\s\-]?|\b\d{2}[\s\-])\d{4,5}[\s\-]?\d{4}\b|\+\d{10,15}\b`)
)

// RedactText redige todos os padroes de PII configurados no texto informado.
func (r *PIIRedactor) RedactText(text string, m *RedactionMap) (string, GuardReport) {
	report := GuardReport{Direction: DirectionInput}
	if r == nil || text == "" {
		return text, report
	}
	if m == nil {
		m = NewRedactionMap()
	}

	out := text
	apply := func(kind string, re *regexp.Regexp, validate func(string) bool) {
		count := 0
		out = re.ReplaceAllStringFunc(out, func(match string) string {
			if validate != nil && !validate(match) {
				return match
			}
			count++
			return m.Placeholder(kind, match)
		})
		if count > 0 {
			report.Modified = true
			report.RedactedCount += count
			report.Findings = append(report.Findings, Finding{
				Rule:       "pii." + strings.ToLower(kind),
				Kind:       kind,
				Action:     ActionSanitize,
				Message:    fmt.Sprintf("redigido %d ocorrencia(s) de %s", count, kind),
				MatchCount: count,
			})
		}
	}

	// Ordem importante: chaves de API e CNPJ/cartao antes de CPF/telefone
	// para evitar correspondencia parcial sobre sequencias mais longas.
	if r.enabled[PIIAPIKey] {
		apply(string(PIIAPIKey), reAPIKey, nil)
	}
	if r.enabled[PIIEmail] {
		apply(string(PIIEmail), reEmail, nil)
	}
	if r.enabled[PIICNPJ] {
		apply(string(PIICNPJ), reCNPJ, IsValidCNPJ)
	}
	if r.enabled[PIICreditCard] {
		apply(string(PIICreditCard), reCard, IsValidCreditCard)
	}
	if r.enabled[PIICPF] {
		apply(string(PIICPF), reCPF, IsValidCPF)
	}
	if r.enabled[PIIPhone] {
		apply(string(PIIPhone), rePhone, isLikelyPhone)
	}
	for _, cp := range r.custom {
		apply(cp.name, cp.re, nil)
	}

	return out, report
}

// RedactRequest redige PII em todas as mensagens e partes de texto de uma
// copia defensiva de ai.ChatRequest.
func (r *PIIRedactor) RedactRequest(req ai.ChatRequest) (ai.ChatRequest, *RedactionMap, GuardReport) {
	m := NewRedactionMap()
	report := GuardReport{Direction: DirectionInput}
	if r == nil {
		return req, m, report
	}

	cloned := req.Clone()
	for i := range cloned.Messages {
		msg := &cloned.Messages[i]
		if msg.Content != "" {
			redacted, rep := r.RedactText(msg.Content, m)
			if rep.Modified {
				msg.Content = redacted
				for j := range rep.Findings {
					rep.Findings[j].Field = fmt.Sprintf("messages[%d].content", i)
				}
				report.Merge(rep)
			}
		}
		for p := range msg.Parts {
			if msg.Parts[p].Type == ai.PartText && msg.Parts[p].Text != "" {
				redacted, rep := r.RedactText(msg.Parts[p].Text, m)
				if rep.Modified {
					msg.Parts[p].Text = redacted
					for j := range rep.Findings {
						rep.Findings[j].Field = fmt.Sprintf("messages[%d].parts[%d].text", i, p)
					}
					report.Merge(rep)
				}
			}
		}
	}
	return cloned, m, report
}

// RestoreResponse restaura placeholders no conteudo da resposta quando
// RestoreOnOutput estiver habilitado.
func (r *PIIRedactor) RestoreResponse(resp ai.ChatResponse, m *RedactionMap) ai.ChatResponse {
	if r == nil || !r.restoreOnOutput || m == nil || m.Count() == 0 {
		return resp
	}
	cloned := resp.Clone()
	cloned.Message.Content = m.Restore(cloned.Message.Content)
	for i := range cloned.Message.Parts {
		if cloned.Message.Parts[i].Type == ai.PartText {
			cloned.Message.Parts[i].Text = m.Restore(cloned.Message.Parts[i].Text)
		}
	}
	return cloned
}

func onlyDigits(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, ch := range s {
		if unicode.IsDigit(ch) {
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

func allSameDigit(digits string) bool {
	if len(digits) == 0 {
		return true
	}
	first := digits[0]
	for i := 1; i < len(digits); i++ {
		if digits[i] != first {
			return false
		}
	}
	return true
}

// IsValidCPF valida um CPF pelos dois digitos verificadores (modulo 11).
func IsValidCPF(raw string) bool {
	digits := onlyDigits(raw)
	if len(digits) != 11 || allSameDigit(digits) {
		return false
	}
	calc := func(length int) int {
		sum := 0
		for i := range length {
			sum += int(digits[i]-'0') * (length + 1 - i)
		}
		rem := (sum * 10) % 11
		if rem == 10 {
			return 0
		}
		return rem
	}
	return calc(9) == int(digits[9]-'0') && calc(10) == int(digits[10]-'0')
}

// IsValidCNPJ valida um CNPJ pelos dois digitos verificadores (modulo 11).
func IsValidCNPJ(raw string) bool {
	digits := onlyDigits(raw)
	if len(digits) != 14 || allSameDigit(digits) {
		return false
	}
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	calc := func(weights []int) int {
		sum := 0
		for i, w := range weights {
			sum += int(digits[i]-'0') * w
		}
		rem := sum % 11
		if rem < 2 {
			return 0
		}
		return 11 - rem
	}
	return calc(weights1) == int(digits[12]-'0') && calc(weights2) == int(digits[13]-'0')
}

// IsValidCreditCard valida um numero de cartao de credito pelo algoritmo de Luhn.
func IsValidCreditCard(raw string) bool {
	digits := onlyDigits(raw)
	if len(digits) < 13 || len(digits) > 19 || allSameDigit(digits) {
		return false
	}
	// Evita falso positivo em CNPJ valido com 14 digitos.
	if len(digits) == 14 && IsValidCNPJ(digits) {
		return false
	}
	sum := 0
	alt := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func isLikelyPhone(raw string) bool {
	digits := onlyDigits(raw)
	if len(digits) < 10 || len(digits) > 15 {
		return false
	}
	if len(digits) == 11 && IsValidCPF(digits) {
		return false
	}
	return !slices.Contains([]string{}, digits)
}
