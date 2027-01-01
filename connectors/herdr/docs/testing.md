# Testes com herdrcoretest

Testes de código que usa o `herdrcore` nunca devem se conectar ao socket real
da máquina nem executar comandos reais do `hc` (`hc run`, `hc kill`, `hc rm`,
`hc server`, etc.).

## Servidor falso em memória (`herdrcoretest`)

O pacote `herdrcoretest` entrega um core falso completo em memória sobre
`net.Pipe`, compatível com Linux, macOS e Windows:

```go
func TestWorkerFlow(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t,
		herdrcoretest.WithTemplates(herdrcore.TemplateInfo{
			Name:        "reviewer",
			Description: "Revisor somente leitura",
			Command:     "claude",
		}),
	)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.Terminals.Run(t.Context(), &herdrcore.RunOptions{
		Argv: []string{"sh"},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv.SetScreen(res.Address, "pronto\n")
}
```

Recursos disponíveis em `*herdrcoretest.Server`:

- `WithVersion`, `WithGeneration`, `WithMethods`: testam negociação de versão e métodos ausentes.
- `WithTerminals`, `WithTemplates`, `WithFiles`, `WithMachines`: populam estado inicial de terminais, templates, arquivos e máquinas.
- `FileBytes(on, path)` e `PutFiles(address)`: inspecionam arquivos gravados via `file.write`/`file.edit` e arquivos enviados via `terminal.put`.
- `SetExecHandler(fn)`: define o comportamento de `machine.exec` em memória sem executar nenhum processo real.
- Documentos (`doc.get` e `doc.set`): armazenam JSON em memória com controle otimista de versão e devolvem `ErrConflict` em conflito.
- `SetError(method, kind, message)`: injeta qualquer `data.kind` (inclusive kinds futuros).
- `DropOn(method)`: simula queda de conexão no meio da chamada para testar `ErrUnknownOutcome` e `ErrConnectionLost`.
- `HoldMethod(method)`: segura uma chamada sem `time.Sleep` para testar chamadas simultâneas fora de ordem e cancelamento por contexto.
- `Calls()` e `SentTexts(address)`: inspecionam chamadas e textos entregues.

### Limite do `herdrcoretest` para modo `framed`

O `herdrcoretest.Server` fala JSON-RPC 2.0 em linhas (NDJSON) sobre `net.Pipe`
e não implementa o upgrade binário `framed: true`. Por isso:

- `Terminals.Attach` e o envio em partes (`Terminals.OpenUpload` / `PutReader`, que chamam `terminal.put_begin`, `put_chunk`, `put_finish` e `put_abort`) exigem modo `framed`. No `herdrcoretest`, os métodos `terminal.put_*` devolvem `ErrNeedsFramed` (exatamente como o `herdr-core` real faz em modo texto).
- Para testar envios de arquivos no `herdrcoretest`, use `Terminals.Put`. Para testar o fluxo completo de `Attach` ou `OpenUpload`/`PutReader`, use um servidor de protocolo enquadrado como nos testes `attach_test.go`, `put_test.go` e `contract_test.go`.

## Isolamento de ambiente

Em testes que exercitam `ResolveSocketPath` ou `NewClientFromEnv`, limpe
sempre `HC_SESSION`, `HC_SOCKET`, `HC_TERMINAL_ID` e `XDG_RUNTIME_DIR` com
`t.Setenv` apontando para diretórios temporários (`t.TempDir()`).

## Teste de contrato OpenRPC

O repositório inclui `TestOpenRPCContract` em `contract_test.go`, que carrega
`openrpc/openrpc.json`, valida os nomes e parâmetros enviados por todos os 36
métodos do contrato (com servidor enquadrado dedicado para os 4 métodos
`terminal.put_*`) e verifica que a resposta Go preserva todos os campos
declarados no schema ao ser serializada de volta com `json.Marshal`.
