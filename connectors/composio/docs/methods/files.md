# Files (Composio SDK para Go)

Listagem de arquivos e envio seguro para armazenamento externo via URL pré-assinada.

### Files.All

Percorre automaticamente todas as páginas de arquivos cadastrados na Composio.

**Quando usar:** Use quando precisar varrer todos os arquivos sem controlar o cursor manualmente.

**Rota da API:** Iterador local que chama Files.List página a página até o fim.

```go
func (s *FilesService) All(ctx context.Context, opts *FileListOptions) iter.Seq2[FileEntry, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.ToolSlug` | `string` | Não | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[FileEntry, error]`. Devolve um iterador Go (iter.Seq2) que entrega um arquivo por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
for f, err := range client.Files.All(ctx, &composio.FileListOptions{ToolkitSlug: "gmail"}) {
	if err != nil {
		return err
	}
	fmt.Println(f.Filename)
}
```

### Files.List

Lista uma página de arquivos enviados para uso em ferramentas da Composio.

**Quando usar:** Use para consultar arquivos já disponíveis por toolkit ou ferramenta.

**Rota da API:** `GET /api/v3.1/files/list`

```go
func (s *FilesService) List(ctx context.Context, opts *FileListOptions) (Page[FileEntry], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.ToolkitSlug` | `string` | Não | Slug identificador do toolkit (por exemplo, gmail ou slack). |
| `opts.ToolSlug` | `string` | Não | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[FileEntry], *Response, error)`. Devolve uma página de arquivos (Page[FileEntry]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `CurrentPage` | `int` | Número da página atual retornada. |
| `TotalItems` | `int` | Total geral de itens encontrados. |
| `TotalPages` | `int` | Total de páginas disponíveis na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
page, _, err := client.Files.List(ctx, &composio.FileListOptions{ToolkitSlug: "gmail"})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Files.PutPresigned

Atalho de Files que envia os bytes de um arquivo para a URL pré-assinada sem cabeçalhos de autenticação da Composio.

**Quando usar:** Use logo após Files.RequestUpload para concluir o envio do arquivo com segurança.

**Rota da API:** Delega para Client.PutPresigned enviando PUT diretamente à URL pré-assinada externa.

```go
func (s *FilesService) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `presignedURL` | `string` | Sim | URL pré-assinada externa gerada por RequestUpload ou MountUploadURL. |
| `body` | `io.Reader` | Sim | Leitor (io.Reader) com os bytes do arquivo a enviar no upload. |
| `opts.ContentType` | `string` | Não | Tipo de conteúdo HTTP (Content-Type) enviado no upload. |
| `opts.ContentLength` | `int64` | Não | Tamanho exato em bytes do corpo enviado no upload. |
| `opts.IdleTimeout` | `time.Duration` | Não | Tempo máximo de inatividade permitido durante a transferência. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP (*Response) confirmando o upload.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
resp, err := client.Files.PutPresigned(ctx, "https://storage.example.com/upload-assinado", strings.NewReader("conteudo"), &composio.PutPresignedOptions{
	ContentType: "text/plain",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Files.RequestUpload

Solicita uma URL pré-assinada para enviar um arquivo à Composio antes de usá-lo em uma ferramenta. Não repete automaticamente.

**Quando usar:** Use antes de Files.PutPresigned para obter a URL pré-assinada e a chave do arquivo.

**Rota da API:** `POST /api/v3.1/files/upload/request`

```go
func (s *FilesService) RequestUpload(ctx context.Context, in FileUploadRequest) (FileUploadResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.Filename` | `string` | Sim | Nome do arquivo enviado ou listado. |
| `in.MD5` | `string` | Sim | Hash MD5 do arquivo para verificação de integridade no upload. |
| `in.Mimetype` | `string` | Sim | Tipo MIME do arquivo (por exemplo, application/pdf). |
| `in.ToolSlug` | `string` | Sim | Slug identificador da ferramenta (por exemplo, GMAIL_SEND_EMAIL). |
| `in.ToolkitSlug` | `string` | Sim | Slug identificador do toolkit (por exemplo, gmail ou slack). |

**Retorno:** `(FileUploadResponse, *Response, error)`. Devolve a URL pré-assinada e os metadados do upload (FileUploadResponse), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Key` | `string` | Chave identificadora do arquivo ou configuração no armazenamento. |
| `Metadata` | `*FileUploadResponseMetadata` | Propriedade metadata usada no objeto FileUploadResponse da API Composio. |
| `NewPresignedURL` | `string` | Endereço de new presigned configurado em FileUploadResponse. |
| `NewPresignedURLAlt` | `string` | Propriedade new presigned url alt usada no objeto FileUploadResponse da API Composio. |
| `Type` | `string` | Categoria ou classificação do item. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.Files.RequestUpload(ctx, composio.FileUploadRequest{
	Filename:    "relatorio.pdf",
	Mimetype:    "application/pdf",
	MD5:         "d41d8cd98f00b204e9800998ecf8427e",
	ToolkitSlug: "gmail",
	ToolSlug:    "GMAIL_SEND_EMAIL",
})
if err != nil {
	return err
}
fmt.Println(res.Key)
```

