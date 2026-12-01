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
just new                                # scaffold today's day with empty input.txt and example.txt
$EDITOR 2026/day01/example.txt          # paste the puzzle's example, and your input into input.txt
just watch                              # re-run its tests and the example on every save
```

Every recipe takes a day, defaulting to today (puzzles unlock at midnight EST), then a part: `1`, `2` or `all` (the default).
`just run 3 2` solves day 3 part 2. Another year: `just year=2023 run 4`, or `AOC_YEAR=2023`.

| Recipe | Does |
| ------ | ---- |
| `just new [day]` | Copy `<year>/_template` into `<year>/dayNN`, with empty `input.txt` and `example.txt` to paste into |
| `just next` | Scaffold the day after the year's last one |
| `just run [day] [part]` | Solve against the day's `input.txt` |
| `just example [day] [part]` | Solve against the day's `example.txt` |
| `just test [day] [part]` | Check against `example.txt`; a part skips until it and the answer are filled in |
| `just watch [day] [part]` | Test and run the example on every save |
| `just do <recipe> [day] [part]` | Any recipe of the year's own justfile, e.g. `just do bench 3 2`, `just do debug 3 1` |
| `just rm <day>` | Delete a day you started but won't finish; asks first (`just --yes rm 3` skips the prompt) |
| `just rm-year <year>` | Delete a year and drop it from `devenv.yaml`; asks first |

## Adding a year

```sh
just init go 2027       # copies templates/go to 2027/, imports it into devenv.yaml and scaffolds day 1 (today in December)
direnv reload
```

A year is self-describing: `devenv.nix` brings its toolchain, `justfile` implements `run`, `example`, `test` and `watch` for a zero-padded day and a part,
and `_template/` holds the files of a new day, with `@YEAR@` and `@DAY@` substituted.
Inside a year's directory, `just new <day>` and `just next` work too; they pass through to the root justfile.
A new language is a new directory under [`templates/`](templates); tweak a year's own copy to change only that year.

## Layout

```
devenv.nix, devenv.yaml   shared tools; devenv.yaml imports each year's devenv.nix
justfile                  init, new; run/example/test/watch dispatch to <year>/justfile
templates/<lang>/         year skeletons (go, deno)
internal/aoc/             Go helpers: Check, Bench, Ints, Lines, Grid
<year>/dayNN/             one day; input.txt and example.txt are pasted in, never committed
```

Inputs and examples stay out of git because [Advent of Code asks](https://adventofcode.com/about#faq_copying) that puzzle content is not shared.
