// Command derivatives-analysis values a portfolio of derivatives and shows it in a browser.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"derivatives-analysis/internal/analysis"
	"derivatives-analysis/internal/api"
	"derivatives-analysis/internal/generate"
	"derivatives-analysis/internal/source/csvfile"
	"derivatives-analysis/internal/source/csvfolder"
)

const usage = `Usage:
  derivatives-analysis serve [source] [-port n]      show the portfolio in a browser
  derivatives-analysis value [source] [-out file]    save the portfolio's value on every day
  derivatives-analysis generate [-seed n] [-out dir] save a made-up year as CSV files

Where the data comes from:
  -source csv [-data dir]       a folder of CSV files (the default)
  -source generated [-seed n]   a made-up year, straight from memory`

func main() {
	err := run(os.Args[1:])
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "derivatives-analysis:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("no command given\n" + usage)
	}
	switch args[0] {
	case "serve":
		return serve(args[1:])
	case "value":
		return value(args[1:])
	case "generate":
		return saveYear(args[1:])
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
}

// sourceFlags says where the data comes from.
type sourceFlags struct {
	kind, dir *string
	seed      *uint64
}

func addSourceFlags(flags *flag.FlagSet) sourceFlags {
	return sourceFlags{
		kind: flags.String("source", "csv", "csv or generated"),
		dir:  flags.String("data", "data", "folder of CSV files, for the csv source"),
		seed: flags.Uint64("seed", 1, "which made-up year, for the generated source"),
	}
}

// service connects the analysis to its data. This is the only place that names a particular
// source, so a new one needs a new case here and no changes elsewhere.
func (f sourceFlags) service() (*analysis.Service, error) {
	switch *f.kind {
	case "csv":
		folder := csvfolder.New(*f.dir)
		return analysis.NewService(folder, folder), nil
	case "generated":
		year, err := generate.NewYear(*f.seed)
		if err != nil {
			return nil, err
		}
		return analysis.NewService(year, year), nil
	}
	return nil, fmt.Errorf("unknown source %q: use csv or generated", *f.kind)
}

func parse(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("%s does not take %q", flags.Name(), flags.Arg(0))
	}
	return nil
}

func serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	source := addSourceFlags(flags)
	port := flags.Int("port", 8080, "port to listen on")
	web := flags.String("web", "web/dist", "folder of built web pages")
	if err := parse(flags, args); err != nil {
		return err
	}
	service, err := source.service()
	if err != nil {
		return err
	}
	// Find problems with the data now, not when the first page loads.
	if _, err := service.Days(context.Background()); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(*web, "index.html")); err != nil {
		fmt.Printf("The web pages are not built, so only the API will work. Run: cd web && npm install && npm run build\n")
	}

	// Only this computer can connect.
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		return err
	}
	fmt.Printf("Open http://%s\n", listener.Addr())
	server := http.Server{Handler: api.New(service, *web), ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(listener)
}

func value(args []string) error {
	flags := flag.NewFlagSet("value", flag.ContinueOnError)
	source := addSourceFlags(flags)
	out := flags.String("out", "out/daily.csv", "where to save the daily values")
	if err := parse(flags, args); err != nil {
		return err
	}
	service, err := source.service()
	if err != nil {
		return err
	}
	days, err := service.Days(context.Background())
	if err != nil {
		return err
	}
	if len(days) == 0 {
		return errors.New("there is no market data")
	}
	if err := saveDays(*out, days); err != nil {
		return err
	}

	best, worst, last := days[0], days[0], days[len(days)-1]
	for _, d := range days {
		if d.Change > best.Change {
			best = d
		}
		if d.Change < worst.Change {
			worst = d
		}
	}
	fmt.Printf("%d days, %s to %s\n\n", len(days), days[0].Date, last.Date)
	fmt.Printf("Profit or loss  $%.0f\n", last.Total)
	fmt.Printf("Best day        $%.0f on %s\n", best.Change, best.Date)
	fmt.Printf("Worst day       $%.0f on %s\n", worst.Change, worst.Date)
	fmt.Printf("\nDaily values: %s\n", *out)
	return nil
}

func saveDays(path string, days []analysis.Day) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	dollars := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
	var rows [][]string
	for _, d := range days {
		rows = append(rows, []string{
			d.Date.String(), csvfile.Number(d.Index), strconv.Itoa(d.Open),
			dollars(d.Positions), dollars(d.Cash), dollars(d.Total), dollars(d.Change),
		})
	}
	return csvfile.Write(path, []string{"date", "index", "open", "positions", "cash", "total", "change"}, rows)
}

func saveYear(args []string) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	seed := flags.Uint64("seed", 1, "a different seed makes a different year")
	out := flags.String("out", "generated", "folder to write to")
	if err := parse(flags, args); err != nil {
		return err
	}
	if err := writeYear(*seed, *out); err != nil {
		return err
	}
	fmt.Printf("Made-up year saved to %s\n", *out)
	return nil
}

func writeYear(seed uint64, dir string) error {
	year, err := generate.NewYear(seed)
	if err != nil {
		return err
	}
	ctx := context.Background()
	days, err := year.Days(ctx)
	if err != nil {
		return err
	}
	trades, err := year.Trades(ctx)
	if err != nil {
		return err
	}
	if err := csvfolder.New(dir).Save(days, trades); err != nil {
		return err
	}
	return year.SaveAnswerKey(filepath.Join(dir, "answer_key.csv"))
}
