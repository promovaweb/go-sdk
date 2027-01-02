# `infra/updater`: Auto-Update Seguro e Assinado para Binários Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/updater.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/updater)

O pacote `updater` (`github.com/promovaweb/go-sdk/infra/updater`) entrega atualização automática segura, verificada e com rollback para CLIs, TUIs, agentes e servidores Go self-hosted, construído **100% sobre a biblioteca padrão do Go** (`go 1.27`, zero dependências externas e zero `replace`).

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Características

```bash
go get github.com/promovaweb/go-sdk/infra/updater
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/updater`
- **Pacote Go:** `updater`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (100% biblioteca padrão do Go).
- **CGO:** não necessário.
- **Concorrência:** `Updater` é imutável após `New` e seguro para uso concorrente sob `-race`.

---

## O Que o Pacote Resolve

Distribuir binários Go diretamente para máquinas de usuários e servidores exige três garantias fundamentais:

1. **Descoberta confiável da versão mais recente:** suporta tanto a API de releases do GitHub (`GitHubReleaseSource`) quanto um `manifest.json` próprio hospedado em CDN ou R2 (`ManifestSource`).
2. **Verificação criptográfica *fail-closed*:** nenhum byte substitui o binário instalado sem validação obrigatória de `SHA-256` em tempo constante (`crypto/subtle`) e verificação opcional ou obrigatória de assinatura digital `Ed25519` (`crypto/ed25519`).
3. **Substituição atômica com rollback:** o download acontece para um arquivo temporário no mesmo diretório do binário alvo (mesmo filesystem). Antes da troca, o executável atual é movido para `<alvo>.old`. Se a substituição falhar, o backup é restaurado automaticamente.

---

## Comparação SemVer em Stdlib Pura

O módulo traz um parser e comparador completo seguindo a especificação SemVer 2.0.0:

- Aceita prefixo opcional `v` ou `V` (`v1.2.3`, `1.2.3`).
- Ignora metadados de build (`+build.42`) na ordenação.
- Trata prereleases corretamente (`2.0.0-alpha.1 < 2.0.0-alpha.2 < 2.0.0-alpha.10 < 2.0.0-beta.1 < 2.0.0`).
- Compara identificadores numéricos numericamente e alfanuméricos lexicograficamente.

```go
cmp, err := updater.CompareSemver("v1.2.0-beta.1", "v1.2.0")
// cmp == -1, err == nil
```

---

## Exemplos de Uso

### 1. Verificar e Atualizar via GitHub Releases

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/updater"
)

func main() {
	src := &updater.GitHubReleaseSource{
		Owner:   "promovaweb",
		Repo:    "meu-cli",
		Channel: updater.ChannelStable,
	}

	u := updater.New(src)
	check, err := u.CheckUpdate(context.Background(), "v1.0.0")
	if err != nil {
		log.Fatal(err)
	}
	if !check.UpdateAvailable {
		fmt.Println("Você já está na versão mais recente:", check.CurrentVersion)
		return
	}

	execPath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	res, err := u.Apply(context.Background(), check.Release, updater.ApplyOptions{
		TargetPath: execPath,
		OnProgress: func(downloaded, total int64) {
			fmt.Printf("Baixados %d / %d bytes\n", downloaded, total)
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Atualizado para %s (backup em %s)\n", res.NewVersion, res.BackupPath)
}
```

### 2. Atualizar via `ManifestSource` com Assinatura Ed25519

Para distribuição via CDN, S3 ou Cloudflare R2, publique um `manifest.json`:

```json
{
  "version": "v2.1.0",
  "channel": "stable",
  "release_notes": "Correções de estabilidade e desempenho.",
  "platforms": {
    "linux/amd64": {
      "asset_name": "app-linux-amd64",
      "url": "https://downloads.exemplo.com/v2.1.0/app-linux-amd64",
      "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "signature_hex": "0123456789abcdef..."
    }
  }
}
```

No cliente, informe a chave pública Ed25519 embutida no binário via `WithPublicKey`:

```go
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/updater"
)

func main() {
	pubBytes, err := hex.DecodeString("SUA_CHAVE_PUBLICA_ED25519_HEX_32_BYTES")
	if err != nil {
		log.Fatal(err)
	}

	src := &updater.ManifestSource{
		URL: "https://downloads.exemplo.com/manifest.json",
	}

	u := updater.New(src, updater.WithPublicKey(ed25519.PublicKey(pubBytes)))

	check, err := u.CheckUpdate(context.Background(), "v2.0.0")
	if err != nil {
		log.Fatal(err)
	}
	if !check.UpdateAvailable {
		return
	}

	execPath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}

	res, err := u.Apply(context.Background(), check.Release, updater.ApplyOptions{
		TargetPath: execPath,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Binário assinado verificado (%v) e instalado: %s\n", res.SignatureVerified, res.NewVersion)
}
```

### 3. Validação em `DryRun` (Sem Alterar o Binário)

O modo `DryRun` baixa o artefato, valida `SHA-256` e `Ed25519`, preenche `ApplyResult` e remove o arquivo temporário sem tocar no executável instalado:

```go
res, err := u.Apply(ctx, check.Release, updater.ApplyOptions{
	TargetPath: execPath,
	DryRun:     true,
})
if err != nil {
	log.Fatal(err)
}
fmt.Printf("Dry-run OK: %s (%d bytes, assinatura=%v)\n", res.NewVersion, res.BytesDownloaded, res.SignatureVerified)
```

---

## Segurança: SHA-256 e Ed25519

- **SHA-256 obrigatório (`fail-closed`):** se `ReleaseInfo.SHA256` estiver vazio, `Apply` retorna `ErrMissingChecksum` imediatamente antes de abrir conexão de download.
- **Comparação em tempo constante:** o hash calculado durante o streaming é comparado ao esperado usando `crypto/subtle.ConstantTimeCompare`. Em caso de divergência, o arquivo temporário é removido e `ErrChecksumMismatch` é retornado.
- **Assinatura Ed25519:** quando `WithPublicKey(pub)` é usado, a verificação torna-se obrigatória. O pacote valida a assinatura hexadecimal de 64 bytes sobre o conteúdo completo do binário baixado (`ed25519.Verify`). Assinatura ausente, malformada ou inválida retorna `ErrInvalidSignature`.
- **Backup e Rollback:** a troca acontece com `os.Rename` no mesmo diretório do arquivo alvo. Se a renomeação final falhar, o arquivo `.old` volta para o caminho original automaticamente.

---

## Testes 100% Offline

A suíte de testes utiliza `httptest.NewServer` e `t.TempDir()`, sem depender de rede ou de APIs reais:

```bash
cd infra/updater
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Erros Sentinela

| Erro | Quando Ocorre |
| --- | --- |
| `ErrInvalidSemver` | Versão não segue `MAJOR.MINOR.PATCH[-pre][+build]`. |
| `ErrNoReleaseFound` | Nenhuma release elegível para o canal solicitado. |
| `ErrNoMatchingAsset` | Nenhum artefato compatível com `GOOS`/`GOARCH`. |
| `ErrInvalidTargetPath` | `ApplyOptions.TargetPath` vazio. |
| `ErrMissingChecksum` | `ReleaseInfo.SHA256` vazio (*fail-closed*). |
| `ErrChecksumMismatch` | Hash SHA-256 calculado difere do esperado. |
| `ErrMissingPublicKey` | Assinatura exigida sem chave pública Ed25519 configurada. |
| `ErrInvalidSignature` | Assinatura Ed25519 ausente, malformada ou inválida. |

---

## Licença

MIT License — © Promovaweb.
