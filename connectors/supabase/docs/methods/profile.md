# Profile (Supabase SDK para Go)

Consulta ao perfil do usuário autenticado na Management API.

### Profile.GetProfile

Retorna o perfil (ID, nome e e-mail) do usuário autenticado na Management API.

**Quando usar:** Use como verificação rápida de conectividade e validade do PAT ou token OAuth.

**Rota da API:** `GET /v1/profile`

```go
func (s *ProfileService) GetProfile(ctx context.Context) (*ProfileResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |

**Retorno:** `(*ProfileResponse, *Response, error)`. ProfileResponse do usuário autenticado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GotrueID` | `string` | Campo de configuração ou resposta referente a gotrue identificador em profile. |
| `PrimaryEmail` | `string` | Campo de configuração ou resposta referente a primary email em profile. |
| `Username` | `string` | Nome de usuário exibido. |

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
prof, _, err := mgmt.Profile.GetProfile(ctx)
if err != nil {
	return err
}
fmt.Println(prof.GotrueID, prof.PrimaryEmail)
```

