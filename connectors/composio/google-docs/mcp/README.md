# Servidor MCP do Google Docs (pelo Composio)

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp`) construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp) para expor o Google Docs, pelo Composio, a agentes de IA via Model Context Protocol (MCP).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp@latest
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

## Modelo de segurança

- **Somente leitura por padrão**: o perfil padrão lista contas, busca documentos, lê estrutura e texto simples, consulta o índice final, lê metadados e permissões do Drive e consulta valores e gráficos de planilhas vinculadas.
- **Grupos opcionais e isolados**:
  - `write`: criação e cópia de documentos, acréscimo e inserção de texto, substituição global e criação de abas (habilitado com `sdkmcp.AllowWrite()` e `sdkmcp.WithGroups("write")`).
  - `overwrite` (`WithOverwrite()`): grupo isolado, desligado por padrão, para sobrescrita integral do corpo do documento em Markdown (`gdocs_update_document_markdown`).
  - `delete` (`WithDelete()`): grupo isolado, desligado por padrão, para exclusão de intervalo de texto, abas, cabeçalhos e rodapés (`gdocs_delete_content_range`, `gdocs_delete_tab`, `gdocs_delete_header`, `gdocs_delete_footer`).
- **Confirmação humana com prévia completa**: toda ação de escrita, sobrescrita ou exclusão exige confirmação humana mostrando título do documento, donos pelo nome, aviso destacado quando o documento é compartilhado, antes e depois por inteiro e conteúdo ou abas filhas que serão perdidos.
- **Identidade fixa por conta**: `UserID` e `ConnectedAccountID` são fixados no cadastro da conta no servidor e verificados na API do Composio antes de cada operação.
- **Conteúdo externo marcado e segredos mascarados**: textos vindos do Google Docs e Drive têm caracteres invisíveis removidos, segredos mascarados e são envolvidos em `sdkmcp.Untrusted`.

## Exemplos executáveis

- [Servidor STDIO local](examples/stdio/main.go)
- [Servidor Streamable HTTP com OAuth 2.1](examples/http/main.go)

## Documentação das ferramentas

- [Referência das ferramentas MCP](docs/tools.md)
- [Referência JSON para agentes](docs/tools.json)

