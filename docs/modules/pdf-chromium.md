# Módulo `pdf/renderer/chromium`

O módulo `github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium` implementa a interface `pdf.Renderer` executando binários headless locais em servidores Linux (**Chromium**, **Google Chrome Headless**, **Playwright CLI** e **Puppeteer CLI**), usando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/pdf`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium`
- **Go:** `1.27+`
- **Dependências Go:** `github.com/promovaweb/go-sdk/infra/pdf` + stdlib pura.
- **Dependências de sistema:** `chromium` (`apt` / `apk` / `brew`), `playwright` (`npx playwright install --with-deps chromium`) ou `puppeteer` / `node`.

---

## API Principal

- **Engines (`Engine`):**
  - `EngineChromium` (`"chromium"`): auto-detecta `chromium`, `chromium-browser`, `google-chrome` ou `google-chrome-stable`.
  - `EnginePlaywright` (`"playwright"`): auto-detecta `playwright` ou `npx`.
  - `EnginePuppeteer` (`"puppeteer"`): auto-detecta `puppeteer` ou `node`.
- **Execução segura (`CommandRunner`):**
  - `ExecRunner`: executa binários diretamente via `exec.CommandContext` sem `sh -c`.
  - `FakeRunner`: implementação thread-safe para testes 100% offline.
- **Diagnóstico (`CheckDependencies(runner)`):**
  - Retorna `[]DependencyStatus` com `Found`, `ResolvedPath` e `InstallHints` para `apt`, `apk`, `brew` e `npx`.
- **Renderer (`New(cfg) (*Renderer, error)`):**
  - `RenderPDF(ctx, pdf.HTMLInput, pdf.PDFOptions) ([]byte, error)` — grava HTML temporário (quando `input.HTML != ""`), executa o binário headless com `--print-to-pdf=...` e remove arquivos temporários via `defer os.RemoveAll`.
  - `RenderScreenshot(ctx, pdf.HTMLInput, pdf.ScreenshotOptions) ([]byte, error)` — captura tela com `--screenshot=...` e `--window-size=...` (ou flags equivalentes do Playwright/Puppeteer).

---

## Testes Offline

```bash
cd infra/pdf/renderer/chromium && go vet ./... && go test -race -v ./...
```
