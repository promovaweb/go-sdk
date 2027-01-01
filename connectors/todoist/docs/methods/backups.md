# Backups (Todoist SDK para Go)

Lista e baixa arquivos de backup gerados automaticamente pelo Todoist.

### Backups.Download

Abre um fluxo de leitura para baixar o arquivo compactado de um backup da conta, respeitando o tempo limite de inatividade e um teto opcional de bytes.

**Quando usar:** Para salvar cópias de segurança localmente ou arquivar backups da conta em armazenamento externo sem carregar o arquivo inteiro na memória.

**Rota da API:** `GET /api/v1/backups/download`

```go
func (s *BackupsService) Download(ctx context.Context, file string, opts ...DownloadOptions) (*DownloadStream, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file` | `string` | Sim | Nome ou identificador do arquivo de backup obtido na listagem de backups disponíveis. |
| `opts.MaxBytes` | `int64` | Não | Teto máximo de bytes aceitos na leitura do fluxo; zero remove o limite fixo mantendo apenas timeout de inatividade e cancelamento do contexto. |

**Retorno:** `(*DownloadStream, *Response, error)`. Fluxo de leitura do arquivo que deve ser fechado após o uso, resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrResponseTooLarge`: Quando o arquivo de backup ultrapassa o limite máximo de bytes configurado na chamada.
- `ErrBadRequest`: O Todoist recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, datas ou filtros no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou revogado (HTTP 401). Verifique a credencial configurada ou refaça o fluxo OAuth.
- `ErrForbidden`: A conta ou o escopo OAuth não tem permissão para esta operação (HTTP 403). Revise os escopos concedidos ou o plano da conta no Todoist.
- `ErrNotFound`: O recurso informado não existe ou não está acessível pela conta autenticada (HTTP 404). Confirme o identificador antes de repetir.
- `ErrConflict`: Conflito com o estado atual do recurso no Todoist (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrUnprocessableEntity`: O Todoist recusou os dados por regra de validação (HTTP 422). Leia ErrorTag e Message no APIError para corrigir o valor rejeitado.
- `ErrRateLimited`: Limite de requisições da API do Todoist atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Falha interna nos servidores do Todoist (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para criações e alterações, consulte o estado antes de repetir.
- `ErrWriteResponseUnreadable`: O Todoist aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso remoto antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
stream, _, err := client.Backups.Download(ctx, "2026-01-15_backup.zip", todoist.DownloadOptions{
	MaxBytes: 50 << 20,
})
if err != nil {
	return err
}
defer stream.Close()
n, err := io.Copy(io.Discard, stream)
if err != nil {
	return err
}
fmt.Println(n)
```

### Backups.List

Lista os backups automáticos disponíveis para download na conta autenticada, aceitando um código de verificação em duas etapas quando exigido.

**Quando usar:** Antes de iniciar um download de backup, para descobrir as datas disponíveis e o endereço de cada arquivo gerado pelo Todoist.

**Rota da API:** `GET /api/v1/backups`

```go
func (s *BackupsService) List(ctx context.Context, opts BackupListOptions) ([]Backup, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.MFAToken` | `Secret` | Não | Código opcional de verificação em duas etapas protegido pelo tipo Secret. |

**Retorno:** `([]Backup, *Response, error)`. Lista de backups com versão e endereço de download, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Version` | `string` | Rótulo de versão baseado na data e hora em que o backup foi criado. |
| `URL` | `string` | Endereço direto para baixar o pacote de backup gerado. |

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
backups, _, err := client.Backups.List(ctx, todoist.BackupListOptions{
	MFAToken: todoist.NewSecret("482910"),
})
if err != nil {
	return err
}
fmt.Println(len(backups))
```

