# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/guardrails`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 19 tipo(s), 20 função(ões), 18 método(s), 1 constante(s), 3 variável(is)

## Pacote `guardrails`

```go
import "github.com/promovaweb/go-sdk/ai/guardrails"
```

Package guardrails fornece um middleware fail-closed de seguranca e
governanca para provedores de modelos de linguagem (ai.Provider),
utilizando exclusivamente a biblioteca padrao do Go e o modulo ai.

O pacote oferece:
  - Redacao e restauracao deterministica de PII (CPF, CNPJ, e-mail,
    telefone BR/E.164, cartao de credito com validacao Luhn e chaves de API)
    com placeholders unicos por requisicao.
  - Deteccao de prompt injection e exfiltracao de system prompt em PT-BR e EN,
    com suporte a classificador secundario opcional (ClassifierFunc).
  - Validacao de saida (termos proibidos, vazamento de system prompt, limite
    de tamanho, JSON valido e validador customizado) com auto-retry.
  - Pipeline composto de regras customizadas (InputRule e OutputRule) e
    hook de auditoria (AuditHook).

### Constantes

- `DefaultLeakMinSubstringLen` = `28`: DefaultLeakMinSubstringLen e o tamanho minimo padrao de trecho usado para

### Variáveis e Erros

- `ErrBlockedByGuardrail`: ErrBlockedByGuardrail indica que a requisicao ou resposta foi bloqueada
- `ErrNilProvider`: ErrNilProvider indica que um ai.Provider nulo foi informado ao
- `ErrOutputValidationFailed`: ErrOutputValidationFailed indica que a resposta do modelo falhou na

### Funções

```go
func IsValidCNPJ(raw string) bool
```

- **Parâmetros:** `raw string`
- **Retornos:** `bool`

IsValidCNPJ valida um CNPJ pelos dois digitos verificadores (modulo 11).

```go
func IsValidCPF(raw string) bool
```

- **Parâmetros:** `raw string`
- **Retornos:** `bool`

IsValidCPF valida um CPF pelos dois digitos verificadores (modulo 11).

```go
func IsValidCreditCard(raw string) bool
```

- **Parâmetros:** `raw string`
- **Retornos:** `bool`

IsValidCreditCard valida um numero de cartao de credito pelo algoritmo de Luhn.

### Tipos

#### `type Action` (named)

```go
type Action string
```

Action define o comportamento aplicado quando uma regra detecta uma violacao.

#### `type AuditHook` (named)

```go
type AuditHook func(ctx context.Context, report GuardReport)
```

AuditHook recebe notificacoes de auditoria sempre que ocorre um bloqueio,
redacao, sanitizacao ou alerta.

#### `type BlockedError` (struct)

```go
type BlockedError struct {
	Report GuardReport
}
```

BlockedError e o erro tipado retornado quando uma acao ActionBlock e
disparada, carregando o GuardReport completo.

**Campos:**

- `Report` (`GuardReport`)

**Métodos:**

```go
func (e *BlockedError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

```go
func (e *BlockedError) Unwrap() error
```

- **Retornos:** `error`

Unwrap permite verificacao com errors.Is(err, ErrBlockedByGuardrail).

#### `type ClassifierFunc` (named)

```go
type ClassifierFunc func(ctx context.Context, text string) (flagged bool, reason string, err error)
```

ClassifierFunc permite acoplar uma segunda camada opcional de deteccao
(por exemplo, um modelo leve) para identificar prompt injection.

#### `type Direction` (named)

```go
type Direction string
```

Direction identifica o fluxo analisado pelo guardrail.

#### `type Finding` (struct)

```go
type Finding struct {
	Rule       string `json:"rule"`
	Kind       string `json:"kind"`
	Action     Action `json:"action"`
	Message    string `json:"message"`
	Field      string `json:"field,omitempty"`
	MatchCount int    `json:"match_count,omitempty"`
	Snippet    string `json:"snippet,omitempty"`
}
```

Finding descreve um achado individual produzido por uma regra de seguranca.

**Campos:**

- `Rule` (`string`) — tag ``json:"rule"``
- `Kind` (`string`) — tag ``json:"kind"``
- `Action` (`Action`) — tag ``json:"action"``
- `Message` (`string`) — tag ``json:"message"``
- `Field` (`string`) — tag ``json:"field,omitempty"``
- `MatchCount` (`int`) — tag ``json:"match_count,omitempty"``
- `Snippet` (`string`) — tag ``json:"snippet,omitempty"``

#### `type GuardReport` (struct)

```go
type GuardReport struct {
	Direction     Direction `json:"direction"`
	Blocked       bool      `json:"blocked"`
	Modified      bool      `json:"modified"`
	Retries       int       `json:"retries,omitempty"`
	Findings      []Finding `json:"findings,omitempty"`
	RedactedCount int       `json:"redacted_count,omitempty"`
}
```

GuardReport consolida o resultado de uma execucao de guardrails sobre uma
requisicao (input) ou resposta (output).

**Campos:**

- `Direction` (`Direction`) — tag ``json:"direction"``
- `Blocked` (`bool`) — tag ``json:"blocked"``
- `Modified` (`bool`) — tag ``json:"modified"``
- `Retries` (`int`) — tag ``json:"retries,omitempty"``
- `Findings` (`[]Finding`) — tag ``json:"findings,omitempty"``
- `RedactedCount` (`int`) — tag ``json:"redacted_count,omitempty"``

**Métodos:**

```go
func (r GuardReport) HasFindings() bool
```

- **Retornos:** `bool`

HasFindings informa se houve ao menos um achado no relatorio.

```go
func (r *GuardReport) Merge(other GuardReport)
```

- **Parâmetros:** `other GuardReport`

Merge incorpora os dados de outro relatorio mantendo a direcao atual.

#### `type GuardedProvider` (struct)

```go
type GuardedProvider struct {
	inner     ai.Provider
	name      string
	pipeline  *Pipeline
	pii       *PIIRedactor
	injection *InjectionGuard
	output    *OutputGuard
	audit     AuditHook
}
```

GuardedProvider encapsula qualquer ai.Provider aplicando politicas de
seguranca fail-closed em entrada e saida.

**Construtores:**

```go
func Wrap(inner ai.Provider, opts ...Option) (*GuardedProvider, error)
```

- **Parâmetros:** `inner ai.Provider`, `opts ...Option`
- **Retornos:** `*GuardedProvider`, `error`

Wrap cria um GuardedProvider envolvendo inner. Retorna ErrNilProvider se
inner for nulo.

**Métodos:**

```go
func (p *GuardedProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa o fluxo completo de guardrails sobre uma requisicao:
 1. InputRules + InjectionGuard + PIIRedactor.RedactRequest
 2. Chamada ao ai.Provider interno
 3. OutputRules + OutputGuard (com auto-retry ate MaxRetries)
 4. Restauracao opcional de PII (RestoreOnOutput)
 5. Disparo de AuditHook em qualquer bloqueio, redacao ou alerta.

```go
func (p *GuardedProvider) Name() string
```

- **Retornos:** `string`

Name implementa ai.Provider.

#### `type InjectionGuard` (struct)

```go
type InjectionGuard struct {
	action     Action
	rules      []injectionRule
	classifier ClassifierFunc
}
```

InjectionGuard detecta tentativas de prompt injection, delimitadores
maliciosos e exfiltracao de system prompt.

**Construtores:**

```go
func NewInjectionGuard(opts ...InjectionGuardOption) *InjectionGuard
```

- **Parâmetros:** `opts ...InjectionGuardOption`
- **Retornos:** `*InjectionGuard`

NewInjectionGuard cria um InjectionGuard fail-closed com ActionBlock por padrao.

**Métodos:**

```go
func (g *InjectionGuard) Check(ctx context.Context, text string) (string, GuardReport, error)
```

- **Parâmetros:** `ctx context.Context`, `text string`
- **Retornos:** `string`, `GuardReport`, `error`

Check analisa um texto contra as regras deterministicas e o classificador opcional.

```go
func (g *InjectionGuard) CheckRequest(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatRequest`, `GuardReport`, `error`

CheckRequest implementa a analise sobre mensagens de usuario em ai.ChatRequest.

#### `type InjectionGuardOption` (named)

```go
type InjectionGuardOption func(*InjectionGuard)
```

InjectionGuardOption configura um InjectionGuard.

**Construtores:**

```go
func WithClassifier(fn ClassifierFunc) InjectionGuardOption
```

- **Parâmetros:** `fn ClassifierFunc`
- **Retornos:** `InjectionGuardOption`

WithClassifier registra um classificador secundario opcional.

```go
func WithInjectionAction(action Action) InjectionGuardOption
```

- **Parâmetros:** `action Action`
- **Retornos:** `InjectionGuardOption`

WithInjectionAction define a acao aplicada quando uma injecao e detectada.

#### `type InputRule` (interface)

```go
type InputRule interface {
	ApplyInput(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error)
}
```

InputRule define uma regra customizada executada antes do envio ao modelo.

**Métodos da interface:**

- `ApplyInput` (`func(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error)`)

#### `type Option` (named)

```go
type Option func(*GuardedProvider)
```

Option configura um GuardedProvider.

**Construtores:**

```go
func WithAuditHook(hook AuditHook) Option
```

- **Parâmetros:** `hook AuditHook`
- **Retornos:** `Option`

WithAuditHook registra um hook chamado em bloqueios, redacoes ou alertas.

```go
func WithInjectionGuard(g *InjectionGuard) Option
```

- **Parâmetros:** `g *InjectionGuard`
- **Retornos:** `Option`

WithInjectionGuard configura o detector de prompt injection.

```go
func WithName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithName define um nome customizado para o provedor encapsulado.

```go
func WithOutputGuard(g *OutputGuard) Option
```

- **Parâmetros:** `g *OutputGuard`
- **Retornos:** `Option`

WithOutputGuard configura o validador de saida com suporte a auto-retry.

```go
func WithPIIRedactor(r *PIIRedactor) Option
```

- **Parâmetros:** `r *PIIRedactor`
- **Retornos:** `Option`

WithPIIRedactor configura o redator e restaurador de PII.

```go
func WithPipeline(pl *Pipeline) Option
```

- **Parâmetros:** `pl *Pipeline`
- **Retornos:** `Option`

WithPipeline configura o Pipeline de regras customizadas.

#### `type OutputGuard` (struct)

```go
type OutputGuard struct {
	ForbiddenTerms        []string
	BlockSystemPromptLeak bool
	LeakMinSubstringLen   int
	MaxOutputChars        int
	RequireJSON           bool
	CustomValidator       func(ctx context.Context, text string) error
	MaxRetries            int
}
```

OutputGuard valida a resposta gerada pelo modelo antes de devolve-la ao
chamador, suportando auto-retry com feedback de correcao.

**Campos:**

- `ForbiddenTerms` (`[]string`)
- `BlockSystemPromptLeak` (`bool`)
- `LeakMinSubstringLen` (`int`)
- `MaxOutputChars` (`int`)
- `RequireJSON` (`bool`)
- `CustomValidator` (`func(ctx context.Context, text string) error`)
- `MaxRetries` (`int`)

**Métodos:**

```go
func (g *OutputGuard) Validate(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (GuardReport, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`, `resp ai.ChatResponse`
- **Retornos:** `GuardReport`, `error`

Validate verifica uma resposta do modelo contra todas as politicas ativas.
Quando houver violacao, retorna um GuardReport com Blocked=true e o erro
correspondente (*BlockedError).

#### `type OutputRule` (interface)

```go
type OutputRule interface {
	ApplyOutput(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (ai.ChatResponse, GuardReport, error)
}
```

OutputRule define uma regra customizada executada sobre a resposta do modelo.

**Métodos da interface:**

- `ApplyOutput` (`func(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (ai.ChatResponse, GuardReport, error)`)

#### `type PIIRedactor` (struct)

```go
type PIIRedactor struct {
	enabled         map[PIIType]bool
	restoreOnOutput bool
	custom          []customPIIPattern
}
```

PIIRedactor detecta e substitui dados pessoais sensiveis por placeholders
antes do envio ao provedor externo.

**Construtores:**

```go
func NewPIIRedactor(opts ...PIIRedactorOption) *PIIRedactor
```

- **Parâmetros:** `opts ...PIIRedactorOption`
- **Retornos:** `*PIIRedactor`

NewPIIRedactor cria um PIIRedactor com todos os detectores nativos ativos
por padrao e restauracao de saida desativada ate ser explicitamente ativada.

**Métodos:**

```go
func (r *PIIRedactor) RedactRequest(req ai.ChatRequest) (ai.ChatRequest, *RedactionMap, GuardReport)
```

- **Parâmetros:** `req ai.ChatRequest`
- **Retornos:** `ai.ChatRequest`, `*RedactionMap`, `GuardReport`

RedactRequest redige PII em todas as mensagens e partes de texto de uma
copia defensiva de ai.ChatRequest.

```go
func (r *PIIRedactor) RedactText(text string, m *RedactionMap) (string, GuardReport)
```

- **Parâmetros:** `text string`, `m *RedactionMap`
- **Retornos:** `string`, `GuardReport`

RedactText redige todos os padroes de PII configurados no texto informado.

```go
func (r *PIIRedactor) RestoreOnOutput() bool
```

- **Retornos:** `bool`

RestoreOnOutput informa se o redator deve restaurar placeholders na saida.

```go
func (r *PIIRedactor) RestoreResponse(resp ai.ChatResponse, m *RedactionMap) ai.ChatResponse
```

- **Parâmetros:** `resp ai.ChatResponse`, `m *RedactionMap`
- **Retornos:** `ai.ChatResponse`

RestoreResponse restaura placeholders no conteudo da resposta quando
RestoreOnOutput estiver habilitado.

#### `type PIIRedactorOption` (named)

```go
type PIIRedactorOption func(*PIIRedactor)
```

PIIRedactorOption configura um PIIRedactor.

**Construtores:**

```go
func WithCustomPattern(name string, re *regexp.Regexp) PIIRedactorOption
```

- **Parâmetros:** `name string`, `re *regexp.Regexp`
- **Retornos:** `PIIRedactorOption`

WithCustomPattern adiciona uma expressao regular customizada de redacao.

```go
func WithPIITypes(types ...PIIType) PIIRedactorOption
```

- **Parâmetros:** `types ...PIIType`
- **Retornos:** `PIIRedactorOption`

WithPIITypes define exatamente quais tipos nativos de PII serao redigidos.

```go
func WithRestoreOnOutput(restore bool) PIIRedactorOption
```

- **Parâmetros:** `restore bool`
- **Retornos:** `PIIRedactorOption`

WithRestoreOnOutput ativa ou desativa a restauracao automatica de
placeholders na resposta final devolvida pelo provedor.

#### `type PIIType` (named)

```go
type PIIType string
```

PIIType identifica a categoria de dado pessoal sensivel detectado.

**Construtores:**

```go
func DefaultPIITypes() []PIIType
```

- **Retornos:** `[]PIIType`

DefaultPIITypes retorna todos os tipos nativos de PII suportados.

#### `type Pipeline` (struct)

```go
type Pipeline struct {
	InputRules  []InputRule
	OutputRules []OutputRule
}
```

Pipeline compoe regras de entrada e saida em ordem deterministica.

**Campos:**

- `InputRules` (`[]InputRule`)
- `OutputRules` (`[]OutputRule`)

**Construtores:**

```go
func NewPipeline(input []InputRule, output []OutputRule) *Pipeline
```

- **Parâmetros:** `input []InputRule`, `output []OutputRule`
- **Retornos:** `*Pipeline`

NewPipeline cria um Pipeline vazio pronto para composicao de regras.

**Métodos:**

```go
func (p *Pipeline) RunInput(ctx context.Context, req ai.ChatRequest) (ai.ChatRequest, GuardReport, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatRequest`, `GuardReport`, `error`

RunInput executa todas as InputRules em sequencia.

```go
func (p *Pipeline) RunOutput(ctx context.Context, req ai.ChatRequest, resp ai.ChatResponse) (ai.ChatResponse, GuardReport, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`, `resp ai.ChatResponse`
- **Retornos:** `ai.ChatResponse`, `GuardReport`, `error`

RunOutput executa todas as OutputRules em sequencia.

#### `type RedactionMap` (struct)

```go
type RedactionMap struct {
	byPlaceholder map[string]string
	byValue       map[string]string
	counters      map[string]int
}
```

RedactionMap armazena o mapeamento placeholder -> valor original para uma
unica requisicao, permitindo restauracao segura sem estado compartilhado.

**Construtores:**

```go
func NewRedactionMap() *RedactionMap
```

- **Retornos:** `*RedactionMap`

NewRedactionMap cria um mapa de redacao vazio para uma requisicao.

**Métodos:**

```go
func (m *RedactionMap) Count() int
```

- **Retornos:** `int`

Count retorna o total de valores unicos redigidos nesta requisicao.

```go
func (m *RedactionMap) Placeholder(label, original string) string
```

- **Parâmetros:** `label string`, `original string`
- **Retornos:** `string`

Placeholder retorna um placeholder deterministico para o valor original,
reutilizando o mesmo token se o valor ja tiver sido redigido nesta requisicao.

```go
func (m *RedactionMap) Restore(text string) string
```

- **Parâmetros:** `text string`
- **Retornos:** `string`

Restore substitui todos os placeholders conhecidos pelos seus valores originais.

