# Servidor MCP do Google Planilhas pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp`, package `sheetsmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do Google Planilhas via Composio a assistentes de IA com perfil padrão
somente leitura, confirmação humana completa em todas as escritas e isolamento
por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Segurança e garantias

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `googlesheets`) é verificada no servidor antes de executar ações.
- **Conteúdo externo protegido e precisão numérica preservada:** títulos de planilhas, nomes de abas, cabeçalhos e valores de células passam por máscara de segredos de melhor esforço e são devolvidos como `sdkmcp.Untrusted`, preservando números grandes sem perda de precisão em ponto flutuante.
- **Perfil padrão somente leitura:** habilita apenas consulta de contas cadastradas, busca de planilhas, metadados e nomes de abas, leitura de intervalos, leitura por cabeçalho, busca de linha e leitura em lote com sinalizador `complete` fiel.
- **Escrita controlada (`write`, desligado por padrão):** criar planilhas, adicionar abas, acrescentar linhas e atualizar intervalos usam `RAW` por padrão contra injeção de fórmulas (destacando quando `USER_ENTERED` é solicitado) e exibem a prévia completa com destino pelo nome e valores antes/depois.
- **Grupo destrutivo isolado (`destructive`, desligado por padrão):** ativado somente com `sheetsmcp.WithDestructive()`, `sdkmcp.AllowDelete()` e `sdkmcp.WithGroups("destructive")`, cobrindo limpeza de intervalos, exclusão de abas inteiras (mostrando amostra dos dados que serão perdidos) e remoção de linhas ou colunas.
- **Sem repetição automática em escrita:** falhas de rede, erros HTTP 5xx ou respostas sem identificador confirmado retornam `uncertain_outcome` orientando consultar a planilha antes de repetir.
- **Operações de alto impacto fora do MCP:** SQL direto (`ExecuteSQL`), `BatchUpdate` bruto, limpeza em lote, exportação binária para PDF/Drive, movimentação de pastas e alterações globais ficam excluídos com motivo registrado em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := sheetsmcp.NewAccountRegistry()
_ = reg.Register("local", sheetsmcp.Account{
	Alias:              "principal",
	Label:              "Planilhas Principal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_GOOGLESHEETS_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID"),
})
srv, _ := sheetsmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).

