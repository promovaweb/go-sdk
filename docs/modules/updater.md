# `infra/updater` — Auto-Update Seguro e Assinado de Binários Go

O módulo `github.com/promovaweb/go-sdk/infra/updater` (pacote `updater`) implementa atualização automática segura e *fail-closed* para binários Go (CLIs, TUIs, agentes e servidores self-hosted), sem nenhuma dependência externa além da biblioteca padrão do Go (`go 1.27`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/updater
```

## Recursos Principais

1. **Comparação SemVer 2.0.0 (`semver.go`):**
   - `ParseSemver(raw string) (Semver, error)` e `CompareSemver(a, b string) (int, error)`.
   - Suporta prefixo `v`/`V`, prereleases (`-alpha.1`, `-beta.2`) e metadados de build (`+build.1`).
2. **Fontes de Release (`source.go`):**
   - Interface `ReleaseSource` com `Latest(ctx context.Context, channel string) (ReleaseInfo, error)`.
   - `GitHubReleaseSource`: consulta `/repos/{owner}/{repo}/releases`, ignora drafts, filtra por canal (`stable` ou `prerelease`), seleciona o ativo para `GOOS`/`GOARCH` e lê `checksums.txt` automaticamente quando disponível.
   - `ManifestSource`: lê um `manifest.json` hospedado em CDN/R2 com metadados por plataforma (`linux/amd64`, `linux_amd64` ou `linux-amd64`), `SHA256` e `SignatureHex`.
3. **Verificação Criptográfica *Fail-Closed* (`updater.go`):**
   - `SHA-256` obrigatório em toda operação `Apply` (`ErrMissingChecksum`, `ErrChecksumMismatch`).
   - Comparação de hash em tempo constante com `crypto/subtle.ConstantTimeCompare`.
   - Assinatura `Ed25519` opcional ou obrigatória via `WithPublicKey(ed25519.PublicKey)` (`ErrInvalidSignature`, `ErrMissingPublicKey`).
4. **Download e Troca Atômica com Rollback:**
   - Cria arquivo temporário no mesmo diretório do executável alvo para garantir `os.Rename` atômico no mesmo filesystem.
   - Preserva as permissões do binário existente (ou `0o755` quando novo).
   - Move o binário atual para `<alvo>.old` e restaura automaticamente se a troca falhar.
   - Suporta `DryRun` e callback `OnProgress(downloaded, total int64)`.

## API Resumida

### Tipos Principais

- `ReleaseInfo`: `Version`, `Channel`, `AssetName`, `DownloadURL`, `SHA256`, `SignatureHex`, `ReleaseNotes`, `PublishedAt`.
- `UpdateCheck`: `CurrentVersion`, `LatestVersion`, `UpdateAvailable`, `Release`.
- `ApplyOptions`: `TargetPath`, `DryRun`, `OnProgress`.
- `ApplyResult`: `NewVersion`, `TargetPath`, `BackupPath`, `SHA256`, `BytesDownloaded`, `SignatureVerified`, `DryRun`.
- `Manifest` e `ManifestPlatform`: estrutura JSON para `ManifestSource`.

### Opções de `New(source, opts...)`

| Opção | Descrição |
| --- | --- |
| `WithPublicKey(pub ed25519.PublicKey)` | Define a chave pública Ed25519 e torna a verificação de assinatura obrigatória. |
| `WithRequireSignature(require bool)` | Exige assinatura mesmo antes de configurar a chave pública. |
| `WithHTTPClient(client *http.Client)` | Injeta cliente HTTP customizado (timeouts, proxy ou `httptest.Server`). |
| `WithChannel(channel string)` | Define o canal padrão (`ChannelStable` ou `ChannelPrerelease`). |

## Exemplo Completo

```go
src := &updater.ManifestSource{
	URL: "https://cdn.exemplo.com/releases/manifest.json",
}

u := updater.New(src, updater.WithPublicKey(pubKey))

check, err := u.CheckUpdate(ctx, "v1.4.0")
if err != nil {
	return err
}
if !check.UpdateAvailable {
	return nil
}

res, err := u.Apply(ctx, check.Release, updater.ApplyOptions{
	TargetPath: execPath,
	OnProgress: func(downloaded, total int64) {
		// Atualiza barra de progresso no terminal ou log.
	},
})
if err != nil {
	return err
}
fmt.Printf("Atualizado para %s (backup: %s)\n", res.NewVersion, res.BackupPath)
```

## Boas Práticas de Operação

- **Sempre assine releases em produção** com Ed25519 e embuta apenas a chave pública no binário.
- **Mantenha `checksums.txt` ou `manifest.json`** gerados no mesmo pipeline de build antes de publicar a release.
- **Use `DryRun: true`** em comandos de diagnóstico (`app update --check --dry-run`) para validar integridade antes da troca.
- **Configure timeouts no `http.Client`** para evitar que downloads travados bloqueiem o encerramento da CLI ou do serviço.

## Erros Sentinela

- `ErrInvalidSemver`
- `ErrNoReleaseFound`
- `ErrNoMatchingAsset`
- `ErrInvalidTargetPath`
- `ErrMissingChecksum`
- `ErrChecksumMismatch`
- `ErrMissingPublicKey`
- `ErrInvalidSignature`

## Testes e Validação

Todos os testes rodam 100% offline com `httptest.NewServer` e `t.TempDir()`:

```bash
cd infra/updater
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
