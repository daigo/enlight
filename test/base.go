package test

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

type TestFunc func(t *testing.B, filename string)

func collectFiles(root string, n int) ([]string, error) {
	var ret []string
	var first string

	err := filepath.Walk(root,
		func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			if info.IsDir() {
				return nil
			}
			if filepath.Ext(path) != ".csa" {
				return nil
			}

			// Keep a fallback for small corpora that the random sample misses.
			if first == "" {
				first = path
			}
			if rand.Intn(100) < 90 {
				return nil
			}

			ret = append(ret, path)
			if len(ret) == n {
				return filepath.SkipAll
			}

			return nil
		})

	if err != nil {
		return nil, err
	}

	if len(ret) == 0 && first != "" {
		ret = append(ret, first)
	}
	return ret, nil
}

func RunEach(t *testing.B, fn TestFunc) {
	dir := os.Getenv("ENLIGHT_DATA_DIR")
	if dir == "" {
		dir = filepath.Join(os.Getenv("GOPATH"), "src", "gitlab.com", "daigo", "data", "FILES")
	}
	info, err := os.Stat(dir)
	if os.IsNotExist(err) || (err == nil && !info.IsDir()) {
		t.Skipf("Directory containing test data not found: %s", dir)
	}
	if err != nil {
		t.Fatal(err)
	}

	files, err := collectFiles(dir, t.N)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Skipf("No CSA records in %s", dir)
	}

	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		fn(t, files[i%len(files)])
	}
}

/* vim: set ts=4 sw=4 ft=go : */
