# sound

Toca arquivos `.wav` com o player do sistema. Sem player ou sem o arquivo, toca o
sino do terminal.

> Ainda sem versão publicada.

```go
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/hatus/go-libs/sound"
)

func main() {
	player := sound.New(sound.Options{
		Dir:            "sons",
		Volume:         sound.SystemVolume,
		FailureMessage: "não foi possível tocar o som",
		Beep:           func() { fmt.Print("\a") },
		Warn:           func(message string) { fmt.Fprintln(os.Stderr, message) },
	})
	defer player.Finish(time.Second)

	player.Play("alarme") // toca sons/alarme.wav
}
```

## Limites

- `Beep` e `Warn` são obrigatórios.
- Um `Player` só pode ser usado por uma goroutine.
- O volume vai de 0 (mudo) a 100, ou `SystemVolume`; `aplay` não ajusta volume.

## Plataformas

macOS usa `afplay`. Linux usa o primeiro encontrado entre `pw-play`, `paplay` e
`aplay`.
