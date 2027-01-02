# `infra/backup`: Snapshots, Criptografia AES-256-GCM, Retenção GFS e Restore Automático

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/backup.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/backup)

O pacote `backup` (`github.com/promovaweb/go-sdk/infra/backup`) implementa criação de snapshots determinísticos em `.tar.gz`, manifesto interno `manifest.json` com checksums SHA-256, criptografia opcional **AES-256-GCM** em repouso, verificação não destrutiva, política de retenção **GFS** (Grandfather-Father-Son) e restauração atômica com proteção contra *zip-slip* / *path traversal* sobre `infra/storage`.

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
go get github.com/promovaweb/go-sdk/infra/backup
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/backup`
- **Pacote Go:** `backup`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk`:
  - `github.com/promovaweb/go-sdk/core/tenant v0.39.0`
  - `github.com/promovaweb/go-sdk/infra/storage v0.39.0`
  - `github.com/promovaweb/go-sdk/runtime/events v0.39.0`
- Zero dependências externas, zero CGO e 100% biblioteca padrão Go.

---

## Arquitetura e Principais Recursos

1. **Fontes Plugáveis (`Source`):**
   - `DirSource`: percorre um diretório local recursivamente, suporta `Prefix` interno no arquivo e exclusões por glob/prefixo (`Exclude`).
   - `BytesSource`: empacota um slice de bytes em memória como uma entrada única.
   - `ReaderSource`: consome qualquer `io.Reader` diretamente para dentro do snapshot.
   - `SQLDumpSource`: executa um callback `func(ctx context.Context, w io.Writer) error` ideal para dumps SQL ou snapshots SQLite.
2. **Empacotamento Determinístico com Manifesto SHA-256:**
   - Gera `.tar.gz` com entradas ordenadas por caminho, timestamps normalizados em UTC e `manifest.json` interno contendo `version`, `snapshot_id`, `name`, `tenant_id`, `created_at`, `encrypted`, `items` (`path`, `size`, `sha256`) e `archive_sha256`.
3. **Criptografia Opcional AES-256-GCM em Repouso:**
   - Ativada por `WithEncryptionKey(key)` com chave de exatamente 32 bytes.
   - Formato binário autenticado: cabeçalho mágico `PWSDKBAK`, byte de versão `1`, nonce aleatório de 12 bytes e payload cifrado com tag GCM.
   - A chave é copiada defensivamente na construção do `Service` e **nunca** é exposta em logs ou mensagens de erro.
4. **Isolamento Multi-Tenant *Fail-Closed* e Eventos:**
   - Todas as operações (`CreateSnapshot`, `ListSnapshots`, `Verify`, `Restore`, `ApplyRetention`) exigem tenant válido via `tenant.Require(ctx)`.
   - Quando `WithEventBus(bus)` é configurado, o serviço publica `backup.snapshot.created` e `backup.snapshot.deleted`.
5. **Retenção GFS (`ApplyRetention`):**
   - Mantém os snapshots mais recentes de cada dia (`KeepDaily`), semana ISO (`KeepWeekly`) e mês (`KeepMonthly`), removendo os excedentes no `storage.Store`.
6. **Verificação e Restore Seguro (`Verify` e `Restore`):**
   - `Verify` baixa, descriptografa (quando aplicável) e confere todos os SHA-256 sem escrever nada em disco.
   - `Restore` valida cada caminho contra *zip-slip* / *path traversal*, rejeita symlinks e hardlinks (`tar.TypeSymlink`, `tar.TypeLink`), suporta `DryRun` e extrai atomicamente via diretório temporário.

---

## Contrato de Segurança

| Controle | Comportamento |
| --- | --- |
| AES-256-GCM | Chave obrigatória de 32 bytes (`ErrInvalidKey`). Nonce aleatório por snapshot via `crypto/rand`. |
| Proteção da chave | Cópia defensiva (`bytes.Clone`). Erros retornam sentinels (`ErrDecryptionFailed`, `ErrInvalidKey`) sem incluir bytes da chave. |
| Anti *path traversal* | Rejeita `..`, caminhos absolutos (`/`), barras invertidas (`\`), bytes nulos e links simbólicos/hardlinks (`ErrPathTraversal`). |
| Restore atômico | Extrai para `.backup-restore-*` no diretório pai e faz `os.Rename` somente após gravar todos os arquivos. |
| Sobrescrita segura | Se `targetDir` existir e `Overwrite: false`, retorna `ErrTargetExists` antes de modificar o disco. |
| Multi-tenant | Prefixo `<prefix>/<tenantID>/` e validação `tenant.Require(ctx)` em todas as operações. |

---

## Exemplos de Uso

### 1. Snapshot completo com criptografia AES-256-GCM e eventos

```go
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/backup"
	"github.com/promovaweb/go-sdk/infra/storage"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "empresa-a")
	store := storage.NewMemoryStore()
	bus := events.NewBus()
	defer bus.Close()

	key := make([]byte, backup.EncryptionKeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		panic(err)
	}

	svc, err := backup.NewService(
		store,
		backup.WithEncryptionKey(key),
		backup.WithEventBus(bus),
		backup.WithPrefix("backups-prod"),
	)
	if err != nil {
		panic(err)
	}

	snap, err := svc.CreateSnapshot(
		ctx,
		"diario",
		backup.DirSource{Dir: "./configs", Prefix: "etc", Exclude: []string{"*.tmp", "cache/"}},
		backup.ReaderSource{Path: "notas/versao.txt", Reader: strings.NewReader("v1.0.0")},
		backup.SQLDumpSource{
			Path: "db/dump.sql",
			Dump: func(_ context.Context, w io.Writer) error {
				_, err := w.Write([]byte("CREATE TABLE users (id INT PRIMARY KEY);\n"))
				return err
			},
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Snapshot criado: %s (%d itens, criptografado=%v)\n", snap.ID, snap.ItemCount, snap.Encrypted)
}
```

### 2. Verificação não destrutiva e Restore com DryRun

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/backup"
)

func verificarERestaurar(ctx context.Context, svc *backup.Service, snapshotID, destino string) error {
	vr, err := svc.Verify(ctx, snapshotID)
	if err != nil || !vr.Valid {
		return fmt.Errorf("snapshot inválido: %w", err)
	}
	fmt.Printf("Integridade OK: %d arquivos, %d bytes\n", vr.ItemCount, vr.TotalBytes)

	dry, err := svc.Restore(ctx, snapshotID, destino, backup.RestoreOptions{DryRun: true})
	if err != nil {
		return err
	}
	fmt.Printf("DryRun validado: %d arquivos seriam restaurados\n", dry.FilesRestored)

	res, err := svc.Restore(ctx, snapshotID, destino, backup.RestoreOptions{Overwrite: true})
	if err != nil {
		return err
	}
	fmt.Printf("Restauração concluída em %s (%d arquivos)\n", res.TargetDir, res.FilesRestored)
	return nil
}
```

### 3. Política de retenção GFS (Grandfather-Father-Son)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/backup"
)

func aplicarRetencao(ctx context.Context, svc *backup.Service) error {
	res, err := svc.ApplyRetention(ctx, backup.RetentionPolicy{
		KeepDaily:   7,
		KeepWeekly:  4,
		KeepMonthly: 12,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Avaliados: %d | Mantidos: %d | Removidos: %d\n", res.Evaluated, len(res.Kept), len(res.Deleted))
	return nil
}
```

---

## Referência Rápida da API

| Símbolo | Descrição |
| --- | --- |
| `NewService(store, opts...)` | Cria um `*Service` sobre `storage.Store`. |
| `WithEncryptionKey(key)` | Ativa criptografia AES-256-GCM (32 bytes). |
| `WithEventBus(bus)` | Publica `backup.snapshot.created` e `backup.snapshot.deleted`. |
| `WithPrefix(prefix)` | Define o prefixo de armazenamento (padrão: `backups`). |
| `WithClock(fn)` | Injeta relógio determinístico para testes e retenção. |
| `CreateSnapshot(ctx, name, sources...)` | Coleta fontes, empacota, cifra (opcional) e salva no store. |
| `ListSnapshots(ctx)` | Lista snapshots do tenant ordenados do mais recente ao mais antigo. |
| `Verify(ctx, snapshotID)` | Valida descriptografia, manifesto e SHA-256 de todos os itens. |
| `Restore(ctx, snapshotID, targetDir, opts)` | Restaura atomicamente com proteção anti *path traversal*. |
| `ApplyRetention(ctx, policy)` | Executa retenção GFS e remove snapshots excedentes. |

---

## Erros Sentinelas

- `ErrNilStore`: `NewService` recebeu `storage.Store` nulo.
- `ErrInvalidKey`: chave de criptografia com tamanho diferente de 32 bytes.
- `ErrInvalidName`: nome de snapshot vazio ou com caracteres inseguros.
- `ErrNoSources`: `CreateSnapshot` chamado sem nenhuma fonte.
- `ErrSnapshotNotFound`: snapshot inexistente no tenant atual.
- `ErrCorruptedArchive`: arquivo `.tar.gz` inválido, sem `manifest.json` ou com divergência de SHA-256.
- `ErrDecryptionFailed`: falha de autenticação/descriptografia AES-256-GCM (chave errada ou adulteração).
- `ErrEncryptionKeyRequired`: tentativa de ler snapshot criptografado sem configurar chave.
- `ErrPathTraversal`: entrada maliciosa com `..`, caminho absoluto, backslash ou symlink/hardlink.
- `ErrTargetExists`: diretório de destino já existe e `Overwrite` é `false`.

---

## Testes Offline

Os testes do módulo não exigem rede, Docker nem serviços externos: utilizam `storage.MemoryStore` e `t.TempDir()`.

```bash
go test -race -v ./...
```

---

## Licença

Este projeto é distribuído sob a [Licença MIT](../../LICENSE).
