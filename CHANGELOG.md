# Enlight

This document provides a high-level view of the changes to the Enlight by release.
For a detailed view of what has changed, refer to the [commit history](https://github.com/daigo/enlight/commits/master) on Gitlab.

## v2.3.0 (2026-12-05)

### Added

- `enlight -version` shows the build time and Git revision.
- `floodgate-replay` compares Enlight’s move rulings with local Floodgate records and writes a report. [Run instructions](docs/20261205-integration-test/README.md)
- CSA benchmarks can read game records from `ENLIGHT_DATA_DIR`.

### Fixed

- Move validation handles mandatory lance promotion and pawn drops that leave the moving king in check. Legal reply counts include moves that decline promotion.
- Capture evaluation accounts for promotions and recaptures. Position comparisons include both players’ pieces in hand.
- USI rejects positions with a missing king and moves that leave the king in check. Errors from `usi.StrToMoves` identify the illegal move.
- CSA records apply handicap removals, recognize Floodgate result summaries, and preserve resignation times. Kakinoki records identify the correct winner after resignation.
- Record readers reject malformed CSA, Kakinoki, and PSN input. Compressed boards reject invalid king positions.
- Piece notation uses `K` for kings and `G` for golds.

### Changed

- Use `osl.BlackWhite` in place of the type-specific player selectors. Use `csa.GameRecord` in place of the deprecated `CsaFileMinimal` and `CsaString` readers.
- CI reports lint findings on changed lines and provides a downloadable coverage report.

### Removed

- The `enlight.Position` and `enlight.StateInfo` types were removed. Use `osl.NumEffectState` for board state and moves.
- Removed `osl/eval` and its weight reader, along with unused types and helpers in `osl` and `misc`.

## v2.2.0 (2026-12-05)

### Added

- Compressed boards now support all nine handicap positions, including lance handicap games.

### Fixed

- `make build` now installs the `enlight` executable.
- CSA benchmarks now run the requested number of operations and skip directories without CSA records.
- The USI move parser now returns a parse error for trailing characters on moves and drops.
- The USI position parser now returns a parse error for empty input, missing position fields, and incomplete boards.
- The minimal CSA reader now loads standard and handicap starting positions from `PI` lines.

### Changed

- Enlight now requires Go 1.27.0 and specifies Go 1.27.4 as its toolchain. CI tests with the latest Go 1.27.x release.
- The SVG renderer writes formatted elements directly to its output buffer to reduce allocations.
- OSL now uses Go’s `math/bits` package to scan and count set bits.

## v2.1.0 (2026-07-11)

### Added

- `osl.PositionHistory` for sennichite (fourfold repetition) and oute-sennichite (perpetual-check) detection.
- `osl.HandicapState`: the nine shogi-server handicap starting positions.
- Legality judgments `JudgeMove` / `IsLegalMove` / `IsCheckmate` / `IsPawnDropCheckmate` (uchifuzume detection).
- Tests verifying `CanDeclareWin` against the reference Ruby shogi-server `good_kachi?` implementation.
- `csa.ShowState`: CSA position-notation serializer.
- `csa.GameRecord`: full CSA kifu record model and serializer.
- `osl.SfenBoardAndHands`, an extracted SFEN board/hands renderer.
- `csa.TestJudgeRecords`: replays a curated wdoor floodgate corpus (56 records spanning every logic-judged end type) through the osl judging primitives.

### Fixed

- `IsValidMoveByRule` now rejects drops of promoted pieces.
- `InitPawnPos` now skips unplaced pawn slots.
- `csa.StrToMove` returns an error instead of panicking on king-capturing or short/malformed tokens.

### Changed

- Remove the deprecated Glide files and references now that the project is on Go modules.
- Refresh `CLAUDE.md` for the Go-modules era and add a code-review TODO list.
- Document why the position key stays a USI string rather than a `CompressedBoard`.

## v2.0.1 (2026-04-26)

### Changed

- Migrate module path to `github.com/daigo/enlight/v2` for use as a versioned Go library; update all internal imports accordingly.

## v2.0.0 (2026-04-26)

### Changed

- Upgrade to Go 1.26 and migrate from Glide-vendored dependencies to Go modules (`go.mod` / `go.sum`); refresh vendored deps and simplify the Makefile `get` target.
- Upgrade Ginkgo from v1.16.5 to v2.28.1: import-path swap, rewrite the removed `Measure()` spec on top of `gomega/gmeasure` (preserving the per-sample <10ms assertion via `StatMax`), Makefile CLI flag renames to v2 kebab-case forms, and drop `--progress` (removed in v2).
- Refresh transitive dependencies in `go.mod` / `go.sum` / `vendor/` to their latest versions (`google/pprof`, `golang.org/x/{mod,net,sync,sys,text,tools}`); direct deps were already at the latest.

### Fixed

- Resolve `go vet` errors surfaced by the Go 1.26 upgrade: convert `log.Panic` calls with format directives to `log.Panicf`, fix a `P=% ` format typo, avoid recursive `String()` in panic messages in `osl/eval`, and fix `fmt.Sprint` / format-spec mismatches in `move.go`.
- Skip file-walking benchmarks when the CSA data directory is missing instead of failing `make bench`; also guard the `IsDir()` check against non-`NotExist` stat errors.

### Added

- `CLAUDE.md` with project guidance for Claude Code.

## v1.0.2 (2017-05-06)

### Changed

- Fix #11: Vendor dependencies

## v0.1.0

- See ChangeLog_old.txt
