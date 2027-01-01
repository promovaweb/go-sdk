# 0008 Guia Comece com seu agente

Status: done

## Objetivo

Oferecer um ponto de entrada pronto para uso por agentes de código no `README.md` e em `COMECE-COM-AGENTE.md`, com exemplos compiláveis de criação de servidor MCP sobre `go-sdk-mcp`.

## Requisitos

- R1: `COMECE-COM-AGENTE.md` na raiz (até 24 KB) orienta agentes a instalar, registrar módulos e ferramentas com `ToolAnnotations`, configurar permissões em duas camadas, confirmações com `Preview`, tratamento de `*ToolError`, transporte HTTP com OAuth 2.1 e testes em memória com `mcptest`, sem contagens de recursos nem ressalva sobre a origem do pacote.
- R2: `README.md` inclui a seção `## Comece com seu agente` com bloco pronto de copiar e colar.
- R3: teste automatizado compila os blocos Go de `COMECE-COM-AGENTE.md`, executa o teste com `mcptest`, confere o teto de 24 KB e valida a referência no `README.md`.

## Uso

```bash
go test -race ./...
```

## Superfície

Nada muda.

## HTTP

Nada muda.

## Variáveis

Nada muda.

## Erros

Nada muda.

## Testes

- [x] R1, R3: TestAgentGuideBlocks: compilar blocos Go do guia, conferir teto de 24 KB e executar o teste em memória com `mcptest`
- [x] R1, R2, R3: TestAgentGuideREADMEURL: conferir seção e link no `README.md` e ausência de ressalva sobre a origem do pacote

## Tarefas

- [x] Escrever `COMECE-COM-AGENTE.md` na raiz
- [x] Adicionar a seção `## Comece com seu agente` no `README.md`
- [x] Criar teste automatizado para compilar exemplos do guia

## Notas

- 2027-01-01: concluído com `COMECE-COM-AGENTE.md`, seção `## Comece com seu agente` no `README.md`, `agent_guide_test.go`, registro no `CHANGELOG.md`, sincronização das skills com `go-sdk-skills` `v0.13.0` e prova em projeto Go temporário vazio.
- 2027-01-01: ajustado o texto copiável da seção `## Comece com seu agente` no `README.md` para o padrão completo (campo `ESCREVA AQUI`, leitura do guia, credenciais, teste com servidor falso `mcptest` e aviso sobre chaves).
