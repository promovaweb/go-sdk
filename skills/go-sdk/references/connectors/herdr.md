# Connector Herdr (`connectors/herdr`)

O connector Herdr integra o `herdr-core` (`hc`) em Go com zero dependências
externas (stdlib pura), comunicando-se via JSON-RPC 2.0 sobre Unix domain socket
local ou `hc connect` (incluindo acesso remoto via SSH). Cobre terminais,
execução de comandos, attach interativo, eventos em tempo real, máquinas,
arquivos, documentos, templates e status do servidor.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/herdr
```

## Uso do cliente (`connectors/herdr`)

O pacote `herdrcore` (`github.com/promovaweb/go-sdk/connectors/herdr`) oferece
descoberta automática de socket, timeouts por chamada, tratamento explícito de
erros (`ErrUnknownOutcome` quando a conexão cai durante escrita) e streaming de
eventos.

```go
package main

import (
	"context"
	"fmt"
	"log"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

func main() {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	status, err := client.Server.Status(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("herdr-core %s (live: %d, finished: %d)\n", status.Version, status.Live, status.Finished)
}
```

### Variáveis de ambiente

- `HC_SOCKET`: sobrescreve diretamente o caminho do Unix socket.
- `HC_SESSION`: seleciona o nome da sessão do `herdr-core` (padrão `"default"`).
- `HERDRCORE_TIMEOUT`: timeout padrão por chamada no formato `time.ParseDuration` (ex.: `30s`).
- `HERDRCORE_HC_PATH`: caminho explícito do binário `hc` quando `HC_SOCKET` não está definido.

### Testes offline com `herdrcoretest`

Use `github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest` para subir um
servidor JSON-RPC falso em memória e testar fluxos do cliente sem conectar a uma
instância real do `herdr-core`. Exemplos executáveis ficam em `examples/basic`,
`examples/events` e `examples/exec`.

## Verificação

```bash
cd connectors/herdr && go vet ./... && go test -race ./...
```
