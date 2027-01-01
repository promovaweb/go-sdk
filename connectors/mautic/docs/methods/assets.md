# Assets (Mautic SDK para Go)

Arquivos rastreáveis para download (PDFs, planilhas e materiais ricos) vinculados a campanhas e formulários.

### Assets.All

Percorre todos os materiais rastreáveis para download disponíveis na biblioteca do Mautic.

**Quando usar:** Ideal para inventariar PDFs e arquivos ricos sem controlar offset manualmente.

**Rota da API:** Iterador Go que pagina Assets.List automaticamente.

```go
func (s *AssetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Asset, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[Asset, error]`. Emite cada Asset em sequência via iter.Seq2[Asset, error].

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
for asset, err := range client.Assets.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(asset.ID, asset.Title)
}
```

### Assets.BatchCreate

Cadastra vários materiais para download em uma única chamada ao Mautic.

**Quando usar:** Agilize a publicação de uma coleção de PDFs ou guias de uma só vez.

**Rota da API:** `POST /api/assets/batch/new`

```go
func (s *AssetsService) BatchCreate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do material alvo em lotes. |
| `items.Title` | `*string` | Não | Título do arquivo. |
| `items.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `items.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `items.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `items.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `items.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[Asset], *Response, error)`. BatchResult[Asset] com cada material salvo e falhas individuais, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
t1 := "Guia Técnico"
res, _, err := client.Assets.BatchCreate(ctx, []mautic.AssetInput{{Title: &t1}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Assets.BatchDelete

Exclui definitivamente os materiais para download indicados em ids.

**Quando usar:** Recorra a este lote para tirar do ar arquivos antigos que não devem mais receber downloads.

**Rota da API:** `DELETE /api/assets/batch/delete`

```go
func (s *AssetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Asset], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs numéricos dos materiais a apagar. |

**Retorno:** `(BatchResult[Asset], *Response, error)`. BatchResult[Asset] confirmando quais materiais foram removidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Assets.BatchDelete(ctx, []int{10, 11})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Assets.BatchReplace

Substitui integralmente via PUT os campos de vários materiais para download.

**Quando usar:** Prefira apenas quando enviar o objeto completo de cada material, pois PUT limpa campos ausentes.

**Rota da API:** `PUT /api/assets/batch/edit`

```go
func (s *AssetsService) BatchReplace(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do material alvo em lotes. |
| `items.Title` | `*string` | Não | Título do arquivo. |
| `items.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `items.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `items.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `items.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `items.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[Asset], *Response, error)`. BatchResult[Asset] refletindo o estado final após o PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 10
t := "Manual Atualizado"
res, _, err := client.Assets.BatchReplace(ctx, []mautic.AssetInput{{ID: &id, Title: &t}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Assets.BatchUpdate

Aplica ajustes parciais via PATCH em múltiplos materiais para download preservando os demais campos.

**Quando usar:** Apropriado para trocar categoria ou status de publicação de vários arquivos de uma vez.

**Rota da API:** `PATCH /api/assets/batch/edit`

```go
func (s *AssetsService) BatchUpdate(ctx context.Context, items []AssetInput) (BatchResult[Asset], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do material alvo em lotes. |
| `items.Title` | `*string` | Não | Título do arquivo. |
| `items.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `items.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `items.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `items.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `items.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[Asset], *Response, error)`. BatchResult[Asset] com os materiais atualizados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 10
pub := true
res, _, err := client.Assets.BatchUpdate(ctx, []mautic.AssetInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Assets.Create

Registra um novo material rastreável (arquivo local já enviado em Files ou URL remota).

**Quando usar:** Chame logo após subir o arquivo em Files.Upload ou para rastrear um link externo.

**Rota da API:** `POST /api/assets/new`

```go
func (s *AssetsService) Create(ctx context.Context, in AssetInput) (Asset, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do material alvo em lotes. |
| `in.Title` | `*string` | Não | Título do arquivo. |
| `in.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `in.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `in.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `in.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `in.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(Asset, *Response, error)`. O Asset criado com link público rastreado DownloadURL.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do material. |
| `Title` | `string` | Título público do material. |
| `Alias` | `string` | Slug usado no endereço de download. |
| `Description` | `string` | Notas internas sobre o conteúdo do arquivo. |
| `StorageLocation` | `string` | Origem do arquivo: "local" ou "remote". |
| `Path` | `string` | Caminho interno quando hospedado localmente. |
| `RemotePath` | `string` | URL externa quando StorageLocation é "remote". |
| `OriginalFileName` | `string` | Nome original do arquivo enviado. |
| `MIME` | `string` | Tipo MIME detectado para o download. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `DownloadCount` | `FlexInt` | Total acumulado de downloads. |
| `UniqueDownloadCount` | `FlexInt` | Downloads únicos contabilizados. |
| `DownloadURL` | `string` | Endereço público rastreado entregue aos leads. |
| `IsPublished` | `bool` | Indica se o download está liberado. |
| `Category` | `*CategorySummary` | Categoria do material, se atribuída. |
| `DateAdded` | `Timestamp` | Momento de cadastro do material. |
| `DateModified` | `Timestamp` | Última modificação nos metadados do material. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
title := "Planilha de Custos"
loc := "remote"
remote := "https://cdn.example.com/planilha.pdf"
asset, _, err := client.Assets.Create(ctx, mautic.AssetInput{Title: &title, StorageLocation: &loc, RemotePath: &remote})
if err != nil {
	return err
}
fmt.Println(asset.ID, asset.DownloadURL)
```

### Assets.Delete

Apaga permanentemente um material para download pelo seu ID.

**Quando usar:** Remova o material quando o link rastreado não puder mais ficar acessível.

**Rota da API:** `DELETE /api/assets/{id}/delete`

```go
func (s *AssetsService) Delete(ctx context.Context, id int) (Asset, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do material a apagar. |

**Retorno:** `(Asset, *Response, error)`. Snapshot do Asset removido antes da exclusão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do material. |
| `Title` | `string` | Título público do material. |
| `Alias` | `string` | Slug usado no endereço de download. |
| `Description` | `string` | Notas internas sobre o conteúdo do arquivo. |
| `StorageLocation` | `string` | Origem do arquivo: "local" ou "remote". |
| `Path` | `string` | Caminho interno quando hospedado localmente. |
| `RemotePath` | `string` | URL externa quando StorageLocation é "remote". |
| `OriginalFileName` | `string` | Nome original do arquivo enviado. |
| `MIME` | `string` | Tipo MIME detectado para o download. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `DownloadCount` | `FlexInt` | Total acumulado de downloads. |
| `UniqueDownloadCount` | `FlexInt` | Downloads únicos contabilizados. |
| `DownloadURL` | `string` | Endereço público rastreado entregue aos leads. |
| `IsPublished` | `bool` | Indica se o download está liberado. |
| `Category` | `*CategorySummary` | Categoria do material, se atribuída. |
| `DateAdded` | `Timestamp` | Momento de cadastro do material. |
| `DateModified` | `Timestamp` | Última modificação nos metadados do material. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
del, _, err := client.Assets.Delete(ctx, 10)
if err != nil {
	return err
}
fmt.Println(del.Title)
```

### Assets.Get

Busca os metadados e contadores de download de um material específico.

**Quando usar:** Consulte quando quiser ler DownloadCount, MIME ou DownloadURL de um arquivo conhecido.

**Rota da API:** `GET /api/assets/{id}`

```go
func (s *AssetsService) Get(ctx context.Context, id int) (Asset, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do material consultado. |

**Retorno:** `(Asset, *Response, error)`. Asset encontrado na instância.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do material. |
| `Title` | `string` | Título público do material. |
| `Alias` | `string` | Slug usado no endereço de download. |
| `Description` | `string` | Notas internas sobre o conteúdo do arquivo. |
| `StorageLocation` | `string` | Origem do arquivo: "local" ou "remote". |
| `Path` | `string` | Caminho interno quando hospedado localmente. |
| `RemotePath` | `string` | URL externa quando StorageLocation é "remote". |
| `OriginalFileName` | `string` | Nome original do arquivo enviado. |
| `MIME` | `string` | Tipo MIME detectado para o download. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `DownloadCount` | `FlexInt` | Total acumulado de downloads. |
| `UniqueDownloadCount` | `FlexInt` | Downloads únicos contabilizados. |
| `DownloadURL` | `string` | Endereço público rastreado entregue aos leads. |
| `IsPublished` | `bool` | Indica se o download está liberado. |
| `Category` | `*CategorySummary` | Categoria do material, se atribuída. |
| `DateAdded` | `Timestamp` | Momento de cadastro do material. |
| `DateModified` | `Timestamp` | Última modificação nos metadados do material. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
asset, _, err := client.Assets.Get(ctx, 10)
if err != nil {
	return err
}
fmt.Println(asset.Title, asset.DownloadCount)
```

### Assets.List

Recupera uma página de materiais para download com filtro de busca e ordenação.

**Quando usar:** Empregue para exibir arquivos paginados em telas administrativas.

**Rota da API:** `GET /api/assets`

```go
func (s *AssetsService) List(ctx context.Context, opts ListOptions) (Page[Asset], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Asset], *Response, error)`. Page[Asset] com total de registros e os itens da página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.Assets.List(ctx, mautic.ListOptions{Search: "ebook", Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total, len(page.Items))
```

### Assets.Replace

Sobrescreve totalmente um material para download via PUT (campos omitidos são apagados).

**Quando usar:** Adote apenas quando reescrever toda a definição do material; para edições pontuais use Assets.Update.

**Rota da API:** `PUT /api/assets/{id}/edit`

```go
func (s *AssetsService) Replace(ctx context.Context, id int, in AssetInput) (Asset, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do material a substituir. |
| `in.ID` | `*int` | Não | ID do material alvo em lotes. |
| `in.Title` | `*string` | Não | Título do arquivo. |
| `in.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `in.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `in.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `in.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `in.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(Asset, *Response, error)`. Asset gravado após a substituição completa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do material. |
| `Title` | `string` | Título público do material. |
| `Alias` | `string` | Slug usado no endereço de download. |
| `Description` | `string` | Notas internas sobre o conteúdo do arquivo. |
| `StorageLocation` | `string` | Origem do arquivo: "local" ou "remote". |
| `Path` | `string` | Caminho interno quando hospedado localmente. |
| `RemotePath` | `string` | URL externa quando StorageLocation é "remote". |
| `OriginalFileName` | `string` | Nome original do arquivo enviado. |
| `MIME` | `string` | Tipo MIME detectado para o download. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `DownloadCount` | `FlexInt` | Total acumulado de downloads. |
| `UniqueDownloadCount` | `FlexInt` | Downloads únicos contabilizados. |
| `DownloadURL` | `string` | Endereço público rastreado entregue aos leads. |
| `IsPublished` | `bool` | Indica se o download está liberado. |
| `Category` | `*CategorySummary` | Categoria do material, se atribuída. |
| `DateAdded` | `Timestamp` | Momento de cadastro do material. |
| `DateModified` | `Timestamp` | Última modificação nos metadados do material. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
title := "E-book v2"
asset, _, err := client.Assets.Replace(ctx, 10, mautic.AssetInput{Title: &title})
if err != nil {
	return err
}
fmt.Println(asset.Title)
```

### Assets.Update

Edita apenas os campos informados de um material para download via PATCH.

**Quando usar:** Indicado para ajustar título, alias ou publicação sem perder configurações existentes.

**Rota da API:** `PATCH /api/assets/{id}/edit`

```go
func (s *AssetsService) Update(ctx context.Context, id int, in AssetInput) (Asset, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do material a editar. |
| `in.ID` | `*int` | Não | ID do material alvo em lotes. |
| `in.Title` | `*string` | Não | Título do arquivo. |
| `in.Alias` | `*string` | Não | Slug opcional da URL de download. |
| `in.Description` | `*string` | Não | Resumo do conteúdo do material. |
| `in.StorageLocation` | `*string` | Não | Define "local" ou "remote". |
| `in.File` | `*string` | Não | Nome do arquivo previamente enviado em Files.Upload para assets. |
| `in.RemotePath` | `*string` | Não | URL externa do arquivo quando remoto. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a disponibilidade do link. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(Asset, *Response, error)`. Asset já atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do material. |
| `Title` | `string` | Título público do material. |
| `Alias` | `string` | Slug usado no endereço de download. |
| `Description` | `string` | Notas internas sobre o conteúdo do arquivo. |
| `StorageLocation` | `string` | Origem do arquivo: "local" ou "remote". |
| `Path` | `string` | Caminho interno quando hospedado localmente. |
| `RemotePath` | `string` | URL externa quando StorageLocation é "remote". |
| `OriginalFileName` | `string` | Nome original do arquivo enviado. |
| `MIME` | `string` | Tipo MIME detectado para o download. |
| `Size` | `FlexInt` | Tamanho do arquivo em bytes. |
| `DownloadCount` | `FlexInt` | Total acumulado de downloads. |
| `UniqueDownloadCount` | `FlexInt` | Downloads únicos contabilizados. |
| `DownloadURL` | `string` | Endereço público rastreado entregue aos leads. |
| `IsPublished` | `bool` | Indica se o download está liberado. |
| `Category` | `*CategorySummary` | Categoria do material, se atribuída. |
| `DateAdded` | `Timestamp` | Momento de cadastro do material. |
| `DateModified` | `Timestamp` | Última modificação nos metadados do material. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
pub := false
asset, _, err := client.Assets.Update(ctx, 10, mautic.AssetInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(asset.IsPublished)
```

