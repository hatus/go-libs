# go-libs

Bibliotecas Go para aplicativos de terminal no macOS e no Linux, um módulo por
pasta.

> **Ainda não há versão publicada.** Só versões com tag terão suporte: não
> dependa de um commit sem tag, porque os contratos ainda vão mudar antes da primeira release de cada módulo.

## Módulos

| Módulo | O que faz | Dependências |
|---|---|---|
| [`sound`](sound) | toca `.wav` com o player do sistema, com o sino como reserva | só a biblioteca padrão |
| [`config`](config) | config YAML por schema, preservando comentários, e diretórios XDG | yaml |
| [`tui`](tui) | desenho, teclado, laço de eventos, diálogos e terminal de teste | tcell |

Nenhum módulo depende de outro. Quem usa só `sound` não leva tcell nem yaml.

## Instalação e suporte

Requer Go 1.26 ou mais novo. Depois da primeira release:

```bash
go get github.com/hatus/go-libs/<módulo>@latest
```

Têm suporte a última versão minor de cada módulo, no macOS e no Linux, sem prazo
de resposta prometido. Falhas de segurança: veja [SECURITY.md](SECURITY.md).

Os pacotes nasceram no [`cli-kit`](https://github.com/hatus/cli-kit), cujo
histórico está aqui.

## Contribuir

Veja [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[MIT](LICENSE).
