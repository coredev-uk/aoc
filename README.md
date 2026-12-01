<img src="assets/logo.svg" alt="" width="100" align="left">

### Advent of Code

[![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)](go.mod)
[![Deno](https://img.shields.io/badge/deno-2-000000?logo=deno&logoColor=white)](templates/deno)
[![Built with devenv](https://img.shields.io/endpoint?url=https://devenv.sh/devenv-badge.json)](https://devenv.sh)

My [Advent of Code](https://adventofcode.com) solutions, one language per year, in a dev shell that sets up each year from a template.

[Years](#years) •
[Getting started](#getting-started) •
[Adding a year](#adding-a-year) •
[Layout](#layout)

<br clear="left">

## Years

| Year | Language | Days |
| ---- | -------- | ---- |
| [2026](2026) | Go | in progress |
| [2023](2023) | TypeScript (Deno) | 1–4 |
| [2022](2022) | TypeScript (Deno) | 3 |

## Getting started

Needs [Nix](https://nixos.org) and [devenv](https://devenv.sh); [direnv](https://direnv.net) loads the shell on `cd`.

```sh
direnv allow                            # or: devenv shell
echo 'AOC_SESSION=<cookie>' >> .env     # the "session" cookie from adventofcode.com
just new                                # scaffold today's day and download its input
just watch                              # re-run its tests and solution on every save
```

Every recipe takes a day and defaults to today (puzzles unlock at midnight EST).
Another year: `just year=2023 run 4`, or `AOC_YEAR=2023` in `.env`.

| Recipe | Does |
| ------ | ---- |
| `just new [day]` | Copy `<year>/_template` into `<year>/dayNN` and fetch the input |
| `just fetch [day]` | Download `input.txt`; refuses before the puzzle unlocks |
| `just run [day] [args]` | Solve both parts against `input.txt` (Go: `-part 2`, `-input example.txt`) |
| `just test [day]` | Check the parts against the examples pasted into the day's tests |
| `just watch [day]` | Test and run on every save |
| `just do <recipe> [day]` | Any recipe of the year's own justfile, e.g. `just do bench 3`, `just do debug 3` |

## Adding a year

```sh
just init go 2027       # copies templates/go to 2027/ and imports it into devenv.yaml
direnv reload
```

A year is self-describing: `devenv.nix` brings its toolchain, `justfile` implements `run`, `test` and `watch` for a zero-padded day,
and `_template/` holds the files of a new day, with `@YEAR@` and `@DAY@` substituted.
A new language is a new directory under [`templates/`](templates); tweak a year's own copy to change only that year.

## Layout

```
devenv.nix, devenv.yaml   shared tools; devenv.yaml imports each year's devenv.nix
justfile                  init, new, fetch; run/test/watch dispatch to <year>/justfile
templates/<lang>/         year skeletons (go, deno)
internal/aoc/             Go helpers: Run, Check, Bench, Ints, Lines, Grid
<year>/dayNN/             one day; input.txt is downloaded, never committed
```

Inputs stay out of git because [Advent of Code asks](https://adventofcode.com/about#faq_copying) that they are not shared.
