# Módulo `doctor`

O módulo `github.com/promovaweb/go-sdk/core/doctor` fornece um motor de diagnóstico de ambiente reutilizável em CLIs, servidores e aplicações Go, construído apenas com a biblioteca padrão.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/doctor
```

- **Import path:** `github.com/promovaweb/go-sdk/core/doctor`
- **Go:** `1.27+`
- **Dependências:** apenas biblioteca padrão do Go.

---

## Execução com `Runner`

O `Runner` registra verificações (`Check`) e executa todas em paralelo (padrão) ou sequencialmente (`WithParallel(false)`), preservando a ordem de registro nos resultados.

- **Timeout por check:** configurado via `WithTimeout(d)` (padrão: `10s`).
- **Recuperação de panic:** qualquer panic dentro de um check é capturado e convertido em `StatusFail` sem derrubar os demais checks.
- **Relatório (`Report`):** consolida `Status` geral (`ok`, `warn`, `fail`), contadores (`Passed`, `Warnings`, `Failed`), `Duration`, `Timestamp`, `OK()` e `ExitCode()` (`0` sem falhas, `1` com falhas).

---

## Checks Embutidos

- **`NewEnvCheck(name, vars...)`**: exige variáveis de ambiente não vazias sem jamais expor seus valores em `Message`, `Hint` ou `Details`. Suporta `LookupEnv` injetável.
- **`NewBinaryCheck(binary, hint)`**: verifica a presença de um binário no `PATH` usando `LookPath` injetável e retorna dica de instalação em caso de ausência.
- **`NewDirWritableCheck(name, dir)`**: valida se o diretório existe e aceita escrita criando e removendo um arquivo temporário.
- **`NewHTTPCheck(name, url)`**: faz requisição HTTP (com `Client` injetável) e valida o status retornado (2xx por padrão ou `ExpectedStatus`).

---

## Formatação de Saída

- **`report.Text()`**: gera saída legível para terminal com tags `[OK]`, `[WARN]` e `[FAIL]`, duração, hints e detalhes ordenados.
- **`report.JSON()`**: serializa o relatório completo em JSON indentado para consumo por scripts, CI ou dashboards.
