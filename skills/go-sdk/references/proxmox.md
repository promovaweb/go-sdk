# Referência: `infra/proxmox` (Cliente REST do Proxmox VE)

Use o módulo `github.com/promovaweb/go-sdk/infra/proxmox` (pacote `proxmox`) para automatizar clusters Proxmox VE (`/api2/json`), VMs QEMU, contêineres LXC, Cloud-Init, snapshots, backups `vzdump`, storages e firewall sem dependências externas.

## Importação

```go
import "github.com/promovaweb/go-sdk/infra/proxmox"
```

- **Go:** `go 1.27`, 100% biblioteca padrão pura, zero `replace`, zero CGO.

## Inicialização e Segurança

```go
client, err := proxmox.NewClient(proxmox.Config{
	BaseURL:      "https://pve.interno:8006",
	TokenID:      "automation@pam!gosdk",
	TokenSecret:  os.Getenv("PVE_TOKEN_SECRET"),
	TLSConfig:    tlsCfg, // recomendado carregar pve-root-ca.pem em RootCAs
	PollInterval: 500 * time.Millisecond,
})
```

- Envia `Authorization: PVEAPIToken=<TokenID>=<TokenSecret>`.
- **Redação automática:** `TokenSecret` nunca vaza em `*APIError` (401/500), erros de rede, `Logger`, `Config.String()` ou `Client.String()`.
- **Anti-traversal:** `node`, `storage`, `snapname`, `disk` e `upid` rejeitam `..`, `/`, `\` e caracteres de controle antes do envio.

## Superfície Principal da API

### Cluster, Nós e Tarefas (`UPID`)

- `ClusterStatus(ctx) ([]ClusterStatusEntry, error)`
- `ListNodes(ctx) ([]NodeSummary, error)`
- `NodeStatus(ctx, node string) (*NodeStatus, error)`
- `ListTasks(ctx, node string, opts *TaskListOptions) ([]TaskSummary, error)`
- `GetTaskStatus(ctx, node, upid string) (*TaskStatus, error)`
- `WaitTask(ctx, node, upid string) (*TaskStatus, error)`: faz *polling* cancelável até `status == "stopped"` e exige `exitstatus == "OK"` (caso contrário retorna `*TaskError` com `errors.Is(err, proxmox.ErrTaskFailed)`).

### VMs QEMU e Contêineres LXC

- `ListVMs(ctx, node string) ([]VMSummary, error)`
- `GetVMStatus(ctx, node string, vmid int) (*VMStatus, error)`
- `StartVM(ctx, node string, vmid int) (string, error)`
- `StopVM(ctx, node string, vmid int) (string, error)`
- `ShutdownVM(ctx, node string, vmid int, opts *ShutdownOptions) (string, error)`
- `RebootVM(ctx, node string, vmid int) (string, error)`
- `CloneVM(ctx, node string, vmid int, req CloneVMRequest) (string, error)`
- `ResizeDisk(ctx, node string, vmid int, disk, size string) (string, error)`
- `SetCloudInit(ctx, node string, vmid int, cfg CloudInitConfig) error` (codifica `SSHKeys` automaticamente no formato percentual esperado pelo Proxmox)
- `ListLXCs(ctx, node string) ([]LXCSummary, error)`
- `StartLXC(ctx, node string, vmid int) (string, error)`
- `StopLXC(ctx, node string, vmid int) (string, error)`

### Snapshots, Backups (`vzdump`), Storages e Firewall

- `ListSnapshots(ctx, node string, vmid int) ([]SnapshotSummary, error)`
- `CreateSnapshot(ctx, node string, vmid int, req CreateSnapshotRequest) (string, error)`
- `RollbackSnapshot(ctx, node string, vmid int, snapname string) (string, error)`
- `DeleteSnapshot(ctx, node string, vmid int, snapname string) (string, error)`
- `CreateBackup(ctx, node string, req BackupRequest) (string, error)`
- `ListStorages(ctx, node string) ([]StorageSummary, error)`
- `ListStorageContent(ctx, node, storage, contentType string) ([]StorageContentItem, error)`
- `ListFirewallRules(ctx, node string) ([]FirewallRule, error)`
- `AddFirewallRule(ctx, node string, rule FirewallRule) error`
- `DeleteFirewallRule(ctx, node string, pos int) error`

## Padrão Assíncrono com `UPID`

Operações mutáveis do Proxmox (`StartVM`, `CloneVM`, `CreateSnapshot`, `CreateBackup`) retornam um `upid` imediatamente. Sempre encadeie `WaitTask` com timeout no contexto quando a etapa seguinte depender da conclusão:

```go
upid, err := client.CreateBackup(ctx, "pve1", proxmox.BackupRequest{
	VMID:     101,
	Storage:  "pbs-prod",
	Mode:     "snapshot",
	Compress: "zstd",
})
if err != nil {
	return err
}
if _, err := client.WaitTask(ctx, "pve1", upid); err != nil {
	return err
}
```

## Erros Sentinela e Tipos de Erro

- `*APIError` (`errors.As(err, &apiErr)`)
- `*TaskError` (`errors.As(err, &taskErr)` / `errors.Is(err, proxmox.ErrTaskFailed)`)
- `ErrInvalidConfig`
- `ErrInvalidIdentifier`
- `ErrInvalidVMID`
- `ErrInvalidUPID`
- `ErrTaskFailed`

## Validação Offline

```bash
cd infra/proxmox
GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
