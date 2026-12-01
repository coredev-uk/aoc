# Advent of Code. Days default to today (AoC unlocks at midnight EST, UTC-5);
# pick another year with `just year=2023 run 4` or AOC_YEAR=2023.

set shell := ["bash", "-euo", "pipefail", "-c"]

year := env("AOC_YEAR", `date -u -d '-5 hours' +%Y`)
today := `date -u -d '-5 hours' +%-d`

_default:
    @just --list --unsorted

# Start a year from templates/<lang> and add it to the dev shell
init lang yr=year:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -d templates/{{ lang }} ]; then
      echo "no template '{{ lang }}'; available: $(ls templates | tr '\n' ' ')" >&2; exit 1
    fi
    if [ -e {{ yr }} ]; then echo "{{ yr }} already exists" >&2; exit 1; fi
    cp -r templates/{{ lang }} {{ yr }}
    grep -qx '  - ./{{ yr }}' devenv.yaml || printf '  - ./%s\n' {{ yr }} >> devenv.yaml
    echo "created {{ yr }} ({{ lang }}); reload the shell: direnv reload"

# Scaffold a day from <year>/_template, with an empty input.txt to paste into
new day=today:
    #!/usr/bin/env bash
    set -euo pipefail
    num=$((10#{{ day }})); tpl={{ year }}/_template; dir={{ year }}/day$(printf %02d "$num")
    if [ ! -d "$tpl" ]; then echo "$tpl missing; start the year: just init <lang> {{ year }}" >&2; exit 1; fi
    mkdir -p "$dir"
    for src in "$tpl"/*; do
      dst=$dir/$(basename "$src")
      [ -e "$dst" ] || sed -e 's/@YEAR@/{{ year }}/g' -e "s/@DAY@/$num/g" "$src" > "$dst"
    done
    touch "$dir/input.txt"
    echo "scaffolded $dir; paste your input into $dir/input.txt"

# Run a day's solution against its input.txt; part is 1, 2 or all
run day=today part="all" *args: (_part part) (do "run" day part args)

# Test a day's parts against their examples
test day=today part="all": (_part part) (do "test" day part)

# Re-run a day's tests and solution on save
watch day=today part="all": (_part part) (do "watch" day part)

# Run any recipe from <year>/justfile with a zero-padded day, e.g. `just do bench 3 2`
do recipe day=today *args:
    @just -f {{ year }}/justfile {{ recipe }} {{ replace_regex(day, '^0*(\d)$', '0$1') }} {{ args }}

# Lint and test every year listed in devenv.yaml (what CI runs)
check:
    for y in $(sed -n 's|^  - \./||p' devenv.yaml); do echo "── $y"; just -f "$y/justfile" check; done

_part part:
    @{{ if part =~ '^(1|2|all)$' { "true" } else { error("part must be 1, 2 or all, not '" + part + "'") } }}
