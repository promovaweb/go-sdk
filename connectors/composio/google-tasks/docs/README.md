# Documentação do Google Tarefas SDK para Go

Guias de uso, operação segura e referência das ferramentas do Google Tasks pelo Composio.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, atalhos principais e tratamento de datas sem hora.
- [Conectar conta no Composio](connect-account.md): OAuth2 gerenciado ou próprio, permissões e expiração em modo Testing.
- [Lista de ferramentas](tools.md): tabela completa com método Go, slug Composio, categoria e avisos de escrita/exclusão.
- [Tratamento de erros](errors.md): `*ProviderError`, `ErrUnrecognizedResponse`, sentinelas dos atalhos e preservação de `LogID` e `Raw`.
- [Testes com servidor falso](testing.md): uso do `composiotest.Server`, testes determinísticos e verificação do catálogo por reflexão.
- [Limites do Google Tasks](limits.md): cotas, limites de tamanho, paginação, restrições de datas e operações irreversíveis.
- [Arquitetura do pacote](architecture.md): camada sobre `composio-sdk-go`, geração determinística e garantias de segurança.
- [Exemplos executáveis](../examples/README.md): cinco programas prontos para executar.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): módulo separado para conectar assistentes de IA ao Google Tarefas com leitura segura por padrão e confirmações humanas.
- [Ferramentas do servidor MCP](../mcp/docs/tools.md): referência em português das ferramentas, parâmetros e exemplos reais de confirmação.
