package tui_test

import (
	"context"
	"log"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui"
	"github.com/hatus/go-libs/tui/input"
)

func ExampleChoose() {
	screen, err := tcell.NewScreen()
	if err != nil {
		log.Print(err)
		return
	}
	if err := screen.Init(); err != nil {
		log.Print(err)
		return
	}
	defer screen.Fini()

	menu := tui.Menu{Title: "Ferramentas", Verb: "abre", Items: []tui.Item{{Label: "relógio", Detail: "mostra as horas"}}}
	if index, ok := tui.Choose(context.Background(), screen, menu, input.Translate); ok {
		log.Print(menu.Items[index].Label)
	}
}
