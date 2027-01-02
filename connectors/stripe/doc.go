// Package stripe fornece um cliente HTTP completo em biblioteca padrão pura
// do Go para a Stripe REST API v1, incluindo verificação HMAC-SHA256 de
// webhooks (header Stripe-Signature).
//
// Todos os valores monetários são representados em int64 (centavos na menor
// unidade da moeda, nunca float64).
//
// O cliente envia formulários application/x-www-form-urlencoded conforme o
// padrão da API v1 do Stripe, suporta cabeçalho Idempotency-Key via contexto
// (WithIdempotencyKey) e realiza redação automática de chaves de API em erros.
package stripe
