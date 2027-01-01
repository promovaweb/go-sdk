# Testes com `supabasetest`

O pacote `github.com/promovaweb/go-sdk/connectors/supabase/supabasetest` sobe um servidor
HTTP falso em memória (`httptest.Server`) que valida as três superfícies sem
rede e sem credenciais reais:

- **Management API (`/v1/...`)**: exige `Authorization: Bearer <token>` e recusa
  cabeçalho `apikey`.
- **Queues (`pgmq_public`, `/rest/v1/rpc/*`)**: exige `apikey`,
  `Content-Profile: pgmq_public` e `Accept-Profile: pgmq_public`, recusa tokens
  `sbp_` ou `sb_secret_` em `Authorization` e implementa fila em memória com
  tempo de invisibilidade (`vt`) e `read_ct`.
- **Edge Functions (`/functions/v1/{slug}`)**: exige `apikey` e despacha para
  handlers registrados com `HandleFunction`.

```go
srv := supabasetest.NewServer()
defer srv.Close()

srv.SeedProject(supabase.ProjectWithDatabaseResponse{
	ID:   "abcdefghijklmnopqrst",
	Name: "Demo",
})

mgmt, _ := srv.ManagementClient()
queues, _ := srv.QueuesClient()
fns, _ := srv.FunctionsClient()
```

Para cenários avançados, use `srv.SetHandler(...)` ou `supabasetest.WithClock(...)`
para testar expiração de visibilidade (`vt`) de forma 100% determinística.
