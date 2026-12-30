#!/usr/bin/env bash
# Gates de cada módulo e fronteiras entre eles. A CI chama este mesmo script.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
readonly root
export GOWORK=off

readonly modules="sound config tui"

# dependências diretas permitidas de cada módulo
allowed_deps() {
  case "$1" in
    sound) ;;
    config) echo "go.yaml.in/yaml/v3" ;;
    tui) echo "github.com/gdamore/tcell/v3" ;;
  esac
}

fail=0

report() {
  echo "falha   $1" >&2
  fail=1
}

# nenhum módulo importa outro, nem em teste, nem por dependência transitiva
check_boundaries() {
  local module="$1" deps direct dep
  deps="$(go list -deps -test -f '{{.ImportPath}}' ./...)" || return 1
  if grep '^github\.com/hatus/' <<<"$deps" |
    grep -Ev "^github\.com/hatus/go-libs/$module(_test)?([/. ]|$)"; then
    echo "$module importa código de fora do próprio módulo" >&2
    return 1
  fi
  direct="$(go list -m -f '{{if not (or .Indirect .Main)}}{{.Path}}{{end}}' all)" || return 1
  for dep in $direct; do
    [[ " $(allowed_deps "$module") " == *" $dep "* ]] || {
      echo "dependência direta não permitida em $module: $dep" >&2
      return 1
    }
  done
}

check_module() {
  cd "$root/$1"
  go mod tidy -diff || return 1
  go vet ./... || return 1
  golangci-lint run || return 1
  go test -race ./... || return 1
  go build ./... || return 1
  check_boundaries "$1" || return 1
}

command -v golangci-lint >/dev/null || { echo "falha   golangci-lint ausente" >&2; exit 1; }
[[ ! -e "$root/go.mod" ]] || report "a raiz não pode ter go.mod"

# módulo novo precisa entrar na lista acima
while read -r found <&3; do
  path="${found#./}"
  path="${path%/go.mod}"
  [[ " $modules go.mod " == *" $path "* ]] || report "módulo fora da lista: $path"
done 3< <(cd "$root" && find . -name go.mod)

for module in $modules; do
  if [[ ! -f "$root/$module/go.mod" ]]; then
    report "módulo ausente: $module"
  elif (check_module "$module"); then
    echo "ok      $module"
  else
    report "$module"
  fi
done

exit "$fail"
