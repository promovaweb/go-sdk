# Files (Brevo SDK para Go)

Envia, lista, baixa e remove arquivos anexados a registros do CRM da Brevo.

### Files.Delete

Exclui permanentemente um arquivo armazenado no CRM da Brevo. Esta ação não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Apagar um contrato ou anexo obsoleto do CRM por revisão de documentos ou solicitação de privacidade.

**Rota da API:** `DELETE /crm/files/{id}`

```go
func (s *FilesService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do arquivo no CRM que será removido permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do arquivo e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Files.Delete(ctx, "file_77")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Files.DownloadLink

Gera e retorna um link temporário para baixar um arquivo armazenado no CRM da Brevo.

**Quando usar:** Obter uma URL temporária para que o sistema ou o usuário baixe um documento anexado no CRM.

**Rota da API:** `GET /crm/files/{id}`

```go
func (s *FilesService) DownloadLink(ctx context.Context, id string) (FilesDownloadLinkResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do arquivo no CRM para o qual se deseja obter o link de download. |

**Retorno:** `(FilesDownloadLinkResult, *Response, error)`. Devolve o endereço de download do arquivo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileURL` | `string` | Endereço exclusivo gerado pela API para fazer o download do arquivo solicitado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Files.DownloadLink(ctx, "file_77")
if err != nil {
	return err
}
fmt.Println(res.FileURL)
```

### Files.Get

Consulta os metadados de um arquivo no CRM (como nome, tamanho, autor e vínculos com contatos, empresas ou negócios).

**Quando usar:** Conferir tamanho, nome original e vínculos de um anexo do CRM sem precisar baixar o conteúdo.

**Rota da API:** `GET /crm/files/{id}/data`

```go
func (s *FilesService) Get(ctx context.Context, id string) (FileData, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual do arquivo no CRM cujos detalhes serão consultados. |

**Retorno:** `(FileData, *Response, error)`. Devolve os metadados do arquivo encontrado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do arquivo armazenado na Brevo. |
| `Name` | `string` | Nome original do arquivo enviado. |
| `AuthorID` | `string` | Identificador da conta do usuário que fez o envio do arquivo. |
| `ContactID` | `int64` | Identificador numérico do contato ao qual o arquivo foi anexado. |
| `DealID` | `string` | Identificador do negócio (deal) no CRM ao qual o arquivo está vinculado. |
| `CompanyID` | `string` | Identificador da empresa no CRM à qual o arquivo está vinculado. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `CreatedAt` | `string` | Data e hora em que o arquivo foi enviado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
file, _, err := client.Files.Get(ctx, "file_77")
if err != nil {
	return err
}
fmt.Println(file.Name, file.Size)
```

### Files.List

Lista os arquivos armazenados no CRM da Brevo, permitindo filtrar por período de criação e por entidade vinculada.

**Quando usar:** Listar os documentos anexados a um negócio, contato ou empresa para exibir na ficha do cliente.

**Rota da API:** `GET /crm/files`

```go
func (s *FilesService) List(ctx context.Context, opts *FilesListOptions) ([]FileData, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Entity` | `string` | Não | Tipo de entidade do CRM (como contatos, empresas ou negócios) usada para filtrar os arquivos vinculados. |
| `opts.EntityIDs` | `string` | Não | Identificadores específicos das entidades escolhidas para restringir os arquivos listados. |
| `opts.DateFrom` | `*int64` | Não | Data inicial (em formato de data ou carimbo de tempo aceito pela API) para filtrar arquivos criados a partir desse momento. |
| `opts.DateTo` | `*int64` | Não | Data final para filtrar arquivos criados até esse momento. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para paginar a lista de arquivos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de arquivos retornados por página. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos arquivos retornados. |

**Retorno:** `([]FileData, *Response, error)`. Devolve a lista de metadados dos arquivos encontrados, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do arquivo armazenado na Brevo. |
| `Name` | `string` | Nome original do arquivo enviado. |
| `AuthorID` | `string` | Identificador da conta do usuário que fez o envio do arquivo. |
| `ContactID` | `int64` | Identificador numérico do contato ao qual o arquivo foi anexado. |
| `DealID` | `string` | Identificador do negócio (deal) no CRM ao qual o arquivo está vinculado. |
| `CompanyID` | `string` | Identificador da empresa no CRM à qual o arquivo está vinculado. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `CreatedAt` | `string` | Data e hora em que o arquivo foi enviado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
files, _, err := client.Files.List(ctx, &brevo.FilesListOptions{
	Entity:    "deals",
	EntityIDs: "deal_55",
})
if err != nil {
	return err
}
fmt.Println(len(files))
```

### Files.Upload

Envia um novo arquivo para o CRM da Brevo e, opcionalmente, o vincula a uma empresa, a um contato ou a um negócio.

**Quando usar:** Anexar uma proposta comercial, boleto ou contrato diretamente a uma ficha do CRM.

**Rota da API:** `POST /crm/files`

```go
func (s *FilesService) Upload(ctx context.Context, file UploadFile, companyID string, contactID int64, dealID string) (FileData, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file.Filename` | `string` | Não | Nome do arquivo com extensão que aparecerá salvo no CRM. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo (por exemplo, application/pdf ou image/png). |
| `file.Body` | `io.Reader` | Não | Fluxo de leitura (io.Reader) contendo os bytes do arquivo que será enviado. |
| `companyID` | `string` | Sim | Identificador textual opcional da empresa no CRM à qual o arquivo será anexado. |
| `contactID` | `int64` | Sim | Identificador numérico opcional do contato no CRM ao qual o arquivo será anexado. |
| `dealID` | `string` | Sim | Identificador textual opcional do negócio no CRM ao qual o arquivo será anexado. |

**Retorno:** `(FileData, *Response, error)`. Devolve os metadados do arquivo recém-enviado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do arquivo armazenado na Brevo. |
| `Name` | `string` | Nome original do arquivo enviado. |
| `AuthorID` | `string` | Identificador da conta do usuário que fez o envio do arquivo. |
| `ContactID` | `int64` | Identificador numérico do contato ao qual o arquivo foi anexado. |
| `DealID` | `string` | Identificador do negócio (deal) no CRM ao qual o arquivo está vinculado. |
| `CompanyID` | `string` | Identificador da empresa no CRM à qual o arquivo está vinculado. |
| `Size` | `int64` | Tamanho do arquivo em bytes. |
| `CreatedAt` | `string` | Data e hora em que o arquivo foi enviado. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
file := brevo.UploadFile{
	Filename:    "proposta.pdf",
	ContentType: "application/pdf",
	Body:        bytes.NewReader([]byte("%PDF-1.4")),
}
res, _, err := client.Files.Upload(ctx, file, "comp_22", 101, "deal_55")
if err != nil {
	return err
}
fmt.Println(res.ID, res.Name)
```

