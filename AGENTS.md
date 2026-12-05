# Enlight repository guide

Enlight is a Go port of Stockfish for shogi (Japanese chess). It uses a Go port of the Osaka Shogi Library (OSL) for board state, move generation, and evaluation.

## Build and test

Use Go 1.27 on a 64-bit target. Use the module path `github.com/daigo/enlight/v2` for internal imports, for example `github.com/daigo/enlight/v2/osl`. The checkout can live outside `GOPATH`.

Run Make targets from the repository root. CI runs `make get`, `make build`, and `make fullcoverage.html` in order. The workflow summary shows statement coverage and provides the HTML report under Artifacts as `coverage-report`. A separate CI job reports lint findings on lines changed by a pull request or push to `master`.

| Command | Purpose |
| --- | --- |
| `make get` | Installs the Ginkgo v2 CLI. The Makefile adds the Go binary directory to its own `PATH`. |
| `make build` | Builds and installs `cmd/enlight` with the build time and Git commit hash. |
| `make test` | Runs Ginkgo recursively with randomized suites and specs, coverage, traces, and race detection. It disables vet and fails on pending specs. |
| `make bench` | Runs the test suite, then runs Go benchmarks with `-benchtime=3s`. |
| `make lint` | Runs golangci-lint, prints its findings, and writes them to `lint.log`. |
| `make fullcoverage.html` | Runs the tests once and uses their combined `coverage.out` profile to generate the HTML report and print coverage by function. |
| `make clean` | Runs Go cleanup and removes coverage files, logs, and editor test binaries. |

Before you run `make lint`, install the [golangci-lint v2.15.0 binary](https://github.com/golangci/golangci-lint/releases/tag/v2.15.0) for your platform in a directory on your `PATH`.

For a single Go test, run `go test -vet=off -run '^TestUsiMove$' ./osl/usi`. For a Ginkgo spec, use its description with `--focus`. From the root, run `go run github.com/onsi/ginkgo/v2/ginkgo --focus='build a NumEffectState from a USI line' ./osl/usi`. Use `make test` for the full CI test run.

For benchmarks that call `test.RunEach`, set `ENLIGHT_DATA_DIR` to the directory that contains the external CSA game records. If the variable is empty or unset, benchmarks search `$GOPATH/src/gitlab.com/daigo/data/FILES`. These benchmarks skip when the selected directory is missing or contains no `.csa` files.

## Code layout and conventions

| Area | Where to work |
| --- | --- |
| Stockfish port | The root `enlight` package contains score and move helpers in `types.go` and `move.go`. Follow the original function names, such as `Make_score` and `Value_mate_in`. Preserve the C++ reference comments and license headers. |
| Board state and moves | `osl/osl_types.go` defines pieces, players, squares, and moves. Add operations on these types as methods. Start in `osl/osl_position.go` for board state and attack counts, or `osl/osl_movegen.go` for move generation. |
| Shogi rules | `osl/osl_legality.go` handles legal moves, checkmate, and illegal pawn-drop mate. `osl/osl_position_history.go` handles repetition and perpetual check. `osl/osl_handicap.go` defines handicap starting positions. |
| Notation and records | `osl/usi` uses `osl/psn` for move coordinates. `osl/csa` reads and writes CSA game records. See `osl/kanji` for Japanese notation and `osl/record/kakinoki` for Kakinoki records. |
| Evaluation | `osl/eval/openMidEndingEval` evaluates positions across game phases. `osl/eval/newProgress` tracks game progress. When changing weight readers or feature tables, preserve the file layout and the order of values. |
| Other packages | `compress` packs board positions. `inaniwa` detects the Inaniwa opening. `misc` contains shared helpers. |

The repository uses standard Go tests and Ginkgo v2 with Gomega. For a new Ginkgo spec, use `github.com/onsi/ginkgo/v2`. Make sure that the package has a `*_suite_test.go` file that calls `RunSpecs`. Tests for specific OSL features also live in `osl/move_generator`, `osl/move_classifier`, `osl/king8info`, and `osl/numEffectState`.

## Dependency changes

Builds use the dependencies in `vendor/`. To add or upgrade a dependency, run these commands from the repository root.

1. Run `go get <module>@<version>` with the desired module and version.
2. Run `go mod tidy`.
3. Run `go mod vendor`.

Commit the resulting changes to `go.mod`, `go.sum`, and `vendor/` together.
