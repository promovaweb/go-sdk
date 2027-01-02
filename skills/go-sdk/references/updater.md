# Referência: `infra/updater` (Auto-Update Seguro e Assinado)

Use o módulo `github.com/promovaweb/go-sdk/infra/updater` (pacote `updater`) quando um CLI, TUI, agente ou servidor Go precisar se atualizar sozinho com segurança e sem dependências externas.

## Importação

```go
import "github.com/promovaweb/go-sdk/infra/updater"
```

- **Go:** `go 1.27`, 100% biblioteca padrão pura, zero `replace`, zero CGO.

## Componentes Principais

- **SemVer (`semver.go`):**
  - `ParseSemver(raw string) (Semver, error)`
  - `CompareSemver(a, b string) (int, error)`
  - Suporta prefixo `v`, prereleases e metadados de build.
- **Fontes (`source.go`):**
  - `ReleaseSource` interface (`Latest(ctx, channel) (ReleaseInfo, error)`).
  - `GitHubReleaseSource`: `Owner`, `Repo`, `BaseURL` (útil para testes offline), `Token`, `Channel` (`ChannelStable`/`ChannelPrerelease`), `GOOS`, `GOARCH`, `HTTPClient`, `AssetMatcher`. Lê `checksums.txt` se existir na release.
  - `ManifestSource`: `URL`, `GOOS`, `GOARCH`, `HTTPClient`, `Headers`. Lê `manifest.json` com `Platforms` (`goos/goarch`, `goos_goarch`, `goos-goarch`), `SHA256` e `SignatureHex`.
- **Atualizador (`updater.go`):**
  - `New(source ReleaseSource, opts ...Option) *Updater`
  - Opções: `WithPublicKey(ed25519.PublicKey)`, `WithRequireSignature(bool)`, `WithHTTPClient(*http.Client)`, `WithChannel(string)`.
  - `CheckUpdate(ctx, currentVersion string) (*UpdateCheck, error)`
  - `Apply(ctx, release ReleaseInfo, opts ApplyOptions) (ApplyResult, error)`

## Fluxo Mínimo

```go
src := &updater.GitHubReleaseSource{
	Owner:   "promovaweb",
	Repo:    "meu-app",
	Channel: updater.ChannelStable,
}

u := updater.New(src, updater.WithPublicKey(pubKey))
check, err := u.CheckUpdate(ctx, currentVersion)
if err != nil || !check.UpdateAvailable {
	return err
}

res, err := u.Apply(ctx, check.Release, updater.ApplyOptions{
	TargetPath: execPath,
	DryRun:     false,
	OnProgress: func(downloaded, total int64) {},
})
```

## Garantias de Segurança

- `SHA-256` é **obrigatório** (*fail-closed*): vazio retorna `ErrMissingChecksum`, divergente retorna `ErrChecksumMismatch` (comparação via `crypto/subtle.ConstantTimeCompare`).
- Quando `WithPublicKey` é passado, a assinatura **Ed25519** sobre os bytes do binário torna-se obrigatória (`ErrInvalidSignature` se ausente ou inválida).
- O arquivo temporário é criado no mesmo diretório de `TargetPath` para troca atômica via `os.Rename`.
- O binário anterior é preservado em `<TargetPath>.old` e restaurado automaticamente se a troca final falhar.

## Erros Sentinela

- `ErrInvalidSemver`
- `ErrNoReleaseFound`
- `ErrNoMatchingAsset`
- `ErrInvalidTargetPath`
- `ErrMissingChecksum`
- `ErrChecksumMismatch`
- `ErrMissingPublicKey`
- `ErrInvalidSignature`

## Validação Offline

```bash
cd infra/updater
GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
