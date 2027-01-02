# `storage/driver/local` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/storage/driver/local`, que implementa `storage.Store` sobre o sistema de arquivos local usando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/storage`.

---

## Arquitetura e Comportamento

Ao inicializar com `local.New(rootDir)`, o driver valida o caminho raiz, cria o diretório se necessário (`0o750`) e resolve o caminho canônico via `filepath.Abs` e `filepath.EvalSymlinks`.

- **`Put`**:
  - Normaliza e valida a chave com `storage.CleanKey`.
  - Verifica que nenhum componente existente no caminho é um symlink apontando para fora da raiz.
  - Cria automaticamente os subdiretórios intermediários (`os.MkdirAll`).
  - Grava o conteúdo em um arquivo temporário (`.gosdk-tmp-*`) no mesmo diretório, calculando o hash SHA-256 (`ETag`) em streaming e aplicando `PutOptions.MaxBytes` quando maior que zero.
  - Executa `Sync()`, `Close()` e `os.Rename` para substituição atômica.
  - Define `ContentType` a partir de `PutOptions.ContentType`, ou deduz pela extensão do arquivo via `mime.TypeByExtension` (fallback `application/octet-stream`).
- **`Get`**:
  - Valida a chave e symlinks, abre o arquivo, calcula o `ETag` em SHA-256 e reposiciona o cursor para o início antes de retornar `io.ReadCloser` e `storage.ObjectInfo`.
  - Converte arquivos inexistentes ou diretórios em `storage.ErrNotFound`.
- **`Stat` e `Exists`**:
  - `Stat` retorna `storage.ObjectInfo` (`Key`, `Size`, `ContentType`, `ETag`, `UpdatedAt`) sem manter descritor aberto.
  - `Exists` retorna `(bool, error)` convertendo `storage.ErrNotFound` em `(false, nil)`.
- **`Delete`**:
  - Valida a chave e remove o arquivo alvo, retornando `storage.ErrNotFound` quando inexistente.
- **`List`**:
  - Percorre a raiz com `filepath.WalkDir`, ignora arquivos temporários `.gosdk-tmp-*` e symlinks que escapem da raiz, filtra pelo prefixo normalizado e ordena lexicograficamente por `Key`.

---

## Proteção contra Path Traversal

Toda operação aplica duas camadas de defesa:

1. **Validação lexical (`storage.CleanKey`)**: bloqueia chaves vazias, bytes nulos (`\x00`), barras iniciais (`/` ou `\`), barras invertidas e segmentos `..`.
2. **Validação de filesystem (`resolveSafePath` / `ensureWithinRoot`)**: verifica `filepath.Rel(root, target)` e resolve symlinks dos ancestrais existentes e do alvo com `filepath.EvalSymlinks`, retornando `storage.ErrPathTraversal` caso qualquer destino escape do diretório raiz.

---

## Estratégia de Testes Offline

A suíte em `infra/storage/driver/local/local_test.go` usa `t.TempDir()` sem qualquer dependência externa:

- Ciclo completo `Put`, `Get`, `Stat`, `Exists` e `Delete`, incluindo detecção de `ContentType` por extensão e cálculo de `ETag`.
- Validação de `PutOptions.MaxBytes` (`storage.ErrTooLarge`) sem deixar arquivos residuais.
- Listagem completa e filtrada por prefixo (`List`).
- Proteção contra path traversal com `..`, caminhos absolutos, barras invertidas e symlinks de arquivo e diretório apontando para fora da raiz.
- Execução concorrente sob `-race`.
- Integração com `storage.TenantStore` garantindo isolamento *fail-closed* entre tenants.

Para validar localmente:

```bash
cd infra/storage/driver/local
go vet ./...
go test -race -v ./...
```
