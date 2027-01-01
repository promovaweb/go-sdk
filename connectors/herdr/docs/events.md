# Eventos ao vivo (`events.subscribe`)

`Client.Events.Subscribe` acompanha mudanças de terminais e documentos em tempo
real como um `iter.Seq2[Event, error]`, sobre uma conexão dedicada em modo
texto (NDJSON). Por usar uma conexão própria, uma inscrição ativa ou lenta
nunca bloqueia chamadas comuns (`Server.Status`, `Terminals.List`, etc.) feitas
no mesmo `Client`.

## Uso básico

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
	if err != nil {
		return err
	}
	switch ev.Kind {
	case herdrcore.EventKindSnapshot:
		// Retrato inicial (ou novo retrato após reconexão).
		if ev.Reconnected {
			// Recarregue documentos observados se necessário.
		}
	case herdrcore.EventKindMissed:
		// Assinante ficou para trás ou máquina remota reconectou.
		// ev.Snapshot traz o retrato atualizado e ev.PossibleLoss é true.
	case herdrcore.EventKindChange:
		// ev.Type indica a mudança (created, status, turn, finished, doc, ...).
	case herdrcore.EventKindHeartbeat:
		// Sinal de vida periódico com ev.Seq.
	case herdrcore.EventKindDropped:
		// Perda local no fim do fluxo sob OverflowDropNewest (ev.DroppedBefore).
	case herdrcore.EventKindUnknown:
		// Notificação futura preservada em ev.Method e ev.RawData.
	}
}
```

## Filtros (`SubscribeParams`)

- `Terminal`: acompanha apenas um terminal (`t7`, nome ou `maquina/t7`).
- `ChildrenOf`: acompanha apenas filhos do terminal informado.
- `Labels`: acompanha apenas terminais que carregam todos os rótulos informados.
- `Docs`: acompanha eventos `doc` por nome exato ou prefixo terminado em `*`.
  Assinar somente documentos produz snapshots com lista de terminais vazia.

## Snapshot, ordem e `missed`

O protocolo entrega primeiro o snapshot inicial (`EventKindSnapshot`) com
`Seq` e a lista de terminais correspondentes. A partir daí, cada mudança
chega em ordem crescente de `Seq`.

- O SDK descarta automaticamente eventos cujo `Seq` seja menor ou igual ao
  último `Seq` já entregue (incluindo eventos anteriores ao `Seq` do snapshot
  inicial ou de uma notificação `missed`).
- Quando o assinante fica para trás ou uma máquina remota reconecta, o core
  envia `missed` com um snapshot fresco (`EventKindMissed`, `PossibleLoss: true`).
  Assinantes de documentos devem reler os documentos via `doc.get` após
  `EventKindMissed` ou reconexão, porque snapshots carregam apenas terminais.

## Eventos tipados e eventos desconhecidos

Todos os 13 tipos documentados do `herdr-core` são decodificados em campos
tipados no `Event`: `created`, `lost`, `restarted`, `keep`, `finished`,
`removed`, `status`, `turn`, `title`, `labels`, `size`, `foreground` (incluindo
`ForegroundCleared: true` quando `data` é `null`) e `doc`.

- `Event.Type` é um tipo `string` aberto (`EventType`). Tipos novos adicionados
  por versões futuras do `herdr-core` não falham a decodificação: o nome fica
  em `Event.Type` e o JSON original em `Event.RawData`.
- Métodos de notificação desconhecidos são entregues como `EventKindUnknown`,
  preservando `Event.Method` e `Event.RawData`.

## Leitor lento

`WithEventBuffer(n)` define o tamanho da fila local (padrão `64`) e
`WithSlowConsumerPolicy` escolhe o comportamento quando a fila enche:

- `OverflowBlock` (padrão): pausa a leitura no socket dedicado até o consumidor
  avançar. Isso permite que o próprio `herdr-core` detecte o leitor lento e
  envie `missed` + snapshot, sem travar chamadas comuns do `Client`.
- `OverflowDropOldest`: descarta o evento comum mais antigo da fila e informa
  `DroppedBefore` e `PossibleLoss: true` no próximo item.
- `OverflowDropNewest`: descarta o evento comum recém-chegado e informa
  `DroppedBefore` e `PossibleLoss: true` no próximo item (ou via
  `EventKindDropped` se a fila esvaziar sem novos eventos).

Eventos `EventKindSnapshot` e `EventKindMissed` nunca são descartados.

## Conexão muda e timeout de inatividade

O `herdr-core` envia `heartbeat` a cada 15 segundos quando não há eventos na
fila. Em conexões sobre rede ou SSH que morrem em silêncio, o leitor detecta a
inatividade após `DefaultEventIdleTimeout` (45 segundos por padrão), trata como
`ErrConnectionLost` e reconecta automaticamente quando `WithReconnect(true)`
está habilitado.

Use `WithEventIdleTimeout(d)` para ajustar o prazo ou `WithEventIdleTimeout(0)`
para desabilitar o limite de inatividade.

## Reconexão opcional (somente leitura)

Por padrão (`WithReconnect(false)`), uma queda de conexão encerra o laço com
`ErrConnectionLost`. Com `WithReconnect(true)` e `WithReconnectBackoff(init, max)`:

- A reconexão atua apenas na leitura da assinatura, nunca em operações de escrita.
- Erros permanentes (`ErrNotFound`, `ErrMachineUnknown`, `ErrUnsupportedGeneration`,
  `ErrMethodNotSupported`, `ErrSocketPermission`, `ErrClosed`, cancelamento de
  contexto) encerram imediatamente sem reconectar.
- Se o core não estiver rodando na primeira tentativa (`ErrCoreNotRunning`), o
  iterador falha imediatamente; se cair após uma conexão estabelecida, reconecta
  com espera exponencial e variação aleatória.
- Ao reconectar, o SDK obtém um novo snapshot (pois `Seq` reinicia com um novo
  processo do core) e entrega `EventKindSnapshot` com `Reconnected: true` e
  `PossibleLoss: true`.

## Encerramento e reuso

Sair do `for` com `break`, cancelar `ctx` ou chamar `client.Close()` fecha a
conexão dedicada imediatamente e aguarda a goroutine de leitura terminar antes
de retornar. O iterador devolvido por `Subscribe` é de uso único; iterar uma
segunda vez devolve `ErrIteratorReused`.
