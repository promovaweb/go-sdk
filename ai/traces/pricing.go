package traces

import (
	"strings"
	"sync"
)

const tokensPerMillion int64 = 1_000_000

// ModelPrice define o preco de um modelo em micro-cents inteiros por 1 milhao
// de tokens (1 USD = 100 cents = 100_000_000 micro-cents).
type ModelPrice struct {
	Provider         string `json:"provider"`
	Model            string `json:"model"`
	InputPer1M       int64  `json:"input_per_1m"`
	OutputPer1M      int64  `json:"output_per_1m"`
	CachedInputPer1M int64  `json:"cached_input_per_1m"`
}

// PricingTable mantem um catalogo thread-safe de precos por (Provider, Model).
type PricingTable struct {
	mu     sync.RWMutex
	prices map[string]ModelPrice
}

// NewPricingTable cria uma tabela de precos vazia.
func NewPricingTable() *PricingTable {
	return &PricingTable{
		prices: make(map[string]ModelPrice),
	}
}

// DefaultPricingTable retorna uma tabela pre-populada com referencias iniciais
// para provedores comuns (OpenAI, Anthropic, Gemini e Ollama com custo zero).
// Os valores estao em micro-cents por 1 milhao de tokens (int64).
func DefaultPricingTable() *PricingTable {
	pt := NewPricingTable()
	defaults := []ModelPrice{
		// OpenAI (referencia em USD * 100_000_000 micro-cents)
		{Provider: "openai", Model: "gpt-4o", InputPer1M: 250_000_000, OutputPer1M: 1_000_000_000, CachedInputPer1M: 125_000_000},
		{Provider: "openai", Model: "gpt-4o-mini", InputPer1M: 15_000_000, OutputPer1M: 60_000_000, CachedInputPer1M: 7_500_000},
		{Provider: "openai", Model: "o3-mini", InputPer1M: 110_000_000, OutputPer1M: 440_000_000, CachedInputPer1M: 55_000_000},
		// Anthropic
		{Provider: "anthropic", Model: "claude-3-5-sonnet-latest", InputPer1M: 300_000_000, OutputPer1M: 1_500_000_000, CachedInputPer1M: 30_000_000},
		{Provider: "anthropic", Model: "claude-3-5-haiku-latest", InputPer1M: 80_000_000, OutputPer1M: 400_000_000, CachedInputPer1M: 8_000_000},
		// Gemini
		{Provider: "gemini", Model: "gemini-2.0-flash", InputPer1M: 10_000_000, OutputPer1M: 40_000_000, CachedInputPer1M: 2_500_000},
		{Provider: "gemini", Model: "gemini-2.5-pro", InputPer1M: 125_000_000, OutputPer1M: 1_000_000_000, CachedInputPer1M: 31_250_000},
		// Ollama (local = custo zero)
		{Provider: "ollama", Model: "llama3.2", InputPer1M: 0, OutputPer1M: 0, CachedInputPer1M: 0},
		{Provider: "ollama", Model: "qwen2.5", InputPer1M: 0, OutputPer1M: 0, CachedInputPer1M: 0},
	}
	for _, p := range defaults {
		pt.Set(p)
	}
	return pt
}

func priceKey(provider, model string) string {
	return strings.ToLower(strings.TrimSpace(provider)) + "\x00" + strings.ToLower(strings.TrimSpace(model))
}

// Set adiciona ou atualiza o preco de um modelo na tabela.
func (pt *PricingTable) Set(price ModelPrice) {
	if pt == nil {
		return
	}
	pt.mu.Lock()
	defer pt.mu.Unlock()
	if pt.prices == nil {
		pt.prices = make(map[string]ModelPrice)
	}
	pt.prices[priceKey(price.Provider, price.Model)] = price
}

// Lookup busca o preco exato de (provider, model). Para provedores locais
// como "ollama", retorna custo zero mesmo se o modelo nao estiver listado.
func (pt *PricingTable) Lookup(provider, model string) (ModelPrice, bool) {
	if pt == nil {
		return ModelPrice{}, false
	}
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	if p, ok := pt.prices[priceKey(provider, model)]; ok {
		return p, true
	}
	if strings.EqualFold(strings.TrimSpace(provider), "ollama") {
		return ModelPrice{Provider: provider, Model: model}, true
	}
	return ModelPrice{}, false
}

// EstimateCost calcula o custo estimado em micro-cents inteiros (int64) usando
// exclusivamente aritmetica inteira, sem float64.
// Tokens de entrada em cache sao cobrados pela tarifa CachedInputPer1M e
// descontados de inputTokens quando cachedInputTokens <= inputTokens.
func (pt *PricingTable) EstimateCost(provider, model string, inputTokens, outputTokens, cachedInputTokens int64) int64 {
	if pt == nil {
		return 0
	}
	price, ok := pt.Lookup(provider, model)
	if !ok {
		return 0
	}
	if inputTokens < 0 {
		inputTokens = 0
	}
	if outputTokens < 0 {
		outputTokens = 0
	}
	if cachedInputTokens < 0 {
		cachedInputTokens = 0
	}
	if cachedInputTokens > inputTokens {
		cachedInputTokens = inputTokens
	}
	billableInput := inputTokens - cachedInputTokens

	inputCost := (billableInput * price.InputPer1M) / tokensPerMillion
	cachedCost := (cachedInputTokens * price.CachedInputPer1M) / tokensPerMillion
	outputCost := (outputTokens * price.OutputPer1M) / tokensPerMillion
	return inputCost + cachedCost + outputCost
}
