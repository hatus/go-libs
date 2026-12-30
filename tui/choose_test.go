package tui

import (
	"context"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/input"
	"github.com/hatus/go-libs/tui/screentest"
)

func TestChooseLeavesOnClosedScreen(t *testing.T) {
	_, screen := screentest.New(t, 80, 24)
	screen.Fini()
	ignore := func(tcell.Event) (input.Event, bool) { return input.Event{}, false }
	done := make(chan bool, 1)
	go func() {
		_, ok := Choose(context.Background(), screen, Menu{Items: []Item{{Label: "a"}}}, ignore)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Error("ok = true, quero false")
		}
	case <-time.After(time.Second):
		t.Fatal("Choose não voltou em 1 s")
	}
}
