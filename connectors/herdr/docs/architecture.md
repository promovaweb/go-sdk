# Arquitetura

O pacote `herdrcore` é um SDK local sem código HTTP e sem dependências
externas, organizado em três camadas:

1. **Superfície pública (`package herdrcore`)**:
   - `client.go`, `options.go`, `env.go`, `socket.go`, `socket_unix.go`, `socket_other.go`: configuração, descoberta de socket, ciclo de vida da conexão e tradução de erros.
   - `errors.go`: `ErrorKind`, sentinelas dos 26 kinds do contrato, `*CoreError`, `*ProtocolVersionError`, `*DocConflictError` e `*UnknownOutcomeError`.
   - `hello.go`, `server.go`, `templates.go`, `terminals.go`, `events.go`, `attach.go`, `framed.go`, `put.go`, `files.go`, `documents.go`, `exec.go`, `machines.go`: serviços tipados, sessões enquadradas e structs de entrada e saída separados por assunto.
   - `secret.go`: tipo `Secret` para proteção de credenciais em memória e logs.
2. **Camada interna (`internal/`)**:
   - `internal/transport`: enquadramento em linhas (NDJSON), discagem Unix com verificação de dono (`SO_PEERCRED` no Linux) e processo filho com encerramento em etapas do grupo de processos.
   - `internal/jsonrpc`: cliente JSON-RPC 2.0 concorrente com casamento por `id`, cancelamento sem corromper o fio e sem repetição automática.
   - `internal/rpctest`: servidor JSON-RPC falso em memória (`net.Pipe`) ou socket temporário curto para testes internos e teste de contrato.
3. **Apoio a testes e contrato**:
   - `herdrcoretest/`: core falso em memória para consumidores do SDK.
   - `openrpc/openrpc.json`: cópia canônica do schema OpenRPC 1.3.2 do `herdr-core`, conferida por `make openrpc-check` e exercitada por `TestOpenRPCContract`.
