# Processes (Brevo SDK para Go)

Acompanha e aguarda a conclusão de processos assíncronos executados em segundo plano pela Brevo.

### Processes.All

Cria um iterador em Go (iter.Seq2) que percorre automaticamente todas as páginas de processos em segundo plano da conta usando paginação por deslocamento.

**Quando usar:** Para percorrer todos os processos assíncronos da conta página por página em um laço simples, sem controlar manualmente deslocamento e paginação.

**Rota da API:** Helper de iteração no lado do cliente sem rota HTTP própria; consome internamente GET /processes em páginas sucessivas.

```go
func (s *ProcessesService) All(ctx context.Context, limit int64) iter.Seq2[Process, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `limit` | `int64` | Sim | Quantidade de processos buscada por página (quando menor ou igual a zero, o SDK usa 50 por padrão). |

**Retorno:** `iter.Seq2[Process, error]`. Devolve um iterador Go que entrega cada processo encontrado ou um erro caso alguma página falhe.

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
for proc, err := range client.Processes.All(ctx, 20) {
	if err != nil {
		return err
	}
	fmt.Println(proc)
}
```

### Processes.Get

Consulta a situação atual e os detalhes de um processo assíncrono em segundo plano (como importações ou exportações).

**Quando usar:** Para checar pontualmente o andamento ou o resultado de uma importação, exportação ou outra tarefa assíncrona disparada anteriormente.

**Rota da API:** `GET /processes/{processId}`

```go
func (s *ProcessesService) Get(ctx context.Context, processID int64) (Process, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `processID` | `int64` | Sim | Identificador numérico positivo do processo em segundo plano que será consultado. |

**Retorno:** `(Process, *Response, error)`. Devolve os dados do processo (incluindo status e informações de conclusão), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único do processo em segundo plano. |
| `Name` | `string` | Nome ou tipo do processo executado em segundo plano. |
| `Status` | `string` | Situação atual do processo (como na fila, em andamento ou concluído). |
| `Info` | `*ProcessInfo` | Detalhes adicionais do resultado, retornados apenas para processos concluídos de importação de contatos. |
| `ExportURL` | `string` | Link para baixar o arquivo gerado quando um processo de exportação termina com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
proc, _, err := client.Processes.Get(ctx, 9001)
if err != nil {
	return err
}
fmt.Println(proc)
```

### Processes.List

Lista os processos assíncronos em segundo plano registrados na conta da Brevo.

**Quando usar:** Para exibir uma página recente de tarefas em segundo plano da conta em um monitor operacional ou tela de histórico.

**Rota da API:** `GET /processes`

```go
func (s *ProcessesService) List(ctx context.Context, opts *ProcessesListOptions) (ProcessList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de processos retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para avançar pelas páginas de processos. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos processos retornados. |

**Retorno:** `(ProcessList, *Response, error)`. Devolve a página de processos encontrados com a contagem total, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de processos disponíveis na conta. |
| `Processes` | `[]Process` | Lista detalhada dos processos em segundo plano retornados. |

**Erros para tratar:**

- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
limit := int64(10)
offset := int64(0)
out, _, err := client.Processes.List(ctx, &brevo.ProcessesListOptions{
	Limit:  &limit,
	Offset: &offset,
	Sort:   "desc",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Processes.Wait

Consulta periodicamente o andamento de um processo em segundo plano até ele terminar (concluído, falhou ou cancelado) ou o contexto ser cancelado. Por padrão, aguarda 2 segundos entre cada consulta.

**Quando usar:** Em scripts ou jobs que precisam aguardar a conclusão de uma importação ou exportação antes de seguir para a etapa seguinte.

**Rota da API:** `GET /processes/{processId}`

```go
func (s *ProcessesService) Wait(ctx context.Context, processID int64, opts ...WaitOption) (Process, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `processID` | `int64` | Sim | Identificador numérico positivo do processo em segundo plano que o código vai aguardar. |
| `opts` | `...WaitOption` | Não | Opções opcionais de espera, como WithPollInterval para ajustar o intervalo entre consultas de status. |

**Retorno:** `(Process, error)`. Devolve o último estado conhecido do processo e um erro se a consulta falhar, o contexto expirar ou o processo encerrar com falha ou cancelamento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único do processo em segundo plano. |
| `Name` | `string` | Nome ou tipo do processo executado em segundo plano. |
| `Status` | `string` | Situação atual do processo (como na fila, em andamento ou concluído). |
| `Info` | `*ProcessInfo` | Detalhes adicionais do resultado, retornados apenas para processos concluídos de importação de contatos. |
| `ExportURL` | `string` | Link para baixar o arquivo gerado quando um processo de exportação termina com sucesso. |

**Erros para tratar:**

- `ErrProcessFailed`: Retornado (encapsulado no erro) quando o processo em segundo plano termina com status de falha (failed) ou cancelado (cancelled).
- `ErrBadRequest`: A Brevo recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, formatos de data, e-mail ou telefone e tente novamente após corrigir a entrada.
- `ErrUnauthorized`: Autenticação recusada pela Brevo (HTTP 401). Verifique se a chave api-key ou partner-key está correta, ativa e configurada no cliente.
- `ErrPaymentRequired`: Conta sem créditos suficientes ou fora do limite do plano na Brevo (HTTP 402). Verifique o saldo de envios ou o plano contratado antes de repetir.
- `ErrForbidden`: A conta ou chave informada não tem permissão para esta operação (HTTP 403). Revise as permissões da chave na Brevo ou use a chave de conta principal em rotas corporativas.
- `ErrNotFound`: O recurso informado não existe ou já foi removido na Brevo (HTTP 404). Confirme o identificador ou e-mail consultado antes de prosseguir.
- `ErrConflict`: Os dados entraram em conflito com um registro já existente na Brevo (HTTP 409). Consulte o recurso atual para decidir se deve atualizar em vez de criar.
- `ErrUnprocessableEntity`: A Brevo entendeu a requisição, mas recusou os dados por regra de negócio (HTTP 422). Leia o campo Message do APIError para ajustar o valor recusado.
- `ErrRateLimited`: Limite de chamadas da API da Brevo atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter antes de fazer nova tentativa.
- `ErrServer`: Falha interna nos servidores da Brevo (HTTP 500 a 599). Para leituras, aguarde e tente novamente; para envios e escritas, consulte o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta ultrapassou o limite de bytes configurado no cliente ou no download. Aumente o limite em WithMaxResponseBytes ou paginação se o volume for esperado.
- `ErrWriteResponseUnreadable`: A Brevo aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
proc, err := client.Processes.Wait(ctx, 9001, brevo.WithPollInterval(3*time.Second))
if err != nil {
	return err
}
fmt.Println(proc)
```

