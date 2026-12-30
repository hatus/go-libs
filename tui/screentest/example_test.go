package screentest_test

import (
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/screentest"
)

func ExampleAssert() {
	// dentro de um teste
	_ = func(t *testing.T) {
		term, screen := screentest.New(t, 20, 3)
		screen.PutStrStyled(0, 0, "recorde", tcell.StyleDefault)
		screen.Show()
		screentest.Assert(t, term, 20, 3, "recorde") // testdata/recorde.golden
	}
}
