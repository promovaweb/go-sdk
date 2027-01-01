# Primeiros passos

Instale o módulo com Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/supabase
```

## Escolhendo o cliente certo

O pacote separa três superfícies com credenciais isoladas:

1. **`ManagementClient`** (`https://api.supabase.com/v1`, apenas Cloud):
   gerenciar organizações, projetos, banco de dados, migrações, backups,
   secrets, chaves de API, branches, domínios e deploy de Edge Functions.
2. **`QueuesClient`** (`https://<ref>.supabase.co` ou self-hosted):
   enviar, ler, arquivar e apagar mensagens em filas `pgmq_public`.
3. **`FunctionsClient`** (`https://<ref>.supabase.co` ou self-hosted):
   invocar Edge Functions em `/functions/v1/{slug}` (JSON, texto, binário ou fluxo).

Para consultas PostgREST em tabelas, Auth e Storage, use o SDK oficial
[supabase/supabase-go](https://github.com/supabase/supabase-go) (em alpha público).

Veja também:

- [Banco de dados](database.md)
- [Filas (pgmq_public)](queues.md)
- [Edge Functions](functions.md)
- [Autenticação](authentication.md)
