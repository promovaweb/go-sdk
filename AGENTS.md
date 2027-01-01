# Promovaweb Go SDK (`github.com/promovaweb/go-sdk`)

Regras obrigatórias para qualquer agente ou pessoa contribuindo neste monorepo.

## 1. Contrato `sdk-spec` obrigatório

Toda mudança no repositório (novo módulo, connector, endpoint, opção, correção
de bug, ajuste de texto, documentação, skill ou ativo visual) exige uma spec em
`sdkspec/NNNN-slug.md` antes de escrever código ou editar texto.

- Siga a skill `skills/sdk-spec/SKILL.md` e consulte `SDKSPEC.md`.
- Atualize o status da spec em `sdkspec/NNNN-slug.md` e em `SDKSPEC.md` ao
  iniciar (`in_progress`) e ao concluir (`done`).
- Cite `sdkspec/NNNN-slug.md` na versão correspondente do `CHANGELOG.md`.

## 2. Isolamento estrito de `go.mod`

Cada módulo de fundação, módulo de domínio (`modules/`) e connector
(`connectors/`) possui seu próprio `go.mod`:

- `identity/`, `tenant/` e todos os clients em `connectors/<sistema>` usam
  apenas biblioteca padrão do Go (stdlib pura).
- `mcp/` nunca puxa Bubble Tea (`tui/`) nem Cobra (`cli/`).
- Nunca commite diretivas `replace` em `go.mod` publicados. Use `go.work` para
  desenvolvimento local.

## 3. Testes 100% offline

Antes de finalizar qualquer alteração, execute e confirme tudo verde:

```bash
make test && make vet
```

- 100% dos testes rodam offline (`go test -race ./...` e `go vet ./...`), sem
  chamar APIs reais nem ler credenciais ou diretórios reais do usuário.
- Nunca marque como concluído um teste que não foi executado.

## 4. Commits e idioma

- Faça commits individuais e coesos por módulo ou connector (1 commit por
  módulo/connector).
- Código Go e comentários em inglês; README, documentação, skills e specs em
  português.

## 5. Skills do repositório

As skills oficiais ficam em `skills/` e são descobertas automaticamente via
`.agents/skills`, `.claude/skills` e `.codex/skills`.
