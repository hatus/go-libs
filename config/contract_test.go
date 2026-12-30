package config_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hatus/go-libs/config"
)

var contractSchema = []config.Field{
	{Key: "n", Kind: config.Int, Default: 1, Min: 0, Max: 9},
	{Key: "g.x", Kind: config.Bool, Default: false},
}

func TestInvalidNamesAreRefused(t *testing.T) {
	for _, name := range []string{"", ".", "..", "a/b", "../x", "x/", "/"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "conf")
			// o arquivo que o nome alcançaria, se fosse aceito
			reached := filepath.Clean(dir) + "/" + name + ".yaml"
			if err := os.MkdirAll(filepath.Join(dir, "a"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(reached), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(reached, []byte("n: 7\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			values, warnings := config.Load(dir, []string{name}, contractSchema)
			if values.Int("n") != 1 || len(warnings) != 1 {
				t.Errorf("Load(%q) = %v, %q; quero o padrão e um aviso", name, values, warnings)
			}
			for _, changes := range []config.Values{{"n": 2}, {}, nil} {
				if err := config.Save(dir, name, contractSchema, changes); err == nil {
					t.Errorf("Save(%q, %v) sem erro", name, changes)
				}
			}
			if data, err := os.ReadFile(reached); err != nil || string(data) != "n: 7\n" {
				t.Errorf("Save(%q) mexeu no arquivo: %q, %v", name, data, err)
			}
		})
	}
}

func TestEmptyDirIgnoresNames(t *testing.T) {
	if _, warnings := config.Load("", []string{"", "a/b"}, contractSchema); warnings != nil {
		t.Errorf("avisos = %q, quero nenhum", warnings)
	}
}

func TestWarningCitesValueInEffect(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"first": "n: 5\ng:\n  x: true\n", "second": "n: 99\ng: 1\n"} {
		if err := os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	values, warnings := config.Load(dir, []string{"first", "second"}, contractSchema)
	second := filepath.Join(dir, "second.yaml")
	want := []string{
		second + ": 'g' deveria ser um mapa, ignorado",
		second + ": valor inválido em 'n' (99), continua valendo 5",
	}
	if values.Int("n") != 5 || !values.Bool("g.x") || !slices.Equal(warnings, want) {
		t.Errorf("Load = %v, %q; quero %q", values, warnings, want)
	}
}
