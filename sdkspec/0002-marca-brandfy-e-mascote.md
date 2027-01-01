# 0002 Marca oficial Brandfy e mascote Gopher

Status: done
Release: v0.2.0

## Objetivo

Estabelecer a identidade visual oficial do `promovaweb/go-sdk` gerada pelo sistema Brandfy (`Peça Encaixe` com logos light/dark, ícones SVG/PNG e social card) e separar o mascote Go Gopher com os óculos da Promovaweb em `brand/mascot/`.

## Módulos afetados

- `brand/logo/` (suíte gerada pelo Brandfy)
- `brand/mascot/gopher-promovaweb.png`
- `README.md`

## Requisitos

- R1: `brand/logo/` contém `icon.svg`, `icon-light.svg`, `icon-dark.svg`, `icon-mono.svg`, `icon-16.svg`, `icon.png`, `logo-light.svg`, `logo-dark.svg` e `social.png`.
- R2: `brand/mascot/gopher-promovaweb.png` preserva o mascote Go Gopher usando os óculos da Promovaweb em PNG transparente.
- R3: `README.md` exibe o logo oficial via `<picture>` (`logo-dark.svg` / `logo-light.svg`) e referencia o mascote separadamente.

## Uso

```markdown
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="brand/logo/logo-dark.svg" />
  <source media="(prefers-color-scheme: light)" srcset="brand/logo/logo-light.svg" />
  <img src="brand/logo/logo-light.svg" alt="Promovaweb Go SDK" width="280" />
</picture>
```

## Superfície

| Módulo / Nome | Mudança | Descrição |
| --- | --- | --- |
| `brand/logo/*` | novo | Ativos vetoriais e PNG gerados pelo Brandfy |
| `brand/mascot/gopher-promovaweb.png` | alterado | Mascote movido de `brand/logo/` para `brand/mascot/` |

## Operação / HTTP

Nada muda.

## Variáveis

Nada muda.

## Erros

Nada muda.

## Testes

- [x] R1: Inspeção visual de `icon.png` (512×512) e `social.png` (1280×640)
- [x] R2: Inspeção visual de `gopher-promovaweb.png` com transparência íntegra
- [x] R3: Conferência dos caminhos referenciados no `README.md`

## Tarefas

- [x] Gerar suíte Brandfy via `brand/go-sdk/gerar.mjs`
- [x] Copiar ativos para `brand/logo/` e mover mascote para `brand/mascot/`
- [x] Atualizar cabeçalho do `README.md` com `<picture>` light/dark

## Notas

- 2027-01-01: Solicitado pelo Luiz para separar claramente a marca institucional (Brandfy) do mascote (Gopher de óculos).
