# CommunityPackages (n8n SDK para Go)

Listagem, instalação, atualização e remoção de pacotes comunitários npm na instância n8n.

### CommunityPackages.Install

Instala um pacote comunitário npm na instância n8n.

**Quando usar:** Use para automatizar a instalação de nós da comunidade em novas instâncias.

**Rota da API:** `POST /community-packages` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CommunityPackagesService) Install(ctx context.Context, in CommunityPackageInstallRequest, opts ...CallOption) (*CommunityPackage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.Name` | `string` | Sim | Nome do pacote npm a instalar. |
| `in.Version` | `string` | Não | Versão semver específica opcional. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*CommunityPackage, *Response, error)`. Devolve o CommunityPackage instalado com versão e eventuais restrições de política.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PackageName` | `string` | Nome do pacote no registro npm. |
| `InstalledVersion` | `string` | Versão semver instalada atualmente. |
| `AuthorName` | `string` | Nome do autor do pacote. |
| `AuthorEmail` | `string` | E-mail de contato do autor do pacote. |
| `FailedLoading` | `bool` | Indica se o pacote falhou ao carregar no servidor. |
| `InstalledNodes` | `[]CommunityPackageNode` | Lista de nós fornecidos por este pacote. |
| `UpdateAvailable` | `string` | Versão mais nova disponível quando há atualização. |
| `PolicyRestrictions` | `*CommunityPackagePolicyRestrictions` | Restrições de governança aplicadas aos nós do pacote. |
| `CreatedAt` | `*time.Time` | Data e hora da instalação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pkg, _, err := client.CommunityPackages.Install(ctx, n8n.CommunityPackageInstallRequest{
	Name:    "n8n-nodes-exemplo",
	Version: "1.0.0",
})
if err != nil {
	return err
}
fmt.Println(pkg.PackageName, pkg.InstalledVersion)
```

### CommunityPackages.List

Lista todos os pacotes comunitários npm instalados na instância n8n.

**Quando usar:** Use para inventariar versões instaladas e detectar pacotes com atualização disponível.

**Rota da API:** `GET /community-packages` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CommunityPackagesService) List(ctx context.Context) ([]CommunityPackage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `([]CommunityPackage, *Response, error)`. Devolve a lista de CommunityPackage instalados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PackageName` | `string` | Nome do pacote no registro npm. |
| `InstalledVersion` | `string` | Versão semver instalada atualmente. |
| `AuthorName` | `string` | Nome do autor do pacote. |
| `AuthorEmail` | `string` | E-mail de contato do autor do pacote. |
| `FailedLoading` | `bool` | Indica se o pacote falhou ao carregar no servidor. |
| `InstalledNodes` | `[]CommunityPackageNode` | Lista de nós fornecidos por este pacote. |
| `UpdateAvailable` | `string` | Versão mais nova disponível quando há atualização. |
| `PolicyRestrictions` | `*CommunityPackagePolicyRestrictions` | Restrições de governança aplicadas aos nós do pacote. |
| `CreatedAt` | `*time.Time` | Data e hora da instalação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pkgs, _, err := client.CommunityPackages.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(pkgs))
```

### CommunityPackages.Uninstall

Desinstala permanentemente um pacote comunitário npm pelo nome. Ação irreversível que pode quebrar workflows dependentes; nunca repete sozinha sem WithIdempotencyKey.

**Quando usar:** Use para remover um pacote comunitário que não é mais utilizado na instância.

**Rota da API:** `DELETE /community-packages/{name}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CommunityPackagesService) Uninstall(ctx context.Context, name string, opts ...CallOption) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `name` | `string` | Sim | Nome completo do pacote npm instalado. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.CommunityPackages.Uninstall(ctx, "n8n-nodes-exemplo"); err != nil {
	return err
}
```

### CommunityPackages.Update

Atualiza um pacote comunitário npm já instalado para a versão informada ou a mais recente.

**Quando usar:** Use em janelas de manutenção para aplicar correções de nós comunitários.

**Rota da API:** `PATCH /community-packages/{name}` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *CommunityPackagesService) Update(ctx context.Context, name string, in *CommunityPackageUpdateRequest, opts ...CallOption) (*CommunityPackage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `name` | `string` | Sim | Nome completo do pacote npm a atualizar. |
| `in.Version` | `string` | Não | Versão semver de destino da atualização. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*CommunityPackage, *Response, error)`. Devolve o CommunityPackage atualizado com a nova versão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `PackageName` | `string` | Nome do pacote no registro npm. |
| `InstalledVersion` | `string` | Versão semver instalada atualmente. |
| `AuthorName` | `string` | Nome do autor do pacote. |
| `AuthorEmail` | `string` | E-mail de contato do autor do pacote. |
| `FailedLoading` | `bool` | Indica se o pacote falhou ao carregar no servidor. |
| `InstalledNodes` | `[]CommunityPackageNode` | Lista de nós fornecidos por este pacote. |
| `UpdateAvailable` | `string` | Versão mais nova disponível quando há atualização. |
| `PolicyRestrictions` | `*CommunityPackagePolicyRestrictions` | Restrições de governança aplicadas aos nós do pacote. |
| `CreatedAt` | `*time.Time` | Data e hora da instalação. |
| `UpdatedAt` | `*time.Time` | Data e hora da última atualização. |

**Erros para tratar:**

- `ErrBadRequest`: A instância n8n recusou os dados enviados (HTTP 400). Confira campos obrigatórios, tipos e propriedades adicionais proibidas no schema antes de reenviar.
- `ErrUnauthorized`: A chave de API ou token Bearer está ausente, vencido ou inválido (HTTP 401). Verifique N8N_API_KEY ou a opção passada em WithAPIKey/WithBearerToken.
- `ErrForbidden`: A chave não tem escopo ou a instância não possui licença Enterprise para esta rota (HTTP 403). Confira os escopos em Insights.Discover ou a licença da instância.
- `ErrNotFound`: O recurso informado não existe ou a instância está em uma versão sem esta rota (HTTP 404). Confirme o ID ou verifique se a rota exige n8n v3+.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso ou revisão esperada (HTTP 409). Consulte o estado atual antes de tentar de novo.
- `ErrRateLimited`: A instância atingiu o limite de requisições da API Pública (HTTP 429). Aguarde o prazo indicado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: A instância n8n retornou erro interno (HTTP 5xx). Leituras repetem sozinhas; em escritas sem WithIdempotencyKey, consulte o recurso antes de repetir.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com HTTP 2xx, mas a resposta veio ilegível ou acima do limite. Consulte o recurso na instância antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
pkg, _, err := client.CommunityPackages.Update(ctx, "n8n-nodes-exemplo", &n8n.CommunityPackageUpdateRequest{Version: "1.1.0"})
if err != nil {
	return err
}
fmt.Println(pkg.InstalledVersion)
```

