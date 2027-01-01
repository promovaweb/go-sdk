# Documentação

Guias de uso e arquitetura do pacote. A referência de cada símbolo exportado fica no [pkg.go.dev](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/eduzz).

| Página | Assunto |
| --- | --- |
| [getting-started.md](getting-started.md) | Instalar, criar o cliente e fazer a primeira chamada |
| [authentication.md](authentication.md) | Regra de token único ativo, `TokenStore`, OAuth 2.0 e Token Pessoal |
| [configuration.md](configuration.md) | Options, variáveis de ambiente, padrões e validações |
| [http.md](http.md) | Timeout, retry, escritas sem repetição, redirects, limites e logs |
| [errors.md](errors.md) | `APIError`, sentinelas, `ErrWriteResponseUnreadable` e redação de segredos |
| [pagination.md](pagination.md) | Paginação `page`/`itemsPerPage` e iteradores `iter.Seq2` |
| [webhooks.md](webhooks.md) | Assinatura `x-signature` HMAC-SHA256 hex, `ping`, `originSecret` e eventos |
| [testing.md](testing.md) | Servidor falso `eduzztest`, cobertura total (100%) e testes de contrato |
| [architecture.md](architecture.md) | Fluxo de uma chamada, serviços de domínio e camada de patches do OpenAPI |
| [methods.md](methods.md) | Referência completa de métodos, constantes e erros |
| [Ferramentas MCP](../mcp/docs/tools.md) | Catálogo em português das ferramentas do servidor MCP |

Guias de construção e manutenção do SDK (`pkgspec`, OpenAPI, publicação e atualização das skills) ficam nas referências do [go-sdk-skills v0.12.1](https://github.com/promovaweb/go-sdk-skills/tree/v0.12.1).
