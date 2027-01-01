# Filas (Supabase Queues / `pgmq_public`)

O `QueuesClient` chama as 6 funções RPC expostas pelo schema `pgmq_public` via
PostgREST (`POST /rest/v1/rpc/<fn>`), funcionando tanto no Supabase Cloud
(`https://<ref>.supabase.co`) quanto em instâncias self-hosted ou locais
(`http://127.0.0.1:54321`).

## Pré-requisito no projeto

Por padrão, o schema `pgmq_public` vem desativado no PostgREST. Ative **Expose
Queues via PostgREST** no painel do Supabase (ou adicione `pgmq_public` em
`db_schema` via `mgmt.PostgREST.UpdatePostgrestServiceConfig`) e configure as
permissões/RLS adequadas.

## Credenciais isoladas

`QueuesClient` exige `WithProjectURL` (ou `WithBaseURL`) e `WithAPIKey`:

- A chave do projeto (`sb_secret_...` ou `sb_publishable_...`) é enviada
  **somente** no cabeçalho `apikey`, nunca em `Authorization`.
- Quando operar em nome de uma pessoa usuária autenticada (com RLS), informe o
  JWT dela via `WithUserToken` (`Authorization: Bearer <jwt>`).
- Tokens de conta da Management API (`sbp_...`) são recusados.

## Mensagens tipadas, visibilidade e entrega repetida

Use as funções genéricas para decodificar o payload direto no seu struct Go:

```go
type EmailJob struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
}

queues, err := supabase.NewQueuesClient(
	supabase.WithProjectURL("https://abcdefghijklmnopqrst.supabase.co"),
	supabase.WithAPIKey(supabase.NewSecret(projectKey)),
)

// Enfileirar (sleepSeconds = 0 deixa visível imediatamente)
msgID, _, err := supabase.SendQueueMessage(ctx, queues, "emails", EmailJob{
	To:      "ana@example.com",
	Subject: "Boas-vindas",
}, 0)

// Ler até 5 mensagens escondendo-as por 30 segundos (visibility timeout)
msgs, _, err := supabase.ReadQueueMessages[EmailJob](ctx, queues, "emails", 30, 5)
for _, m := range msgs {
	// m.MsgID, m.ReadCt, m.EnqueuedAt, m.VT, m.Message
	if err := process(m.Message); err != nil {
		// Não arquive nem apague: após 30s (m.VT) a mensagem volta à fila
		// com m.ReadCt incrementado (entrega pelo menos uma vez / at-least-once).
		continue
	}
	_, _, _ = queues.Archive(ctx, "emails", m.MsgID)
}
```

### Sem retries automáticos

- **`Send` / `SendBatch`**: não se repetem sozinhos para evitar mensagens duplicadas.
- **`Read`**: não se repete sozinho porque esconde mensagens pelo tempo de invisibilidade (`vt`) e incrementa `read_ct`.
- **`Pop`**: lê e apaga imediatamente (entrega *at-most-once*); não se repete sozinho.
- **`Archive` / `Delete`**: mutam o estado da fila e não se repetem sozinhos.

> Para workers de alto volume conectados diretamente ao PostgreSQL (`pgmq.*`),
> prefira uma conexão `pgx/v5` com [craigpastro/pgmq-go](https://github.com/craigpastro/pgmq-go).
