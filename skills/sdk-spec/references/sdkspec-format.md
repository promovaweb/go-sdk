# Formato do sdk-spec

O `sdk-spec` adapta o contrato do `pkgspec` para o monorepo multi-módulo `github.com/promovaweb/go-sdk`. Ele registra o que muda antes do código existir e confere na entrega se os módulos, testes, contratos e changelog permaneceram alinhados.

| Arquivo | Quantos | Responde |
| --- | --- | --- |
| `SDKSPEC.md` | um, na raiz | o que é o monorepo, arquitetura, isolamento de `go.mod`, catálogo de módulos/connectors e índice de specs |
| `sdkspec/NNNN-slug.md` | um por mudança | o que muda, quais módulos são afetados, como usar e quais testes comprovam |

## Quando escrever uma spec

| Mudança | Spec obrigatória |
| --- | --- |
| Novo módulo de fundação, `modules/` ou `connectors/` | sim |
| Novo comando CLI (`cmd/gosdk`), skill ou template | sim |
| Nome exportado novo, opção, endpoint ou variável de ambiente | sim |
| Correção de bug ou hardening de segurança | sim |
| Ajuste de marca, mascote, README ou documentação | sim |
| Refatoração interna | sim |

Toda versão registrada no `CHANGELOG.md` cita pelo menos um arquivo `sdkspec/NNNN-slug.md` existente em `sdkspec/`.

## Estrutura do `SDKSPEC.md`

As seções da raiz seguem esta ordem:

| Seção | Conteúdo |
| --- | --- |
| `## Monorepo` | tabela com `Repositório`, `Go mínimo`, `Licença`, `Isolamento` e `Alvos` |
| `## Objetivo` | o problema que o SDK resolve e quem consome |
| `## Requisitos` | regras permanentes do monorepo (`- P1: ...`, `- P2: ...`) |
| `## Fora do escopo` | o que o monorepo não assume |
| `## Módulos` | tabela `Módulo`, `Import path`, `Dependências`, `Spec`, `Status` (`planejado`, `pronto`, `fora do escopo`) |
| `## Specs` | índice com `ID`, `Título`, `Release`, `Status` |
| `## Notas` | escolhas arquiteturais com data |

## Estrutura de `sdkspec/NNNN-slug.md`

Nome do arquivo: quatro dígitos sequenciais seguidos de slug ASCII minúsculo com hífens. Cabeçalho:

```markdown
# 0003 Fundação MCP, CLI, TUI e Server

Status: in_progress
Release: v0.2.0
```

Seções em ordem obrigatória (seções sem impacto recebem `Nada muda.`):

| Seção | Conteúdo |
| --- | --- |
| `## Objetivo` | o que a pessoa passa a conseguir e o que fica de fora |
| `## Módulos afetados` | lista de `go.mod` ou pastas do monorepo tocadas pela entrega |
| `## Requisitos` | itens `- R1: ...`, cada um verificável por teste |
| `## Uso` | bloco `go` ou comando mostrando o uso real |
| `## Superfície` | tabela `Módulo / Nome`, `Mudança` (`novo`, `alterado` ou `removido`), `Descrição` |
| `## Operação / HTTP` | rotas, endpoints, comandos ou contratos de transporte |
| `## Variáveis` | variáveis de ambiente lidas ou alteradas |
| `## Erros` | tabela `Situação`, `Erro` |
| `## Testes` | itens `- [ ] R1: TestNome: o que comprova` |
| `## Tarefas` | entregas em checkbox na ordem de execução |
| `## Notas` | dúvidas e escolhas registradas com data |

## Status

| Status | Significado | Exige |
| --- | --- | --- |
| `draft` | em escrita | título e seções na ordem |
| `ready` | aprovada para implementar | todo requisito citado em teste e ao menos uma tarefa |
| `in_progress` | em implementação | o mesmo de `ready` |
| `done` | entregue e validada | todas as caixas marcadas, testes verdes e código no repositório |
| `dropped` | abandonada | motivo registrado em `## Notas` |

## Comandos previstos no `gosdk`

```bash
gosdk spec list
gosdk spec new --title "Add connector X"
gosdk spec status --id 0004 --status done
gosdk spec check
```
