package xdg_test

import (
	"os"
	"testing"

	"github.com/hatus/go-libs/config/xdg"
)

func TestDirsAreAlwaysAbsolute(t *testing.T) {
	type env struct {
		value string
		isSet bool
	}
	variables := []env{{"/custom", true}, {"relativo", true}, {"", true}, {"", false}}
	homes := []env{{"/home/ana", true}, {"ana", true}, {"", false}}
	dirs := []struct {
		variable, fallback string
		dir                func(app string) (string, error)
	}{
		{"XDG_CONFIG_HOME", "/.config", xdg.ConfigDir},
		{"XDG_DATA_HOME", "/.local/share", xdg.DataDir},
	}
	set := func(t *testing.T, name string, e env) {
		t.Setenv(name, e.value) // registra a restauração
		if !e.isSet {
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, d := range dirs {
		for _, variable := range variables {
			for _, home := range homes {
				t.Run(d.variable+"="+variable.value+" HOME="+home.value, func(t *testing.T) {
					set(t, d.variable, variable)
					set(t, "HOME", home)
					want := ""
					switch {
					case variable.value == "/custom":
						want = "/custom/app"
					case home.value == "/home/ana":
						want = "/home/ana" + d.fallback + "/app"
					}
					got, err := d.dir("app")
					if got != want || (err != nil) != (want == "") {
						t.Errorf("diretório = %q, %v; quero %q", got, err, want)
					}
				})
			}
		}
	}
}
