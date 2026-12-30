package xdg_test

import (
	"fmt"
	"os"

	"github.com/hatus/go-libs/config/xdg"
)

func ExampleConfigDir() {
	dir, err := xdg.ConfigDir("meu-app") // ~/.config/meu-app
	if err != nil {
		// sem diretório: não junte nomes de arquivo a um caminho vazio
		fmt.Fprintln(os.Stderr, err)
		return
	}
	fmt.Println(dir)
}
