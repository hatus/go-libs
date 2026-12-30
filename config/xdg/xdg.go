// Package xdg resolve os diretórios de um aplicativo segundo o XDG, no macOS e
// no Linux.
//
// O parâmetro app é o nome do diretório do aplicativo. O resultado é sempre um
// caminho absoluto: uma variável XDG vazia ou relativa é ignorada, e sem base
// absoluta a função devolve erro.
package xdg

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigDir é $XDG_CONFIG_HOME/app, senão $HOME/.config/app.
func ConfigDir(app string) (string, error) {
	return appDir("XDG_CONFIG_HOME", ".config", app)
}

// DataDir é $XDG_DATA_HOME/app, senão $HOME/.local/share/app.
func DataDir(app string) (string, error) {
	return appDir("XDG_DATA_HOME", filepath.Join(".local", "share"), app)
}

// appDir usa a variável, se for absoluta; senão, o caminho padrão dentro de
// $HOME, se $HOME for absoluto.
func appDir(variable, fallback, app string) (string, error) {
	if base := os.Getenv(variable); filepath.IsAbs(base) {
		return filepath.Join(base, app), nil
	}
	home := os.Getenv("HOME")
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("sem diretório: %s e HOME não têm caminho absoluto", variable)
	}
	return filepath.Join(home, fallback, app), nil
}
