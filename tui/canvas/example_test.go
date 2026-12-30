package canvas_test

import (
	"log"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/canvas"
)

func ExampleCanvas() {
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

	target := canvas.New(screen)
	target.Clear()
	target.Text(0, 0, "recorde", tcell.StyleDefault)
	target.Wide(8, 0, "👑", tcell.StyleDefault)
	screen.Show()
}
