package tui_test

import (
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui"
)

func TestStylesAreFunctions(t *testing.T) {
	palette := func(n int) tcell.Style { return tcell.StyleDefault.Foreground(tcell.PaletteColor(n)) }
	cases := map[string]struct {
		style func() tcell.Style
		want  tcell.Style
	}{
		"Border":   {tui.Border, palette(245)},
		"Title":    {tui.Title, palette(220).Bold(true)},
		"Dim":      {tui.Dim, palette(244)},
		"Selected": {tui.Selected, palette(0).Background(tcell.PaletteColor(114)).Bold(true)},
	}
	for name, test := range cases {
		if got := test.style(); got != test.want {
			t.Errorf("%s() = %v, quero %v", name, got, test.want)
		}
	}
}
