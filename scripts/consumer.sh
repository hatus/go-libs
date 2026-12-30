#!/usr/bin/env bash
# Compila, fora do repositório, um módulo que importa todos os pacotes de um
# módulo daqui, e confere que ele não arrasta dependências alheias.
#
#   scripts/consumer.sh <módulo>            usa o código deste checkout
#   scripts/consumer.sh <módulo> <versão>   baixa a versão publicada
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly root
readonly module="${1:?uso: consumer.sh <módulo> [versão]}"
readonly version="${2:-}"
readonly path="github.com/hatus/go-libs/$module"
export GOWORK=off

case "$module" in
  sound) forbidden='gdamore|go\.yaml\.in' ;;
  config) forbidden='gdamore' ;;
  tui) forbidden='go\.yaml\.in' ;;
  *) echo "módulo desconhecido: $module" >&2; exit 2 ;;
esac

work="$(mktemp -d)"
readonly work
trap 'rm -rf "$work"' EXIT

packages="$(cd "$root/$module" && go list ./...)"

cd "$work"
go mod init example.test/consumer 2>/dev/null
{
  echo "package main"
  echo
  for package in $packages; do echo "import _ \"$package\""; done
  echo
  echo "func main() {}"
} >main.go

if [[ -z "$version" ]]; then
  go mod edit -require="$path@v0.0.0" -replace="$path=$root/$module"
else
  go get "$path@$version"
fi
go mod tidy
go build ./...

deps="$(go list -m all)"
if grep -E "$forbidden|github\.com/hatus/" <<<"$deps" | grep -v "^$path "; then
  echo "falha   $module arrasta dependência que não é dele" >&2
  exit 1
fi
echo "ok      consumidor de $module"
