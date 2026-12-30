# config

Configuração em YAML por schema: padrões, depois os arquivos pedidos, em ordem.
Ao gravar, muda só as chaves pedidas e preserva os comentários. O subpacote
`xdg` resolve os diretórios do usuário.

> Ainda sem versão publicada.

```go
package main

import (
	"fmt"
	"os"

	"github.com/hatus/go-libs/config"
	"github.com/hatus/go-libs/config/xdg"
)

func main() {
	schema := []config.Field{{Key: "speed.start", Kind: config.Int, Default: 5, Min: 1, Max: 10}}
	dir, err := xdg.ConfigDir("meu-app") // ~/.config/meu-app
	if err != nil {
		// sem diretório, Load fica nos padrões e Save devolve erro
		fmt.Fprintln(os.Stderr, err)
	}

	values, warnings := config.Load(dir, []string{"app"}, schema)
	for _, warning := range warnings {
		fmt.Fprintln(os.Stderr, warning)
	}

	changes := config.Values{"speed.start": values.Int("speed.start")}
	if err := config.Save(dir, "app", schema, changes); err != nil {
		fmt.Fprintln(os.Stderr, config.SaveReason(err))
	}
}
```

## Limites

- O schema vem de quem chama; chave desconhecida é ignorada com aviso.
- O nome do arquivo é simples: vazio, `.`, `..` e nomes com separador são
  recusados.
- Gravações simultâneas não são coordenadas: vale a última.
- Links simbólicos são seguidos; o diretório precisa vir de fonte confiável.
- `Values` entra em panic com uma chave fora do schema.

## Plataformas

macOS e Linux. `XDG_CONFIG_HOME` e `XDG_DATA_HOME` valem nos dois, se forem
caminhos absolutos; senão vale `$HOME`. Sem nenhum dos dois absoluto, `ConfigDir`
e `DataDir` devolvem erro.
