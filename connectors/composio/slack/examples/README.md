# Exemplos executáveis

Cada pasta contém um programa curto pronto para rodar contra uma conta Slack conectada na Composio.

> **Atenção:** este toolkit opera com **User Token** e age **como a pessoa conectada**, não como bot. Todo exemplo que envia mensagem, agenda, altera lista ou sobe arquivo exige `COMPOSIO_CONFIRM_WRITE=yes`.

## Pré-requisitos

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

## Como rodar cada exemplo

| Exemplo | Tipo | Comando |
| --- | --- | --- |
| [thread-summary](thread-summary/main.go) | Leitura (+ escrita opcional) | `SLACK_CHANNEL_ID=C123 SLACK_THREAD_TS=1700000000.000001 go run ./examples/thread-summary` |
| [schedule-reminder](schedule-reminder/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes SLACK_CHANNEL_ID=C123 go run ./examples/schedule-reminder` |
| [search-decisions](search-decisions/main.go) | Leitura | `SLACK_SEARCH_QUERY="decisão in:#geral" go run ./examples/search-decisions` |
| [slack-list-update](slack-list-update/main.go) | Leitura (+ escrita opcional) | `SLACK_LIST_ID=F123 go run ./examples/slack-list-update` |
| [upload-file](upload-file/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes SLACK_CHANNEL_ID=C123 SLACK_FILE_PATH=./relatorio.pdf go run ./examples/upload-file` |
