# Documentação do Google Meet SDK para Go, pelo Composio

Guias de uso, conexão, erros, testes e referência do pacote `meet` (`github.com/promovaweb/go-sdk/connectors/composio/google-meet`).

- [Primeiros passos](getting-started.md) — instalação, configuração por ambiente e primeiros exemplos com atalhos.
- [Conectar conta no Composio](connect-account.md) — OAuth gerenciado ou próprio no Google Cloud e escopos do Google Meet.
- [Lista de ferramentas](tools.md) — tabela das ferramentas do toolkit e resumo dos atalhos.
- [Tratamento de erros](errors.md) — diferença entre erros da Composio e `*ProviderError`, sentinelas e proteção de dados.
- [Testes com servidor falso](testing.md) — como testar seu código com `composiotest.Server` sem tocar na API real.
- [Limites e permissões do Google Meet](limits.md) — cotas, edições do Google Workspace, gravações, Smart Notes e paginação.
- [Arquitetura do pacote](architecture.md) — relação com `composio-sdk-go`, fixação de versão e política de não repetição em escritas.
- [Exemplos executáveis](../examples/README.md) — programas curtos prontos para rodar.
- [Servidor MCP](mcp.md) — uso do módulo `mcp/` para assistentes de IA, segurança por padrão e grupos isolados.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
