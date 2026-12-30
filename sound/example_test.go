package sound_test

import (
	"fmt"
	"os"
	"time"

	"github.com/hatus/go-libs/sound"
)

func Example() {
	player := sound.New(sound.Options{
		Dir:            "sons",
		Volume:         80,
		FailureMessage: "não foi possível tocar o som",
		Beep:           func() { fmt.Print("\a") },
		Warn:           func(message string) { fmt.Fprintln(os.Stderr, message) },
	})
	defer player.Finish(time.Second)

	player.Play("alarme") // toca sons/alarme.wav
}
