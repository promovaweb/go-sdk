# Documentação — Google Planilhas SDK para Go, pelo Composio

Guias de uso, configuração, segurança e referência para o pacote `github.com/promovaweb/go-sdk/connectors/composio/google-sheets`.

## Guias principais

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiras chamadas.
- [Conectar a conta no Composio](connect-account.md) — OAuth gerenciado ou próprio, escopos e `connected_account_id`.
- [Atalhos de leitura e escrita](helpers.md) — `ReadRows`, `AppendRows`, `UpdateRange`, `Create` e escolha entre `RAW` e `USER_ENTERED`.
- [Tratamento de erros e segurança](errors.md) — `*ProviderError`, separação de erros da Composio e proteção contra fórmulas e duplicação.
- [Testes com servidor falso](testing.md) — como testar sua aplicação sem rede usando `composiotest`.
- [Limites e cotas do Google Sheets](limits.md) — limites da API, refresh tokens, tabelas e ações irreversíveis.
- [Lista de ferramentas](tools.md) — tabela completa com slugs, tipos e parâmetros.
- [Arquitetura](architecture.md) — organização do pacote e dependência única sobre `composio-sdk-go`.
- [Exemplos executáveis](../examples/README.md) — cinco programas curtos prontos para rodar.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
