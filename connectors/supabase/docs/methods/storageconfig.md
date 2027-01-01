# StorageConfig (Supabase SDK para Go)

Listagem de buckets e ajuste de limites e recursos do Supabase Storage.

### StorageConfig.GetStorageConfig

Consulta o limite de tamanho de arquivo, recursos (S3, transformação de imagem, Iceberg, Vector Buckets) e capacidades do Storage.

**Quando usar:** Verifique limites e recursos habilitados antes de alterar a configuração do Storage.

**Rota da API:** `GET /v1/projects/{ref}/config/storage`

```go
func (s *StorageConfigService) GetStorageConfig(ctx context.Context, ref string) (*StorageConfigResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*StorageConfigResponse, *Response, error)`. StorageConfigResponse com limites e recursos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Capabilities` | `StorageConfigResponseCapabilities` | Campo de configuração ou resposta referente a capabilities em storage config. |
| `External` | `StorageConfigResponseExternal` | Campo de configuração ou resposta referente a external em storage config. |
| `Features` | `StorageConfigResponseFeatures` | Campo de configuração ou resposta referente a features em storage config. |
| `FileSizeLimit` | `int64` | Tamanho máximo permitido por arquivo no Storage em bytes. |
| `MigrationVersion` | `string` | Campo de configuração ou resposta referente a migration version em storage config. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
cfg, _, err := mgmt.Storage.GetStorageConfig(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(cfg.FileSizeLimit)
```

### StorageConfig.ListBuckets

Lista todos os repositórios de arquivos do Supabase Storage configurados no projeto.

**Quando usar:** Audite quais buckets existem e quais estão marcados como públicos.

**Rota da API:** `GET /v1/projects/{ref}/storage/buckets`

```go
func (s *StorageConfigService) ListBuckets(ctx context.Context, ref string) ([]StorageBucketResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `([]StorageBucketResponse, *Response, error)`. Slice de StorageBucketResponse.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação registrada em storage bucket. |
| `ID` | `string` | Identificador único no contexto de storage bucket. |
| `Name` | `string` | Nome exibido em storage bucket. |
| `Owner` | `string` | Campo de configuração ou resposta referente a owner em storage bucket. |
| `Public` | `bool` | Indica se o bucket permite acesso público de leitura. |
| `UpdatedAt` | `string` | Data e hora da última atualização em storage bucket. |

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
buckets, _, err := mgmt.Storage.ListBuckets(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(buckets))
```

### StorageConfig.UpdateStorageConfig

Atualiza o limite de tamanho de upload (FileSizeLimit) e flags de recursos do Supabase Storage.

**Quando usar:** Ajuste o teto de tamanho de arquivo ou ative recursos como protocolo S3 e transformação de imagens.

**Rota da API:** `PATCH /v1/projects/{ref}/config/storage`

```go
func (s *StorageConfigService) UpdateStorageConfig(ctx context.Context, ref string, body UpdateStorageConfigBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.External.UpstreamTarget` | `string` | Sim | Campo de configuração ou resposta referente a upstream target em update storage config body external. |
| `body.Features.IcebergCatalog.Enabled` | `bool` | Sim | Indica se o recurso está habilitado em update storage config body features iceberg catalog. |
| `body.Features.IcebergCatalog.MaxCatalogs` | `int64` | Sim | Campo de configuração ou resposta referente a max catalogs em update storage config body features iceberg catalog. |
| `body.Features.IcebergCatalog.MaxNamespaces` | `int64` | Sim | Campo de configuração ou resposta referente a max namespaces em update storage config body features iceberg catalog. |
| `body.Features.IcebergCatalog.MaxTables` | `int64` | Sim | Campo de configuração ou resposta referente a max tables em update storage config body features iceberg catalog. |
| `body.Features.ImageTransformation.Enabled` | `bool` | Sim | Indica se o recurso está habilitado em update storage config body features image transformation. |
| `body.Features.PurgeCache.Enabled` | `bool` | Sim | Indica se o recurso está habilitado em update storage config body features purge cache. |
| `body.Features.S3Protocol.Enabled` | `bool` | Sim | Indica se o recurso está habilitado em update storage config body features s3protocol. |
| `body.Features.VectorBuckets.Enabled` | `bool` | Sim | Indica se o recurso está habilitado em update storage config body features vector buckets. |
| `body.Features.VectorBuckets.MaxBuckets` | `int64` | Sim | Campo de configuração ou resposta referente a max buckets em update storage config body features vector buckets. |
| `body.Features.VectorBuckets.MaxIndexes` | `int64` | Sim | Campo de configuração ou resposta referente a max indexes em update storage config body features vector buckets. |
| `body.FileSizeLimit` | `*int64` | Não | Tamanho máximo permitido por arquivo no Storage em bytes. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a atualização.

**Erros para tratar:**

- `ErrBadRequest`: A API do Supabase recusou os parâmetros ou o corpo enviado (HTTP 400). Revise campos obrigatórios, formatos de versão e sintaxe SQL ou JSON.
- `ErrUnauthorized`: O token de acesso (PAT, OAuth, API key do projeto ou JWT do usuário) está ausente, vencido ou inválido (HTTP 401). Confira o tipo de credencial exigido pelo cliente usado.
- `ErrForbidden`: A conta, organização ou chave não possui permissão ou plano para esta operação (HTTP 403). Verifique o papel do usuário na organização ou as políticas RLS.
- `ErrNotFound`: O projeto, branch, função, fila ou chave informada não existe ou o endpoint legado foi desativado (HTTP 404). Confirme o ref do projeto e o identificador.
- `ErrConflict`: A operação conflitou com o estado atual do projeto, restrição de rede em revisão ou nome duplicado (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A conta atingiu o limite de requisições da API do Supabase (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de repetir.
- `ErrServer`: O servidor do Supabase respondeu com erro interno temporário (HTTP 5xx). Leituras repetem sozinhas; em escritas, deploys, SQL ou filas, confira o estado antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou invocação com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Verifique o estado no projeto antes de tentar de novo para evitar duplicidade.

**Exemplo:**

```go
mgmt, err := supabase.NewManagementClient(supabase.WithAccessToken(supabase.NewSecret("sbp_exemplo_001")))
if err != nil {
	return err
}
limit := int64(52428800)
if _, err := mgmt.Storage.UpdateStorageConfig(ctx, "proj_ref_exemplo", supabase.UpdateStorageConfigBody{FileSizeLimit: &limit}); err != nil {
	return err
}
```

