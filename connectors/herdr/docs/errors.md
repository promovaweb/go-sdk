# Erros e resultado desconhecido

O SDK classifica todas as falhas em quatro grupos claros: conexão/transporte,
versão de protocolo, erros de domínio do `herdr-core` (`data.kind`) e resultado
desconhecido em operações de escrita.

## Erros de conexão e plataforma

| Sentinela | Quando ocorre |
| --- | --- |
| `ErrCoreNotRunning` | Nenhum `herdr-core` está escutando no socket resolvido (conectar nunca inicia o core sem `WithAutoStart(true)`) |
| `ErrSocketPermission` | Permissão insuficiente no socket ou no diretório pai |
| `ErrSocketPathTooLong` | Caminho do socket Unix excede o limite do sistema operacional |
| `ErrUnsupportedPlatform` | Tentativa de socket Unix direto no Windows (use `WithHCConnect` ou `WithSSH`) |
| `ErrMessageTooLarge` | Mensagem excede `WithMaxMessageBytes` |
| `ErrInvalidResponse` | Resposta ilegível, `null` ou sem o campo identificador obrigatório |
| `ErrConnectionLost` | Transporte caiu durante uma chamada |
| `ErrClosed` | O `Client` já foi fechado com `Close()` |

## Erros de versão e método não suportado

Quando o `hello` retorna uma geração diferente de `ProtocolGeneration` (`1`) ou
quando o core não suporta um método solicitado, o SDK devolve
`*ProtocolVersionError`:

```go
var verErr *herdrcore.ProtocolVersionError
if errors.As(err, &verErr) {
	fmt.Printf("encontrada=%d necessária=%d versão=%s método=%s\n",
		verErr.FoundGeneration, verErr.RequiredGeneration, verErr.ServerVersion, verErr.Method)
}
```

- `errors.Is(err, herdrcore.ErrUnsupportedGeneration)` casa geração incompatível.
- `errors.Is(err, herdrcore.ErrMethodNotSupported)` casa método ausente no core.

## Erros de domínio (`data.kind` e `*CoreError`)

Todo erro JSON-RPC retornado pelo `herdr-core` chega como `*CoreError` com
`Method`, `Code`, `Kind` (`ErrorKind`, string aberta), `Message`, `Hint` e
`Data` bruto (`json.RawMessage`).

Todos os 26 `data.kind` do contrato possuem sentinela dedicada (`ErrNotFound`,
`ErrBlocked`, `ErrStatusMismatch`, `ErrNameTaken`, `ErrLive`, `ErrFinished`,
`ErrInvalidParams`, `ErrSpawnFailed`, `ErrUnavailable`, `ErrConflict`,
`ErrNotText`, `ErrEditFailed`, `ErrIO`, `ErrNeedsFramed`, `ErrMachineUnknown`,
`ErrUnreachable`, `ErrHCMissing`, entre outras). Kinds novos de versões futuras
do `herdr-core` são preservados em `coreErr.Kind` sem falhar na decodificação.

Em `Documents.Set`, um conflito de versão devolve `*DocConflictError`, que
envolve o `*CoreError` original e casa com `errors.Is(err, herdrcore.ErrConflict)`.

## Operações de escrita e `ErrUnknownOutcome`

Nenhuma operação que altera estado (`server.stop`, `server.restart`,
`terminal.run`, `terminal.kill`, `terminal.rm`, `terminal.keep`,
`terminal.label`, `terminal.send`, `terminal.keys`, `terminal.interrupt`,
`terminal.put`, `terminal.put_begin`, `terminal.put_chunk`,
`terminal.put_finish`, `terminal.put_abort`, `file.write`, `file.edit`,
`doc.set`, `machine.exec`, `machine.add`, `machine.connect`, `machine.rename`,
`machine.rm`) é repetida automaticamente pelo SDK.

Se a conexão cair, `Close()` for chamado no meio da escrita, o contexto
expirar após o envio ou o core devolver uma resposta inútil (ilegível, `null`,
`{}` sem o campo identificador obrigatório ou acima de `MaxMessageBytes`), o
SDK devolve `*UnknownOutcomeError`, que casa tanto com `ErrUnknownOutcome`
quanto com a causa subjacente (`ErrConnectionLost`, `ErrClosed`,
`ErrInvalidResponse`, `ErrMessageTooLarge` ou `context.DeadlineExceeded`).

Já falhas ocorridas **antes** de enviar bytes ao core (como `ctx` já cancelado
antes da chamada ou requisição de envio acima de `MaxMessageBytes` recusada
localmente) nunca devolvem `ErrUnknownOutcome`. Em leituras, respostas
ilegíveis, `null` ou incompletas devolvem `ErrInvalidResponse`.

O que fazer ao receber `*UnknownOutcomeError`:

- **Terminais (`Run`, `Send`, `Kill`, `Label`, `Keep`, `Remove`)**: consulte `Terminals.List`, `Terminals.Get` ou `Terminals.Read` para confirmar o estado real antes de tentar novamente.
- **Arquivos (`Files.Write`, `Files.Edit`)**: leia o arquivo com `Files.Read` para conferir se o conteúdo desejado já foi gravado.
- **Documentos (`Documents.Set`)**: chame `Documents.Get` para ver se a versão avançou e qual valor está salvo.
- **Envio em partes (`Upload.Finish`)**: se `Finish` falhar com `ErrUnknownOutcome`, verifique no destino se o arquivo foi finalizado; se a queda ocorreu antes de `Finish`, o core descarta o envio inacabado automaticamente.
- **Execução e máquinas (`Machines.Exec`, `Add`, `Rename`, `Remove`)**: confira o efeito do comando ou chame `Machines.List` antes de repetir.

```go
if errors.Is(err, herdrcore.ErrUnknownOutcome) {
	// A operação pode ter sido executada no core.
	// Consulte o estado (por exemplo Terminals.Get, Files.Read,
	// Documents.Get ou Machines.List) antes de decidir tentar novamente.
}
```
