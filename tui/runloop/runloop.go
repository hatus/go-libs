// Package runloop é o laço de eventos de uma tela: uma só goroutine desenha,
// espera, trata os eventos e anda o relógio.
package runloop

import (
	"context"
	"time"

	"github.com/gdamore/tcell/v3"

	"github.com/hatus/go-libs/tui/input"
)

// Session é o que o laço precisa de uma tela em andamento.
type Session interface {
	// Draw desenha o quadro inteiro. O laço o mostra na tela depois.
	Draw()
	// Update anda o relógio. É chamado depois de um lote de eventos ou do fim do
	// prazo.
	Update()
	// Timeout é quanto falta para o Update ter o que fazer.
	Timeout() time.Duration
	// Resize avisa que a tela mudou de tamanho.
	Resize()
	// HandleEvent devolve true para sair. No [input.EOF] o laço sai de qualquer
	// jeito.
	HandleEvent(input.Event) (quit bool)
}

// Run roda o laço da tela numa só goroutine: desenha, espera um evento, o prazo
// do relógio ou o cancelamento, trata tudo o que já chegou, anda o relógio e
// desenha de novo. translate diz que evento é o do tcell. Devolve true se
// a tela fechou (EOF).
//
// Com o canal de eventos fechado (depois de screen.Fini), a sessão recebe
// [input.EOF] e o laço sai, mesmo que translate ignore o fim.
func Run(ctx context.Context, screen tcell.Screen, session Session, translate func(tcell.Event) (input.Event, bool)) (gone bool) {
	run := runner{screen: screen, session: session, translate: translate}
	run.draw()
	timer := time.NewTimer(session.Timeout())
	defer timer.Stop()
	events := screen.EventQ()
	for {
		select {
		case <-ctx.Done():
			return false
		case event, open := <-events:
			if !open {
				run.end()
				return true
			}
			if quit, closed := run.handleQueued(ctx, event, events); quit {
				return closed
			}
		case <-timer.C:
		}
		session.Update()
		run.draw()
		timer.Reset(session.Timeout())
	}
}

// runner junta o que o laço precisa para desenhar e tratar eventos.
type runner struct {
	screen    tcell.Screen
	session   Session
	translate func(tcell.Event) (input.Event, bool)
}

func (r runner) draw() {
	r.session.Draw()
	r.screen.Show()
}

// handle passa um evento à sessão; quit para sair, e closed se foi porque a tela
// fechou.
func (r runner) handle(event tcell.Event) (quit, closed bool) {
	if _, ok := event.(*tcell.EventResize); ok {
		r.screen.Sync()
		r.session.Resize()
		return false, false
	}
	translated, ok := r.translate(event)
	if !ok {
		return false, false
	}
	closed = translated.Kind == input.EOF
	// com a tela fechada o canal não para de entregar nil: sai sempre
	quit = r.session.HandleEvent(translated) || closed
	return quit, closed
}

// end avisa a sessão de que o canal de eventos fechou.
func (r runner) end() {
	r.session.HandleEvent(input.Event{Kind: input.EOF})
}

// handleQueued trata first e tudo o que já chegou depois dele, até um pedir para
// sair, o canal fechar ou ctx ser cancelado.
func (r runner) handleQueued(
	ctx context.Context, first tcell.Event, events <-chan tcell.Event,
) (quit, closed bool) {
	for event := first; ; {
		if quit, closed := r.handle(event); quit {
			return true, closed
		}
		if ctx.Err() != nil {
			return true, false
		}
		select {
		case next, open := <-events:
			if !open {
				r.end()
				return true, true
			}
			event = next
		default:
			return false, false
		}
	}
}
