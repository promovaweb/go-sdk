<p align="center">
  <a href="https://promovaweb.com">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://promovaweb.com/promovaweb-logo-dark-586.png">
      <img alt="Promovaweb" src="https://promovaweb.com/promovaweb-logo-light-586.png" width="240">
    </picture>
  </a>
</p>

<p align="center">
  <img src="brand/logo/icon.svg" alt="Google Tarefas SDK para Go, pelo Composio" height="96">
</p>

<h1 align="center">Google Tarefas SDK para Go, pelo Composio</h1>

<p align="center">
  <img src="docs/assets/google-tasks.svg" alt="Google Tasks" height="48">
  &nbsp;&nbsp;&nbsp;
  <img src="docs/assets/composio.svg" alt="Composio" height="28">
</p>

<p align="center">
  SDK da Promovaweb para você integrar o Google Tarefas, pelo Composio, no seu sistema desenvolvido em Go.
</p>

<p align="center">
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-tasks/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/promovaweb/go-sdk/connectors/composio/google-tasks/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/promovaweb/go-sdk/connectors/composio/google-tasks/releases/latest"><img alt="Versão" src="https://img.shields.io/github/v/release/promovaweb/google-tasks-composio-sdk-go"></a>
  <a href="https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/google-tasks"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/composio/google-tasks.svg"></a>
  <a href="LICENSE"><img alt="Licença MIT" src="https://img.shields.io/github/license/promovaweb/google-tasks-composio-sdk-go"></a>
  <a href="https://go.dev"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/promovaweb/google-tasks-composio-sdk-go"></a>
</p>

<p align="center">
  <a href="https://promovaweb.com/discord"><img alt="Discord: obter ajuda e conversar com a Comunidade" src="https://img.shields.io/badge/Discord-Obter%20ajuda%20e%20conversar%20com%20a%20Comunidade-5865F2?style=for-the-badge&logo=discord&logoColor=white"></a>
</p>

> Este SDK foi criado com o [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit)
> e as skills do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills),
> e você pode criar o seu próprio SDK em Go seguindo o mesmo modelo.

## Comece com seu agente

Copie o bloco abaixo, troque o trecho entre colchetes pelo que você quer fazer e envie ao seu agente de código (Claude Code, Codex, Cursor, Antigravity ou Muse):

```text
Quero integrar o Google Tarefas neste projeto com o SDK da Promovaweb para Go.

O que eu quero fazer: [ESCREVA AQUI, por exemplo: criar uma tarefa com data de vencimento usando Date sem hora e listar tarefas atrasadas usando composiotest nos testes]

Antes de escrever código, leia este arquivo inteiro e siga na ordem:
https://raw.githubusercontent.com/promovaweb/google-tasks-composio-sdk-go/main/COMECE-COM-AGENTE.md

Veja como este projeto é organizado, instale o pacote, diga quais credenciais preciso criar e onde colocá-las, implemente, teste com o servidor falso e me mostre como usar. Não peça minhas chaves na conversa nem grave chaves no código. Pergunte antes de chamar a API de verdade.
```

**Para conectar o Google Tarefas ao seu assistente de IA (MCP)**

```text
Quero conectar o Google Tarefas ao meu assistente de IA usando o servidor MCP do SDK da Promovaweb para Go.

Antes de escrever código ou configurar o servidor, leia este arquivo inteiro e siga a seção "Servidor MCP":
https://raw.githubusercontent.com/promovaweb/google-tasks-composio-sdk-go/main/COMECE-COM-AGENTE.md

Instale o submódulo MCP, me diga onde gerar a chave da Composio e em qual variável colocar, suba com o perfil padrão somente leitura (pergunte antes de ligar escrita ou exclusão definitiva) e me mostre como conectar no meu assistente. Não peça minhas chaves na conversa nem grave chaves no código.
```

Quer ler o passo a passo completo antes de enviar? Veja [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).

## Recursos

- **Ferramentas do toolkit Google Tasks**: métodos tipados com nomes naturais em Go e validação de parâmetros obrigatórios antes do envio.
- **Atalhos seguros para o dia a dia**: `CreateTask` (com subtarefas), `ListDueTasks` (hoje e atrasadas, com paginação protegida contra cursor repetido), `CompleteTask`, `ReopenTask`, `MoveTaskToList`, `ClearCompletedTasks` e `RemoveTaskList` (os dois últimos com confirmação explícita).
- **Datas de vencimento sem hora e sem virar o dia**: o Google Tarefas guarda apenas a data (`AAAA-MM-DD`). O tipo `Date` envia e lê somente a data calendário, sem conversão de fuso e sem fabricar horário.
- **Início simples ou conexão compartilhada**: `NewClientFromEnv()` cria a conexão com o Composio e o cliente Google Tasks em uma chamada; `NewClient(base, ...)` reaproveita um `*composio.Client` já configurado.
- **Versão do toolkit fixada por padrão**: envia `DefaultVersion` (`"20261116_00"`) em toda chamada, configurável por `WithVersion` ou `COMPOSIO_GOOGLETASKS_VERSION`.
- **Erros do Google Tasks separados da Composio**: falhas da API do Google Tasks retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status` e `Unwrap()` para `*composio.ToolExecutionError`.
- **Dependência única e leve**: depende apenas de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio) (100% biblioteca padrão do Go).
- **Servidor MCP pronto em módulo separado (`mcp/`)**: conecte assistentes de IA ao Google Tarefas com leitura segura por padrão, grupos isolados para escrita e exclusão sob confirmação humana e exemplos STDIO e HTTP OAuth 2.1 ([saiba mais](mcp/README.md)).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-tasks@latest
```

## Primeiro uso

Você precisa de uma conta no [Composio](https://composio.dev), da chave de API dela e da sua conta do Google Tarefas conectada lá ([como conectar](docs/connect-account.md)).

Defina sua chave da Composio em `COMPOSIO_API_KEY` (e, opcionalmente, o ID da conta Google Tasks conectada em `COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID`):

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := tasks.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	due, err := tasks.NewDate(2027, time.January, 15)
	if err != nil {
		log.Fatal(err)
	}

	created, err := client.CreateTask(ctx, tasks.CreateTaskRequest{
		Title: "Revisar metas da semana",
		Due:   &due,
		Subtasks: []tasks.SubtaskInput{
			{Title: "Conferir pendências atrasadas"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Tarefa criada:", created.Task.ID)

	briefing, err := client.ListDueTasks(ctx, tasks.ListDueRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Hoje: %d | Atrasadas: %d\n", len(briefing.Today), len(briefing.Overdue))
}
```

Veja também os [exemplos executáveis](examples/README.md).

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-tasks-composio-sdk-go" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=google-tasks-composio-sdk-go" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-tasks-composio-sdk-go"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=google-tasks-composio-sdk-go"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplos

Cinco exemplos curtos e executáveis estão em [examples/README.md](examples/README.md):

- [`01-daily-briefing`](examples/01-daily-briefing/main.go): lista tarefas pendentes de hoje e atrasadas em todas as listas (`ListDueTasks`).
- [`02-onboarding-batch`](examples/02-onboarding-batch/main.go): cria um checklist de onboarding em lote (`BatchExecute`).
- [`03-subtasks-hierarchy`](examples/03-subtasks-hierarchy/main.go): cria tarefa mãe com subtarefas e prazos sem hora (`CreateTask`).
- [`04-weekly-cleanup`](examples/04-weekly-cleanup/main.go): move tarefa entre listas (`MoveTaskToList`) e limpa concluídas (`ClearCompletedTasks`).
- [`05-recent-tasks-sync`](examples/05-recent-tasks-sync/main.go): consulta tarefas atualizadas nas últimas 24h (`ListTasks`).

Exemplos que escrevem ou apagam exigem `COMPOSIO_CONFIRM_WRITE=yes`.

## Erros e novas tentativas

- Falhas da API do Google Tasks retornam `*ProviderError` (compatível com `ErrProviderAPI` e `composio.ErrProviderError`), com `Code`, `Status`, `LogID` e `Unwrap()` para `*composio.ToolExecutionError`.
- Falhas da plataforma Composio permanecem como `*composio.ToolExecutionError`.
- Operações de escrita e exclusão **nunca** são repetidas automaticamente. Ações de limpeza e exclusão nos atalhos (`ClearCompletedTasks`, que oculta as tarefas concluídas, e `RemoveTaskList`, irreversível) exigem confirmação explícita (`ConfirmClear: true` / `ConfirmDelete: true`).
- Veja detalhes e sentinelas em [Tratamento de erros](docs/errors.md).

## Testes na sua aplicação

Use o servidor falso [`composiotest.Server`](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/composio/composiotest) para testar integrações com Google Tarefas sem acessar a rede nem depender de credenciais reais. Veja o guia completo em [Testes com servidor falso](docs/testing.md).

## Documentação

- [Referência de métodos](docs/methods.md)
- [Primeiros passos](docs/getting-started.md)
- [Conectar conta no Composio](docs/connect-account.md)
- [Lista de ferramentas](docs/tools.md)
- [Tratamento de erros](docs/errors.md)
- [Testes com servidor falso](docs/testing.md)
- [Limites do Google Tasks](docs/limits.md)
- [Arquitetura do pacote](docs/architecture.md)
- [Exemplos executáveis](examples/README.md)
- [Servidor MCP](mcp/README.md) e [referência de ferramentas MCP](mcp/docs/tools.md)

## Feito com o Go SDK Starter Kit

Este repositório segue a estrutura, as convenções e as validações automatizadas do [Go SDK Starter Kit](https://github.com/promovaweb/go-sdk-starter-kit) e do [Go SDK Skills](https://github.com/promovaweb/go-sdk-skills).

<!-- colaboracao:inicio -->
## Colabore

Não recebemos pull requests neste repositório. Se você encontrou um erro, teve uma ideia ou quer propor uma melhoria, copie a frase abaixo e cole no seu agente de IA para abrir uma issue:

```text
Leia https://raw.githubusercontent.com/promovaweb/google-tasks-composio-sdk-go/main/CONTRIBUTING.md e abra para mim uma issue no repositório promovaweb/google-tasks-composio-sdk-go. O que eu quero contar: <escreva aqui o erro, a ideia ou a melhoria, do seu jeito>
```

Prefere escrever direto pelo navegador? [Abra uma issue no GitHub](https://github.com/promovaweb/go-sdk/connectors/composio/google-tasks/issues/new/choose).
<!-- colaboracao:fim -->

## Contribuir, segurança e licença

Veja [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md) e [LICENSE](LICENSE).

Os nomes e logos das ferramentas citadas pertencem aos seus donos.
