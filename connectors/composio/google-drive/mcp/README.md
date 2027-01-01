# Servidor MCP do Google Drive pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp`, package `drivemcp`)
sobre [`go-sdk-mcp`](https://github.com/promovaweb/go-sdk/mcp) para expor
operações do Google Drive via Composio a assistentes de IA com perfil padrão
somente leitura, confirmação humana completa nas escritas, isolamento estrito
por conta e grupos isolados para compartilhamento e exclusão permanente.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp
```

## Segurança e garantias

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `googledrive`) é verificada no servidor antes de executar ações.
- **Texto externo protegido:** nomes de arquivos e pastas, descrições, comentários, revisões, textos de documentos, células de planilhas e nomes de drives compartilhados passam por mascaramento de dados sensíveis e são devolvidos como `sdkmcp.Untrusted`.
- **Perfil padrão somente leitura:** expõe consultas para contas, armazenamento (`get_about`), busca de arquivos e pastas, metadados, drives compartilhados, permissões, comentários, revisões, Google Docs e leitura de planilhas Google Sheets, sempre com `complete` fiel e conferência do ID devolvido.
- **Escrita sob confirmação:** criar pasta, criar arquivo de texto, atualizar título/descrição, mover arquivo, enviar/restaurar da lixeira, comentar, responder comentário e atualizar células de planilha exigem habilitação de escrita no servidor e confirmação humana com prévia completa (mostrando destino pelo nome, antes/depois e itens filhos afetados). Nunca repete automaticamente em `uncertain_outcome`.
- **Grupos isolados desligados por padrão:**
  - `sharing_write` (`drivemcp.WithSharing()`): conceder (`create_permission`) e revogar (`delete_permission`) permissões, mostrando arquivo, destinatário, papel, alcance e aviso em destaque quando o acesso fica público (`anyone`). Transferência de propriedade (`transferOwnership`) permanece permanentemente excluída do MCP.
  - `permanent_delete` (`drivemcp.WithPermanentDelete()`): excluir arquivo/pasta permanentemente (`delete_file_permanently`) e esvaziar lixeira (`empty_trash`, com `BulkDestructive`), mostrando nome do alvo e resumo de itens filhos ou itens na lixeira que serão perdidos.
- **Operações fora do MCP:** transferência de propriedade, permissões em lote, canais de webhook (`watch`), upload/download binário e administração destrutiva de drives compartilhados ficam excluídos com motivo registrado em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := drivemcp.NewAccountRegistry()
_ = reg.Register("local", drivemcp.Account{
	Alias:              "trabalho",
	Label:              "Drive Trabalho",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GOOGLEDRIVE_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID"),
})
srv, _ := drivemcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).
