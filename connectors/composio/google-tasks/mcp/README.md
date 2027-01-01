# Servidor MCP do Google Tarefas pelo Composio

Módulo separado `github.com/promovaweb/go-sdk/connectors/composio/google-tasks/mcp` (package `tasksmcp`) construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp) para conectar assistentes de IA ao Google Tarefas via Composio.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-tasks/mcp@latest
```

O módulo raiz `github.com/promovaweb/go-sdk/connectors/composio/google-tasks` permanece independente e sem dependência do `go-sdk-mcp`.

## Segurança e grupos de ferramentas

- **Perfil padrão somente leitura**: sem opções extras, o servidor expõe apenas leitura de contas, listas, tarefas, pendências e tarefas atrasadas (calculadas no fuso `America/Sao_Paulo`).
- **Posse verificada no servidor**: `UserID` e `ConnectedAccountID` são fixos no cadastro de cada conta e verificados contra a API da Composio antes de cada operação (incluindo conferência do toolkit `googletasks`).
- **Conteúdo externo protegido**: títulos de listas, títulos de tarefas, notas e links passam por mascaramento de segredos e são devolvidos como `Untrusted`.
- **Grupos isolados desligados por padrão**:
  - `tasks_write` (`WithTasksWrite()`): criação, edição, conclusão, reabertura, movimentação, gestão de listas e ocultação de tarefas concluídas, sempre sob confirmação humana completa com antes e depois.
  - `permanent_delete` (`WithPermanentDelete()`): exclusão irreversível de tarefas e listas, mostrando subtarefas, tarefas ocultas, avisos de tarefas atribuídas pelo Google Docs/Chat e exigindo confirmação humana.
- **Limpar concluídas apenas oculta**: `tasks_clear_completed_tasks` marca tarefas concluídas como ocultas na visualização padrão (`hidden=true`), sem apagá-las definitivamente.

## Uso rápido (STDIO)

```go
reg := tasksmcp.NewAccountRegistry()
_ = reg.Register("local", tasksmcp.Account{
	Alias:              "pessoal",
	Label:              "Tarefas Pessoais",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GOOGLETASKS_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID"),
})
srv, _ := tasksmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

## Exemplos e referência

- [Exemplo STDIO](examples/stdio/main.go)
- [Exemplo HTTP com OAuth 2.1](examples/http/main.go)
- [Referência das ferramentas em português](docs/tools.md)
- [Histórico de versões](CHANGELOG.md)
