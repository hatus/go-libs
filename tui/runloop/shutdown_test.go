package runloop

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/input"
	"github.com/hatus/go-libs/tui/screentest"
)

// runFor roda o laço e falha se ele não voltar em um segundo.
func runFor(
	t *testing.T, ctx context.Context, screen tcell.Screen, session Session,
	translate func(tcell.Event) (input.Event, bool),
) (gone bool) {
	t.Helper()
	done := make(chan bool, 1)
	go func() { done <- Run(ctx, screen, session, translate) }()
	select {
	case gone = <-done:
		return gone
	case <-time.After(time.Second):
		t.Fatal("Run não voltou em 1 s")
		return false
	}
}

func TestRunLeavesOnClosedScreen(t *testing.T) {
	ignore := func(tcell.Event) (input.Event, bool) { return input.Event{}, false }
	for name, queued := range map[string]int{"fila vazia": 0, "com eventos na fila": 3} {
		t.Run(name, func(t *testing.T) {
			_, screen := screentest.New(t, 80, 24)
			session := &fakeSession{timeout: time.Millisecond}
			session.onUpdate = func() {
				session.onUpdate = func() {}
				for range queued {
					screen.EventQ() <- tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone)
				}
				screen.Fini()
			}
			if !runFor(t, context.Background(), screen, session, ignore) {
				t.Error("gone = false, quero true")
			}
			if last := session.calls[len(session.calls)-1]; last != "eof" {
				t.Errorf("chamadas = %q, quero eof no fim", session.calls)
			}
		})
	}
}

func TestRunStopsOnCancelWithFullQueue(t *testing.T) {
	_, screen := screentest.New(t, 80, 24)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	handled := 0
	// cada evento tratado repõe um na fila, que nunca esvazia
	translate := func(event tcell.Event) (input.Event, bool) {
		select {
		case screen.EventQ() <- tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone):
		default:
		}
		if handled++; handled == 100 {
			cancel()
		}
		return input.Translate(event)
	}
	screen.EventQ() <- tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone)
	session := &fakeSession{timeout: time.Hour, onUpdate: func() {}}
	if runFor(t, ctx, screen, session, translate) {
		t.Error("gone = true, quero false")
	}
	if slices.Contains(session.calls, "eof") {
		t.Error("cancelamento não é EOF")
	}
}
