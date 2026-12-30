# sound

Toca arquivos `.wav` com o player do sistema. Sem player ou sem o arquivo, toca o
sino do terminal.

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

- `Beep` e `Warn` são opcionais; sem eles, não há sino nem aviso.
- Um `Player` só pode ser usado por uma goroutine.
- O volume vai de 0 (mudo) a 100, ou `SystemVolume`; fora da faixa é ajustado.
  O `aplay` não ajusta volume.
- O nome do efeito é simples, sem separador de caminho, e o diretório precisa
  vir de fonte confiável: nenhum dos dois é validado.

## Plataformas

macOS usa `afplay`. Linux usa o primeiro encontrado entre `pw-play`, `paplay` e
`aplay`. No Linux, o som só foi testado com processos simulados.
