package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"derivatives-analysis/internal/source/csvfolder"
	"derivatives-analysis/internal/source/sourcetest"
)

// The committed data must be what the code makes, so the two can never drift apart.
func TestCommittedDataIsUpToDate(t *testing.T) {
	fresh := t.TempDir()
	if err := saveMarket(sample, fresh); err != nil {
		t.Fatal(err)
	}
	files := func(folder string) map[string][]byte {
		contents := map[string][]byte{}
		err := fs.WalkDir(os.DirFS(folder), ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			contents[path], err = os.ReadFile(filepath.Join(folder, path))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return contents
	}
	want, got := files(fresh), files("data")
	for path := range want {
		if !bytes.Equal(got[path], want[path]) {
			t.Errorf("data/%s is out of date: run `go run . generate -out data`", path)
		}
	}
	for path := range got {
		if want[path] == nil {
			t.Errorf("data/%s is not made by the code, so delete it", path)
		}
	}
}

func TestCommittedDataKeepsToTheRules(t *testing.T) {
	folder := csvfolder.New("data")
	sourcetest.CheckMarket(t, folder)
	sourcetest.CheckTrades(t, folder, folder)
}

// Both sources hold the same market, so swapping one for the other must change nothing.
func TestSourcesAreInterchangeable(t *testing.T) {
	results := func(source string) string {
		service, err := newService(source, "data", sample)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		overview, err := service.Overview(ctx)
		if err != nil {
			t.Fatal(err)
		}
		portfolio, err := service.Portfolio(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(overview, portfolio) // as text, because NaN never equals NaN
	}
	if results("csv") != results("generated") {
		t.Error("the csv and generated sources gave different results")
	}
}
