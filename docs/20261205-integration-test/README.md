# Regression test harness for move legality and game results

The goal is to design and implement a harness that replays Floodgate games in Enlight and compares its rulings with the game records.
Timing and race conditions are outside the scope of this test.

Download a full year of game records, such as `wdoor2025.7z`, from the
[shogi-server kifu archive release](https://github.com/shogi-server/shogi-server/releases/tag/2026-04-10).
Replay separate games concurrently to reduce elapsed time. Within each game, replay the moves in their recorded order.

A game passes when Enlight meets each applicable condition.

- Enlight accepts every move that the server accepted as legal.
- If the record identifies a move as illegal, Enlight rejects that move.
- If a legal move produces a draw, Enlight accepts the move and recognizes the draw at that position.
- If the game ends in a draw solely because it reaches the server's move limit, skip the comparison of the final result.
  The move-legality checks still apply.

## Markdown report

After each run, write a Markdown report. Identify the archive and the Enlight revision used for the run.
Include the elapsed time and the number of games that passed, failed, or could not be replayed.

For each finding, include the record path within the archive so a developer can replay the game.
For a ruling mismatch, give the move number, the move as recorded, the expected ruling, and the actual ruling.
If the harness cannot read or replay a record, include the error and the point where replay stopped, if known.

## Run the harness

Download the archive from the release linked above. Extract it into an empty directory with 7-Zip.

```sh
7z x wdoor2025.7z -o/tmp/floodgate-2025
```

From the Enlight checkout, build the command with Git revision information. Point it at the extraction directory to preserve archive-relative paths in the report.

```sh
go build -buildvcs=true -o /tmp/floodgate-replay ./cmd/floodgate-replay
/tmp/floodgate-replay -dir /tmp/floodgate-2025 -archive wdoor2025.7z -report floodgate-report.md
```

Use `-workers N` to set the number of concurrent games. The default is Go's current processor limit.
The harness skips records with no recorded moves. A recorded rejected attempt counts as a move.
The command exits with status 0 when all records pass or are skipped, 1 when the report contains findings, and 2 for a setup or output error.
Move 0 in the report means that replay stopped before the first move.

The [2025 replay report](report.md) lists the findings from the full archive.
