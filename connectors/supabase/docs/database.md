# Banco de dados (Management API)

O serviço `ManagementClient.Database` cobre as 47 operações de banco de dados da
Management API do Supabase (`https://api.supabase.com/v1`), incluindo consultas
SQL, consultas somente leitura, migrações, backups e PITR, tipos TypeScript,
configuração do PostgreSQL/pooler, JIT access, réplicas de leitura e SSL.

> A Management API existe apenas no Supabase Cloud (`https://api.supabase.com`).

## Consultas SQL e proteção contra vazamento

- `Database.Query` (`POST /v1/projects/{ref}/database/query`): executa SQL
  arbitrário. **Nunca** se repete automaticamente após falha.
- `Database.QueryReadOnly` (`POST /v1/projects/{ref}/database/query/read-only`):
  executa SQL com o papel somente leitura (`supabase_read_only_user`).

Passe valores dinâmicos em `Parameters` em vez de concatenar texto no SQL. O SDK
nunca registra o texto SQL em logs nem mensagens de erro, e substitui por
`[REDACTED]` tanto o SQL (incluindo migrações, `CreateProjectBody.DBSQL` e logs)
quanto valores de texto e número de `Parameters` com 3 caracteres ou mais (cru,
escapado em JSON, URL-escaped e base64) caso o servidor os repita em uma
resposta de erro. Respostas `200` que não sejam JSON válido são recusadas:
`Query` retorna `ErrWriteResponseUnreadable` com `*Response`, e `QueryReadOnly`
retorna erro de decodificação.

```go
rows, _, err := mgmt.Database.QueryReadOnly(ctx, projectRef, supabase.ReadOnlyQueryBody{
	Query: "SELECT id, created_at FROM public.orders WHERE status = $1 LIMIT 20",
})
```

Para consultas com parâmetros em `Query`:

```go
rows, _, err := mgmt.Database.Query(ctx, projectRef, supabase.RunQueryBody{
	Query:      "SELECT id FROM public.orders WHERE status = $1",
	Parameters: []json.RawMessage{json.RawMessage(`"paid"`)},
	ReadOnly:   new(true),
})
```

## Migrações

- `ListMigrationHistory` (`GET /v1/projects/{ref}/database/migrations`)
- `ApplyMigration` (`POST /v1/projects/{ref}/database/migrations`)
- `UpsertMigration` (`PUT /v1/projects/{ref}/database/migrations`)
- `GetMigration` (`GET /v1/projects/{ref}/database/migrations/{version}`)
- `PatchMigration` (`PATCH /v1/projects/{ref}/database/migrations/{version}`)
- `RollbackMigrations` (`DELETE /v1/projects/{ref}/database/migrations`, destrutiva, sem retry)

## Backups e restauração (PITR)

- `ListBackups` (`GET /v1/projects/{ref}/database/backups`)
- `GetBackupSchedule` / `UpdateBackupSchedule`
- `GetRestorePoint` / `CreateRestorePoint` / `Undo`
- **`RestoreBackup`** (`POST .../backups/restore`) e **`RestorePITR`** (`POST .../backups/restore-pitr`): operações destrutivas que restauram o banco para um ponto anterior; nunca se repetem automaticamente.

## Tipos TypeScript, OpenAPI e configuração

- `GenerateTypescriptTypes` (`GET /v1/projects/{ref}/types/typescript`)
- `GetDatabaseOpenapi` (`GET /v1/projects/{ref}/database/openapi`)
- `GetPostgresConfig`, `PatchPostgresConfig`, `UpdatePostgresConfig`
- `GetPoolerConfig`, `UpdatePoolerConfig`, `GetProjectPgbouncerConfig` (as `connection_string` retornadas usam `Secret`)
- `UpdateDatabasePassword` (recebe senha em `Secret`)
- `GetSSLEnforcementConfig` / `UpdateSSLEnforcementConfig`
- `GetJITAccessConfig` / `UpdateJITAccessConfig` e operações de convite/papel JIT
- `SetUpReadReplica` / `RemoveReadReplica`
