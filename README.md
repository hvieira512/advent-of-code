# Advent of Code

My [Advent of Code](https://adventofcode.com) solutions, in Go.

| Year | Folder |
|---|---|
| 2019 | [2019](2019) |
| 2020 | [2020](2020) |
| 2022 | [2022](2022) |
| 2023 | [2023](2023) |
| 2024 | [2024](2024) |
| 2025 | [2025](2025) |
| 2026 | [2026](2026) |

Puzzle inputs are not committed, as the AoC author requests.

## `aoc` CLI

Downloads inputs and submits answers through the AoC HTTP interface (Go stdlib only).

```sh
cd aoc && go install .   # installs `aoc` into $GOBIN
aoc login                # copy the adventofcode.com "session" cookie first; saved to ~/.config/aoc/session
```

```sh
aoc get                         # today's puzzle → YEAR/dayN/input.txt + example.txt
aoc -y 2024 -d 3 get            # any year/day (uses YEAR/cmd/dayN when YEAR/cmd exists)
go run . | aoc submit 1         # submits the "Part 1: X" line from your solution
aoc submit 2 12345              # or submit a value directly
```

Year and day are taken from the current directory (e.g. `2026/day5`) when not given. Existing files are never overwritten, so each input is only downloaded once. `example.txt` is the first code block on the puzzle page, which isn't always the example. `AOC_SESSION` overrides the saved session.
