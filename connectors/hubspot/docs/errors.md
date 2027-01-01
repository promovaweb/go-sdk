# Erros

## `*APIError` e sentinelas HTTP

Respostas HTTP fora de `2xx` retornam `*hubspot.APIError`, que implementa `Is` para as sentinelas:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrRateLimited` (429)
- `ErrServer` (5xx)

Além de `StatusCode`, `Message` e `RequestID`, `*APIError` expõe os campos próprios da HubSpot: `CorrelationID`, `Category`, `SubCategory` e `Errors` (`[]ErrorItem`), verificáveis via `apiErr.HasCode(...)`.

## HTTP `207 Multi-Status` em lotes (`ErrPartialSuccess`)

Operações em lote (`BatchCreate`, `BatchRead`, `BatchUpdate`, `BatchUpsert`, `Associations.BatchCreate`, `Associations.BatchRead`, `Associations.BatchArchive`) podem retornar HTTP `207 Multi-Status` quando parte dos itens falha.

Nesse caso, o SDK devolve **os resultados efetivamente retornados pelo servidor** em `BatchResult[T]` (nunca inventando entradas omitidas) junto com um `*PartialBatchError` compatível com `errors.Is(err, hubspot.ErrPartialSuccess)`:

```go
res, _, err := client.Contacts.BatchCreate(ctx, params)
if errors.Is(err, hubspot.ErrPartialSuccess) {
	var partial *hubspot.PartialBatchError
	if errors.As(err, &partial) {
		fmt.Printf("sucesso=%d falhas=%d\n", len(res.Results), partial.NumErrors)
	}
}
```

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) recebe status `2xx` do servidor, mas o corpo vem vazio, truncado, inválido ou excede `WithMaxResponseBytes`, o SDK retorna um erro que casa com `errors.Is(err, hubspot.ErrWriteResponseUnreadable)` (mantendo a causa original via `Unwrap`) junto com o `*Response` contendo status e `RequestID`.

```go
created, resp, err := client.Contacts.Create(ctx, params)
if errors.Is(err, hubspot.ErrWriteResponseUnreadable) {
	// A HubSpot aceitou a escrita (status 2xx). Não repita sem consultar antes.
	fmt.Printf("status=%d request_id=%s err=%v\n", resp.StatusCode, resp.RequestID, err)
	return err
}
```

## Teto de 10.000 resultados em buscas (`ErrSearchLimitReached`)

A Search API da HubSpot limita cada consulta a 10.000 resultados (`MaxSearchResults`). O iterador `SearchAll` devolve `ErrSearchLimitReached` ao atingir esse teto em vez de encerrar silenciosamente.

## Redação de credenciais e dados de cliente

Antes de devolver `*APIError`, `*PartialBatchError` ou erros de rede (`*url.Error`), e ao gravar caminhos no logger de depuração, o SDK substitui por `[REDACTED]`:

- **Credenciais**: tokens Bearer/Basic, `client_secret`, `refresh_token`, códigos de autorização e tokens presentes no caminho da URL (`/oauth/v1/access-tokens/{token}`, `/oauth/v1/refresh-tokens/{token}`), nas formas crua, escapada para URL, escapada em JSON e em base64 (valores com 6 ou mais bytes).
- **Dados de cliente pelo lugar no pedido (independente do nome da propriedade)**:
  - todo valor de `Properties` em `Create`, `Update`, `BatchCreate`, `BatchUpdate` e `BatchUpsert` (inclusive propriedades customizadas como `cpf_do_cliente`, `renda_mensal` ou `hs_note_body`, sejam textos, números, datas ou textos com aspas, acentos e quebras de linha);
  - `Query`, `Value`, `HighValue` e `Values` em `Search` e `SearchAll`;
  - identificadores usados com `IDProperty` preenchido (`Get`, `Update`, `GDPRDelete`, `BatchRead`, `BatchUpdate`, `BatchUpsert`), inclusive na forma codificada na URL e no caminho gravado em log;
  - e-mail de filtro em `Owners.List` e nome/caminho/URL de arquivo em `Files.Upload`, `Files.Search` e `Files.Update`.

Nomes de propriedade, operadores de busca, códigos e categorias de erro (`VALIDATION_ERROR`, `INVALID_VALUE`) permanecem visíveis para diagnóstico. Valores curtos (menores que 6 bytes, como `1` ou `true`) são trocados apenas como valores JSON exatos ou entre limites de palavra, evitando corromper o restante da mensagem.

### Como conferir o valor original quando precisar depurar

O SDK omite os dados de cliente dos erros e logs justamente para evitar vazamento acidental em sistemas de observabilidade. Quando precisar inspecionar o valor exato que causou a rejeição, consulte diretamente o struct de entrada que o seu código acabou de enviar (por exemplo, `params.Properties.Raw("cpf_do_cliente")` ou `params.Query`), correlacionando-o com o nome da propriedade (`item.Field`) e o `CorrelationID` devolvidos em `*APIError`.
