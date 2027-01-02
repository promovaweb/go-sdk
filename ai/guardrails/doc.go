// Package guardrails fornece um middleware fail-closed de seguranca e
// governanca para provedores de modelos de linguagem (ai.Provider),
// utilizando exclusivamente a biblioteca padrao do Go e o modulo ai.
//
// O pacote oferece:
//   - Redacao e restauracao deterministica de PII (CPF, CNPJ, e-mail,
//     telefone BR/E.164, cartao de credito com validacao Luhn e chaves de API)
//     com placeholders unicos por requisicao.
//   - Deteccao de prompt injection e exfiltracao de system prompt em PT-BR e EN,
//     com suporte a classificador secundario opcional (ClassifierFunc).
//   - Validacao de saida (termos proibidos, vazamento de system prompt, limite
//     de tamanho, JSON valido e validador customizado) com auto-retry.
//   - Pipeline composto de regras customizadas (InputRule e OutputRule) e
//     hook de auditoria (AuditHook).
package guardrails
