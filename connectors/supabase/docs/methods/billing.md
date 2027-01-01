# Billing (Supabase SDK para Go)

Consulta, contratação e remoção de add-ons de cobrança e porte de instância de computação.

### Billing.ApplyProjectAddon

Contrata ou altera um add-on faturável do projeto (como porte de compute, PITR ou IPv4). Atenção: gera cobrança na fatura da organização.

**Quando usar:** Escale a instância de computação ou habilite add-ons somente com aprovação de custo.

**Rota da API:** `PATCH /v1/projects/{ref}/billing/addons`

```go
func (s *BillingService) ApplyProjectAddon(ctx context.Context, ref string, body ApplyProjectAddonBody) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `body.AddonType` | `string` | Sim | Campo de configuração ou resposta referente a addon type em apply project addon. |
| `body.AddonVariant` | `json.RawMessage` | Sim | Campo de configuração ou resposta referente a addon variant em apply project addon. |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a aplicação do add-on.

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
if _, err := mgmt.Billing.ApplyProjectAddon(ctx, "proj_ref_exemplo", supabase.ApplyProjectAddonBody{
	AddonType:    "compute_instance",
	AddonVariant: json.RawMessage(`"ci_small"`),
}); err != nil {
	return err
}
```

### Billing.ListProjectAddons

Lista os add-ons já contratados e as opções disponíveis com preço para o projeto.

**Quando usar:** Consulte preços e variantes válidas antes de alterar compute ou add-ons.

**Rota da API:** `GET /v1/projects/{ref}/billing/addons`

```go
func (s *BillingService) ListProjectAddons(ctx context.Context, ref string) (*ListProjectAddonsResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |

**Retorno:** `(*ListProjectAddonsResponse, *Response, error)`. ListProjectAddonsResponse com AvailableAddons e SelectedAddons.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AvailableAddons` | `[]ListProjectAddonsResponseAvailableAddonsItem` | Campo de configuração ou resposta referente a available addons em list project addons. |
| `SelectedAddons` | `[]ListProjectAddonsResponseSelectedAddonsItem` | Campo de configuração ou resposta referente a selected addons em list project addons. |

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
res, _, err := mgmt.Billing.ListProjectAddons(ctx, "proj_ref_exemplo")
if err != nil {
	return err
}
fmt.Println(len(res.SelectedAddons), len(res.AvailableAddons))
```

### Billing.RemoveProjectAddon

Cancela um adicional faturável ou reduz o porte da instância de computação do projeto.

**Quando usar:** Cancele recursos adicionais que não são mais necessários para reduzir custos.

**Rota da API:** `DELETE /v1/projects/{ref}/billing/addons/{addon_variant}`

```go
func (s *BillingService) RemoveProjectAddon(ctx context.Context, ref string, addonVariant string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `ref` | `string` | Sim | Referência única (project ref) do projeto no Supabase Cloud. |
| `addonVariant` | `string` | Sim | Identificador da variante do add-on a remover (por exemplo, "ci_small"). |

**Retorno:** `(*Response, error)`. Retorna o *Response HTTP confirmando a remoção do add-on.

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
if _, err := mgmt.Billing.RemoveProjectAddon(ctx, "proj_ref_exemplo", "ci_small"); err != nil {
	return err
}
```

