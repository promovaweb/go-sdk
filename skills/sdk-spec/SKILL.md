---
name: sdk-spec
description: Escreve, valida e mantém a especificação oficial do Promovaweb Go SDK no formato sdk-spec, com SDKSPEC.md na raiz e uma spec numerada por mudança em sdkspec/. Use antes de qualquer modificação, melhoria, novidade, novo módulo, novo connector, correção, ajuste de marca ou documentação no repositório promovaweb/go-sdk.
---

# Especificar com o sdk-spec

Toda alteração no monorepo `github.com/promovaweb/go-sdk` nasce em uma spec sob `sdkspec/` antes do código ou do texto e fecha com o status atualizado no índice `SDKSPEC.md` e no `CHANGELOG.md`.

## Quando ler a referência

Leia [references/sdkspec-format.md](references/sdkspec-format.md) antes da primeira spec da sessão para conferir a ordem exata das seções, os status aceitos, os escopos de monorepo (`fundacao`, `modules/`, `connectors/`, `cmd/gosdk`, `skills/`, `brand/`, `docs/`) e o que a conferência automática cobra.

## Regras

1. Toda mudança no repositório tem spec em `sdkspec/NNNN-slug.md` antes do código, da documentação ou do ativo visual: pacote novo, módulo de domínio, connector, endpoint, opção, variável de ambiente, correção de bug, ajuste de texto, marca ou refatoração.
2. Quando o assunto já tiver spec aberta (`draft`, `ready` ou `in_progress`), acrescente o requisito nela em vez de duplicar o arquivo.
3. Uma spec cabe em uma entrega coerente: um módulo de fundação, um grupo fechado de release ou um connector completo com seu `/mcp`.
4. Cada requisito (`R1`, `R2`, ...) descreve um comportamento verificável por teste offline (`go test -race ./...` e `go vet ./...`), cobrindo sucesso e falha.
5. Respeite o isolamento de `go.mod` do monorepo em toda spec: `identity/`, `tenant/` e clients em `connectors/<sistema>` ficam em stdlib pura; `mcp/` nunca puxa Bubble Tea (`tui/`) nem Cobra (`cli/`).
6. O bloco `## Uso` vem antes de `## Superfície`. Se a chamada parecer confusa, revise a assinatura antes de escrever código.
7. Dúvida em aberto fica registrada em `## Notas` com data, mantendo a spec em `draft`.
8. Só a pessoa aprova a passagem de `draft` para `ready` (pedido direto com escopo definido vale como aceite, registrado em `## Notas`).
9. Requisito que muda durante a implementação é corrigido primeiro na spec.
10. Nunca marque como concluído um teste que não rodou.

## Criar uma spec

1. Leia `SDKSPEC.md` e confira `sdkspec/` para não duplicar assunto aberto.
2. Crie `sdkspec/NNNN-slug.md` com o próximo número sequencial de quatro dígitos e registre a linha correspondente na tabela `## Specs` do `SDKSPEC.md` (ou use `gosdk spec new` quando o CLI estiver disponível).
3. Preencha na ordem obrigatória: `Objetivo`, `Módulos afetados`, `Requisitos`, `Uso`, `Superfície`, `Operação / HTTP`, `Variáveis`, `Erros`, `Testes`, `Tarefas` e `Notas`.
4. Atualize a tabela `## Módulos` do `SDKSPEC.md` com novos módulos ou connectors como `planejado`.

## Implementar e fechar

1. Passe o status para `in_progress` na spec e no `SDKSPEC.md`.
2. Implemente commit a commit (1 commit por módulo ou connector), validando `go test -race ./...` e `go vet ./...` antes de avançar.
3. Marque cada caixa de `## Testes` e `## Tarefas` apenas depois da execução verde.
4. Ao fechar: atualize `## Módulos` no `SDKSPEC.md` para `pronto`, troque o status da spec para `done` no arquivo e no índice, e cite `sdkspec/NNNN-slug.md` na versão correspondente do `CHANGELOG.md`.
5. Spec abandonada recebe motivo em `## Notas` e status `dropped` (sem apagar o arquivo).

## Saída

Informe o caminho da spec, o status atual, a contagem de requisitos e testes, o resultado da validação e eventuais dúvidas abertas.
