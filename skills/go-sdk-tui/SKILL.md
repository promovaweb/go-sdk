---
name: go-sdk-tui
description: Guia de uso de github.com/promovaweb/go-sdk/tui para construir interfaces de terminal em Go com Bubble Tea v2, shell de abas, overlays, tema modern unix e testes determinísticos com harness por frame.
---

# Usar `tui`

O módulo `github.com/promovaweb/go-sdk/tui` fornece o motor visual em Bubble Tea
v2 (`charm.land/bubbletea/v2`) do Promovaweb Go SDK, com shell de abas, paleta
de comandos, overlays, tema *modern unix* e suporte nativo a testes por frame.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/tui
```

## Arquitetura do shell

O shell gerencia o frame completo da aplicação:
- Cabeçalho com título, versão e rótulo de plataforma.
- Barra de menu com abas (`Screens`), navegável por teclado (`←`, `→`, `[`, `]`, `1..9`, `Tab`/`Shift+Tab`) e mouse.
- Área ativa da tela (exibe aviso quando o terminal está abaixo de `MinWidth` 60 e `MinHeight` 16).
- Rodapé com status, ações da tela, ajuda (`?`), saída (`q`/`Esc`/`Ctrl+C`) e paleta de comandos (`Ctrl+K` ou `:`).

O shell remonta a tela ativa quando a classe de largura muda, monitora arquivos
declarados em `Watch` a cada segundo, pausa a tela quando a janela perde foco e
descarta resultados assíncronos de telas que já foram fechadas.

```go
package main

import (
	"github.com/promovaweb/go-sdk/tui"
)

func runTUI(screens []tui.Screen) error {
	opts := tui.Options{
		Title:   "MyApp",
		Version: "0.1.0",
		Screens: screens,
		Mouse:   true,
	}
	return tui.Run(opts)
}
```

## Componentes, overlays e tema

- **Telas (`Screen`)**: implemente telas de domínio sem acoplar lógica de transporte HTTP ou banco dentro do renderizador; use `Context.Do` para trabalho assíncrono.
- **Overlays (`overlays.go`)**: use diálogos, paleta de comandos e ajuda integrados ao shell; `Esc` fecha o overlay ativo antes de encerrar a aplicação.
- **Tema (`theme.go`)**: detecta a paleta do terminal (com timeout de 300 ms) e aplica o tema *modern unix*; em testes, injete `Theme` diretamente via `Options.Theme`.
- **Canvas, espaçamento e Markdown (`canvas.go`, `spacing.go`, `markdown.go`, `text.go`)**: padronizam layout, largura e renderização legível em terminais estreitos e largos.

## Testes determinísticos com harness por frame

Configure `tui.Options` com `Manual: true`, `Theme: &theme`, `Width` e `Height`
fixos para executar o shell sem timers nem dependência de TTY real. Isso permite
testar navegação de teclado, redimensionamento, overlays e conteúdo renderizado
frame a frame em `go test -race ./...` 100% offline.
