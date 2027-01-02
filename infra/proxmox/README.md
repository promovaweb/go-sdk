# `infra/proxmox`: Cliente REST da API do Proxmox VE em Go (Stdlib Pura)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/proxmox.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/proxmox)

O pacote `proxmox` (`github.com/promovaweb/go-sdk/infra/proxmox`) implementa um cliente REST completo, seguro e *thread-safe* para a API `/api2/json` do **Proxmox Virtual Environment (Proxmox VE)** usando 100% da biblioteca padrão do Go (`go 1.27`), sem nenhuma dependência externa e sem CGO.

---

## Visão Geral

Projetado para automação de infraestrutura, provedores de VPS, controladores de laboratório, agentes operacionais e CLIs de provisionamento, o módulo cobre inspeção de cluster e nós, acompanhamento de tarefas assíncronas (`UPID`), ciclo de vida de máquinas virtuais QEMU (incluindo clonagem, redimensionamento de disco e Cloud-Init), contêineres LXC, snapshots, backups `vzdump`, storages e regras de firewall.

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
go get github.com/promovaweb/go-sdk/infra/proxmox
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/proxmox`
- **Pacote Go:** `proxmox`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** zero. Construído exclusivamente sobre pacotes nativos (`context`, `crypto/tls`, `encoding/json`, `errors`, `fmt`, `io`, `net/http`, `net/url`, `sort`, `strconv`, `strings`, `time`).
- **CGO:** desabilitado / não utilizado.

---

## Principais Recursos

1. **Autenticação Segura via `PVEAPIToken`:**
   - Envia `Authorization: PVEAPIToken=<user>@<realm>!<tokenid>=<secret>` em todas as chamadas `/api2/json`.
   - Valida o formato de `TokenID`, `TokenSecret` e `BaseURL` (rejeitando credenciais embutidas na URL ou caracteres de controle).
   - **Redação automática de segredo:** `TokenSecret` (em formato bruto ou URL-encoded) é substituído por `[REDACTED]` em `*APIError`, erros de transporte HTTP, callbacks de `Logger` e nos métodos `Config.String()` / `Client.String()`.
2. **Cluster, Nós e Tarefas Assíncronas (`UPID`):**
   - `ClusterStatus`, `ListNodes` e `NodeStatus` para telemetria completa de quorum, CPU, RAM, swap e `rootfs`.
   - `ListTasks`, `GetTaskStatus` e `WaitTask(ctx, node, upid)` com *polling* cancelável até `status == "stopped"`, validando `exitstatus == "OK"` ou retornando `*TaskError` (compatível com `errors.Is(err, proxmox.ErrTaskFailed)`).
3. **Máquinas Virtuais QEMU e Contêineres LXC:**
   - QEMU: `ListVMs`, `GetVMStatus`, `StartVM`, `StopVM`, `ShutdownVM` (com timeout ACPI/Guest-Agent), `RebootVM`, `CloneVM`, `ResizeDisk` e `SetCloudInit` (com codificação percentual automática de `sshkeys` exigida pelo Proxmox VE).
   - LXC: `ListLXCs`, `StartLXC` e `StopLXC`.
4. **Snapshots, Backups (`vzdump`), Storages e Firewall:**
   - Snapshots de VM: `ListSnapshots`, `CreateSnapshot`, `RollbackSnapshot` e `DeleteSnapshot`.
   - Backup: `CreateBackup` (`POST /nodes/{node}/vzdump` com modo `snapshot`, compressão `zstd`, notas e proteção).
   - Storages: `ListStorages` e `ListStorageContent` (filtrável por `backup`, `iso`, `images`, `vztmpl`).
   - Firewall de nó: `ListFirewallRules`, `AddFirewallRule` e `DeleteFirewallRule`.

---

## Segurança: `PVEAPIToken`, TLS e Prevenção de Path Traversal

### Menor Privilégio com API Tokens

No Proxmox VE (`Datacenter -> Permissions -> API Tokens`), crie um token dedicado com **Privilege Separation** habilitado (por exemplo `automation@pam!gosdk`) e atribua apenas os papéis necessários (`PVEVMUser`, `PVEVMAdmin` ou `PVEAuditor`) nos pools ou storages correspondentes. Nunca utilize a senha da conta `root@pam` em automações.

### Verificação TLS com CA Própria

Clusters Proxmox VE internos frequentemente utilizam certificados emitidos por uma CA corporativa ou pelo `pve-root-ca.pem` do cluster. Carregue o certificado da CA em um `x509.CertPool` e passe em `Config.TLSConfig`:

```go
caPEM, err := os.ReadFile("/etc/pve/pve-root-ca.pem")
if err != nil {
	return err
}
pool := x509.NewCertPool()
pool.AppendCertsFromPEM(caPEM)

tlsCfg := &tls.Config{
	RootCAs:    pool,
	MinVersion: tls.VersionTLS12,
}
```

Evite `InsecureSkipVerify: true` em produção; utilize-o apenas de forma explícita e temporária em laboratórios locais isolados.

### Proteção contra Path Traversal

Todos os segmentos dinâmicos interpolados em rotas (`node`, `storage`, `snapname`, `target`, `disk` e `upid`) passam por validação estrita antes de qualquer requisição de rede. Valores vazios ou contendo `..`, `/`, `\`, espaços ou caracteres de controle falham imediatamente com `ErrInvalidIdentifier` ou `ErrInvalidUPID`.

---

## Exemplos Reais em Go

### 1. Inspeção do Cluster, Nós e VMs Ativas

```go
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/infra/proxmox"
)

func main() {
	ctx := context.Background()

	caPEM, err := os.ReadFile(os.Getenv("PVE_CA_CERT"))
	if err != nil {
		panic(err)
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(caPEM)

	client, err := proxmox.NewClient(proxmox.Config{
		BaseURL:     os.Getenv("PVE_BASE_URL"),     // ex.: "https://pve01.interno:8006"
		TokenID:     os.Getenv("PVE_TOKEN_ID"),     // ex.: "automation@pam!gosdk"
		TokenSecret: os.Getenv("PVE_TOKEN_SECRET"), // ex.: UUID do token
		TLSConfig: &tls.Config{
			RootCAs:    roots,
			MinVersion: tls.VersionTLS12,
		},
	})
	if err != nil {
		panic(err)
	}

	nodes, err := client.ListNodes(ctx)
	if err != nil {
		panic(err)
	}

	for _, n := range nodes {
		st, err := client.NodeStatus(ctx, n.Node)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Nó %s (%s) — PVE %s — RAM usada: %d MiB\n",
			n.Node, n.Status, st.PVEVersion, st.Memory.Used/(1024*1024))

		vms, err := client.ListVMs(ctx, n.Node)
		if err != nil {
			panic(err)
		}
		for _, vm := range vms {
			fmt.Printf("  VM %d (%s): %s\n", vm.VMID, vm.Name, vm.Status)
		}
	}
}
```

### 2. Provisionamento de VM a partir de Template (Clone + Disco + Cloud-Init + Boot)

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/proxmox"
)

func provisionWorker(ctx context.Context, client *proxmox.Client) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	const (
		node       = "pve1"
		templateID = 9000
		newVMID    = 210
	)

	// 1. Clona o template Cloud-Init em modo full clone para o storage ZFS.
	cloneUPID, err := client.CloneVM(ctx, node, templateID, proxmox.CloneVMRequest{
		NewID:       newVMID,
		Name:        "worker-app-01",
		Description: "Provisionado via promovaweb/go-sdk",
		Storage:     "local-zfs",
		Full:        true,
	})
	if err != nil {
		return err
	}
	if _, err := client.WaitTask(ctx, node, cloneUPID); err != nil {
		return fmt.Errorf("falha na clonagem: %w", err)
	}

	// 2. Expande o disco principal em +40 GiB.
	resizeUPID, err := client.ResizeDisk(ctx, node, newVMID, "scsi0", "+40G")
	if err != nil {
		return err
	}
	if resizeUPID != "" {
		if _, err := client.WaitTask(ctx, node, resizeUPID); err != nil {
			return fmt.Errorf("falha no resize: %w", err)
		}
	}

	// 3. Configura usuário, chave SSH e rede estática via Cloud-Init.
	upgrade := true
	err = client.SetCloudInit(ctx, node, newVMID, proxmox.CloudInitConfig{
		CIUser:       "ubuntu",
		CIUpgrade:    &upgrade,
		SSHKeys:      "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI ops@promovaweb.com",
		IPConfig0:    "ip=10.20.30.210/24,gw=10.20.30.1",
		Nameserver:   "1.1.1.1 8.8.8.8",
		SearchDomain: "interno.promovaweb",
	})
	if err != nil {
		return err
	}

	// 4. Inicia a VM e aguarda conclusão da tarefa qmstart.
	startUPID, err := client.StartVM(ctx, node, newVMID)
	if err != nil {
		return err
	}
	_, err = client.WaitTask(ctx, node, startUPID)
	return err
}
```

### 3. Snapshot Preventivo, Backup `vzdump` e Regra de Firewall

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/proxmox"
)

func prepareMaintenance(ctx context.Context, client *proxmox.Client, node string, vmid int) error {
	// 1. Cria snapshot sem estado de RAM antes da janela de manutenção.
	snapUPID, err := client.CreateSnapshot(ctx, node, vmid, proxmox.CreateSnapshotRequest{
		Name:        "pre-release-20270102",
		Description: "Ponto de restauração antes da migração de banco",
		VMState:     false,
	})
	if err != nil {
		return err
	}
	if _, err := client.WaitTask(ctx, node, snapUPID); err != nil {
		return err
	}

	// 2. Dispara backup comprimido com zstd para o Proxmox Backup Server.
	bkpUPID, err := client.CreateBackup(ctx, node, proxmox.BackupRequest{
		VMID:      vmid,
		Storage:   "pbs-prod",
		Mode:      "snapshot",
		Compress:  "zstd",
		Protected: true,
	})
	if err != nil {
		return err
	}
	if _, err := client.WaitTask(ctx, node, bkpUPID); err != nil {
		return err
	}

	// 3. Confere os artefatos de backup gravados no storage.
	backups, err := client.ListStorageContent(ctx, node, "pbs-prod", "backup")
	if err != nil {
		return err
	}
	fmt.Printf("Total de backups no storage pbs-prod: %d\n", len(backups))

	// 4. Libera acesso administrativo temporário à porta 443 no firewall do nó.
	return client.AddFirewallRule(ctx, node, proxmox.FirewallRule{
		Type:    "in",
		Action:  "ACCEPT",
		Enable:  1,
		Proto:   "tcp",
		Dport:   "443",
		Source:  "10.10.0.0/16",
		Comment: "HTTPS interno",
	})
}
```

---

## Referência Rápida da API

### Configuração e Cliente

- `NewClient(cfg Config) (*Client, error)`
- `Config`: `BaseURL`, `TokenID`, `TokenSecret`, `TLSConfig`, `HTTPClient`, `PollInterval`, `Logger`
- `(c *Client) Redact(s string) string`

### Cluster, Nós e Tarefas

- `ClusterStatus(ctx) ([]ClusterStatusEntry, error)`
- `ListNodes(ctx) ([]NodeSummary, error)`
- `NodeStatus(ctx, node) (*NodeStatus, error)`
- `ListTasks(ctx, node, opts) ([]TaskSummary, error)`
- `GetTaskStatus(ctx, node, upid) (*TaskStatus, error)`
- `WaitTask(ctx, node, upid) (*TaskStatus, error)`

### VMs QEMU e Contêineres LXC

- `ListVMs(ctx, node) ([]VMSummary, error)`
- `GetVMStatus(ctx, node, vmid) (*VMStatus, error)`
- `StartVM(ctx, node, vmid) (string, error)`
- `StopVM(ctx, node, vmid) (string, error)`
- `ShutdownVM(ctx, node, vmid, opts) (string, error)`
- `RebootVM(ctx, node, vmid) (string, error)`
- `CloneVM(ctx, node, vmid, req) (string, error)`
- `ResizeDisk(ctx, node, vmid, disk, size) (string, error)`
- `SetCloudInit(ctx, node, vmid, cfg) error`
- `ListLXCs(ctx, node) ([]LXCSummary, error)`
- `StartLXC(ctx, node, vmid) (string, error)`
- `StopLXC(ctx, node, vmid) (string, error)`

### Snapshots, Backups, Storages e Firewall

- `ListSnapshots(ctx, node, vmid) ([]SnapshotSummary, error)`
- `CreateSnapshot(ctx, node, vmid, req) (string, error)`
- `RollbackSnapshot(ctx, node, vmid, snapname) (string, error)`
- `DeleteSnapshot(ctx, node, vmid, snapname) (string, error)`
- `CreateBackup(ctx, node, req) (string, error)`
- `ListStorages(ctx, node) ([]StorageSummary, error)`
- `ListStorageContent(ctx, node, storage, contentType) ([]StorageContentItem, error)`
- `ListFirewallRules(ctx, node) ([]FirewallRule, error)`
- `AddFirewallRule(ctx, node, rule) error`
- `DeleteFirewallRule(ctx, node, pos) error`

### Erros Tipados e Sentinelas

- `*APIError` (`StatusCode`, `Status`, `Method`, `Path`, `Message`, `Errors`, `Body` — sempre redigido)
- `*TaskError` (`Node`, `UPID`, `ExitStatus` — encapsula `ErrTaskFailed`)
- Sentinelas: `ErrInvalidConfig`, `ErrInvalidIdentifier`, `ErrInvalidVMID`, `ErrInvalidUPID`, `ErrTaskFailed`

---

## Testes Offline

Todos os testes rodam 100% offline com `httptest.NewServer` e `httptest.NewTLSServer`, sem tocar em clusters reais e sem depender de rede externa:

```bash
cd infra/proxmox
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

A suíte valida autenticação `PVEAPIToken`, redação automática de segredo em respostas HTTP 401/500, logs e falhas de transporte, bloqueio de *path traversal*, *polling* de `WaitTask` (sucesso, erro de tarefa e cancelamento por `context.Context`), ciclo completo QEMU/LXC, Cloud-Init, snapshots, `vzdump`, storages, firewall e execução concorrente com 24 goroutines sob `-race`.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
