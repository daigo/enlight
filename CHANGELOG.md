# Enlight

This document provides a high-level view of the changes to the Enlight by release.
For a detailed view of what has changed, refer to the [commit history](https://github.com/daigo/enlight/commits/master) on Gitlab.

## Unreleased

### Added

- Benchmarks can read CSA game records from the directory specified by `ENLIGHT_DATA_DIR`.
- CI shows statement coverage in the workflow summary and provides the HTML coverage report for download.
- `enlight -version` prints the build time and full Git commit hash supplied by `make build`. Missing values appear as `unknown`.

### Removed

- Removed the unused `enlight.Position` and `enlight.StateInfo` types. Use `osl.NumEffectState` to track a board and apply moves.
- Removed `osl/eval` and its subpackages, including the OSL weight reader.
- Removed `misc.Gpsfish_home`, `osl.Algebraic`, `osl.QuadInt`, and `osl.QuadIntPair`.
- Removed five helpers from `misc`: `BoolToUint64`, `IntToBool`, `MaxUInt`, `FillInt`, and `FillUint8`.

### Fixed

- Piece_is_ok rejects values outside the encoded piece range.
- Piece_type_to_char returns K for a king and G for a gold.
- Capturing a promoted rook now credits the rook added to hand.
- Static exchange evaluation now tracks the occupant of the target square after each recapture and promotion.
- Kakinoki records report the opponent of the resigning player as the winner.
- CSA records preserve the time spent on resignation and the time spent on the preceding move.
- Compressed boards require two distinct king squares inside the board.
- NumEffectState.Equal compares the pieces each player holds in hand.
- IsPawnDropCheckmate returns false when the drop leaves the moving king in check.
- NumberOfLegalMoves includes legal replies that decline promotion.
- The USI reader returns a parse error when either king is missing from the board.
- `usi.StrToMoves` now returns an error with the move number and text for an illegal move.
- The USI position reader now rejects moves that leave the moving king in check.
- Move validation now requires a lance to promote when it reaches the last rank from any distance.

- `Direction.IsValid()` now rejects `INVALID_VALUE`, which lies outside the direction tables.
- `osl.IsU` now treats increasing ranks on the same file as forward for White.
- `SCORE_ENSURE_INTEGER_SIZE_N` now gives the minimum signed 32-bit score.
- The Kakinoki reader now returns an error for a move number without move text or a promoted piece name missing the character after `成`.
- `psn.StrToPos` now returns a parse error for square strings shorter or longer than two bytes.
- `Ptype.IsPiece()` now rejects empty squares, board edges, and undefined piece types. The PSN parser now rejects moves from empty squares.
- The CSA game-record reader now applies handicap removals and reads Floodgate results in games without a result command.
- The legacy CSA reader now returns errors for bare `P` lines and malformed Floodgate summaries.

### Changed

- Added capture, promotion, and check generation benchmarks using recorded positions. A shared generic iterator increased promotion generation time by 13% on the benchmark host.
- Added a benchmark for copying handicap keys. The proposed `slices.Clone` increased copy time by 9% on the benchmark host.
- CSA initialization sorts the seven hand pieces by name without allocating. The printed order stays the same.
- Board bounds, move generation, and USI parsing use built-in `min` and `max`. The existing integer and duration helpers remain available.
- Inaniwa detection uses the shared player selector. The two-player benchmark showed no measurable slowdown.
- Use `osl.BlackWhite` in place of `BlackWhiteInt`, `BlackWhiteDir`, `BlackWhiteBool`, `BlackWhiteUint`, and `BlackWhiteString`. For untyped integer constants that must return `uint`, use `osl.BlackWhite[uint]`.

- Static exchange evaluation now scans the remaining attackers once per turn and continues until a side runs out of eligible captures.
- `make fullcoverage.html` now uses Go's coverage tool and the combined profile from Ginkgo. It no longer requires `gover`.
- `make lint` now runs golangci-lint and saves the output in `lint.log`. CI reports lint findings on changed lines.
- The legacy CSA readers now use the shared `GameRecord` parser. `CsaFileMinimal` and `CsaString` are deprecated. [Commit 8aaa7c5](https://github.com/daigo/enlight/commit/8aaa7c5c374dc7f55acc469e7d4ba18ed72b40a3)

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
