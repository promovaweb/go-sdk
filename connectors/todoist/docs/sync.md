# Sync API v1 (`POST /api/v1/sync`)

O endpoint `POST /api/v1/sync` não faz parte do `openapi.json` oficial e segue contrato próprio documentado em <https://developer.todoist.com/api/v1/sync/overview.md>.

## Leitura completa e incremental

```go
res, _, err := client.Sync.Do(ctx, todoist.SyncRequest{
	SyncToken:     "*", // ou último res.SyncToken salvo
	ResourceTypes: []string{"projects", "items", "filters"},
})
```

Recursos adicionais que a API devolver além dos campos tipados ficam preservados em `res.Extra`.

## Escrita em lote (até 100 comandos)

- O limite de **100 comandos** (`MaxSyncCommands`) é verificado antes de abrir conexão HTTP.
- Cada comando recebe um `uuid` v4 gerado uma única vez e reutilizado em retries de rede (janela de idempotência de 14 dias do Todoist).
- Comandos de criação geram `temp_id` (ex.: `SyncProjectAdd`, `SyncItemAdd`, `SyncFilterAdd`) que comandos seguintes no mesmo lote podem referenciar; use `res.ResolveTempID(cmd.TempID)` para obter o ID definitivo.
- **Sucesso parcial nunca vira sucesso geral**: se qualquer entrada em `sync_status` for diferente de `"ok"`, `Sync.Do` retorna o `SyncResponse` preenchido **e** `*todoist.SyncError` (`errors.Is(err, todoist.ErrSyncPartialFailure)`).

```go
projCmd, _ := todoist.SyncProjectAdd(map[string]any{"name": "Produto"})
filterCmd, _ := todoist.SyncFilterAdd("Urgentes", "p1", map[string]any{"color": "red"})

res, _, err := client.Sync.Do(ctx, todoist.SyncRequest{
	Commands: []todoist.SyncCommand{projCmd, filterCmd},
})
```

> **Atenção:** comandos destrutivos (`SyncItemDelete`, `SyncProjectDelete`, `SyncFilterDelete`) e de compartilhamento (`SyncShareProject`) alteram dados ou enviam convites por e-mail; use-os com cuidado.
