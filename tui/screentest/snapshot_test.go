package screentest

import (
	"os"
	"runtime"
	"testing"

	"github.com/gdamore/tcell/v3"
)

// spy anota a falha no lugar de reprovar o teste.
type spy struct {
	testing.TB
	failed bool
}

func (s *spy) Errorf(string, ...any) { s.failed = true }
func (s *spy) Fatalf(string, ...any) { s.failed = true; runtime.Goexit() }
func (s *spy) Fatal(...any)          { s.failed = true; runtime.Goexit() }

// fails diz se check reprovou.
func fails(t *testing.T, check func(testing.TB)) bool {
	t.Helper()
	recorder := &spy{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		check(recorder)
	}()
	<-done
	return recorder.failed
}

func TestNewIgnoresTheCallerTerminal(t *testing.T) {
	t.Setenv("LC_ALL", "C")
	_, screen := New(t, 4, 1)
	screen.Put(0, 0, "─", tcell.StyleDefault)
	if got, _, _ := screen.Get(0, 0); got != "─" {
		t.Errorf("célula = %q", got)
	}
	if got := os.Getenv("LC_ALL"); got != "en_US.UTF-8" {
		t.Errorf("LC_ALL = %q", got)
	}
}

func TestTakeStyleLimit(t *testing.T) {
	for styles, want := range map[int]bool{63: false, 64: true} {
		term, screen := New(t, styles, 1)
		for x := range styles {
			screen.Put(x, 0, "a", tcell.StyleDefault.Foreground(tcell.PaletteColor(x+1)))
		}
		screen.Show()
		if got := fails(t, func(tb testing.TB) { Take(tb, term, styles, 1) }); got != want {
			t.Errorf("%d estilos: falhou = %v, quero %v", styles, got, want)
		}
	}
}

func TestAssert(t *testing.T) {
	t.Chdir(t.TempDir())
	term, screen := New(t, 3, 1)
	screen.Put(0, 0, "a", tcell.StyleDefault)
	screen.Show()
	assert := func(name string) bool {
		return fails(t, func(tb testing.TB) { Assert(tb, term, 3, 1, name) })
	}
	for _, value := range []string{"", "0", "true"} {
		t.Setenv("UPDATE_SNAPSHOTS", value)
		if !assert("tela") {
			t.Errorf("UPDATE_SNAPSHOTS=%q regravou a captura", value)
		}
	}
	t.Setenv("UPDATE_SNAPSHOTS", "1")
	for _, name := range []string{"", ".", "..", "a/b", "../fora"} {
		if !assert(name) {
			t.Errorf("nome %q aceito", name)
		}
	}
	if assert("tela") {
		t.Fatal("não gravou")
	}
	t.Setenv("UPDATE_SNAPSHOTS", "")
	if assert("tela") {
		t.Error("a captura gravada não confere")
	}
	screen.Put(0, 0, "b", tcell.StyleDefault)
	screen.Show()
	if !assert("tela") {
		t.Error("tela diferente passou")
	}
}
