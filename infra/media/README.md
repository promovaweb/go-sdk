# `infra/media`: Processamento de Imagens, Vídeo e Áudio

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/media.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/media)

O pacote `media` reúne utilitários de inspeção de arquivos, sanitização de nomes, manipulação pura de imagens em Go (`Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal`, `Overlay`) e wrappers seguros para `ffmpeg`, `ffprobe` e ImageMagick através da interface `CommandRunner`.

## Visão Geral e Casos de Uso

Aplicações modernas frequentemente recebem uploads de fotos, vídeos curtos e áudios que precisam ser validados, redimensionados, convertidos e preparados para entrega em CDN ou transcrição.

O `infra/media` oferece:

- **Processamento de imagens em Go puro:** redimensionamento, corte, rotação, espelhamento, marca d'água e codificação PNG/JPEG sem dependências externas obrigatórias.
- **Inspeção e sanitização de uploads:** detecção básica de tipo/metadados via `Inspect` e limpeza de nomes de arquivo via `SanitizeFilename` para evitar path traversal e caracteres inválidos.
- **Wrappers para mídia pesada:** `VideoProcessor`, `AudioProcessor` e `ImageMagickProcessor` executados via `CommandRunner`, permitindo testar toda a lógica offline com `FakeRunner`.
- **Diagnóstico de ambiente:** `CheckDependencies` informa quais binários externos estão instalados e traz instruções de instalação (`InstallHints`) para Linux e macOS.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/media`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas Go:** nenhuma (apenas biblioteca padrão do Go).
- **Binários opcionais para vídeo/áudio/ImageMagick:**

```bash
# Debian / Ubuntu
sudo apt-get update && sudo apt-get install -y ffmpeg imagemagick

# Alpine Linux
apk add --no-cache ffmpeg imagemagick

# macOS (Homebrew)
brew install ffmpeg imagemagick
```

---

## Arquitetura e Segurança

- **Execução sem shell:** `ExecRunner` invoca binários diretamente via `exec.CommandContext` com lista de argumentos separada, eliminando riscos de injeção de comandos por shell.
- **Sanitização de nomes:** `SanitizeFilename` remove sequências de diretório, barras e caracteres problemáticos antes de gravar uploads em disco ou object storage.
- **Testabilidade total:** `FakeRunner` implementa `CommandRunner`, registra cada invocação em `Calls()` (`[]RecordedCommand`) e permite validar fluxos de `VideoProcessor`, `AudioProcessor` e `ImageMagickProcessor` sem `ffmpeg` instalado.
- **Verificação proativa:** `CheckDependencies` pode ser integrado a comandos de `doctor` ou startup de workers para falhar cedo com dicas claras de instalação.

---

## Exemplos de Uso

### 1. Setup Básico: Inspeção, Redimensionamento e Codificação de Imagem

```go
package main

import (
	"bytes"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/media"
)

func main() {
	// raw contém os bytes de uma imagem PNG ou JPEG válida.
	var raw []byte
	info, err := media.Inspect(raw)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Arquivo detectado: %s (%d bytes)\n", info.MIMEType, info.Size)

	img, _, err := media.DecodeImage(bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}

	thumb, err := media.Thumbnail(img, 256)
	if err != nil {
		panic(err)
	}

	out, err := media.EncodeJPEG(thumb, 85)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Thumbnail gerada: %d bytes\n", len(out))
}
```

### 2. Uso Avançado: Processamento de Vídeo e Áudio com `FakeRunner` em Testes

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/media"
)

func main() {
	runner := &media.FakeRunner{}
	video := media.NewVideoProcessor(runner)

	ctx := context.Background()
	err := video.Trim(ctx, "entrada.mp4", "corte.mp4", 5*time.Second, 30*time.Second)
	if err != nil {
		panic(err)
	}

	err = video.ExtractFrame(ctx, "corte.mp4", "capa.jpg", 2*time.Second)
	if err != nil {
		panic(err)
	}

	for _, call := range runner.Calls() {
		fmt.Printf("Comando: %s %v\n", call.Name, call.Args)
	}
}
```

### 3. Integração com `infra/tempdir` para Pipeline Temporário de Áudio

```go
package main

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/promovaweb/go-sdk/infra/media"
	"github.com/promovaweb/go-sdk/infra/tempdir"
)

func prepararAudio(ctx context.Context, inputPath string) error {
	statuses := media.CheckDependencies(exec.LookPath)
	for _, st := range statuses {
		if !st.Available {
			fmt.Printf("Aviso: %s ausente\n", st.Name)
		}
	}

	mgr, err := tempdir.NewManager()
	if err != nil {
		return err
	}
	scope, err := mgr.NewScope(ctx, tempdir.WithLabel("media-audio"))
	if err != nil {
		return err
	}
	defer scope.Close()

	outPath, err := scope.Path("normalizado.wav")
	if err != nil {
		return err
	}

	audio := media.NewAudioProcessor(media.ExecRunner{})
	return audio.Normalize(ctx, inputPath, outPath)
}
```

---

## Referência Completa da API

### Dependências e Diagnóstico

- `InstallHints`
- `DependencyStatus`
- `CheckDependencies(lookPath func(string) (string, error)) []DependencyStatus`

### Inspeção e Sanitização

- `FileInfo`
- `Inspect(data []byte) (FileInfo, error)`
- `SanitizeFilename(name string) string`

### Imagens em Go Puro

- `Position`
- `DecodeImage(r io.Reader) (image.Image, string, error)`
- `EncodePNG(img image.Image) ([]byte, error)`
- `EncodeJPEG(img image.Image, quality int) ([]byte, error)`
- `Resize(img image.Image, w, h int) (image.Image, error)`
- `Fit(img image.Image, maxW, maxH int) (image.Image, error)`
- `Thumbnail(img image.Image, size int) (image.Image, error)`
- `Crop(img image.Image, rect image.Rectangle) (image.Image, error)`
- `Rotate90(img image.Image) (image.Image, error)`
- `FlipHorizontal(img image.Image) (image.Image, error)`
- `Overlay(base, watermark image.Image, pos Position) (image.Image, error)`

### Processadores Externos e Runners

- `CommandRunner` (interface)
- `ExecRunner` com `Run(ctx context.Context, name string, args ...string) ([]byte, error)`
- `RecordedCommand`
- `FakeRunner` com `Run(...)` e `Calls() []RecordedCommand`
- `MediaMetadata`, `TranscodeOptions`, `AudioConvertOptions`, `ImageConvertOptions`
- `VideoProcessor` (`NewVideoProcessor`): `Probe`, `Trim`, `ExtractFrame`, `Transcode`, `ExtractAudio`
- `AudioProcessor` (`NewAudioProcessor`): `Probe`, `Trim`, `Convert`, `Normalize`
- `ImageMagickProcessor` (`NewImageMagickProcessor`): `Convert`

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/media && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
