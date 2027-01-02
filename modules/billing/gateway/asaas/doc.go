// Package asaasbilling implementa o contrato [billing.Gateway] e o handler de
// webhooks HTTP do módulo modules/billing sobre o conector oficial connectors/asaas.
//
// Todos os valores monetários são manipulados em centavos (int64) e convertidos
// diretamente para [asaas.Money] sem uso de ponto flutuante.
package asaasbilling
