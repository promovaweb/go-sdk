# `infra/backup` — Snapshots, Criptografia AES-256-GCM, Retenção GFS e Restore

O módulo `github.com/promovaweb/go-sdk/infra/backup` (pacote `backup`) oferece backups determinísticos em `.tar.gz` sobre `infra/storage`, com isolamento multi-tenant *fail-closed* via `core/tenant` e eventos de ciclo de vida via `runtime/events`.

## Visão Geral

- **Zero dependências externas / zero CGO**: apenas biblioteca padrão Go e módulos internos do `go-sdk`.
- **Fontes plugáveis**: `DirSource`, `BytesSource`, `ReaderSource` e `SQLDumpSource`.
- **Integridade garantida**: manifesto interno `manifest.json` com SHA-256 por arquivo e digest consolidado `archive_sha256`.
- **Criptografia opcional**: AES-256-GCM com nonce aleatório de 12 bytes e chave de 32 bytes que nunca aparece em logs ou erros.
- **Retenção GFS**: `ApplyRetention(ctx, RetentionPolicy{KeepDaily, KeepWeekly, KeepMonthly})`.
- **Restore atômico**: validação anti *zip-slip* / *path traversal*, suporte a `DryRun`, controle de `Overwrite` e extração via diretório temporário + `os.Rename`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/backup
```

## Configuração do Serviço

```go
svc, err := backup.NewService(
	store,
	backup.WithEncryptionKey(key32),
	backup.WithEventBus(bus),
	backup.WithPrefix("backups"),
	backup.WithClock(time.Now),
)
```

| Opção | Efeito |
| --- | --- |
| `WithEncryptionKey([]byte)` | Ativa AES-256-GCM com chave de exatamente 32 bytes. |
| `WithEventBus(*events.Bus)` | Publica `backup.snapshot.created` e `backup.snapshot.deleted`. |
| `WithPrefix(string)` | Define o prefixo no `storage.Store` (padrão `backups`). |
| `WithClock(func() time.Time)` | Substitui o relógio UTC usado em IDs e buckets GFS. |

## Fontes de Backup (`Source`)

Toda fonte implementa `Collect(ctx context.Context) ([]Entry, error)`:

- `DirSource{Dir, Prefix, Exclude}`: percorre o diretório recursivamente, ignora arquivos que casam com `Exclude` (glob ou prefixo terminado em `/`) e normaliza os caminhos com `/`.
- `BytesSource{Path, Data, ModTime, Mode}`: empacota dados em memória com cópia defensiva.
- `ReaderSource{Path, Reader, ModTime, Mode}`: lê um `io.Reader` para dentro do arquivo.
- `SQLDumpSource{Path, Dump, ModTime, Mode}`: chama `Dump(ctx, w)` para capturar dumps SQL ou snapshots SQLite.

## Fluxo de Snapshot, Verificação e Restore

1. **`CreateSnapshot(ctx, name, sources...)`**:
   - Valida o tenant via `tenant.Require(ctx)`.
   - Ordena as entradas por `Path` para gerar um `.tar.gz` determinístico.
   - Calcula SHA-256 de cada arquivo e monta `manifest.json`.
   - Se houver chave configurada, cifra com AES-256-GCM (`.tar.gz.enc`).
   - Grava em `<prefix>/<tenantID>/<snapshotID>.tar.gz[.enc]` e publica `backup.snapshot.created`.
2. **`Verify(ctx, snapshotID)`**:
   - Baixa o objeto, descriptografa (se aplicável) e verifica cada `ManifestItem` (existência, tamanho e SHA-256).
   - Nunca escreve arquivos em disco.
3. **`Restore(ctx, snapshotID, targetDir, RestoreOptions{DryRun, Overwrite})`**:
   - Rejeita `..`, caminhos absolutos, barras invertidas, bytes nulos, symlinks e hardlinks.
   - Em `DryRun: true`, valida o pacote e retorna a lista de caminhos sem criar `targetDir`.
   - Em execução real, extrai em `.backup-restore-*` no diretório pai e move atomicamente para `targetDir`.

## Retenção GFS (`ApplyRetention`)

A política `RetentionPolicy` avalia os snapshots do tenant do mais recente ao mais antigo, mantendo o mais novo de cada bucket:

- `KeepDaily`: dias UTC distintos (`2006-01-02`).
- `KeepWeekly`: semanas ISO distintas (`YYYY-Www`).
- `KeepMonthly`: meses UTC distintos (`2006-01`).

Snapshots fora de todos os buckets são removidos do `storage.Store` e geram o evento `backup.snapshot.deleted`.

## Segurança

- A chave AES-256-GCM nunca é formatada em erros nem logs.
- Chave incorreta ou payload adulterado retorna `ErrDecryptionFailed`.
- Snapshot criptografado lido sem chave retorna `ErrEncryptionKeyRequired`.
- Corrupção de `.tar.gz` ou divergência de SHA-256 retorna `ErrCorruptedArchive`.
- Tentativa de *zip-slip* retorna `ErrPathTraversal`.

## Testes

```bash
go test -race -v ./infra/backup/...
```

Os testes cobrem snapshot com e sem AES-256-GCM, chave incorreta, detecção de corrupção, anti *path traversal*, `DryRun`, `Overwrite`, retenção GFS, eventos `runtime/events`, isolamento *fail-closed* e concorrência sob `-race`.
