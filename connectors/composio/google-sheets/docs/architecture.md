# Arquitetura do pacote

O pacote `sheets` (`github.com/promovaweb/go-sdk/connectors/composio/google-sheets`) é uma camada tipada e leve sobre o cliente base [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio), sem dependências externas adicionais.

## Organização dos arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `client.go` | `Client`, `NewClient`, opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `ToolResult` e despacho via `composio.ToolsService.Execute`. |
| `env.go` | `NewClientFromEnv` com leitura de `COMPOSIO_API_KEY` e das variáveis `COMPOSIO_GOOGLESHEETS_*`. |
| `errors.go` | `ProviderError`, `ErrProviderAPI` e classificação entre falhas do Google Sheets e da plataforma Composio. |
| `tools.go` | Constantes `Slug*`, structs `*Params`, validação de campos obrigatórios e métodos para as 58 ferramentas do catálogo. |
| `helpers.go` | Atalhos de alto nível: `ReadRows`, `AppendRows`, `UpdateRange` e `Create`. |
| `version.go` | Constante `Version` do módulo (`0.1.0`). |

## Decisões de projeto

- **Versão fixada (`DefaultVersion = "20261224_00"`)**: toda execução envia explicitamente a versão do toolkit para evitar quebras silenciosas de `latest`.
- **Contratos sem invenção**: campos de objeto ou listas sem formato documentado no catálogo usam `json.RawMessage`, e os atalhos devolvem tanto os campos reconhecidos quanto o `Raw` original.
- **Concorrência segura**: `Client` é imutável após a construção e seguro para uso simultâneo por múltiplas goroutines.
- **Validação antes da rede**: campos obrigatórios e lotes vazios são recusados localmente antes de qualquer chamada HTTP.
