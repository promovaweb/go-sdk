# Documentos versionados

O `Client.Documents` (`DocumentsService`) expõe `doc.get` e `doc.set`, que
armazenam documentos JSON opacos com controle otimista de concorrência por
versão no core local ou em uma máquina remota (`On`).

## Limite de tamanho

O limite de um documento serializado em JSON é `MaxDocumentBytes` (**1 MiB**).
Documentos acima desse limite são recusados antes do envio com
`ErrInvalidParams`.

## Leitura (`Documents.Get`)

`Documents.Get(ctx, name, opts)` devolve `DocGetResult`:

- `Version`: começa em `0` quando o documento nunca foi gravado. Exclusões mantêm a versão.
- `Value`: `json.RawMessage` bruto (ou `null` quando ausente/removido).
- `Exists()`: informa se há valor não nulo.
- `Decode(&dst)`: decodifica `Value` para o tipo Go desejado, devolvendo `ErrNotFound` quando o documento está nulo.
- `DocGetResult` implementa `LogValue()`, `String()` e `GoString()` (`%#v`) ocultando `Value` para proteger o conteúdo contra vazamento em logs.

## Gravação e exclusão com controle de versão (`Documents.Set`)

`Documents.Set(ctx, name, value, version, opts)` grava `value` (até
`MaxDocumentBytes` = 1 MiB serializado em JSON) somente se a versão atual no
core for igual a `version` (passe `0` para um nome nunca gravado):

- Passar `nil` em `value` envia JSON `null`, apagando o valor e preservando a versão.
- Se outra operação atualizou o documento antes, `Set` devolve `*DocConflictError`, que casa com `errors.Is(err, herdrcore.ErrConflict)` e com `errors.As(err, &coreErr)`, trazendo `Name` e `ExpectedVersion`.
- Em caso de queda durante a escrita, devolve `*UnknownOutcomeError` (`ErrUnknownOutcome`) sem repetir automaticamente; chame `Documents.Get` para conferir a versão atual e o conteúdo gravado antes de tentar novamente.

```go
type deployState struct {
	Fase string `json:"fase"`
}

doc, err := client.Documents.Get(ctx, "estado-deploy", nil)
if err != nil {
	return err
}

var current deployState
if doc.Exists() {
	if err := doc.Decode(&current); err != nil {
		return err
	}
}

res, err := client.Documents.Set(ctx, "estado-deploy", deployState{Fase: "ok"}, doc.Version, nil)
if err != nil {
	var conflict *herdrcore.DocConflictError
	if errors.As(err, &conflict) {
		// Releia o documento com Get e tente novamente com a versão nova.
	}
	if errors.Is(err, herdrcore.ErrUnknownOutcome) {
		// A gravação pode ter ocorrido; consulte Documents.Get antes de repetir.
	}
	return err
}
fmt.Println(res.Version)

// Para apagar o valor mantendo a versão:
if _, err := client.Documents.Set(ctx, "estado-deploy", nil, res.Version, nil); err != nil {
	return err
}
```
