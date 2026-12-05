package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

func main() {
	root := flag.String("dir", "", "root of the extracted archive")
	archive := flag.String("archive", "", "source archive name")
	report := flag.String("report", "floodgate-report.md", "Markdown report path")
	workers := flag.Int("workers", runtime.GOMAXPROCS(0), "number of concurrent games")
	flag.Parse()
	if *root == "" || *archive == "" || *workers < 1 {
		flag.Usage()
		os.Exit(2)
	}
	start := time.Now()
	var paths []string
	err := filepath.WalkDir(*root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() && strings.EqualFold(filepath.Ext(path), ".csa") {
			rel, err := filepath.Rel(*root, path)
			if err != nil {
				return err
			}
			paths = append(paths, rel)
		}
		return nil
	})
	if err != nil {
		fatal(err)
	}
	if len(paths) == 0 {
		fatal(fmt.Errorf("no CSA records under %s", *root))
	}
	results := make([]result, len(paths))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(*workers, len(paths)) {
		wg.Go(func() {
			for i := range jobs {
				f, err := os.Open(filepath.Join(*root, paths[i]))
				if err != nil {
					results[i] = stopped(0, "", err.Error())
					continue
				}
				results[i] = replay(f)
				f.Close()
			}
		})
	}
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	totals := map[string]int{}
	for _, r := range results {
		totals[r.status]++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Floodgate replay\n\nArchive: `%s`\n\nEnlight revision: `%s`\n\nElapsed: %s\n\n| Passed | Failed | Could not replay | Skipped (no moves) | Total |\n| ---: | ---: | ---: | ---: | ---: |\n| %d | %d | %d | %d | %d |\n", *archive, revision(), time.Since(start).Round(time.Millisecond), totals["passed"], totals["failed"], totals["unreplayable"], totals["skipped"], len(paths))
	for _, status := range []string{"failed", "unreplayable"} {
		if totals[status] == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\n", map[string]string{"failed": "Ruling mismatches", "unreplayable": "Records that could not be replayed"}[status])
		for i, r := range results {
			if r.status == status {
				fmt.Fprintf(&b, "- `%s` (move %d", filepath.ToSlash(paths[i]), r.ply)
				if r.move != "" {
					fmt.Fprintf(&b, " `%s`", r.move)
				}
				fmt.Fprintf(&b, "): %s\n", r.detail)
			}
		}
	}
	if err := os.WriteFile(*report, []byte(b.String()), 0644); err != nil {
		fatal(err)
	}
	fmt.Printf("%d passed, %d failed, %d could not replay, %d skipped. Report: %s\n", totals["passed"], totals["failed"], totals["unreplayable"], totals["skipped"], *report)
	if totals["failed"]+totals["unreplayable"] > 0 {
		os.Exit(1)
	}
}

func revision() string {
	info, ok := debug.ReadBuildInfo()
	var rev, modified string
	if ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				if s.Value == "true" {
					modified = " (modified)"
				}
			}
		}
	}
	if rev == "" {
		return "unknown"
	}
	return rev + modified
}

func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
