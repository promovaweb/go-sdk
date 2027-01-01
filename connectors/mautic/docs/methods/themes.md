# Themes (Mautic SDK para Go)

Listagem, download em ZIP, instalação e exclusão de temas visuais da instância.

### Themes.Delete

Exclui definitivamente um tema visual instalado na instância Mautic.

**Quando usar:** Remova temas customizados antigos que não são mais usados em e-mails ou páginas.

**Rota da API:** `DELETE /api/themes/{theme}/delete`

```go
func (s *ThemesService) Delete(ctx context.Context, theme string) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `theme` | `string` | Sim | Chave (nome do diretório) do tema a excluir. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse confirmando a remoção do tema.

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
res, _, err := client.Themes.Delete(ctx, "tema-antigo")
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### Themes.Download

Baixa em streaming o pacote ZIP de um tema instalado gravando diretamente em dst.

**Quando usar:** Faça backup ou extraia um tema da produção para editar localmente.

**Rota da API:** `GET /api/themes/{theme}`

```go
func (s *ThemesService) Download(ctx context.Context, theme string, dst io.Writer, opts DownloadOptions) (int64, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `theme` | `string` | Sim | Chave do tema instalado. |
| `dst` | `io.Writer` | Sim | Destino io.Writer onde o arquivo ZIP será gravado. |
| `opts.MaxBytes` | `int64` | Não | Teto de bytes gravados em dst antes de retornar ErrResponseTooLarge. |
| `opts.IdleTimeout` | `time.Duration` | Não | Tempo máximo sem receber bytes durante o download. |

**Retorno:** `(int64, *Response, error)`. Bytes gravados em dst, *Response HTTP e eventual erro.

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
var buf bytes.Buffer
n, _, err := client.Themes.Download(ctx, "blank", &buf, mautic.DownloadOptions{MaxBytes: 10 << 20})
if err != nil {
	return err
}
fmt.Println(n)
```

### Themes.List

Lista todos os temas visuais instalados e seus metadados na instância.

**Quando usar:** Confira os nomes válidos de temas antes de criar landing pages ou e-mails.

**Rota da API:** `GET /api/themes`

```go
func (s *ThemesService) List(ctx context.Context) (ThemeListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(ThemeListResponse, *Response, error)`. ThemeListResponse mapeando chaves de diretório para metadados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Themes` | `map[string]Theme` | Mapeamento da chave de diretório do tema para seus metadados. |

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
res, _, err := client.Themes.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Themes))
```

### Themes.Upload

Instala um tema visual enviando o arquivo ZIP via multipart/form-data.

**Quando usar:** Publique um tema customizado de e-mail ou landing page em sua instância Mautic.

**Rota da API:** `POST /api/themes/new`

```go
func (s *ThemesService) Upload(ctx context.Context, in UploadInput) (SuccessResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.Filename` | `string` | Não | Nome do arquivo informado no cabeçalho Content-Disposition. |
| `in.ContentType` | `string` | Não | Tipo MIME opcional (padrão "application/octet-stream"). |
| `in.Body` | `io.Reader` | Não | Fluxo io.Reader com o conteúdo binário a transmitir. |
| `in.Fields` | `map[string]string` | Não | Campos extras do formulário multipart (por exemplo, "subDir"). |
| `in.IdleTimeout` | `time.Duration` | Não | Tempo limite de inatividade durante a transmissão do arquivo. |

**Retorno:** `(SuccessResponse, *Response, error)`. SuccessResponse indicando se a instalação do ZIP teve êxito.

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
res, _, err := client.Themes.Upload(ctx, mautic.UploadInput{
	Filename:    "tema-marca.zip",
	ContentType: "application/zip",
	Body:        strings.NewReader("zip-exemplo"),
})
if err != nil {
	return err
}
fmt.Println(res.Success)
```

