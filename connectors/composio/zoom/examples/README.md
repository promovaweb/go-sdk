# Exemplos executáveis

Cada subpasta traz um programa curto em Go pronto para rodar contra uma conta Zoom conectada na Composio.

Antes de rodar qualquer exemplo, configure no ambiente:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Exemplos que escrevem no Zoom exigem confirmação explícita com `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | Descrição | Variáveis extras | Escrita |
| --- | --- | --- | --- |
| [transcript](transcript/main.go) | Baixa e exibe a transcrição VTT de uma reunião | `ZOOM_MEETING_ID` | Não |
| [webinar-registrant](webinar-registrant/main.go) | Inscreve um participante em um webinar | `ZOOM_WEBINAR_ID`, `ZOOM_REGISTRANT_EMAIL`, `ZOOM_REGISTRANT_FIRST_NAME` | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |
| [meeting-summary](meeting-summary/main.go) | Busca o resumo IA da última instância ou de um UUID | `ZOOM_MEETING_ID` ou `ZOOM_MEETING_UUID` | Não |
| [attendance-report](attendance-report/main.go) | Gera o relatório de presença com tempo total por pessoa | `ZOOM_MEETING_ID` | Não |
| [export-whiteboard](export-whiteboard/main.go) | Dispara a exportação de um Zoom Whiteboard em PDF | `ZOOM_WHITEBOARD_ID` | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |

## Como executar

```bash
# 1. Transcrição pós-call
ZOOM_MEETING_ID="83767991819" go run ./examples/transcript

# 2. Inscrição em webinar (escrita)
COMPOSIO_CONFIRM_WRITE=yes \
  ZOOM_WEBINAR_ID="83767991819" \
  ZOOM_REGISTRANT_EMAIL="aluna@example.com" \
  ZOOM_REGISTRANT_FIRST_NAME="Ana" \
  go run ./examples/webinar-registrant

# 3. Resumo IA da reunião
ZOOM_MEETING_ID="83767991819" go run ./examples/meeting-summary

# 4. Relatório de presença
ZOOM_MEETING_ID="83767991819" go run ./examples/attendance-report

# 5. Exportar whiteboard em PDF (escrita)
COMPOSIO_CONFIRM_WRITE=yes \
  ZOOM_WHITEBOARD_ID="wb_12345" \
  go run ./examples/export-whiteboard
```
