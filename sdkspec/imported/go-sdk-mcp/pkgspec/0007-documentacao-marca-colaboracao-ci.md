# 0007 Documentação, marca, Apoio, colaboração por issue e CI Linux

Status: in_progress

## Objetivo

Reunir em especificação os ativos de marca e a seção `## Apoio`, o texto direto do `README.md` e guias de módulos SDK, a colaboração exclusiva por issue e a execução da integração contínua somente em Linux.

## Requisitos

- R1: o repositório mantém os ativos de marca, a seção `## Apoio` e abertura direta no `README.md` com links para os guias em `docs/`.
- R2: `README.md` inclui a seção `## Colabore`, `CONTRIBUTING.md` orienta a abertura de issues sem pull requests e `.github/ISSUE_TEMPLATE/` contém os modelos de erro, ideia e melhoria.
- R3: os fluxos em `.github/workflows/` executam os testes apenas em Linux.

## Uso

```bash
make check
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

- [ ] R1: TestBrandAndReadmeAssets: verificar marca, `## Apoio` e guias em `docs/` (hoje comprovado pelos arquivos no repositório e conferência de links em `make check`, sem teste Go dedicado)
- [ ] R2: TestIssueOnlyCollaboration: verificar `## Colabore` no `README.md`, `CONTRIBUTING.md` e `.github/ISSUE_TEMPLATE/` (hoje comprovado pelos arquivos no repositório, sem teste Go dedicado)
- [ ] R3: TestCIWorkflowsLinuxOnly: conferir que `.github/workflows/` executa apenas em Linux (hoje comprovado pelos arquivos de workflow, sem teste Go dedicado)

## Tarefas

- [x] Publicar marca, `## Apoio` e guias em `docs/`
- [x] Manter `## Colabore`, `CONTRIBUTING.md` e `.github/ISSUE_TEMPLATE/` para colaboração exclusiva por issue
- [x] Ajustar `.github/workflows/` para execução somente em Linux
- [ ] Cobrir R1–R3 com testes Go dedicados caso passem a ser exigidos

## Notas

- 2027-01-01: mantida em `in_progress` porque R1–R3 não possuem teste automatizado em Go dedicado.
