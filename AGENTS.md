# Promovaweb Go SDK (`github.com/promovaweb/go-sdk`)

Regras obrigatórias para qualquer agente ou pessoa contribuindo neste monorepo.

## 1. Contrato `sdk-spec` obrigatório

Toda mudança no repositório (novo módulo, connector, endpoint, opção, correção
de bug, ajuste de texto, documentação, skill ou ativo visual) exige uma spec em
`sdkspec/NNNN-slug.md` antes de escrever código ou editar texto.

- Siga a skill `skills/sdk-spec/SKILL.md` e consulte `SDKSPEC.md`.
- Mantenha uma linha do tempo única e sequencial em `sdkspec/` (sem subpasta
  `imported/`). Ao importar um módulo existente, transcreva seu histórico de
  specs diretamente na linha do tempo natural de `sdkspec/`.
- Atualize o status da spec em `sdkspec/NNNN-slug.md` e em `SDKSPEC.md` ao
  iniciar (`in_progress`) e ao concluir (`done`).
- Cite `sdkspec/NNNN-slug.md` na versão correspondente do `CHANGELOG.md`.

## 2. Fluxo de branches e releases (`dev -> staging -> main`)

- Nunca desenvolva diretamente na `main`.
- **Pull Requests são de uso exclusivamente interno da equipe Promovaweb** (a colaboração pública externa acontece somente via Issues, conforme `CONTRIBUTING.md`).
- `dev`: desenvolvimento contínuo (commits individuais por módulo/connector).
- `staging`: recebe Pull Request de `dev` e executa a CI (`.github/workflows/ci.yml`)
  antes de promover para produção.
- `main`: recebe Pull Request de `staging` com CI verde, preservando os commits
  individuais (`--merge`), e recebe as tags sincronizadas (`vX.Y.Z` e
  `<submódulo>/vX.Y.Z`) e a GitHub Release.

## 3. Isolamento estrito de `go.mod`

Cada módulo de fundação, módulo de domínio (`modules/`) e connector
(`connectors/`) possui seu próprio `go.mod`:

- `identity/`, `tenant/` e todos os clients em `connectors/<sistema>` usam
  apenas biblioteca padrão do Go (stdlib pura).
- `mcp/` nunca puxa Bubble Tea (`tui/`) nem Cobra (`cli/`).
- Nunca commite diretivas `replace` em `go.mod` publicados. Use `go.work`
  (com replaces versionados) para desenvolvimento local.
- Scripts auxiliares e de release são escritos exclusivamente em Node.js
  (nunca Python).

## 4. Testes 100% offline

Antes de finalizar qualquer alteração, execute e confirme tudo verde:

```bash
make test && make vet
```

- 100% dos testes rodam offline (`go test -race ./...` e `go vet ./...`), sem
  chamar APIs reais nem ler credenciais ou diretórios reais do usuário.
- Nunca marque como concluído um teste que não foi executado.

## 5. Commits, idioma, marca e skills

- Faça commits individuais e coesos por módulo ou connector (1 commit por
  módulo/connector).
- Código Go e comentários em inglês; README, documentação, skills e specs em
  português.
- Marca institucional (Brandfy) fica em `brand/logo/` (`logo-light.svg`,
  `logo-dark.svg`, ícones e `social.png`); o mascote Gopher com óculos fica
  separado em `brand/mascot/`.
- Toda capacidade entregue no monorepo deve ter sua skill correspondente em
  `skills/` (instalável pelo usuário via `npx skills add promovaweb/go-sdk`),
  compatível com Antigravity (`agy`), Claude Code e Codex, descoberta via
  `.agents/skills`, `.claude/skills` e `.codex/skills`.
