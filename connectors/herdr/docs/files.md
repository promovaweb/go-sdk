# Arquivos e envio para terminais

O SDK cobre a leitura, gravação e edição atômica de arquivos no core local ou
em máquinas remotas (`file.read`, `file.write`, `file.edit`) pelo
`Client.Files`, além do envio de arquivos ao lado de terminais ativos
(`terminal.put` e o envio em partes sobre conexão binária enquadrada via
`Client.Terminals.OpenUpload` e `Client.Terminals.PutReader`).

> **Atenção**: `Files.Write` e `Files.Edit` agem de verdade no sistema de
> arquivos da máquina alvo (local ou remota, quando `On` é definido), criando
> diretórios faltantes e substituindo o arquivo com as permissões da conta do
> `herdr-core`. Nunca passe caminhos sem validação nem execute em produção sem
> conferir o destino.

## Limites e padrão de 16 MiB

- **Mensagem JSON-RPC (`DefaultMaxMessageBytes`)**: 16 MiB por padrão (o mesmo teto de quadro do `herdr-core`), para que cargas de até 8 MiB brutos codificadas em base64 (~11 MiB em JSON) funcionem na ida e na volta sem configuração extra.
- **`Files.Read` e `Files.Write`**: até `MaxFileBytes` (**8 MiB** brutos).
- **`Terminals.Put`**: até `MaxPutBytes` (**8 MiB** brutos).
- **`Upload.WriteChunk` e `Terminals.PutReader`**: pedaços de até `MaxPutChunkBytes` (**1 MiB** brutos; padrão `DefaultPutChunkBytes` de 512 KiB).

## Ler, gravar e editar (`Client.Files`)

### Leitura de texto (`file.read`)

`Files.Read(ctx, path, opts)` lê um arquivo de texto (no core local ou em uma
máquina nomeada por `On`), opcionalmente por faixa de linhas (`Offset` a partir
de 1 e `Limit`):

- Arquivos binários são recusados pelo core com `ErrNotText`.
- Erros de caminho ou permissão devolvem `ErrNotFound` ou `ErrIO`.
- `FileReadResult` implementa `LogValue()`, `String()` e `GoString()` (`%#v`) ocultando o texto para não vazar arquivos em logs.

```go
readRes, err := client.Files.Read(ctx, "/srv/app/config.toml", &herdrcore.FileReadOptions{
	Offset: new(uint64(1)),
	Limit:  new(uint64(100)),
})
if err != nil {
	return err
}
fmt.Println(readRes.First, readRes.Last, readRes.Lines)
```

### Gravação atômica (`file.write`)

`Files.Write(ctx, path, data, opts)` grava bytes binários ou texto (até
`MaxFileBytes` = 8 MiB brutos) de verdade na máquina alvo, criando diretórios
faltantes e trocando o arquivo de forma atômica:

- Arquivo existente preserva o modo de permissão; links simbólicos são seguidos.
- O conteúdo (`data`) é enviado em base64 e nunca aparece em logs nem em erros.
- Por ser uma operação de escrita, nunca é repetida automaticamente; queda no meio devolve `*UnknownOutcomeError` (`ErrUnknownOutcome`). Nesse caso, releia o arquivo com `Files.Read` (ou confira o estado no host) antes de decidir reenviar.

```go
writeRes, err := client.Files.Write(ctx, "/srv/app/estado.txt", []byte("pronto\n"), nil)
if err != nil {
	if errors.Is(err, herdrcore.ErrUnknownOutcome) {
		// O arquivo pode já ter sido gravado; confira com Files.Read antes de repetir.
	}
	return err
}
fmt.Println(writeRes.Path, writeRes.Bytes)
```

### Edição exata (`file.edit`)

`Files.Edit(ctx, path, edits, opts)` aplica uma lista de substituições exatas
(`FileEdit{Old, New}`) de verdade no arquivo da máquina alvo:

- `Old` vazio é recusado localmente com `ErrInvalidParams` (o contrato exige que `Old` apareça exatamente uma vez).
- As edições não podem se sobrepor; tudo é aplicado ou nada muda. Falha de casamento devolve `ErrEditFailed`; arquivo binário devolve `ErrNotText`; erro de E/S devolve `ErrIO`.
- `FileEdit` implementa `LogValue()`, `String()` e `GoString()` (`%#v`) ocultando `Old` e `New`.
- Em caso de `ErrUnknownOutcome`, leia o arquivo com `Files.Read` para verificar se as substituições já foram aplicadas antes de repetir.

```go
editRes, err := client.Files.Edit(ctx, "/srv/app/config.toml", []herdrcore.FileEdit{
	{Old: "debug = false", New: "debug = true"},
}, nil)
if err != nil {
	return err
}
fmt.Println(editRes.Path, editRes.Bytes)
```

## Envio de arquivos ao lado de um terminal (`Client.Terminals`)

### Quando usar `Put` vs. envio em partes (`OpenUpload` / `PutReader`)

- **`Terminals.Put(ctx, terminal, name, data)`** basta para a maioria dos arquivos comuns (até `MaxPutBytes` = 8 MiB brutos): envia em uma única chamada na conexão comum e preserva o nome do arquivo (por exemplo `.png`). Nada é digitado no terminal; o chamador decide o que fazer com `PutResult.Path`.
- **Envio em partes (`Terminals.OpenUpload` / `Terminals.PutReader`)** existe para arquivos grandes ou leitura em stream (`io.Reader`), usando uma **conexão dedicada em modo binário enquadrado (`framed`)** para não segurar a linha principal do JSON-RPC.

```go
putRes, err := client.Terminals.Put(ctx, "t1", "relatorio.txt", []byte("conteudo\n"))
if err != nil {
	return err
}
fmt.Println(putRes.Path, putRes.Bytes)
```

### Sessão enquadrada (`OpenUpload` e `*Upload`)

No protocolo do `herdr-core`, `terminal.put_begin`, `terminal.put_chunk`,
`terminal.put_finish` e `terminal.put_abort` exigem modo `framed` na mesma
conexão (caso contrário o core responde `ErrNeedsFramed`), e qualquer envio
inacabado é descartado automaticamente quando essa conexão cai:

- `up, err := client.Terminals.OpenUpload(ctx, terminal, name, totalBytes, opts)`: abre uma conexão dedicada em modo `framed`, envia `terminal.put_begin` e confere o `transfer` devolvido (abortando e fechando em caso de divergência ou `ErrUnknownOutcome`).
- `up.WriteChunk(ctx, data)`: envia cada pedaço (até `MaxPutChunkBytes` = 1 MiB) no offset atual e confere `PutPieceResult.Bytes`.
- `up.Finish(ctx)`: conclui o arquivo atomicamente (`terminal.put_finish`) e fecha a conexão dedicada. Se `Finish` devolver `ErrUnknownOutcome`, o arquivo pode já ter sido finalizado no destino; verifique antes de reenviar.
- `up.Abort(ctx)` e `up.Close()`: cancelam o envio e encerram a conexão imediatamente, sem travar mesmo se o core parar de ler. `Client.Close()` também encerra todas as sessões `Upload` abertas.

```go
payload := []byte("arquivo em partes")
up, err := client.Terminals.OpenUpload(ctx, "t1", "pacote.bin", uint64(len(payload)), nil)
if err != nil {
	return err
}
defer up.Close()

if _, err := up.WriteChunk(ctx, payload); err != nil {
	_ = up.Abort(context.Background())
	return err
}
res, err := up.Finish(ctx)
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

### Envio por `io.Reader` (`PutReader`)

`Terminals.PutReader(ctx, terminal, name, reader, opts)` abre uma sessão
`Upload`, envia pedaços de até `DefaultPutChunkBytes` (512 KiB, ajustável até
1 MiB) e chama `Finish`:

- Quando `opts.Size` é informado, lê **exatamente** `Size` bytes e nunca tenta ler um byte extra além do tamanho declarado, permitindo consumir streams de rede que não fecham com EOF.
- Em qualquer erro de leitura, erro RPC ou cancelamento do contexto após `OpenUpload`, chama `Abort` e `Close` para não deixar transferência pela metade no core.

```go
body := bytes.NewReader([]byte("stream de entrada"))
res, err := client.Terminals.PutReader(ctx, "t1", "stream.bin", body, &herdrcore.PutReaderOptions{
	Size:      new(uint64(body.Len())),
	ChunkSize: 64 * 1024,
})
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```
