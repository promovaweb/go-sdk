# Módulo `scaffold`

O módulo `github.com/promovaweb/go-sdk/core/scaffold` fornece um motor de geração de projetos e arquivos por templates sobre `fs.FS` e `text/template`, construído apenas com a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

- **Import path:** `github.com/promovaweb/go-sdk/core/scaffold`
- **Go:** `1.27+`
- **Dependências:** apenas biblioteca padrão do Go.

---

## Motor (`Engine`)

O `Engine` percorre qualquer `fs.FS` (como `embed.FS`, `os.DirFS` ou `fstest.MapFS`), interpola variáveis tanto nos caminhos quanto no conteúdo dos arquivos terminados em `.tmpl` (removendo o sufixo ao gerar o destino) e preserva arquivos estáticos sem o sufixo.

- **Delimitadores configuráveis:** `WithDelims(left, right)` permite trocar `{{` / `}}` por delimitadores alternativos.
- **Helpers embutidos:** `lower`, `upper`, `slug`, `camel`, `pascal` e `snake`, extensíveis via `WithFuncMap`.

---

## Planejamento (`Plan`) e Execução (`Apply`)

- **`Plan(src, targetDir, vars, opts)`**: calcula uma lista ordenada de ações (`ActionCreate`, `ActionUpdate`, `ActionSkip`) sem modificar o disco. Suporta `DryRun: true` em `PlanOptions`.
- **`Apply(plan)`**: valida estritamente todos os caminhos contra path traversal (rejeitando `..`, caminhos absolutos ou qualquer destino fora de `targetDir`), aplica a política de conflito (`SkipExisting`, `Overwrite` ou `FailOnConflict`) e realiza gravação atômica via arquivo temporário + `os.Rename`.
- **`Report`**: retorna as listas `Created`, `Updated`, `Skipped`, a flag `DryRun` e o helper `Total()`.
