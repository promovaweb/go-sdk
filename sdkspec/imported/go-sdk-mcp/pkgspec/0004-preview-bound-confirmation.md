# 0004 Confirmação vinculada ao conteúdo da prévia

Status: done

## Objetivo

Garantir que toda confirmação de ação perigosa no `go-sdk-mcp` (via `confirm_token`, `RequestState` SEP-2322 ou Elicitation de ida e volta única) esteja criptograficamente vinculada ao conteúdo da prévia exibida à pessoa (hash SHA-256 canônico de `Summary` e `Details`, ou do campo opcional `Preview.CompareValue`), recusando a execução com `preview_changed` quando o estado muda entre a prévia e a confirmação, adicionando ajudante de contrato em `mcptest` e completando a redação de segredos em `MaskSensitiveText`.

## Requisitos

- R1: Novo código de erro `CodePreviewChanged` (`"preview_changed"`). `confirmStore` armazena o hash SHA-256 canônico da prévia em cada `confirmEntry` (tanto `confirm_token` quanto `RequestState`) e consome o token atomicamente em qualquer tentativa.
- R2: No fluxo de `confirm_token`, quando a prévia refeita diverge da prévia original, nada executa, o token anterior é gasto e a resposta retorna `IsError: true` com `code: "preview_changed"`, explicação, a nova prévia e um novo `confirm_token` vinculado à prévia atualizada.
- R3: No fluxo SEP-2322 (`RequestState`), quando a prévia refeita diverge, nada executa, o `RequestState` anterior é gasto e o servidor devolve um novo pedido de confirmação (`InputRequests` + novo `RequestState`) informando `preview_changed` e a prévia atualizada.
- R4: No fluxo de Elicitation de ida e volta única (`elicitFn`), após o aceite da pessoa o servidor refaz a prévia e compara os hashes antes de executar; se divergir (ou se refazer a prévia falhar/entrar em pânico), nada executa e devolve `preview_changed` (ou o erro da prévia).
- R5: Novo campo opcional `Preview.CompareValue` (`json:"-"`, nunca exibido à pessoa) permite informar exatamente o trecho estável a comparar quando a prévia exibe relógio ou contagem regressiva; quando vazio, compara `Summary` e `Details` completos. Documentar o cuidado de segurança (o que ficar fora de `CompareValue` pode mudar sem aviso) e a pequena janela TOCTOU entre comparação e gravação no servidor externo.
- R6: Novo ajudante `mcptest.AssertRejectsChangedPreview` (`mcptest.ChangedPreviewConfig`) para módulos SDK comprovarem que a ferramenta recusa execução quando o estado muda entre prévia e confirmação e que o token gasto não pode ser reaproveitado.
- R7: `MaskSensitiveText` passa a redigir também atribuições com seta sem colchetes (`'api_key' => 'X'`) e JSON inteiro codificado em porcentagem (`%7B%22api_key%22%3A%22X%22%7D`).

## Uso

```go
preview := sdkmcp.Preview{
	Summary:      fmt.Sprintf("Send campaign to %d contacts (checked at %s)", count, now),
	Details:      map[string]any{"recipient_count": count},
	CompareValue: fmt.Sprintf("campaign=%s|recipients=%d", campaignID, count),
}
```

## Superfície

| Nome | Mudança | Descrição |
| --- | --- | --- |
| `sdkmcp.CodePreviewChanged` | novo | código de erro `"preview_changed"` quando a prévia muda antes da confirmação |
| `sdkmcp.Preview.CompareValue` | novo | campo opcional (`json:"-"`) para definir o conteúdo estável comparado na confirmação |
| `mcptest.ChangedPreviewConfig` | novo | configuração de `mcptest.AssertRejectsChangedPreview` |
| `mcptest.AssertRejectsChangedPreview` | novo | ajudante de teste que verifica recusa `preview_changed` e descarte do token gasto |

## HTTP

Nenhuma rota HTTP nova.

## Variáveis

Nenhuma variável de ambiente nova.

## Erros

| Situação | Erro |
| --- | --- |
| Prévia mudou entre o pedido e a confirmação (`confirm_token`, `RequestState` ou Elicitation) | `*sdkmcp.ToolError` com código `preview_changed` (mais nova prévia e novo token/estado quando aplicável) |
| Reuso de `confirm_token` ou `RequestState` gasto após `preview_changed` | `*sdkmcp.ToolError` com código `invalid_confirm_token` |
| Erro ou pânico ao refazer a prévia na confirmação | erro traduzido ou `internal_error` sem executar o `Handler` |

## Testes

- [x] R1: TestPreviewBoundConfirmationToken: valida hash canônico de `Summary` e `Details`, recusa `preview_changed` quando resumo ou apenas `Details` mudam, sucesso quando não muda e recusa de reuso do token gasto
- [x] R2: TestPreviewBoundConfirmationToken: valida retorno de nova prévia e novo `confirm_token` funcional após `preview_changed`
- [x] R3: TestPreviewBoundConfirmationRequestState: valida recusa `preview_changed` e novo `RequestState` no fluxo SEP-2322 quando `Summary` ou `Details` mudam
- [x] R4: TestPreviewBoundConfirmationElicitation: valida reexecução da prévia após aceite em `elicitFn`, recusa `preview_changed`, bloqueio em erro/pânico ao refazer a prévia e execução quando estável
- [x] R5: TestPreviewCompareValueAndConcurrency: valida `Preview.CompareValue` (oculto no JSON e no prompt, permitindo relógio dinâmico sem falso positivo) e concorrência sob `-race`
- [x] R6: TestAssertRejectsChangedPreview: valida `mcptest.AssertRejectsChangedPreview`
- [x] R7: TestMaskSensitiveTextArrowAndPercentJSON: valida redação de `'api_key' => 'X'` e JSON inteiro codificado em porcentagem

## Tarefas

- [x] Criar spec `pkgspec/0004-preview-bound-confirmation.md` e atualizar `PKGSPEC.md`
- [x] Implementar vínculo de prévia em `errors.go`, `confirm.go`, `server.go`, redação em `upstream.go` e ajudante em `mcptest/preview_changed.go`
- [x] Cobrir 100%, validar `make check`, `make cover`, `make lint`, `store/sqlite` e testar compatibilidade nos MCPs dos SDKs em cópia temporária

## Notas

Mesmo com a conferência da prévia antes da gravação, permanece uma pequena janela TOCTOU entre a recomputação da prévia e a execução da escrita no serviço externo; quando a API externa oferece controle otimista de versão (como `ETag` ou `versionId`), a ferramenta deve usá-lo em conjunto.
