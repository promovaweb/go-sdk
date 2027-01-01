# Tela ao vivo (`terminal.attach`)

`Client.Terminals.Attach` abre um fluxo binário enquadrado (`framed: true`) em
uma conexão dedicada para interagir em tempo real com um terminal ativo do
`herdr-core`. Como a sessão usa sua própria conexão, um attach ativo ou lento
nunca trava chamadas RPC comuns no mesmo `Client`.

## Formato de quadros

Após o handshake `hello` com `framed: true` em modo texto, toda comunicação na
conexão segue o enquadramento binário do `herdr-core`:

```text
[channel u32 LE][kind u8][len u32 LE][payload]
```

- Cabeçalho fixo de 9 bytes em little-endian.
- Limite de payload do protocolo: 16 MiB (`MaxAttachFrameBytes`), redutível por
  sessão com `WithAttachMaxFrameBytes(n)`. Quadros acima do limite são
  rejeitados com `ErrMessageTooLarge` antes de alocar memória.
- Canal `0` transporta JSON-RPC (`terminal.attach`); o canal retornado em
  `AttachSession.Channel()` transporta o stream do terminal.

Tipos de quadro (`FrameKind`):

| Valor | Constante | Direção | Payload |
| --- | --- | --- | --- |
| `0` | `FrameData` | ambos | bytes brutos de saída ou entrada humana |
| `1` | `FrameCredit` | cliente -> core | `u32 LE` de bytes consumidos |
| `2` | `FrameClose` | ambos | vazio no detach; JSON de motivo vindo do core |
| `3` | `FrameResize` | ambos | `u16 LE cols`, `u16 LE rows` |
| `4` | `FrameFocus` | cliente -> core | 1 byte (`1` foco ganho, `0` perdido) |
| `5` | `FrameFacts` | cliente -> core | JSON de `AttachDisplayFacts` |
| `6` | `FrameAutomaticInput` | cliente -> core | respostas automáticas de terminal |
| `7` | `FrameSizeControl` | core -> cliente | `u16 LE cols`, `u16 LE rows`, `u8 flags` (bit 0 = líder) |

## Uso básico

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{
	Terminal: "t7",
	Cols:     120,
	Rows:     40,
})
if err != nil {
	return err
}
defer sess.Close()

// Escrever entrada humana (DATA).
if _, err := sess.Write([]byte("ls\n")); err != nil {
	return err
}

// Redimensionar a grade (RESIZE).
if err := sess.Resize(ctx, 140, 45); err != nil {
	return err
}

// Ler saída bruta como io.Reader (com CREDIT automático).
buf := make([]byte, 4096)
n, err := sess.Read(buf)
```

## Leitura ordenada de quadros (`ReadFrame` e `Frames`)

Quando o visualizador precisa respeitar a posição exata de `FrameResize`
(`resize_notifications: true`) ou `FrameSizeControl` (`size_control: true`)
antes dos bytes `FrameData` seguintes, use `ReadFrame(ctx)` ou `Frames(ctx)`:

```go
for frame, err := range sess.Frames(ctx) {
	if err != nil {
		return err
	}
	switch frame.Kind {
	case herdrcore.FrameSizeControl:
		// Aplique frame.Cols x frame.Rows (frame.Leads indica liderança).
	case herdrcore.FrameResize:
		// Aplique o novo tamanho antes do próximo FrameData.
	case herdrcore.FrameData:
		// Escreva frame.Data na tela.
	case herdrcore.FrameClose:
		// frame.CloseReason traz motivo, código de saída ou sinal.
	}
}
```

## Controle de fluxo (`CREDIT`)

O stream começa com 256 KiB de crédito no `herdr-core`. Por padrão
(`WithAttachAutoCredit(true)`), o SDK acumula bytes consumidos de `FrameData` e
envia `FrameCredit` automaticamente a cada 32 KiB (`WithAttachCreditThreshold`).
Quem preferir gerenciar crédito manualmente pode desabilitar o envio automático
e chamar `sess.SendCredit(ctx, n)`.

## Entrada automática e observadores

- `sess.WriteAutomaticInput(ctx, data)`: envia respostas automáticas de queries
  do terminal (como modo 2048 ou XTGETTCAP) como `FrameAutomaticInput` (kind 6)
  somente quando tanto `hello.features` quanto a resposta de `terminal.attach`
  confirmam `automatic_input`; caso contrário, usa `FrameData` (kind 0), como
  exige o protocolo para não perder entrada em cores mais antigos.
- Modo observador (`Observe: new(true)`): `Write`, `WriteAutomaticInput` e
  `Resize` retornam `ErrInvalidParams`.

## Desligar sem encerrar e fim do processo

- **Desligar (`Detach` / `Close`)**: envia um quadro `FrameClose` vazio, aguarda
  brevemente a confirmação `FrameClose` do core, fecha a conexão dedicada e
  encerra a goroutine de leitura. O programa dentro do terminal continua rodando.
- **Fim do processo**: quando o processo termina ou é perdido, o core envia
  `FrameClose` com JSON (`{"reason":"exited","exit_code":0,"signal":null}`).
  `Read` devolve `io.EOF`, `sess.Done()` fecha e `sess.CloseReason()` retorna
  `Reason`, `ExitCode`, `Signal` e `Raw`.
- **Queda inesperada**: se a conexão cair sem `FrameClose`, `Read` e `ReadFrame`
  devolvem `ErrConnectionLost`.

## Segurança

O conteúdo enviado (`Write`, `WriteAutomaticInput`) e recebido (`FrameData`)
nunca é gravado em logs `slog` nem incluído em mensagens de erro.
