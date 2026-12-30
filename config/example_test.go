package config_test

import (
	"fmt"
	"os"

	"github.com/hatus/go-libs/config"
)

func Example() {
	schema := []config.Field{{Key: "speed.start", Kind: config.Int, Default: 5, Min: 1, Max: 10}}

	// lê meu-app/common.yaml e depois meu-app/app.yaml
	values, warnings := config.Load("meu-app", []string{"common", "app"}, schema)
	for _, warning := range warnings {
		fmt.Fprintln(os.Stderr, warning)
	}
	fmt.Println(values.Int("speed.start"))
	// Output: 5
}
