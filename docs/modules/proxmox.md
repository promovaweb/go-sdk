# `infra/proxmox` — Cliente REST da API do Proxmox VE em Stdlib Pura

O módulo `github.com/promovaweb/go-sdk/infra/proxmox` (pacote `proxmox`) entrega um cliente REST completo e seguro para o **Proxmox Virtual Environment (`/api2/json`)**, escrito 100% com a biblioteca padrão do Go (`go 1.27`), sem dependências externas e sem `replace`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/proxmox
```

## Recursos Principais

1. **Autenticação `PVEAPIToken` com Redação Automática (`client.go`):**
   - Header `Authorization: PVEAPIToken=<TokenID>=<TokenSecret>` enviado automaticamente em todas as requisições.
   - `TokenSecret` é redigido para `[REDACTED]` em `*APIError` (mesmo quando um proxy ou servidor ecoa o cabeçalho em respostas 401 ou 500), erros de transporte HTTP, logs de diagnóstico e representações `String()`.
   - Suporte nativo a `TLSConfig` (para CAs privadas de clusters Proxmox) e `HTTPClient` customizado.
2. **Cluster, Nós e Tarefas `UPID` (`nodes.go`):**
   - `ClusterStatus(ctx)` e `ListNodes(ctx)` inspecionam quorum, membros e disponibilidade.
   - `NodeStatus(ctx, node)` retorna métricas de CPU, memória, swap, `rootfs` e versão do kernel/PVE.
   - `ListTasks(ctx, node, opts)`, `GetTaskStatus(ctx, node, upid)` e `WaitTask(ctx, node, upid)` realizam *polling* cancelável via `context.Context` até `status == "stopped"`, validando `exitstatus == "OK"`.
3. **Máquinas Virtuais QEMU e Contêineres LXC (`vms.go`):**
   - Ciclo de vida QEMU: `ListVMs`, `GetVMStatus`, `StartVM`, `StopVM`, `ShutdownVM`, `RebootVM`.
   - Provisionamento: `CloneVM`, `ResizeDisk` e `SetCloudInit` (com escape percentual automático de `sshkeys`).
   - Ciclo de vida LXC: `ListLXCs`, `StartLXC`, `StopLXC`.
4. **Snapshots, Backups, Storages e Firewall (`storage_firewall.go`):**
   - Snapshots: `ListSnapshots`, `CreateSnapshot`, `RollbackSnapshot`, `DeleteSnapshot`.
   - Backups `vzdump`: `CreateBackup` com suporte a storage PBS/local, modo `snapshot`, compressão `zstd` e proteção.
   - Storages: `ListStorages` e `ListStorageContent` (com filtro opcional de tipo de conteúdo).
   - Firewall: `ListFirewallRules`, `AddFirewallRule` e `DeleteFirewallRule`.

## Configuração do Cliente (`Config`)

| Campo | Tipo | Descrição |
| --- | --- | --- |
| `BaseURL` | `string` | URL do nó ou cluster Proxmox VE (ex.: `https://pve.interno:8006`). Aceita com ou sem `/api2/json`. |
| `TokenID` | `string` | Identificador `<user>@<realm>!<tokenid>` (ex.: `automation@pam!gosdk`). |
| `TokenSecret` | `string` | Segredo UUID do token (nunca exposto em erros ou logs). |
| `TLSConfig` | `*tls.Config` | Configuração TLS opcional (ex.: `RootCAs` com `pve-root-ca.pem`). |
| `HTTPClient` | `*http.Client` | Cliente HTTP customizado opcional (padrão: timeout de 30s). |
| `PollInterval` | `time.Duration` | Intervalo entre consultas em `WaitTask` (padrão: `500ms`). |
| `Logger` | `func(string)` | Callback opcional que recebe resumos já redigidos das chamadas. |

## Exemplo Completo: Clonagem, Cloud-Init e `WaitTask`

```go
client, err := proxmox.NewClient(proxmox.Config{
	BaseURL:      "https://pve01.interno:8006",
	TokenID:      "automation@pam!gosdk",
	TokenSecret:  os.Getenv("PVE_TOKEN_SECRET"),
	TLSConfig:    tlsCfg,
	PollInterval: 1 * time.Second,
})
if err != nil {
	return err
}

upid, err := client.CloneVM(ctx, "pve1", 9000, proxmox.CloneVMRequest{
	NewID:   220,
	Name:    "api-worker-01",
	Storage: "local-zfs",
	Full:    true,
})
if err != nil {
	return err
}
if _, err := client.WaitTask(ctx, "pve1", upid); err != nil {
	return err
}

err = client.SetCloudInit(ctx, "pve1", 220, proxmox.CloudInitConfig{
	CIUser:     "ubuntu",
	SSHKeys:    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI deploy@promovaweb",
	IPConfig0:  "ip=10.0.20.20/24,gw=10.0.20.1",
	Nameserver: "1.1.1.1",
})
if err != nil {
	return err
}

startUPID, err := client.StartVM(ctx, "pve1", 220)
if err != nil {
	return err
}
_, err = client.WaitTask(ctx, "pve1", startUPID)
```

## Exemplo: Backup `vzdump` e Conferência em Storage

```go
bkpUPID, err := client.CreateBackup(ctx, "pve1", proxmox.BackupRequest{
	VMID:      220,
	Storage:   "pbs-prod",
	Mode:      "snapshot",
	Compress:  "zstd",
	Protected: true,
})
if err != nil {
	return err
}
if _, err := client.WaitTask(ctx, "pve1", bkpUPID); err != nil {
	return err
}

items, err := client.ListStorageContent(ctx, "pve1", "pbs-prod", "backup")
if err != nil {
	return err
}
fmt.Printf("Backups disponíveis no storage pbs-prod: %d\n", len(items))
```

## Boas Práticas de Segurança e Operação

- **Privilege Separation no Proxmox:** crie tokens dedicados por serviço e restrinja permissões por pool ou storage em vez de usar tokens com `Administrator` global.
- **Validação de CA (`pve-root-ca.pem`):** configure `TLSConfig.RootCAs` com o certificado raiz do cluster Proxmox; mantenha `InsecureSkipVerify` desligado em produção.
- **Sempre envolva `WaitTask` com timeout:** operações como `CloneVM` full ou `CreateBackup` (`vzdump`) podem levar minutos; passe `context.WithTimeout` compatível com o volume dos discos.
- **Prevenção de Path Traversal:** parâmetros vindos de usuários externos (`node`, `storage`, `snapname`) são validados automaticamente pelo cliente antes da montagem da URL.

## Erros Tipados e Sentinelas

- `*APIError`: retornado para status HTTP fora da faixa `2xx`, com `StatusCode`, `Method`, `Path`, `Message`, `Errors` e `Body` sanitizados.
- `*TaskError`: retornado por `WaitTask` quando a tarefa para com `exitstatus != "OK"` (desembrulha para `ErrTaskFailed`).
- `ErrInvalidConfig`: `BaseURL`, `TokenID`, `TokenSecret` ou payload obrigatório inválido.
- `ErrInvalidIdentifier`: segmento de URL vazio ou contendo caracteres inseguros / *path traversal*.
- `ErrInvalidVMID`: `vmid < 1`.
- `ErrInvalidUPID`: `upid` vazio ou com separadores de caminho/caracteres de controle.
- `ErrTaskFailed`: sentinela base para falhas de tarefas assíncronas do Proxmox.

## Validação Offline

```bash
cd infra/proxmox
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
