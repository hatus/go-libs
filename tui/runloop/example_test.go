package runloop_test

import (
	"context"
	"log"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/input"
	"github.com/hatus/go-libs/tui/runloop"
)

type session struct{ screen tcell.Screen }

func (s session) Draw()                  { s.screen.Clear() }
func (s session) Update()                {}
func (s session) Timeout() time.Duration { return time.Hour }
func (s session) Resize()                {}

func (s session) HandleEvent(event input.Event) bool {
	return event.Kind == input.Quit || event.Kind == input.Interrupt
}

func ExampleRun() {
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

	runloop.Run(context.Background(), screen, session{screen: screen}, input.Translate)
}
