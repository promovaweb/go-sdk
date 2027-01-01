# Audit (n8n SDK para Go)

Geração de relatório de auditoria de segurança sobre credenciais, banco de dados, nós, sistema de arquivos e instância.

### Audit.Generate

Executa uma auditoria de segurança na instância n8n e devolve os achados por categoria.

**Quando usar:** Use em rotinas periódicas de segurança para encontrar credenciais sem uso, workflows abandonados ou nós vulneráveis.

**Rota da API:** `POST /audit` ([documentação oficial](https://docs.n8n.io/api/))

```go
func (s *AuditService) Generate(ctx context.Context, in *AuditRequest, opts ...CallOption) (*AuditReport, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da requisição. |
| `in.AdditionalOptions.DaysAbandonedWorkflow` | `*int` | Não | Quantidade de dias sem atividade para sinalizar workflows abandonados. |
| `in.AdditionalOptions.Categories` | `[]AuditCategory` | Não | Restringe o relatório às categorias selecionadas. |
| `opts` | `...CallOption` | Não | Opções de chamada, paginação ou filtro aceitas pela operação. |

**Retorno:** `(*AuditReport, *Response, error)`. Devolve AuditReport agrupado por credenciais, banco de dados, sistema de arquivos, instância e nós.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CredentialsRiskReport` | `*AuditRiskReport` | Achados da categoria de credenciais. |
| `DatabaseRiskReport` | `*AuditRiskReport` | Achados da categoria de banco de dados. |
| `FilesystemRiskReport` | `*AuditRiskReport` | Achados da categoria de sistema de arquivos. |
| `InstanceRiskReport` | `*AuditRiskReport` | Achados da categoria de instância. |
| `NodesRiskReport` | `*AuditRiskReport` | Achados da categoria de nós. |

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
days := 90
rep, _, err := client.Audit.Generate(ctx, &n8n.AuditRequest{
	AdditionalOptions: &n8n.AuditAdditionalOptions{
		DaysAbandonedWorkflow: &days,
		Categories:            []n8n.AuditCategory{n8n.AuditCategoryCredentials, n8n.AuditCategoryNodes},
	},
})
if err != nil {
	return err
}
fmt.Println(rep.CredentialsRiskReport != nil)
```

