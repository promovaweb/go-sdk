# `infra/media`: Inspeção, Edição de Imagens e Processamento de Vídeo/Áudio

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/media.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/media)

O pacote `media` oferece um conjunto de utilitários em Go puro (biblioteca padrão, zero dependências no `go.mod`) organizado em três camadas: inspeção e edição nativa de imagens em memória, processamento avançado de vídeo/áudio/imagens via binários do servidor e verificação de dependências instaladas no ambiente.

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
- **Dependências Go:** nenhuma (apenas biblioteca padrão).

### Dependências de Servidor (Apenas Camada 2)

| Ferramenta | Debian / Ubuntu (`apt`) | Alpine (`apk`) | macOS (`brew`) |
| --- | --- | --- | --- |
| `ffmpeg` / `ffprobe` | `sudo apt-get install -y ffmpeg` | `apk add --no-cache ffmpeg` | `brew install ffmpeg` |
| `magick` | `sudo apt-get install -y imagemagick` | `apk add --no-cache imagemagick` | `brew install imagemagick` |

---

## Arquitetura e Segurança

- **Detecção por *magic bytes*:** `Inspect` valida o conteúdo real (PNG, JPEG, WebP, GIF, SVG, PDF, MP3, WAV, MP4), não confiando apenas na extensão do arquivo.
- **Sanitização de nomes:** `SanitizeFilename` remove caminhos de diretório, bytes nulos e caracteres inseguros.
- **Execução segura sem shell:** `VideoProcessor`, `AudioProcessor` e `ImageMagickProcessor` executam binários diretamente via `CommandRunner`.
- **Diagnóstico integrado:** `CheckDependencies(lookPath)` reporta disponibilidade e dicas de instalação (`apt`, `apk`, `brew`).

---

## Exemplos de Uso

### 1. Camada Nativa + Diagnóstico + Extração de Frame

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/media"
)

func main() {
	safeName := media.SanitizeFilename("../../Foto Final (1).png")
	fmt.Println("Nome seguro:", safeName)

	for _, dep := range media.CheckDependencies(nil) {
		fmt.Printf("%s instalado=%v path=%s\n", dep.Name, dep.Installed, dep.Path)
	}

	vp := media.NewVideoProcessor(nil)
	_ = vp.ExtractFrame(context.Background(), "video.mp4", "capa.jpg", 3*time.Second)
}
```

### 2. Testes Offline com `FakeRunner`

```go
runner := &media.FakeRunner{}
vp := media.NewVideoProcessor(runner)
_ = vp.Trim(context.Background(), "in.mp4", "out.mp4", 0, 5*time.Second)
```

---

## Referência Completa da API

- **Camada 1 (Go nativo):** `Inspect(data)`, `SanitizeFilename(name)`, `DecodeImage`, `EncodePNG`, `EncodeJPEG`, `Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal`, `Overlay`.
- **Camada 2 (CLI):** `VideoProcessor` (`Probe`, `Trim`, `ExtractFrame`, `Transcode`, `ExtractAudio`), `AudioProcessor` (`Probe`, `Trim`, `Convert`, `Normalize`), `ImageMagickProcessor` (`Convert`).
- **Camada 3 (Diagnóstico):** `CheckDependencies(lookPath)`, `ExecRunner`, `FakeRunner`, `ErrBinaryNotFound`.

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
