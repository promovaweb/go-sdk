# Contribuindo com o Promovaweb Go SDK

Obrigado pelo interesse em colaborar com o `promovaweb/go-sdk`.

## Política de colaboração (somente Issues)

Este repositório aceita colaboração externa **exclusivamente por meio de Issues** (relatos de bugs, sugestões de melhoria, pedidos de novos connectors/módulos e dúvidas técnicas).

- **Não aceitamos Pull Requests externos.** Pull Requests neste repositório são de uso interno da equipe da Promovaweb no fluxo oficial `dev` → `staging` (CI) → `main` (CI + release).
- Antes de abrir uma Issue, verifique se já existe uma Issue semelhante aberta e inclua o módulo afetado, a versão do Go e os passos para reproduzir ou o caso de uso esperado.

## Fluxo interno de desenvolvimento (`dev -> staging -> main`)

- Toda mudança nasce em uma spec sob `sdkspec/NNNN-slug.md` (`SDKSPEC.md`).
- O desenvolvimento acontece na branch `dev` (1 commit por módulo ou connector).
- Para publicar uma release: PR interno `dev` → `staging` (aguarda CI verde + merge), depois PR interno `staging` → `main` (aguarda CI verde + merge), seguido pelas tags sincronizadas e GitHub Release.

## Arquitetura multi-módulo e `go.work`

Cada pacote de primeiro nível possui seu próprio arquivo `go.mod` para manter o grafo de dependências enxuto e isolado:

- O arquivo `go.work` na raiz conecta todos os módulos para desenvolvimento local.
- Ao adicionar um novo módulo, inclua o diretório correspondente em `go.work` e garanta que ele compile e passe nos testes de forma isolada (`cd <modulo> && go test -race ./...`).
- Evite dependências externas desnecessárias; módulos de fundação como `identity` e `tenant` devem permanecer em biblioteca padrão pura (stdlib).

## Idioma

- **Código Go, comentários, nomes de pacotes e símbolos:** inglês.
- **Documentação (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`):** português.

## Como rodar testes e verificações

Na raiz do repositório:

```bash
make test      # Roda go test -race ./... em todos os módulos
make vet       # Roda go vet ./... em todos os módulos
make fmt       # Formata os arquivos .go com gofmt
make modules   # Lista todos os módulos descobertos
```

Para testar um módulo específico de forma isolada:

```bash
cd identity
go vet ./...
go test -race -v ./...
```

Todos os testes devem ser **100% offline** e determinísticos, usando `t.TempDir()` quando houver acesso ao sistema de arquivos.

## Convenções de commit

Utilizamos [Conventional Commits](https://www.conventionalcommits.org/):

- `feat(<escopo>): ...` — nova funcionalidade
- `fix(<escopo>): ...` — correção de bug
- `chore: ...` — tarefas de manutenção, build, CI ou bootstrap
- `docs: ...` — documentação
- `test(<escopo>): ...` — testes adicionais ou refatoração de testes
- `refactor(<escopo>): ...` — refatoração sem mudança de comportamento

## Releases

O script `scripts/release.mjs` (Node.js ESM) valida o repositório, executa `go vet` e `go test -race` em todos os módulos e gera os comandos de tags sincronizadas (`vX.Y.Z` e `<modulo>/vX.Y.Z`):

```bash
node scripts/release.mjs v0.1.0 --dry-run
```
