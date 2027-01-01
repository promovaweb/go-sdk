# Máquinas remotas e execução direta

O `Client.Machines` (`MachinesService`) cobre o cadastro e gerenciamento de
máquinas remotas (`machine.add`, `machine.list`, `machine.connect`,
`machine.rename`, `machine.rm`) e a execução direta de programas sem terminal
(`machine.exec`).

> **Atenção**: `Machines.Exec` executa o programa de verdade na máquina alvo
> (local ou remota, quando `On` é definido), com todas as permissões da conta
> do `herdr-core` naquele host. Nunca passe entrada não confiável como programa
> ou argumentos e nunca rode comandos destrutivos sem confirmação explícita.

## Execução direta sem terminal (`Machines.Exec`)

`Machines.Exec(ctx, argv, opts)` executa um programa diretamente no core local
ou em outra máquina (`On`), retornando código de saída, sinal, `Stdout` e
`Stderr` em bytes brutos:

- **Argumentos sempre separados**: `argv` é passado diretamente ao processo sem montar linha de shell (`line` não é exposto).
- **Limites do protocolo**:
  - `Input` (stdin): até `MaxExecInputBytes` (**8 MiB** brutos).
  - `Stdout`: capturado pelo core até **8 MiB** brutos (suportado pelo `DefaultMaxMessageBytes` de 16 MiB).
  - `Stderr`: capturado pelo core até **1 MiB** bruto (`Truncated: true` quando exceder).
  - `Timeout`: até `MaxExecTimeout` (**600 s**; padrão do core 60 s).
- **Prazo de espera**: como uma execução pode durar até 600 s, `Exec` não é cortado pelo `DefaultTimeout` de 30 s quando o `context.Context` não tem prazo (o prazo do `ctx` continua prevalecendo).
- **Código de saída vs. erro**: saída diferente de zero, encerramento por sinal ou `TimedOut: true` retornam `ExecResult` normal com `err == nil`. Falha ao iniciar o processo devolve `ErrSpawnFailed`; máquina desconhecida ou inacessível devolve `ErrMachineUnknown`, `ErrUnreachable` ou `ErrHCMissing`.
- **`ErrUnknownOutcome`**: se a conexão cair durante a execução, `Exec` devolve `*UnknownOutcomeError` (`ErrUnknownOutcome`) e nunca repete o comando sozinho. O processo pode já ter sido executado ou ainda estar rodando na máquina alvo; verifique o efeito antes de repetir.
- **Privacidade**: `Env`, `Input`, `Stdout` e `Stderr` são ocultados em `LogValue()`, `String()` e `GoString()` (`%#v`).

```go
timeout := 30 * time.Second
res, err := client.Machines.Exec(ctx, []string{"uname", "-a"}, &herdrcore.ExecOptions{
	Timeout: &timeout,
})
if err != nil {
	if errors.Is(err, herdrcore.ErrUnknownOutcome) {
		// A conexão caiu com o comando em voo; verifique o efeito antes de repetir.
	}
	return err
}
fmt.Printf("code=%v timedOut=%v stdout=%d bytes\n", res.Code, res.TimedOut, len(res.Stdout))
```

## Gerenciar máquinas (`Add`, `List`, `Connect`, `Rename`, `Remove`)

- `Machines.Add(ctx, &MachineAddOptions{Target, Name, Session, Temporary, Via})`: cadastra outra máquina por SSH (`Target`, como `deploy@vps.staycloud.example` ou um `Host` de `~/.ssh/config`) ou por comando customizado (`Via`, exigindo `Name`).
- `Machines.List(ctx)`: lista máquinas cadastradas e seu estado atual (`MachineConnected`, `MachineConnecting`, `MachineNeedsLogin`, `MachineUnreachable`).
- `Machines.Connect(ctx, machine)`: disca imediatamente para a máquina informada e devolve o `MachineView` atualizado.
- `Machines.Rename(ctx, machine, newName)`: altera o apelido local da máquina (endereços antigos deixam de funcionar).
- `Machines.Remove(ctx, machine)`: remove o cadastro local da máquina; os programas que rodam nela continuam ativos lá.

```go
added, err := client.Machines.Add(ctx, &herdrcore.MachineAddOptions{
	Target: new("deploy@vps.staycloud.example"),
	Name:   new("vps-prod"),
})
if err != nil {
	return err
}
fmt.Println(added.Name, added.Host)

list, err := client.Machines.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(list.Machines))

connected, err := client.Machines.Connect(ctx, "vps-prod")
if err != nil {
	return err
}
fmt.Println(connected.Status)

if _, err := client.Machines.Rename(ctx, "vps-prod", "vps-sp"); err != nil {
	return err
}
if _, err := client.Machines.Remove(ctx, "vps-sp"); err != nil {
	return err
}
```

## Confiança remota

Adicionar uma máquina concede aos clientes locais do `herdr-core` o mesmo
acesso de conta que o SSH alcança na máquina remota. Use apenas destinos e
comandos `Via` confiáveis.
