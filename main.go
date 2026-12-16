// Command derivatives-analysis makes up a year of index option data and values a portfolio on it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"derivatives-analysis/internal/generate"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/portfolio"
)

const usage = `Usage:
  derivatives-analysis value [-data dir] [-out file]     value the portfolio on every day
  derivatives-analysis generate [-seed n] [-out dir]     make up a new year of data`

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
	case "value":
		return value(args[1:])
	case "generate":
		return makeData(args[1:])
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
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

func makeData(args []string) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	seed := flags.Uint64("seed", 1, "a different seed makes a different year")
	out := flags.String("out", "generated", "folder to write to")
	if err := parse(flags, args); err != nil {
		return err
	}
	result, err := generate.Run(*seed)
	if err != nil {
		return err
	}
	if err := result.Save(*out); err != nil {
		return err
	}
	fmt.Printf("%d days and %d trades saved to %s\n", len(result.Days), len(result.Trades), *out)
	return nil
}

func value(args []string) error {
	flags := flag.NewFlagSet("value", flag.ContinueOnError)
	data := flags.String("data", "data", "folder with the market data and trades")
	out := flags.String("out", "out/daily.csv", "where to save the daily values")
	if err := parse(flags, args); err != nil {
		return err
	}
	days, err := market.Load(*data)
	if err != nil {
		return err
	}
	trades, err := portfolio.LoadTrades(filepath.Join(*data, generate.TradesFile))
	if err != nil {
		return err
	}
	values, err := portfolio.Value(days, trades)
	if err != nil {
		return err
	}
	if len(values) == 0 {
		return fmt.Errorf("%s has no market data", *data)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	if err := portfolio.SaveValues(*out, values); err != nil {
		return err
	}

	best, worst, last := values[0], values[0], values[len(values)-1]
	for _, v := range values {
		if v.Change > best.Change {
			best = v
		}
		if v.Change < worst.Change {
			worst = v
		}
	}
	fmt.Printf("%d trades over %d days, %s to %s\n\n", len(trades), len(values), values[0].Date, last.Date)
	fmt.Printf("Profit or loss  $%.0f\n", last.Total)
	fmt.Printf("Best day        $%.0f on %s\n", best.Change, best.Date)
	fmt.Printf("Worst day       $%.0f on %s\n", worst.Change, worst.Date)
	fmt.Printf("\nDaily values: %s\n", *out)
	return nil
}
