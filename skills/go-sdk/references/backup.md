# Referência: `infra/backup`

Módulo `github.com/promovaweb/go-sdk/infra/backup` (pacote `backup`). Cria snapshots determinísticos em `.tar.gz`, com `manifest.json` e checksums SHA-256, criptografia opcional AES-256-GCM, verificação não destrutiva, retenção GFS e restauração atômica sobre `infra/storage`.

## Dependências

- `github.com/promovaweb/go-sdk/core/tenant v0.39.0` (*fail-closed* multi-tenant)
- `github.com/promovaweb/go-sdk/infra/storage v0.39.0` (`storage.Store`, `storage.MemoryStore`)
- `github.com/promovaweb/go-sdk/runtime/events v0.39.0` (`backup.snapshot.created`, `backup.snapshot.deleted`)
- Apenas stdlib Go, zero CGO.

## Quando usar

- Snapshots de arquivos locais, configurações, uploads ou dumps SQL/SQLite.
- Backups criptografados em repouso antes do envio para Local FS, R2 ou Supabase Storage.
- Rotinas agendadas de retenção GFS (`KeepDaily`, `KeepWeekly`, `KeepMonthly`).
- Verificação automática de integridade sem sobrescrever produção.

## API Principal

```go
svc, err := backup.NewService(
	store,
	backup.WithEncryptionKey(key32), // opcional, 32 bytes AES-256-GCM
	backup.WithEventBus(bus),        // opcional
	backup.WithPrefix("backups"),    // padrão: "backups"
	backup.WithClock(time.Now),      // opcional
)

// Fontes disponíveis:
// - backup.DirSource{Dir, Prefix, Exclude}
// - backup.BytesSource{Path, Data, ModTime, Mode}
// - backup.ReaderSource{Path, Reader, ModTime, Mode}
// - backup.SQLDumpSource{Path, Dump, ModTime, Mode}

snap, err := svc.CreateSnapshot(ctx, "diario", sources...)
list, err := svc.ListSnapshots(ctx)
vr, err   := svc.Verify(ctx, snap.ID)
res, err  := svc.Restore(ctx, snap.ID, targetDir, backup.RestoreOptions{DryRun: false, Overwrite: false})
ret, err  := svc.ApplyRetention(ctx, backup.RetentionPolicy{KeepDaily: 7, KeepWeekly: 4, KeepMonthly: 12})
```

## Regras de Segurança e Erros

- Exija sempre tenant no contexto (`tenant.MustWithTenant` / middleware). Sem tenant: `tenant.ErrMissingTenant`.
- Nunca registre nem inclua a chave AES-256-GCM em logs ou erros.
- `ErrInvalidKey`: chave diferente de 32 bytes.
- `ErrDecryptionFailed`: chave errada ou ciphertext adulterado.
- `ErrEncryptionKeyRequired`: leitura de snapshot criptografado sem chave.
- `ErrCorruptedArchive`: archive inválido ou falha de SHA-256.
- `ErrPathTraversal`: entrada com `..`, caminho absoluto, backslash ou symlink/hardlink.
- `ErrTargetExists`: `targetDir` já existe e `Overwrite` é `false`.

## Eventos Publicados

- `backup.snapshot.created`: payload `SnapshotInfo`.
- `backup.snapshot.deleted`: payload `SnapshotInfo`.

## Validação Offline

```bash
go test -race -v ./infra/backup/...
```
