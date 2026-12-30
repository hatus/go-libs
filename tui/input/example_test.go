package input_test

import (
	"fmt"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/input"
)

func ExampleTranslate() {
	event, ok := input.Translate(tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone))
	fmt.Println(ok, event.Kind == input.Quit)
	// Output: true true
}
