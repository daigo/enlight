package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunEachRepeatsSingleRecord(t *testing.T) {
	root := t.TempDir()
	old := pwd
	pwd = filepath.Join(root, "enlight")
	t.Cleanup(func() { pwd = old })
	dir := filepath.Join(root, "data", "FILES")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	var skipped bool
	testing.Benchmark(func(b *testing.B) {
		defer func() { skipped = b.Skipped() }()
		RunEach(b, func(*testing.B, string) { t.Error("unexpected record in empty directory") })
	})
	if !skipped {
		t.Fatal("expected an empty directory to skip the benchmark")
	}

	file := filepath.Join(dir, "game.csa")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	b := &testing.B{N: 7}
	RunEach(b, func(_ *testing.B, path string) {
		if path != file {
			t.Fatalf("unexpected record %q", path)
		}
		calls++
	})
	if calls != b.N {
		t.Fatalf("processed %d records, want %d", calls, b.N)
	}
}

func TestCollectFilesWalkError(t *testing.T) {
	_, err := collectFiles(filepath.Join(t.TempDir(), "missing"), 1)
	if !os.IsNotExist(err) {
		t.Fatalf("expected missing directory error, got %v", err)
	}
}
