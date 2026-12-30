# Contribuindo

Abra uma issue antes de propor um pacote ou uma quebra de API.

## Quando o código entra

1. **Pacote compartilhado:** quando há um segundo consumidor real, ou o isolamento
   vale por si, sem regra de produto.
2. **Módulo novo:** com consumidor real, responsabilidade coesa e benefício
   demonstrado de versão, dependência ou risco, registrado num texto curto com
   nome, limites e consumidores.
3. **Pacote novo** entra num módulo existente quando muda junto com ele.
4. **Nome:** substantivo curto da responsabilidade. Nada de `kit`, `lib`,
   `module`, `core`, `common`, `utils` ou nomes da biblioteca padrão.
5. **Um módulo não depende de outro**, nem em teste.
6. Nada de módulo vazio nem API sem consumidor.
7. Módulo sem consumidor conhecido é depreciado, não apagado.

## Validação

```bash
bash scripts/check.sh
bash scripts/consumer.sh <módulo>
shellcheck scripts/*.sh
```

## Commits e PRs

Um módulo por PR, com Conventional Commits em português; o título do PR vira o
commit.

- `feat(<módulo>):` acrescenta algo ao contrato do módulo (sobe a minor);
- `fix(<módulo>):` corrige um comportamento visível (sobe a patch);
- `feat(<módulo>)!:` quebra a API (em 0.x, sobe a minor);
- `refactor`, `ci`, `docs`, `build`, `test` e `chore` não geram release.

Cada módulo terá versão, tag (`<módulo>/vX.Y.Z`) e changelog próprios, gerados
pela automação. Não crie tags à mão.
