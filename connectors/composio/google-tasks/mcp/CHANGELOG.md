# Changelog (`mcp`)

Todas as mudanças notáveis no módulo `github.com/promovaweb/go-sdk/connectors/composio/google-tasks/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este módulo adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- Módulo `tasksmcp` sobre `github.com/promovaweb/go-sdk/runtime/mcp` v0.3.1 (sem `replace`) e `github.com/promovaweb/go-sdk/connectors/composio`.
- `AccountRegistry` isolado por `subject` com `APIKey`, `UserID` e `ConnectedAccountID` fixos, validação de posse e toolkit `googletasks` no servidor e restrição ao host oficial `https://backend.composio.dev` (salvo `WithCustomHosts()`).
- Perfil padrão somente leitura com leitura de contas, listas, detalhe de lista, tarefas por lista, pendências, tarefas atrasadas em `America/Sao_Paulo` e detalhe de tarefa, conferência de ID devolvido e conteúdo externo em `Untrusted`.
- Grupos isolados desligados por padrão `tasks_write` (`WithTasksWrite()`) e `permanent_delete` (`WithPermanentDelete()`) sob confirmação humana completa, aviso de ocultação em `tasks_clear_completed_tasks`, contagem de subtarefas/ocultas, avisos de tarefas atribuídas pelo Google Docs/Chat, limites Unicode de título e notas, recusa de prazo com horário e `uncertain_outcome` em falhas 5xx/rede ou respostas sem confirmação.
- `OperationCatalog()` exaustivo sobre `*tasks.Client`, exemplos executáveis (`examples/stdio` e `examples/http` com OAuth 2.1) e documentação de ferramentas em português (`docs/tools.md`, `docs/tools.json` e `docs/tools.pt.json`).
