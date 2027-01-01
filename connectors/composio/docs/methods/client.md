# Client (Composio SDK para Go)

Operações diretas do cliente HTTP, como envio seguro de arquivos para URLs pré-assinadas sem enviar chaves da Composio.

### Client.PutPresigned

Envia o corpo de um arquivo por PUT para uma URL pré-assinada externa sem enviar nenhuma chave da Composio nem cabeçalhos padrão, e sem expor a URL em erros ou logs.

**Quando usar:** Use logo após Files.RequestUpload ou ToolRouter.MountUploadURL para subir o arquivo diretamente ao storage.

**Rota da API:** `PUT {presigned_url}`

```go
func (c *Client) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error)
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
resp, err := client.PutPresigned(ctx, "https://storage.example.com/upload-assinado", strings.NewReader("conteudo"), &composio.PutPresignedOptions{
	ContentType: "text/plain",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

