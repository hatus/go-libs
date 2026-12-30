package screentest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3/vt"
)

const stylesMark = "--- estilos\n"

// marks são as letras da legenda: uma por estilo diferente na tela.
const marks = ".abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Env fixa as variáveis que o tcell lê, para a tela não depender do terminal de
// quem roda o teste. New já o chama: só é preciso chamar antes de abrir uma tela
// sem New. Como usa t.Setenv, não serve num teste com t.Parallel.
func Env(t testing.TB) {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	for _, name := range []string{"COLORTERM", "TERM_PROGRAM", "NO_COLOR", "LINES", "COLUMNS"} {
		t.Setenv(name, "")
	}
}

// Take descreve a tela: o texto, o estilo de cada célula como uma letra e a
// legenda das letras, na ordem em que aparecem. Reprova o teste se a tela tem
// mais de 63 estilos.
func Take(t testing.TB, term vt.MockTerm, cols, rows int) string {
	t.Helper()
	_ = term.Drain()
	var text, styles, legend strings.Builder
	seen := map[string]byte{}
	for y := range rows {
		wide := false // a coluna seguinte a um glifo largo fica vazia
		for x := range cols {
			cell := term.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)})
			switch {
			case cell.C != "":
				text.WriteString(cell.C)
			case !wide: // branco nunca pintado: ocupa a coluna como um espaço
				text.WriteString(" ")
			}
			wide = cell.W == 2
			style := fmt.Sprintf("fg=%v bg=%v attr=%v", cell.S.Fg(), cell.S.Bg(), cell.S.Attr())
			mark, ok := seen[style]
			if !ok {
				if len(seen) == len(marks) {
					t.Fatalf("a tela tem mais de %d estilos diferentes", len(marks))
				}
				mark = marks[len(seen)]
				seen[style] = mark
				fmt.Fprintf(&legend, "%c %s\n", mark, style)
			}
			styles.WriteByte(mark)
		}
		text.WriteString("\n")
		styles.WriteString("\n")
	}
	return text.String() + stylesMark + styles.String() + legend.String()
}

// Assert compara a tela com testdata/<name>.golden. Com UPDATE_SNAPSHOTS=1,
// grava a captura em vez de comparar. name é um nome simples, sem separador.
func Assert(t testing.TB, term vt.MockTerm, cols, rows int, name string) {
	t.Helper()
	if name == "" || name == "." || name == ".." || strings.ContainsRune(name, filepath.Separator) {
		t.Fatalf("nome de captura inválido %q", name)
	}
	got := Take(t, term, cols, rows)
	path := filepath.Join("testdata", name+".golden")
	if os.Getenv("UPDATE_SNAPSHOTS") == "1" {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // caminho fixo do teste
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("tela diferente de %s:\n%s", path, got)
	}
}
