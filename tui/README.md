# tui

Peças de tela de um aplicativo de terminal sobre o tcell.

| Pacote | O que faz |
|---|---|
| `tui` | moldura, caixas de diálogo, menu, configurações e rodapé de atalhos |
| `tui/canvas` | escrita de células, com a regra dos glifos largos |
| `tui/input` | eventos do tcell traduzidos em teclas, foco e fim da tela |
| `tui/runloop` | laço de eventos de uma tela numa só goroutine |
| `tui/screentest` | terminal simulado e capturas de tela para testes |

> Ainda sem versão publicada.

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/canvas"
	"github.com/hatus/go-libs/tui/input"
	"github.com/hatus/go-libs/tui/runloop"
)

type session struct{ screen tcell.Screen }

func (s session) Draw() {
	target := canvas.New(s.screen)
	target.Clear()
	target.Text(0, 0, "q sai", tcell.StyleDefault)
}

func (s session) Update()                {}
func (s session) Timeout() time.Duration { return time.Hour }
func (s session) Resize()                { s.screen.Sync() }

func (s session) HandleEvent(event input.Event) bool {
	return event.Kind == input.Quit || event.Kind == input.Interrupt
}

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}
	if err := screen.Init(); err != nil {
		log.Fatal(err)
	}
	defer screen.Fini()

	runloop.Run(context.Background(), screen, session{screen: screen}, input.Translate)
}
```

## Limites

- O módulo não abre o terminal nem captura sinais: isso é do aplicativo.
- Todo texto é de uma coluna por caractere (sem emoji nem CJK).
- `tcell.Screen` e `tcell.Style` fazem parte do contrato.
- O texto desenhado não é filtrado: para conteúdo de fonte externa, abra a tela
  com `tcell.OptSanitizeContent(true)`.

## Plataformas

macOS e Linux.
