# Devices (Mautic SDK para Go)

Dispositivos rastreados (desktop, smartphone, tablet) associados aos contatos.

### Devices.All

Percorre todos os dispositivos rastreados registrados na instância Mautic.

**Quando usar:** Extraia o conjunto completo de aparelhos para análises de plataforma e sistema operacional.

**Rota da API:** Iterador Go que pagina Devices.List automaticamente.

```go
func (s *DevicesService) All(ctx context.Context, opts ListOptions) iter.Seq2[Device, error]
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

**Retorno:** `iter.Seq2[Device, error]`. iter.Seq2[Device, error] entregando cada dispositivo.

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
for dev, err := range client.Devices.All(ctx, mautic.ListOptions{Limit: 100}) {
	if err != nil {
		return err
	}
	fmt.Println(dev.ID, dev.Device)
}
```

### Devices.BatchCreate

Registra vários dispositivos de contatos em uma única requisição.

**Quando usar:** Importe histórico de aparelhos coletado por outro aplicativo.

**Rota da API:** `POST /api/devices/batch/new`

```go
func (s *DevicesService) BatchCreate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `items.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `items.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `items.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `items.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(BatchResult[Device], *Response, error)`. BatchResult[Device] com os dispositivos salvos.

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
lead := 101
d := "smartphone"
res, _, err := client.Devices.BatchCreate(ctx, []mautic.DeviceInput{{Lead: &lead, Device: &d}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Devices.BatchDelete

Apaga definitivamente os dispositivos listados em ids.

**Quando usar:** Limpe registros de dispositivos antigos ou de teste em lote.

**Rota da API:** `DELETE /api/devices/batch/delete`

```go
func (s *DevicesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Device], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos dispositivos a remover. |

**Retorno:** `(BatchResult[Device], *Response, error)`. BatchResult[Device] das exclusões.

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
res, _, err := client.Devices.BatchDelete(ctx, []int{40, 41})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Devices.BatchReplace

Substitui integralmente múltiplos registros de dispositivos via PUT.

**Quando usar:** Reescreva todos os atributos de hardware de vários dispositivos.

**Rota da API:** `PUT /api/devices/batch/edit`

```go
func (s *DevicesService) BatchReplace(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `items.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `items.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `items.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `items.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(BatchResult[Device], *Response, error)`. BatchResult[Device] atualizado.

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
id := 40
d := "desktop"
res, _, err := client.Devices.BatchReplace(ctx, []mautic.DeviceInput{{ID: &id, Device: &d}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Devices.BatchUpdate

Edita parcialmente atributos de vários dispositivos via PATCH.

**Quando usar:** Corrija marca, modelo ou sistema operacional em lote.

**Rota da API:** `PATCH /api/devices/batch/edit`

```go
func (s *DevicesService) BatchUpdate(ctx context.Context, items []DeviceInput) (BatchResult[Device], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `items.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `items.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `items.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `items.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `items.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(BatchResult[Device], *Response, error)`. BatchResult[Device] modificado.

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
id := 40
osName := "Linux"
res, _, err := client.Devices.BatchUpdate(ctx, []mautic.DeviceInput{{ID: &id, DeviceOSName: &osName}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Devices.Create

Cadastra um novo dispositivo rastreado associado a um contato.

**Quando usar:** Registre manualmente um aparelho conhecido de um lead.

**Rota da API:** `POST /api/devices/new`

```go
func (s *DevicesService) Create(ctx context.Context, in DeviceInput) (Device, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `in.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `in.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `in.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `in.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(Device, *Response, error)`. Device criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do dispositivo. |
| `Device` | `string` | Tipo de aparelho (desktop, smartphone, tablet, etc.). |
| `DeviceOSName` | `string` | Nome completo do sistema operacional. |
| `DeviceOSShortName` | `string` | Sigla do sistema operacional. |
| `DeviceOSVersion` | `string` | Versão do sistema operacional. |
| `DeviceOSPlatform` | `string` | Arquitetura ou plataforma do sistema. |
| `DeviceBrand` | `string` | Fabricante do hardware. |
| `DeviceModel` | `string` | Modelo específico do aparelho. |
| `DateAdded` | `Timestamp` | Data em que o dispositivo foi identificado pela primeira vez. |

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
lead := 101
d := "smartphone"
dev, _, err := client.Devices.Create(ctx, mautic.DeviceInput{Lead: &lead, Device: &d})
if err != nil {
	return err
}
fmt.Println(dev.ID)
```

### Devices.Delete

Remove permanentemente um dispositivo rastreado pelo ID.

**Quando usar:** Elimine um registro de aparelho individual.

**Rota da API:** `DELETE /api/devices/{id}/delete`

```go
func (s *DevicesService) Delete(ctx context.Context, id int) (Device, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do dispositivo a apagar. |

**Retorno:** `(Device, *Response, error)`. Device removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do dispositivo. |
| `Device` | `string` | Tipo de aparelho (desktop, smartphone, tablet, etc.). |
| `DeviceOSName` | `string` | Nome completo do sistema operacional. |
| `DeviceOSShortName` | `string` | Sigla do sistema operacional. |
| `DeviceOSVersion` | `string` | Versão do sistema operacional. |
| `DeviceOSPlatform` | `string` | Arquitetura ou plataforma do sistema. |
| `DeviceBrand` | `string` | Fabricante do hardware. |
| `DeviceModel` | `string` | Modelo específico do aparelho. |
| `DateAdded` | `Timestamp` | Data em que o dispositivo foi identificado pela primeira vez. |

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
dev, _, err := client.Devices.Delete(ctx, 40)
if err != nil {
	return err
}
fmt.Println(dev.ID)
```

### Devices.Get

Consulta categoria, sistema operacional, marca e modelo de um dispositivo.

**Quando usar:** Inspecione um aparelho específico referenciado no perfil do contato.

**Rota da API:** `GET /api/devices/{id}`

```go
func (s *DevicesService) Get(ctx context.Context, id int) (Device, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do dispositivo. |

**Retorno:** `(Device, *Response, error)`. Device encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do dispositivo. |
| `Device` | `string` | Tipo de aparelho (desktop, smartphone, tablet, etc.). |
| `DeviceOSName` | `string` | Nome completo do sistema operacional. |
| `DeviceOSShortName` | `string` | Sigla do sistema operacional. |
| `DeviceOSVersion` | `string` | Versão do sistema operacional. |
| `DeviceOSPlatform` | `string` | Arquitetura ou plataforma do sistema. |
| `DeviceBrand` | `string` | Fabricante do hardware. |
| `DeviceModel` | `string` | Modelo específico do aparelho. |
| `DateAdded` | `Timestamp` | Data em que o dispositivo foi identificado pela primeira vez. |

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
dev, _, err := client.Devices.Get(ctx, 40)
if err != nil {
	return err
}
fmt.Println(dev.Device, dev.DeviceOSName)
```

### Devices.List

Lista uma página de dispositivos rastreados na instância.

**Quando usar:** Consulte aparelhos com paginação manual e filtros.

**Rota da API:** `GET /api/devices`

```go
func (s *DevicesService) List(ctx context.Context, opts ListOptions) (Page[Device], *Response, error)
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

**Retorno:** `(Page[Device], *Response, error)`. Page[Device] da consulta.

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
page, _, err := client.Devices.List(ctx, mautic.ListOptions{Limit: 30})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Devices.Replace

Sobrescreve totalmente um dispositivo via PUT.

**Quando usar:** Substitua integralmente os metadados do aparelho quando tiver o registro completo.

**Rota da API:** `PUT /api/devices/{id}/edit`

```go
func (s *DevicesService) Replace(ctx context.Context, id int, in DeviceInput) (Device, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do dispositivo. |
| `in.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `in.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `in.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `in.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `in.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(Device, *Response, error)`. Device gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do dispositivo. |
| `Device` | `string` | Tipo de aparelho (desktop, smartphone, tablet, etc.). |
| `DeviceOSName` | `string` | Nome completo do sistema operacional. |
| `DeviceOSShortName` | `string` | Sigla do sistema operacional. |
| `DeviceOSVersion` | `string` | Versão do sistema operacional. |
| `DeviceOSPlatform` | `string` | Arquitetura ou plataforma do sistema. |
| `DeviceBrand` | `string` | Fabricante do hardware. |
| `DeviceModel` | `string` | Modelo específico do aparelho. |
| `DateAdded` | `Timestamp` | Data em que o dispositivo foi identificado pela primeira vez. |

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
d := "tablet"
dev, _, err := client.Devices.Replace(ctx, 40, mautic.DeviceInput{Device: &d})
if err != nil {
	return err
}
fmt.Println(dev.Device)
```

### Devices.Update

Altera parcialmente campos de um dispositivo via PATCH.

**Quando usar:** Atualize modelo ou sistema operacional preservando o restante.

**Rota da API:** `PATCH /api/devices/{id}/edit`

```go
func (s *DevicesService) Update(ctx context.Context, id int, in DeviceInput) (Device, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do dispositivo. |
| `in.ID` | `*int` | Não | ID do dispositivo alvo em lotes. |
| `in.Lead` | `*int` | Não | ID do contato dono do aparelho. |
| `in.Device` | `*string` | Não | Categoria do dispositivo (ex.: "smartphone"). |
| `in.DeviceOSName` | `*string` | Não | Sistema operacional informado. |
| `in.DeviceBrand` | `*string` | Não | Marca do fabricante. |
| `in.DeviceModel` | `*string` | Não | Modelo do hardware. |

**Retorno:** `(Device, *Response, error)`. Device atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do dispositivo. |
| `Device` | `string` | Tipo de aparelho (desktop, smartphone, tablet, etc.). |
| `DeviceOSName` | `string` | Nome completo do sistema operacional. |
| `DeviceOSShortName` | `string` | Sigla do sistema operacional. |
| `DeviceOSVersion` | `string` | Versão do sistema operacional. |
| `DeviceOSPlatform` | `string` | Arquitetura ou plataforma do sistema. |
| `DeviceBrand` | `string` | Fabricante do hardware. |
| `DeviceModel` | `string` | Modelo específico do aparelho. |
| `DateAdded` | `Timestamp` | Data em que o dispositivo foi identificado pela primeira vez. |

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
brand := "Acme"
dev, _, err := client.Devices.Update(ctx, 40, mautic.DeviceInput{DeviceBrand: &brand})
if err != nil {
	return err
}
fmt.Println(dev.DeviceBrand)
```

