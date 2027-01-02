# Exemplos do Gmail SDK para Go, pelo Composio

Cinco programas curtos e executáveis para as tarefas mais comuns com Gmail pelo Composio.

## Pré-requisitos

Configure sua chave da Composio e, opcionalmente, o ID da conta Gmail conectada:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID="ca_sua_conta_gmail"
```

Exemplos que modificam a caixa, criam rascunhos ou alteram configurações exigem a trava `COMPOSIO_CONFIRM_WRITE=yes`. Sem ela, rodam em modo somente leitura (`dry-run`).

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

## 1. Triagem da caixa (`triage-inbox`)

Busca mensagens não lidas dos últimos 7 dias e, com `GMAIL_LABEL_ID` e `COMPOSIO_CONFIRM_WRITE=yes`, aplica o marcador em lote:

```bash
export GMAIL_LABEL_ID="Label_123"
export COMPOSIO_CONFIRM_WRITE=yes
go run ./examples/triage-inbox
```

## 2. Rascunho de resposta em thread (`draft-reply`)

Lê uma conversa existente e cria um rascunho pronto para revisão humana:

```bash
export GMAIL_THREAD_ID="18c5f5d1a2b3c4d5"
export GMAIL_RECIPIENT_EMAIL="cliente@example.com"
export COMPOSIO_CONFIRM_WRITE=yes
go run ./examples/draft-reply
```

## 3. Extrator de anexos PDF (`download-pdfs`)

Localiza e-mails com anexos PDF e baixa o anexo informado (somente leitura):

```bash
export GMAIL_MESSAGE_ID="18c5f5d1a2b3c4d5"
export GMAIL_ATTACHMENT_ID="ANGjdJ8..."
export GMAIL_ATTACHMENT_NAME="boleto.pdf"
go run ./examples/download-pdfs
```

## 4. Auditoria de filtros e encaminhamentos (`audit-filters`)

Lista todos os filtros e endereços de encaminhamento ativos da conta (somente leitura):

```bash
go run ./examples/audit-filters
```

## 5. Modo férias pelo terminal (`vacation-mode`)

Consulta a resposta automática atual e, com `COMPOSIO_CONFIRM_WRITE=yes`, ativa o modo férias com datas em milissegundos Unix:

```bash
export GMAIL_VACATION_START_MS="1798848000000"
export GMAIL_VACATION_END_MS="1799452800000"
export COMPOSIO_CONFIRM_WRITE=yes
go run ./examples/vacation-mode
```

