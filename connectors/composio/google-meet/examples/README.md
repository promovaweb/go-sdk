# Exemplos executáveis

Cinco exemplos curtos em Go usando o pacote `meet` sobre o Composio. Todos leem as variáveis descritas em [`.env.example`](../.env.example).

Antes de rodar qualquer exemplo, defina pelo menos:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEMEET_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

| Exemplo | Descrição | Escreve na conta? |
| --- | --- | --- |
| [`transcript_minutes`](transcript_minutes/main.go) | Ata pós-reunião: lê a transcrição completa em ordem com nome de quem falou | Não |
| [`attendance_report`](attendance_report/main.go) | Lista de presença da aula com tempo total por participante (sem contar sessões sobrepostas) | Não |
| [`create_room`](create_room/main.go) | Cria sala do Meet com moderação, gravação automática e co-hosts | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) |
| [`weekly_recordings`](weekly_recordings/main.go) | Lista reuniões dos últimos 7 dias e coleta os IDs das gravações MP4 no Drive | Não |
| [`smart_notes`](smart_notes/main.go) | Lista metadados e links de Google Docs das notas do Gemini (Smart Notes) | Não |

## Como executar

```bash
# 1. Ata pós-reunião (opcional: GOOGLEMEET_CONFERENCE_RECORD_ID ou GOOGLEMEET_SPACE_NAME)
go run ./examples/transcript_minutes

# 2. Lista de presença da aula (opcional: GOOGLEMEET_CONFERENCE_RECORD_ID)
go run ./examples/attendance_report

# 3. Sala pronta com moderação (opcional: GOOGLEMEET_COHOSTS="cohost1@empresa.com,cohost2@empresa.com")
COMPOSIO_CONFIRM_WRITE=yes go run ./examples/create_room

# 4. Coletor de gravações da semana
go run ./examples/weekly_recordings

# 5. Resumo de Smart Notes (opcional: GOOGLEMEET_CONFERENCE_RECORD_ID)
go run ./examples/smart_notes
```
