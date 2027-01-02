// Package stripebilling implementa o contrato [billing.Gateway], o suporte ao
// Stripe Customer Portal e o handler HTTP de webhooks do módulo modules/billing
// sobre o conector oficial connectors/stripe.
//
// Todos os valores monetários são manipulados exclusivamente em int64 centavos,
// sem uso de ponto flutuante.
package stripebilling
