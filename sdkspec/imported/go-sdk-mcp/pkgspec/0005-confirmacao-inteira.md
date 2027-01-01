# 0005 Confirmação inteira sem corte e sem repetição

Status: done

## Objetivo

Garantir que a mensagem de confirmação exibida à pessoa (tanto na MCP Elicitation quanto no `prompt_summary` de fallback) mostre a prévia inteira sem cortar texto com `"..."` nem omitir detalhes com `"+N more"`, recuse prévias acima de `MaxConfirmationMessageBytes` (32 KiB) com `CodePreviewTooLarge`, proteja linhas da prévia com `FormatPreviewField`, comprove a exibição integral com `mcptest.AssertElicitationShowsFullPreview` (0.3.1) e evite repetir em `Details` o mesmo texto que já aparece no `Summary` (acerto previsto para a 0.3.2).

## Requisitos

- R1: `formatConfirmationMessage` preserva as quebras de linha intencionais de `Preview.Summary`, inclui uma linha por item para os campos de `Preview.Details` ainda não exibidos e nunca trunca com `"..."` nem resume campos com `"+N more"`.
- R2: `MaxConfirmationMessageBytes` (`32 * 1024` bytes) define o teto rígido da mensagem de confirmação; qualquer prévia (inicial ou recalculada após mudança) que ultrapasse esse limite é recusada com `CodePreviewTooLarge` (`"preview_too_large"`) e orientação para dividir o pedido, sem jamais truncar e executar.
- R3: `FormatPreviewField(label, value)` formata uma linha `label: value` convertendo quebras de linha externas em espaços (impedindo injeção de linhas falsas), removendo caracteres invisíveis/bidi e destacando sequências longas de espaços como `[N spaces]` (também aplicado em `FormatPreviewBody` e na mensagem de confirmação) sem alterar o payload real enviado à API.
- R4: `mcptest.AssertElicitationShowsFullPreview` (`mcptest.FullElicitationConfig`) comprova, em uma sessão real de MCP Elicitation, que todos os trechos esperados aparecem inteiros na mensagem exibida à pessoa e que a recusa não executa a operação.
- R5 (0.3.2): `detailRepeatedInSummary` não deve repetir na confirmação o mesmo texto de `Preview.Details` quando ele já aparece no `Preview.Summary` com aspas (`QuotePreviewLabel`), sob outro rótulo humano no resumo (fora de blocos e fora de aspas, com comparação de valor sensível a maiúsculas/minúsculas) ou em bloco formatado por `FormatPreviewBody` (incluindo múltiplas linhas prefixadas por `> `). A comparação contra blocos do `FormatPreviewBody` só vale para valores com mais de uma linha ou com 80 caracteres ou mais; abaixo disso, o detalhe sempre aparece para que valores curtos como `notify: yes` ou `recipient: x` nunca sumam por coincidirem com o corpo de uma mensagem curta.

## Uso

```go
line := sdkmcp.FormatPreviewField("Assunto", subject)
mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
	Tool:               "gmail_send_message",
	Arguments:          map[string]any{"to": "ana@example.com", "subject": subject, "body": longBody},
	ExpectedSubstrings: []string{subject, finalClause},
	VerifyNotExecuted:  verifyNotSent,
})
```

## Superfície

| Nome | Mudança | Descrição |
| --- | --- | --- |
| `sdkmcp.MaxConfirmationMessageBytes` | novo (0.3.1) | teto máximo em bytes (32 KiB) para uma mensagem de confirmação |
| `sdkmcp.CodePreviewTooLarge` | novo (0.3.1) | código de erro `"preview_too_large"` quando a prévia excede 32 KiB |
| `sdkmcp.FormatPreviewField` | novo (0.3.1) | formata linha `label: value` segura sem quebras de linha externas e com `[N spaces]` |
| `mcptest.FullElicitationConfig` | novo (0.3.1) | configuração de `mcptest.AssertElicitationShowsFullPreview` |
| `mcptest.AssertElicitationShowsFullPreview` | novo (0.3.1) | ajudante de contrato que valida exibição integral da prévia na Elicitation |

## HTTP

Nenhuma rota HTTP nova.

## Variáveis

Nenhuma variável de ambiente nova.

## Erros

| Situação | Erro |
| --- | --- |
| Mensagem de confirmação (inicial ou recalculada) excede `MaxConfirmationMessageBytes` | `*sdkmcp.ToolError` com código `preview_too_large` e orientação para dividir o pedido |

## Testes

- [x] R1, R3: TestFormatPreviewFieldAndLongSpaces: valida `FormatPreviewField`, bloqueio de linhas falsas, remoção de invisíveis/bidi e marcação `[N spaces]` em `FormatPreviewField` e `FormatPreviewBody`
- [x] R1, R2: TestPreviewTooLargeRefusedInAllConfirmationModes: valida recusa com `CodePreviewTooLarge` nos fluxos `confirm_token`, `RequestState` e Elicitation (tanto na prévia inicial quanto na prévia recalculada) sem executar o handler
- [x] R1, R2: TestSchemaAndConfirmationEdgeCases: valida exibição integral sem corte `"+N more"` e recusa acima de `MaxConfirmationMessageBytes`
- [x] R4: TestAssertElicitationShowsFullPreview: valida caminhos de sucesso e falha de `mcptest.AssertElicitationShowsFullPreview`
- [x] R5: TestConfirmationDoesNotRepeatSummaryText: validar na 0.3.2 que valores já presentes no `Summary` (entre aspas de `QuotePreviewLabel`, em bloco `FormatPreviewBody` multilinha ou com 80+ caracteres, ou sob rótulo equivalente fora de aspas/blocos) não são repetidos ao final da confirmação, e que valores curtos (< 80 caracteres em linha única, como `notify: yes` ou `recipient: x`) permanecem visíveis mesmo quando iguais ao corpo de um bloco

## Tarefas

- [x] Registrar e validar na 0.3.1: `MaxConfirmationMessageBytes`, `CodePreviewTooLarge`, `FormatPreviewField`, exibição integral em `formatConfirmationMessage` e `mcptest.AssertElicitationShowsFullPreview`
- [x] Implementar na 0.3.2 o acerto em `confirm.go` (`detailRepeatedInSummary`) para não repetir texto de `Preview.Details` já exibido no `Preview.Summary` (valores com aspas, corpos multilinha ou com 80+ caracteres via `FormatPreviewBody` e rótulos equivalentes, mantendo visíveis valores curtos < 80 caracteres) com teste `TestConfirmationDoesNotRepeatSummaryText` e 100% de cobertura

## Notas

- Divergência atual observada na 0.3.1 para virar tarefa da 0.3.2: `detailRepeatedInSummary` em `confirm.go` hoje compara apenas `key: value`, `key=value` e `spaced_key: value` em linha única sem aspas, repetindo na mensagem de confirmação campos já exibidos no `Summary` via `QuotePreviewLabel` (ex.: `Account: "work"`) ou via `FormatPreviewBody` (ex.: corpo multilinha com `> `).
