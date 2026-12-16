package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"derivatives-analysis/internal/analysis"
)

// The committed data must be what the code makes, so the two can never drift apart.
func TestCommittedDataIsUpToDate(t *testing.T) {
	fresh := t.TempDir()
	if err := writeYear(1, fresh); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(fresh)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		want, err := os.ReadFile(filepath.Join(fresh, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join("data", f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("data/%s is out of date: run `go run . generate -out data`", f.Name())
		}
	}
}

// Both sources hold the same year, so swapping one for the other must change nothing.
func TestSourcesAreInterchangeable(t *testing.T) {
	days := func(kind string) []analysis.Day {
		dir, seed := "data", uint64(1)
		service, err := sourceFlags{&kind, &dir, &seed}.service()
		if err != nil {
			t.Fatal(err)
		}
		days, err := service.Days(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return days
	}
	if !reflect.DeepEqual(days("csv"), days("generated")) {
		t.Error("the csv and generated sources gave different results")
	}
}
