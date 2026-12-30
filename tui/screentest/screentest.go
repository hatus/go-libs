// Package screentest abre uma tela do tcell sobre um terminal simulado e compara
// o que foi desenhado com capturas guardadas em testdata, para os testes.
package screentest

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// New devolve o terminal simulado e a tela já iniciada, fechada no fim do teste.
// Chama Env antes de abrir a tela.
func New(t testing.TB, cols, rows int) (vt.MockTerm, tcell.Screen) {
	t.Helper()
	Env(t)
	term := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(cols), Y: vt.Row(rows)})
	screen, err := tcell.NewTerminfoScreenFromTty(term)
	if err != nil {
		t.Fatal(err)
	}
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	return term, screen
}
