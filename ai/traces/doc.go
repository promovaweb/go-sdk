// Package traces fornece observabilidade multi-tenant fail-closed para
// chamadas de modelos de linguagem, streaming com medicao de TTFT, tabela de
// precos e estimativa de custos em aritmética inteira (int64 micro-cents),
// auditoria de chamadas de ferramentas e agregacoes para dashboards.
//
// Todos os custos e valores monetarios sao representados exclusivamente em
// int64 (micro-cents: 1 USD = 100 cents = 100_000_000 micro-cents), sem uso
// de float64.
//
// O modulo depende apenas da biblioteca padrao do Go e dos pacotes internos
// ai, core/identity e core/tenant, sem dependencias externas e sem CGO.
package traces
