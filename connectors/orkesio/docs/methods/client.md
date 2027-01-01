# Client (Orkesio SDK para Go)

Métodos utilitários do cliente principal para trocar de caixa de entrada sem recriar transporte e baixar arquivos de mídia com segurança.

### Client.DownloadMediaTo

Baixa o arquivo de uma URL temporária de mídia retornada por Messages.DownloadMedia direto para um io.Writer sem carregar tudo na memória. Nunca envia credenciais da Orkesio ao host da mídia e bloqueia redirecionamentos fora de HTTPS.

**Quando usar:** Use ao baixar vídeos, áudios ou documentos grandes direto para disco ou storage sem ocupar memória RAM.

**Rota da API:** Faz download direto da URL temporária de mídia retornada por POST /messages/media, sem chamar rota autenticada da API.

```go
func (c *Client) DownloadMediaTo(ctx context.Context, rawURL string, dst io.Writer, maxBytes int64) (int64, string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `rawURL` | `string` | Sim | URL temporária de mídia devolvida em MediaDownload.URL. |
| `dst` | `io.Writer` | Sim | Destino io.Writer onde os bytes baixados serão gravados em fluxo contínuo. |
| `maxBytes` | `int64` | Sim | Limite máximo de bytes aceitos no download; acima disso falha com ErrResponseTooLarge. |

**Retorno:** `(int64, string, error)`. Devolve a quantidade de bytes gravados, o Content-Type da resposta e eventual erro.

**Erros para tratar:**

- `ErrResponseTooLarge`: O arquivo excedeu maxBytes. Aumente o limite se o tamanho for esperado ou descarte o arquivo parcial.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
var buf bytes.Buffer
n, contentType, err := client.DownloadMediaTo(ctx, "https://media.example.com/arquivo.pdf", &buf, 50<<20)
if err != nil {
	return err
}
fmt.Println(n, contentType)
```

### Client.DownloadMediaURL

Baixa o conteúdo binário de uma URL temporária de mídia para a memória. Nunca envia credenciais da Orkesio ao host da mídia e restringe redirecionamentos a HTTPS.

**Quando usar:** Use para baixar arquivos pequenos de mídia direto em memória quando precisar processar os bytes imediatamente.

**Rota da API:** Faz download direto da URL temporária de mídia retornada por POST /messages/media, sem chamar rota autenticada da API.

```go
func (c *Client) DownloadMediaURL(ctx context.Context, rawURL string, maxBytes int64) ([]byte, string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `rawURL` | `string` | Sim | URL temporária de mídia devolvida em MediaDownload.URL. |
| `maxBytes` | `int64` | Sim | Limite máximo de bytes carregados em memória; acima disso falha com ErrResponseTooLarge. |

**Retorno:** `([]byte, string, error)`. Devolve os bytes baixados, o Content-Type da resposta e eventual erro.

**Erros para tratar:**

- `ErrResponseTooLarge`: O arquivo excedeu maxBytes. Use Client.DownloadMediaTo gravando em disco em vez de carregar em memória.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
data, contentType, err := client.DownloadMediaURL(ctx, "https://media.example.com/foto.jpg", 10<<20)
if err != nil {
	return err
}
fmt.Println(len(data), contentType)
```

### Client.ForInbox

Cria uma cópia leve do cliente apontando para outra caixa de entrada, reaproveitando o transporte HTTP e as credenciais sem alterar o cliente original.

**Quando usar:** Use quando o mesmo token gerencia mais de uma caixa de entrada e você precisa trocar o inboxid sem recriar o cliente.

**Rota da API:** Operação local em memória que cria cópia rasa do cliente com outro inboxid, sem chamada HTTP.

```go
func (c *Client) ForInbox(inboxID string) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `inboxID` | `string` | Sim | Identificador da caixa de entrada de destino enviado no cabeçalho inboxid. |

**Retorno:** `(*Client, error)`. Devolve um novo *Client configurado para inboxID e eventual erro se o identificador for inválido.

**Erros para tratar:**

- `ErrMissingInboxID`: O inboxID informado está vazio. Passe um identificador válido antes de criar o cliente derivado.
- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
suporte, err := client.ForInbox("inb_exemplo_002")
if err != nil {
	return err
}
fmt.Println(suporte != nil)
```

