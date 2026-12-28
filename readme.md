# Advent of Code

My solutions for [Advent of Code](https://adventofcode.com).

Solutions are organized by year and language:

```
<year>/<lang>/day-XX/
```

For example `2025/go/day-01`. Each year and language has its own readme with
details, e.g. [2025/go](2025/go/readme.md).

> [!NOTE]
> The years 2023, 2024 and 2025 were created before the `aoc` CLI existed and
> were not generated with it, so their code may differ from the current
> templates. 2024 also still uses the old layout without a language directory
> (`2024/day-XX`), and of these only 2025 has a CI workflow.

## Bootstrapping with the `aoc` CLI

The [`aoc`](tools/aoc) CLI generates the placeholder code from templates. All
flags are required. It can be run from anywhere inside the repository.

### Bootstrap a new year

```sh
go run -C tools/aoc . init --year 2026 --lang go
```

This creates `2026/go/readme.md` and the CI workflow
`.github/workflows/2026-go-ci.yml`. Files that already exist are kept.

### Bootstrap a new day

```sh
go run -C tools/aoc . new --year 2026 --day 1 --lang go
```

This creates `2026/go/day-01` with stubs for both parts and empty input files
in `assets/`. Paste the puzzle input and the sample input into them manually.
Existing days are never overwritten.

The tests of a new day fail on purpose until the puzzle is solved and the
expected answers are filled in.

The CI workflow discovers every `day-XX` directory on its own, so there is
nothing to update when adding a day.

### Supported languages

| Language | `--lang` |
| -------- | -------- |
| Go       | `go`     |

Templates live in [tools/aoc/templates](tools/aoc/templates)`/<lang>/{init,new}`.
Paths may contain the placeholders `YEAR` and `DAY`, and files ending in
`.tmpl` are rendered with Go's `text/template` (delimiters `[[` and `]]`). A
new language is added by adding a new template directory.
