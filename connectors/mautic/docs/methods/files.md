# Files (Mautic SDK para Go)

Listagem, upload em streaming e exclusão de arquivos nos diretórios images e assets.

### Files.Delete

Remove permanentemente um arquivo armazenado no diretório images ou assets do Mautic.

**Quando usar:** Apague imagens antigas ou arquivos de mídia que não são mais referenciados.

**Rota da API:** `DELETE /api/files/{dir}/{file}/delete`

```go
func (s *FilesService) Delete(ctx context.Context, dir, file string) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `dir` | `string` | Sim | Diretório alvo (FileDirImages "images" ou FileDirAssets "assets"). |
| `file` | `string` | Sim | Nome do arquivo a excluir. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a exclusão do arquivo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se o servidor confirmou a operação. |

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
res, _, err := client.Files.Delete(ctx, mautic.FileDirImages, "banner-antigo.png")
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Files.List

Lista os nomes de arquivos existentes em "images" ou "assets", com filtro opcional por subpasta.

**Quando usar:** Verifique arquivos já hospedados antes de fazer upload ou criar um Asset local.

**Rota da API:** `GET /api/files/{dir}`

```go
func (s *FilesService) List(ctx context.Context, dir, subDir string) (FileListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `dir` | `string` | Sim | Diretório alvo ("images" ou "assets"). |
| `subDir` | `string` | Sim | Subpasta opcional dentro do diretório (vazio lista a raiz). |

**Retorno:** `(FileListResponse, *Response, error)`. FileListResponse contendo a lista de nomes de arquivos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Files` | `[]string` | Nomes dos arquivos presentes no diretório consultado. |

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
res, _, err := client.Files.List(ctx, mautic.FileDirImages, "")
if err != nil {
	return err
}
fmt.Println(len(res.Files))
```

### Files.Upload

Envia um arquivo em streaming via multipart/form-data para "images" ou "assets".

**Quando usar:** Suba imagens para e-mails/páginas ou arquivos binários para depois vincular em Assets.Create.

**Rota da API:** `POST /api/files/{dir}/new`

```go
func (s *FilesService) Upload(ctx context.Context, dir string, in UploadInput) (FileUploadResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `dir` | `string` | Sim | Diretório destino (FileDirImages ou FileDirAssets). |
| `in.Filename` | `string` | Não | Nome do arquivo informado no cabeçalho Content-Disposition. |
| `in.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.Body` | `io.Reader` | Não | Fluxo io.Reader com o conteúdo binário a transmitir. |
| `in.Fields` | `map[string]string` | Não | Campos extras do formulário multipart (por exemplo, "subDir"). |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade durante a transmissão do arquivo. |

**Retorno:** `(FileUploadResponse, *Response, error)`. FileUploadResponse com o nome armazenado e o link público, quando disponível.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `File` | `FileEntry` | Metadados do arquivo armazenado. |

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
res, _, err := client.Files.Upload(ctx, mautic.FileDirAssets, mautic.UploadInput{
	Filename:    "guia.pdf",
	ContentType: "application/pdf",
	Body:        strings.NewReader("conteudo-pdf-exemplo"),
})
if err != nil {
	return err
}
fmt.Println(res.File.Name, res.File.Link)
```

