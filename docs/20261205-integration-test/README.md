# Run the Floodgate replay test

The harness replays local CSA game records and compares Enlight’s rulings with Floodgate’s rulings. Run the commands from the root of the Enlight Git checkout. Use Go 1.27 on a 64-bit system.

## Try the included records

Build the harness with Git revision information. Run it on the sample records in the repository.

```sh
go build -buildvcs=true -o /tmp/floodgate-replay ./cmd/floodgate-replay
/tmp/floodgate-replay -dir osl/csa/testdata/records -archive "repository samples" -report /tmp/floodgate-samples.md
```

## Replay a full year

1. Download `wdoor2025.7z` to your Downloads directory. [Floodgate archive release](https://github.com/shogi-server/shogi-server/releases/tag/2026-04-10)
2. Use 7-Zip to extract the records into a new directory. If you already extracted the archive, use that directory in step 3.

   ```sh
   7z x "$HOME/Downloads/wdoor2025.7z" -o/tmp/floodgate-2025
   ```

3. Run the binary from the previous section.

   ```sh
   /tmp/floodgate-replay -dir /tmp/floodgate-2025 -archive wdoor2025.7z -report /tmp/floodgate-report.md
   ```

The harness searches `-dir` and its subdirectories for CSA files. The `-archive` value labels the report. Use the extraction directory as `-dir` so that report paths match paths inside the archive.

Games run concurrently. To limit concurrency, add a flag such as `-workers 4`. By default, the harness uses Go’s current processor limit.

## Read the result

Open the Markdown file at the path given by `-report`. It lists the archive, Enlight revision, elapsed time, and counts for each outcome. [Example report for 2025](report.md)

| Exit status | Meaning |
| --- | --- |
| 0 | Every record passed or contained no moves. |
| 1 | Enlight disagreed with a ruling, or the harness could not replay a record. |
| 2 | The command encountered a setup or output error. |

The harness replays moves in order. It tests each accepted move and each recorded rejected attempt. For a repetition draw, Enlight must recognize the draw on the recorded move. For a move-limit draw, the harness tests move legality and skips the final result comparison. It skips records with no moves. Timing and race conditions are outside the scope of the test.

For each mismatch, the report gives the record path, move number, recorded move, expected ruling, and actual ruling. For a replay error, it gives the error and the stopping point when known. Move 0 means that replay stopped before the first move.
