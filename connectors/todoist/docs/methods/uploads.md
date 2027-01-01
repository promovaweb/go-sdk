# Uploads (Todoist SDK para Go)

Envia arquivos para anexar em comentários e remove uploads temporários do Todoist.

### Uploads.Delete

Apaga de forma permanente um arquivo enviado anteriormente para o Todoist a partir da URL do anexo.

**Quando usar:** Indicada para rotinas de limpeza de anexos antigos ou remoção imediata de arquivos enviados por engano.

**Rota da API:** `DELETE /api/v1/uploads`

```go
func (s *UploadsService) Delete(ctx context.Context, fileURL string) (string, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `fileURL` | `string` | Sim | Endereço completo do arquivo já enviado que deve ser excluído. |

**Retorno:** `(string, *Response, error)`. Devolve a mensagem de confirmação retornada pela API, os metadados da resposta HTTP e um eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
status, _, err := client.Uploads.Delete(ctx, "https://cdn.todoist.com/uploads/relatorio-abril.pdf")
if err != nil {
	return err
}
fmt.Println(status)
```

### Uploads.Upload

Transmite um arquivo para o Todoist em formulário multiparte, permitindo informar nome personalizado e vincular o anexo a um projeto.

**Quando usar:** Melhor escolha ao enviar documentos ou imagens que serão anexados a comentários, especialmente quando você precisa passar o identificador do projeto junto.

**Rota da API:** `POST /api/v1/uploads`

```go
func (s *UploadsService) Upload(ctx context.Context, params UploadParams) (UploadResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `params.File.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `params.File.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `params.File.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |
| `params.FileName` | `string` | Não | Nome alternativo opcional enviado no campo file_name do formulário multipart. |
| `params.ProjectID` | `string` | Não | Projeto opcional ao qual o anexo ficará associado. |

**Retorno:** `(UploadResult, *Response, error)`. Devolve os dados do arquivo armazenado, incluindo URL e tamanho, os metadados da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileName` | `string` | Nome final sob o qual o arquivo foi armazenado. |
| `FileSize` | `int64` | Tamanho total do arquivo em bytes. |
| `FileType` | `string` | Tipo MIME detectado para o conteúdo enviado. |
| `FileURL` | `string` | Endereço público ou autenticado onde o arquivo ficou disponível. |
| `ResourceType` | `string` | Classificação do anexo no Todoist, como "file" ou "image". |
| `UploadState` | `string` | Estado atual do processamento do envio, podendo ser "pending" ou "completed". |
| `Image` | `string` | URL da miniatura ou pré-visualização quando o anexo é uma imagem. |
| `ImageWidth` | `*int` | Largura da imagem em pixels, quando aplicável. |
| `ImageHeight` | `*int` | Altura da imagem em pixels, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
content := strings.NewReader("Resumo da reunião de planejamento")
uploaded, _, err := client.Uploads.Upload(ctx, todoist.UploadParams{
	File: todoist.FileUpload{
		FileName:    "ata-planejamento.txt",
		ContentType: "text/plain",
		Reader:      content,
	},
	FileName:  "ata-planejamento.txt",
	ProjectID: "proj_9012",
})
if err != nil {
	return err
}
fmt.Println(uploaded.FileURL, uploaded.FileSize)
```

### Uploads.UploadRaw

Envia os bytes do arquivo diretamente no corpo da requisição HTTP, levando o nome e o tipo de mídia nos cabeçalhos, sem empacotamento multiparte.

**Quando usar:** Boa opção para fluxos de streaming direto em que não há campos extras de formulário e você quer evitar a sobrecarga de codificação multiparte.

**Rota da API:** `POST /api/v1/uploads`

```go
func (s *UploadsService) UploadRaw(ctx context.Context, file FileUpload) (UploadResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file.FileName` | `string` | Sim | Nome do arquivo enviado ao Todoist, não podendo ser vazio nem conter caracteres de controle. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo, como image/png ou text/csv, assumindo application/octet-stream quando vazio. |
| `file.Reader` | `io.Reader` | Não | Fonte obrigatória de leitura que fornece os bytes do arquivo em fluxo contínuo. |

**Retorno:** `(UploadResult, *Response, error)`. Devolve os metadados do anexo criado no Todoist, os detalhes da resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileName` | `string` | Nome final sob o qual o arquivo foi armazenado. |
| `FileSize` | `int64` | Tamanho total do arquivo em bytes. |
| `FileType` | `string` | Tipo MIME detectado para o conteúdo enviado. |
| `FileURL` | `string` | Endereço público ou autenticado onde o arquivo ficou disponível. |
| `ResourceType` | `string` | Classificação do anexo no Todoist, como "file" ou "image". |
| `UploadState` | `string` | Estado atual do processamento do envio, podendo ser "pending" ou "completed". |
| `Image` | `string` | URL da miniatura ou pré-visualização quando o anexo é uma imagem. |
| `ImageWidth` | `*int` | Largura da imagem em pixels, quando aplicável. |
| `ImageHeight` | `*int` | Altura da imagem em pixels, quando aplicável. |

**Erros para tratar:**

- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou use paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
raw := bytes.NewReader([]byte("conteúdo binário do anexo"))
uploaded, _, err := client.Uploads.UploadRaw(ctx, todoist.FileUpload{
	FileName:    "comprovante-pagamento.pdf",
	ContentType: "application/pdf",
	Reader:      raw,
})
if err != nil {
	return err
}
fmt.Println(uploaded.FileURL, uploaded.UploadState)
```

