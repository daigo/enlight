# TODO

Findings from the 2026-07-11 code review. Ordered by suggested priority.

## 1. High-impact bug fixes

- [x] Fix `Ptype.IsPiece()` to accept only piece types from `PIECE_MIN` through `PTYPE_MAX`.
      Regression tests cover the piece type range and a PSN move from an empty square.
- [x] Fix CSA `PI` starting positions in the minimal reader. The reader now copies
      the starting position into the caller’s state. `TestGameRecordPI` covers standard and handicap positions.

## 2. Retire the old CSA reader

- [x] Migrate callers to `GameRecord`. The legacy constructors now use the shared parser
      and return errors for incomplete board lines and malformed Floodgate summaries.

## 3. Repair build tooling / CI

- [x] Install the Enlight command from `make build`. The target now installs `./cmd/enlight`.
- [x] Expose the build metadata. `enlight -version` prints the build time and Git
      commit supplied by `make build`.
- [x] Replace `gometalinter.v1` with golangci-lint. Allow Stockfish names with
      underscores in the root package.
- [x] Generate `fullcoverage.html` and the function summary from Ginkgo's combined
      Go coverage profile.
- [x] Retire the GitLab CI setup. GitHub Actions now selects Go 1.27.x and runs the module build and tests.
- [x] Update the repository guide for Go modules and Ginkgo v2. The project now keeps this guidance in `AGENTS.md`.
- [x] Let benchmarks use `ENLIGHT_DATA_DIR` for CSA records and keep the existing `GOPATH` fallback.

## 4. Harden parsers against malformed input

Same class as the recent `csa.StrToMove` hardening — return errors, never panic:

- [x] Return a parse error from `psn.StrToPos` when the input length is invalid.
      The formatter `ShowPtype` still panics on an unsupported piece type.
- [x] Guard `ParseMoves` against incomplete USI positions. `TestIncompletePosition` covers bare `position` and truncated SFEN input.
- [x] Return errors for Kakinoki records with missing move text or an incomplete
      promoted piece name.

## 5. Small one-line fixes

- [x] Set `SCORE_ENSURE_INTEGER_SIZE_N` to `math.MinInt32`.
- [x] Correct the direction for White in `osl.IsU`.
- [x] Stop compressed board reads at the buffer boundary. A regression test covers a partial read from the first byte.
- [x] Print the stored moves in `Store.Dump`. `Store.Add` accepts every move regardless of its mask.
- [x] Use a named invalid player constant in `CharToPlayer`.

## 6. Larger refactors

- [x] Move `BoardMask` and its lookup tables to `osl/osl_boardmask.go`.
      Move static exchange evaluation (SEE) to `osl/osl_see.go`.
- [x] Rework static exchange evaluation in `osl/osl_see.go`. Each turn scans the
      remaining attackers once. Tests cover exchanges for both players, pins, and promotion on recapture.
- [x] Extract the shared final effect updates from `makeSimpleMove`/
      `makeDropMove`/`makeCaptureMove` in `osl/osl_position.go`.
- [x] Group the shared on-board move generator arguments and direction settings.
      Keep the exported move generation functions compatible with existing callers.
- [x] Replace the five type-specific player selectors with `BlackWhite[T any]`.
- [ ] Rename `this` receivers to short idiomatic names (mechanical, big diff —
      dedicated commit).
- [ ] Delete dead code: `dirToOffset81`,
      `Piece.IsOnBoardNotPromoted`, typo'd zero-ref exports `UnpromoteSalfe`
      (osl_types.go:813) and `IsCaptureOrPrmotion` (:2134), the commented-out
      C++ `FixedCapacityVector` block (osl_types.go:1632-1886), root
      `dummy.go`'s blank `import _ "log"` (types.go:26), and
      `using_tcp_connection` (move.go:38).
- [ ] `map[Move]bool` as a set in `osl_movegen_store.go` → `map[Move]struct{}`.
- [ ] Note: `cmd/enlight/enlight.go` is an 11-line stub and the top-level
      Stockfish port (`Position`/`do_move`) is non-functional scaffolding —
      decide whether to grow or prune it.

## 7. Go generics refactoring candidates

- [ ] Replace the two `misc.IfElseInt` calls in `inaniwa/inaniwa.go` with `osl.BlackWhite(enemy, ...)`.
      Those calls are the only repository uses of `IfElseInt`. Review both exported selectors, `IfElseInt` and `IfElseFloat64`, for deprecation.
- [ ] Use Go's built-in `min` and `max` at the `misc.MinInt` and `misc.MaxInt` call sites.
      These built-ins also accept `time.Duration`. The four exported helpers in `misc/misc.go` can delegate to them for compatibility.
- [ ] Use `slices.SortFunc` for `handOrder` in `osl/csa/show_state.go`.
      Compare two `osl.Ptype` values by CSA name with `cmp.Compare`. Preserve the output order `FU, GI, HI, KA, KE, KI, KY`.
- [ ] Use `slices.Clone` in `HandicapKeys` in `osl/osl_handicap.go`. Each caller needs an independent copy in the documented order.
- [ ] Evaluate a shared `iter.Seq[T]` for piece-mask traversal in `osl/osl_numeffectstate_interator.go`.
      The three iterators visit the same bits and return a piece number, piece, or square.
      Preserve ascending bit order and each existing `Next` method's end value. Benchmark move generation before adopting it.
