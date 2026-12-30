package xdg_test

import (
	"testing"

	"github.com/hatus/go-libs/config/xdg"
)

func TestDirs(t *testing.T) {
	tests := []struct {
		name     string
		dir      func(app string) (string, error)
		variable string
		value    string
		want     string
	}{
		{"config com variável", xdg.ConfigDir, "XDG_CONFIG_HOME", "/custom", "/custom/app"},
		{"config sem variável", xdg.ConfigDir, "XDG_CONFIG_HOME", "", "/home/ana/.config/app"},
		{"dados com variável", xdg.DataDir, "XDG_DATA_HOME", "/custom", "/custom/app"},
		{"dados sem variável", xdg.DataDir, "XDG_DATA_HOME", "", "/home/ana/.local/share/app"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HOME", "/home/ana")
			t.Setenv(test.variable, test.value)
			got, err := test.dir("app")
			if err != nil || got != test.want {
				t.Errorf("diretório = %q, %v; quero %q", got, err, test.want)
			}
		})
	}
}
