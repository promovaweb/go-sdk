# Orkesio MCP (`github.com/promovaweb/go-sdk/connectors/orkesio/mcp`)

Servidor MCP (Model Context Protocol) em Go para a API da [Orkesio](https://orkesio.com/docs/), construído sobre o [go-sdk/connectors/orkesio](https://github.com/promovaweb/go-sdk/tree/main/connectors/orkesio) e o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp).

Com ele, um assistente de IA (Claude, ChatGPT, Cursor, n8n ou qualquer cliente MCP) consulta conversas, contatos, etiquetas e estado das suas caixas de entrada do WhatsApp e, quando você ligar a escrita, resolve conversas e envia mensagens com confirmação explícita antes do disparo.

## O que dá para pedir ao assistente

Com o perfil padrão (somente leitura ligado por padrão, 10 ferramentas):

- "Quem está esperando resposta há mais de uma hora na conta comercial?"
- "Mostre as últimas 15 mensagens da conversa com a Maria e resuma o que falta responder."
- "A caixa de entrada do suporte está conectada agora?"
- "Quantas conversas abertas temos hoje no comercial?"
- "Procure nos contatos quem tem 'Silva' no nome."
- "Esse número 5511999990000 tem WhatsApp?"
- "Quais etiquetas e respostas rápidas existem nessa conta?"

Quando você liga a escrita (`sdkmcp.AllowWrite()`, liberando `orkesio_resolve_chat` e `orkesio_send_message`):

- "Marque a conversa da Maria como resolvida."
- "Envie uma mensagem para o número 5511999990000 na conta comercial avisando que o orçamento foi aprovado." (o servidor busca o nome do contato na própria API, mostra prévia com destinatário, conta e texto completo e exige confirmação antes de enviar)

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

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/orkesio/mcp
```

## Como começar em 1 minuto

### 1. Servidor local (STDIO)

Veja o exemplo completo em [`examples/stdio/`](examples/stdio/):

```bash
export ORKESIO_BASE_URL="https://sua-conta.orkesio.dev"
export ORKESIO_TOKEN="seu-token-da-caixa"
export ORKESIO_INBOX_ID="sua-inbox-id"
export ORKESIO_ACCOUNT_ALIAS="comercial"

cd examples/stdio
go run .
```

O servidor inicia **somente leitura** (10 ferramentas). As ferramentas de escrita (`orkesio_send_message` e `orkesio_resolve_chat`) ficam fora de `tools/list` enquanto a escrita estiver desligada.

### 2. Como ligar o envio de mensagens

Passe `sdkmcp.AllowWrite()` nas opções do `go-sdk-mcp` (ou `ORKESIO_ALLOW_WRITE=true` nos exemplos):

```go
srv, err := orkesiomcp.NewServer(reg, []sdkmcp.Option{
	sdkmcp.AllowWrite(),
})
```

Mesmo com escrita ligada, `orkesio_send_message` **sempre pede confirmação** com prévia mostrando conta, destinatário consultado pela API (nunca um nome informado pelo assistente) e texto completo.

Se você quiser dispensar a confirmação **apenas** para responder em texto puro numa conversa que já existe (nunca para número novo, mídia ou encaminhamento), ative:

```go
srv, err := orkesiomcp.NewServer(
	reg,
	[]sdkmcp.Option{sdkmcp.AllowWrite()},
	orkesiomcp.WithSkipConfirmForExistingChatReplies(),
)
```

Isso habilita `orkesio_reply_chat`, que valida o `chat_id` na API antes de enviar. Envios para número novo, mídia ou encaminhamento continuam usando `orkesio_send_message` com confirmação obrigatória.

### 3. Servidor HTTP com login (OAuth 2.1)

Veja o exemplo completo em [`examples/http/`](examples/http/). Ele expõe Streamable HTTP (`/mcp`) com OAuth 2.1, tela de login embutida e isolamento de contas por usuário autenticado.

## Como conectar seu assistente

- **Claude Desktop / Cursor (local, STDIO):** aponte o comando para o binário compilado de `examples/stdio` com as variáveis `ORKESIO_BASE_URL`, `ORKESIO_TOKEN` e `ORKESIO_INBOX_ID`.
- **ChatGPT / Claude remoto / n8n (HTTP + OAuth 2.1):** publique o servidor de `examples/http` atrás de HTTPS e informe a URL `https://seu-dominio.com/mcp`. O assistente descobre o OAuth automaticamente via `/.well-known/oauth-protected-resource`.

## Documentação completa

Leia [`docs/mcp.md`](docs/mcp.md) para detalhes sobre contas múltiplas, grupos de ferramentas, política contra prompt injection e limites de verificação de números, e [`docs/tools.md`](docs/tools.md) para a referência completa de cada ferramenta.

