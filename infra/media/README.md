# `media`: Inspeção, Edição de Imagens e Processamento de Vídeo/Áudio

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/media.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/media)

O pacote `media` oferece um conjunto de utilitários em Go puro (biblioteca padrão, zero dependências no `go.mod`) organizado em três camadas: inspeção e edição nativa de imagens em memória, processamento avançado de vídeo/áudio/imagens via binários do servidor e verificação de dependências instaladas no ambiente.

---

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/media
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/media`
- **Versão mínima do Go:** `go 1.27`
- **Dependências Go:** nenhuma (apenas biblioteca padrão).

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

## O que roda em Go nativo vs. Dependências do Servidor

### Camada 1 — Go nativo (zero dependências no servidor)

Funciona em qualquer ambiente, container `scratch` ou distroless, sem instalar nenhum binário externo:

- `Inspect(data []byte) (FileInfo, error)`: detecção segura por *magic bytes* (PNG, JPEG, WebP, GIF, SVG, PDF, MP3, WAV, MP4), tamanho, hash `SHA-256` em hexadecimal e dimensões (`Width`, `Height`) para PNG, JPEG e GIF.
- `SanitizeFilename(name string) string`: remove caminhos de diretório, bytes nulos e caracteres inseguros.
- Edição de imagens em memória sobre `image`, `image/png`, `image/jpeg` e `image/draw`: `DecodeImage`, `EncodePNG`, `EncodeJPEG`, `Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal` e `Overlay`.

### Camada 2 — Binários externos no servidor (`ffmpeg`, `ffprobe`, `magick`)

Exigem que as ferramentas correspondentes estejam instaladas no `PATH` do servidor:

- **`ffmpeg`** e **`ffprobe`**: usados por `VideoProcessor` (`Probe`, `Trim`, `ExtractFrame`, `Transcode`, `ExtractAudio`) e `AudioProcessor` (`Probe`, `Trim`, `Convert`, `Normalize`).
- **`magick`** (ImageMagick): usado por `ImageMagickProcessor` (`Convert` para WebP, AVIF e rasterização de PDF/SVG).

Comandos de instalação no servidor:

- **Debian / Ubuntu (`apt`)**:
  ```bash
  sudo apt-get update && sudo apt-get install -y ffmpeg imagemagick
  ```
- **Alpine / Docker (`apk`)**:
  ```bash
  apk add --no-cache ffmpeg imagemagick
  ```
- **macOS (`brew`)**:
  ```bash
  brew install ffmpeg imagemagick
  ```

### Camada 3 — Verificação de dependências

`CheckDependencies(lookPath)` verifica `ffmpeg`, `ffprobe` e `magick`, retornando `Installed`, `Path` e `InstallHints` (`DebianUbuntu`, `Alpine`, `MacOS`). Quando um binário não está presente durante a execução via `ExecRunner`, o erro retornado envolve `ErrBinaryNotFound`.

---

## Exemplo Rápido

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/media"
)

func main() {
	// Camada 1: Go nativo (zero dependências no servidor)
	safeName := media.SanitizeFilename("../../Foto Final (1).png")
	fmt.Println("Nome seguro:", safeName)

	// Camada 3: Diagnóstico de dependências no servidor
	for _, dep := range media.CheckDependencies(nil) {
		fmt.Printf("%s instalado=%v path=%s\n", dep.Name, dep.Installed, dep.Path)
	}

	// Camada 2: Processamento de vídeo via ffmpeg/ffprobe
	vp := media.NewVideoProcessor(nil) // usa ExecRunner por padrão
	_ = vp.ExtractFrame(context.Background(), "video.mp4", "capa.jpg", 3*time.Second)
}
```

---

## Testes Offline com `FakeRunner`

Os processadores aceitam qualquer implementação de `CommandRunner`. Em testes automatizados, injete `&media.FakeRunner{}` para validar os argumentos enviados ao `ffmpeg`, `ffprobe` e `magick` sem depender de binários instalados na máquina de CI.

---

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

