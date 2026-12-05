package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunEachRepeatsSingleRecord(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOPATH", root)
	t.Setenv("ENLIGHT_DATA_DIR", "")
	dir := filepath.Join(root, "src", "gitlab.com", "daigo", "data", "FILES")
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

func TestRunEachUsesConfiguredDirectory(t *testing.T) {
	t.Setenv("GOPATH", t.TempDir())
	dir := t.TempDir()
	t.Setenv("ENLIGHT_DATA_DIR", dir)
	file := filepath.Join(dir, "custom.csa")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var got string
	testing.Benchmark(func(b *testing.B) {
		RunEach(b, func(_ *testing.B, path string) { got = path })
	})
	if got != file {
		t.Fatalf("processed %q, want %q", got, file)
	}
}

func TestCollectFilesWalkError(t *testing.T) {
	_, err := collectFiles(filepath.Join(t.TempDir(), "missing"), 1)
	if !os.IsNotExist(err) {
		t.Fatalf("expected missing directory error, got %v", err)
	}
}
