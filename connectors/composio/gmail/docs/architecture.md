# Arquitetura do pacote `gmail`

O módulo `github.com/promovaweb/go-sdk/connectors/composio/gmail` expõe um único pacote raiz `gmail`, construído sobre `github.com/promovaweb/go-sdk/connectors/composio` sem dependências adicionais.

## Organização dos arquivos

- `version.go`: constante `Version` do módulo (`0.1.0`).
- `doc.go`: documentação de pacote para `pkg.go.dev`.
- `client.go`: `Client`, `DefaultVersion`, `Option` (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `ToolResult`, `NewClient` e o despacho interno `execute`.
- `env.go`: `NewClientFromEnv`, combinando `composio.NewClientFromEnv()` com as variáveis `COMPOSIO_GMAIL_*`.
- `errors.go`: `ProviderError`, `ErrProviderAPI` e `classifyError`, separando falhas da API do Gmail de falhas da plataforma Composio.
- `tools.go`: constantes `Slug*`, structs `*Params`, validação de obrigatórios e métodos das 63 ferramentas do toolkit Gmail.
- `helpers.go`: cinco atalhos de alto nível (`SendMessage`, `ReplyThread`, `SearchMessages`, `ComposeDraft` e `DownloadAttachment`) com leitura tolerante de respostas e preservação de `Raw`.
- `*_test.go`: suíte unitária e teste de contrato por reflexão contra o catálogo de ferramentas, mantendo 100% de cobertura no pacote raiz.
- `examples/`: cinco programas curtos executáveis com trava `COMPOSIO_CONFIRM_WRITE=yes` nos fluxos de escrita.
- `docs/`: guias em português do Brasil.

## Contratos principais

1. **Imutabilidade após criação**: `Client` é seguro para uso concorrente por múltiplas goroutines.
2. **Sem retry em escrita**: toda execução passa por `composio.Tools.Execute` sem repetição automática em mutações.
3. **Sem JSON `null` indevido**: campos opcionais usam `,omitzero` (e ponteiros para `*bool`, `*int64`, `*float64`); listas obrigatórias vazias em lotes ou exclusões são recusadas antes do envio.
