# Usar `doctor`

O módulo `github.com/promovaweb/go-sdk/core/doctor` implementa um motor de diagnóstico de ambiente para CLIs, servidores e apps (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/doctor
```

## Tipos Principais

- `Status`: `StatusOK`, `StatusWarn`, `StatusFail`.
- `Result`: `Name`, `Status`, `Message`, `Hint`, `Duration`, `Details map[string]string`.
- `Check` / `CheckFunc` / `NamedCheck(name, fn)`.
- `Report`: `Status`, `Results`, `Passed`, `Warnings`, `Failed`, `Duration`, `Timestamp`, `OK() bool`, `ExitCode() int`, `JSON() ([]byte, error)`, `Text() string`.
- `Runner`: `NewRunner(WithParallel(bool), WithTimeout(time.Duration))`, `Register(checks...)`, `Run(ctx)`.

## Checks Embutidos

- `NewEnvCheck(name, vars...)`: valida variáveis não vazias sem vazar valores (`LookupEnv` injetável).
- `NewBinaryCheck(binary, hint)`: valida binário no PATH com dica de instalação (`LookPath` injetável).
- `NewDirWritableCheck(name, dir)`: valida existência e escrita no diretório.
- `NewHTTPCheck(name, url)`: valida endpoint HTTP (`Client` e `ExpectedStatus` configuráveis).

## Verificação

```bash
cd core/doctor && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
