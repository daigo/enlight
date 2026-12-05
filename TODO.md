# TODO

Findings from the 2026-07-11 code review. Ordered by suggested priority.

## 1. High-impact bug fixes

- [ ] **`Ptype.IsPiece()` always returns true** — `osl/osl_types.go:767`.
      Tests `PTYPE_MIN <= ptype` (PTYPE_MIN is 0); should be `PIECE_MIN <= ptype`
      so that `PTYPE_EMPTY`/`PTYPE_EDGE` are rejected.
      Silently disables guards at `osl/psn/psn.go:133`, `osl/usi/usi.go:73`
      (via `PtypeO.IsPiece`), and `osl/csa/csa.go:175`.
      Run the full suite after fixing — wide blast radius.
- [ ] **CSA `PI` (hirate) lines load an empty board** — `osl/csa/csa.go:329`.
      `state = osl.HIRATE()` rebinds the local pointer parameter inside
      `parseLine`; the caller in `load()` (csa.go:289) never sees the hirate
      setup. `game_record.go:358` does it correctly with `*state = *hirate`.
      Add a test with a `PI` fixture (none of the current testdata uses `PI`).

## 2. Retire the old CSA reader

- [ ] Port remaining callers of `CsaFileMinimal`/`parseLine` (`osl/csa/csa.go`)
      to `GameRecord`/`ParseGameRecord` (`osl/csa/game_record.go`), then delete
      or thin the old path. The old reader carries the `PI` bug, an unguarded
      `s[1]` index (csa.go:324, a bare `"P"` line panics), and an unchecked
      `items[1]` in the floodgate-summary block (~csa.go:465).

## 3. Repair build tooling / CI

- [ ] `Makefile` `build` target: `go install` at repo root builds the library,
      not the binary, so the `-X main.buildstamp`/`main.githash` ldflags do
      nothing. Use `go install ./cmd/enlight`.
- [ ] `make lint` invokes `gometalinter.v1` (archived 2018, no longer installed
      by `make get`) — the CI test job fails on it. Adopt golangci-lint;
      exempt the top-level package's intentional snake_case Stockfish names.
- [ ] `make fullcoverage.html` depends on `gover` (retired toolchain). Use
      native `go test -coverprofile` merging.
- [ ] Rewrite `.gitlab-ci.yml` for modules: drop the GOPATH symlink dance,
      pin the Go image (currently unpinned `golang:latest`).
- [ ] Update `CLAUDE.md`: it still claims no go.mod, Glide vendoring,
      Ginkgo v1, and a `make get` that installs golint/gox/gometalinter.
- [ ] `test/base.go:15` still resolves test data via `$GOPATH`. Introduce an
      env var (e.g. `ENLIGHT_DATA_DIR`) with the old path as fallback.

## 4. Harden parsers against malformed input

Same class as the recent `csa.StrToMove` hardening — return errors, never panic:

- [ ] `osl/psn/psn.go:100,139,158` — `log.Panicf` in `StrToPos`/`StrToMove`/
      `ShowPtype` on untrusted strings.
- [ ] `osl/usi/usi.go` `ParseMoves` (~lines 241–263) — unchecked `words[0]`
      indexing; a bare `"position"` or truncated sfen panics. (`ParseBoard`
      has a `recover()`; `ParseMoves` has none.)
- [ ] `osl/record/kakinoki/kakinoki.go:184-185` — `tmp[1]` after `SplitN`
      panics on a space-less line; `:76` — `runes[0:2]` panics on a move
      string ending in a lone `成`.

## 5. Small one-line fixes

- [ ] `types.go:235` — `SCORE_ENSURE_INTEGER_SIZE_N` should be
      `math.MinInt32`, not `math.MaxInt32` (compare types.go:166).
- [ ] `osl/osl_types.go:630-640` — `IsU` white branch is a copy of the black
      branch; per the doc comment it should use the reversed subtraction.
      Currently dead code, but wrong.
- [ ] `osl/eval/eval.go:238-249` — `ProgressIndependentFeature.String()`
      drops the first letter of six names ("ISHOP_EXCHANGE_SILVER_KING", …).
- [ ] `osl/eval/openMidEndingEval/openMidEndingEval.go:339` — logs a
      guaranteed-nil `err` in the `!reader.HasNext()` branch; report the real
      cause (empty/short weight file).
- [ ] `compress/board.go:159` — `for nbits > 0 && i >= 0` with `i` unsigned:
      the guard is vacuously true and `i` can wrap. Restructure the loop.
- [ ] `osl/osl_movegen_store.go:28-33` — `Store.Dump` ranges over
      `map[Move]bool` values, printing bools instead of moves. Also:
      `Store.Add` ignores its `MoveMask` argument; use it or drop it.
- [ ] `osl/csa/csa.go:98` — `CharToPlayer` returns magic literal `125` for
      invalid input; use a named invalid constant.

## 6. Larger refactors (after evaluator tests exist)

- [ ] **Add evaluator tests first**: `osl/eval` and all six subpackages have
      zero coverage. A golden-value test (fixed position → expected eval with
      a small checked-in weight file) would protect everything below.
- [ ] Split `osl/osl_position.go` (3,032 lines, ~8 concerns). `BoardMask` +
      the four `BoardMaskTable*` builders (~lines 277–678) and the SEE code
      move cleanly to their own files.
- [ ] Rework the SEE port (`computeValue`, osl_position.go:2753-2887):
      literal C++ transcription with `goto retry` and a hard-coded
      `if c > 10 { break }` infinite-loop guard. Characterization tests first.
- [ ] Extract the ~20-line duplicated epilogue of `makeSimpleMove`/
      `makeDropMove`/`makeCaptureMove` (osl_position.go:2438-2628).
- [ ] Movegen signatures thread 6–9 positional args including several bools
      (e.g. `PieceOnBoard_generatePtypeUnsafeUseDirMask`, osl_movegen.go:290);
      use an options struct or split entry points.
- [ ] Collapse `BlackWhite{Int,Dir,Bool,Uint,String}` (osl_types.go:142-184)
      into one generic `func BlackWhite[T any](p Player, b, w T) T`.
- [ ] Rename one of the two unrelated "int readers":
      `osl/eval/feature/int_reader.go` (fixed weight-table holder) vs
      `osl/eval/openMidEndingEval/intreader.go` (streaming binary reader).
- [ ] Rename `this` receivers to short idiomatic names (mechanical, big diff —
      dedicated commit).
- [ ] Delete dead code: `Algebraic` interface (quadint.go:9-18), `dirToOffset81`,
      `Piece.IsOnBoardNotPromoted`, typo'd zero-ref exports `UnpromoteSalfe`
      (osl_types.go:813) and `IsCaptureOrPrmotion` (:2134), the commented-out
      C++ `FixedCapacityVector` block (osl_types.go:1632-1886), root
      `dummy.go`'s blank `import _ "log"` (types.go:26), and
      `using_tcp_connection` (move.go:38).
- [ ] `map[Move]bool` as a set in `osl_movegen_store.go` → `map[Move]struct{}`.
- [ ] Note: `cmd/enlight/enlight.go` is an 11-line stub and the top-level
      Stockfish port (`Position`/`do_move`) is non-functional scaffolding —
      decide whether to grow or prune it.
