// Package csvfile reads and writes CSV files that start with a fixed header row.
package csvfile

import (
	"encoding/csv"
	"fmt"
	"os"
	"slices"
	"strconv"
)

// Write creates a file, replacing any existing one.
func Write(path string, header []string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	if err := w.WriteAll(append([][]string{header}, rows...)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Read checks the header, then calls parse for every row after it.
func Read(path string, header []string, parse func(row []string) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(rows) == 0 || !slices.Equal(rows[0], header) {
		return fmt.Errorf("%s: expected the columns %v", path, header)
	}
	for i, row := range rows[1:] {
		if err := parse(row); err != nil {
			return fmt.Errorf("%s, line %d: %w", path, i+2, err)
		}
	}
	return nil
}

// Number formats a number with as few digits as it needs.
func Number(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Numbers parses several values, stopping at the first bad one.
func Numbers(values ...string) ([]float64, error) {
	numbers := make([]float64, len(values))
	for i, value := range values {
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", value)
		}
		numbers[i] = n
	}
	return numbers, nil
}
