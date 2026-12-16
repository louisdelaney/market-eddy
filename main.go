// Command derivatives-analysis shows a whole market of shares and options in a browser.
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
	"derivatives-analysis/internal/source/csvfolder"
)

const usage = `Usage:
  derivatives-analysis serve [options]      show the market in a browser
  derivatives-analysis generate [options]   save a made-up market as CSV files

Add -h after a command to see its options.`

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
	case "generate":
		return save(args[1:])
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
}

// newService connects the analysis to its data. This is the only place that names a
// particular source, so a new one needs a new case here and no changes elsewhere.
func newService(source, folder string, size generate.Options) (*analysis.Service, error) {
	switch source {
	case "generated":
		made, err := generate.New(size)
		if err != nil {
			return nil, err
		}
		return analysis.NewService(made, made), nil
	case "csv":
		files := csvfolder.New(folder)
		return analysis.NewService(files, files), nil
	}
	return nil, fmt.Errorf("unknown source %q: use generated or csv", source)
}

// sizeFlags adds the options for a made-up market.
func sizeFlags(flags *flag.FlagSet, size *generate.Options) {
	flags.Uint64Var(&size.Seed, "seed", size.Seed, "a different seed makes a different market")
	flags.IntVar(&size.Companies, "companies", size.Companies, "how many companies to make up")
	flags.IntVar(&size.Days, "days", size.Days, "how many trading days to make up")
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
	size := generate.Options{Seed: 1, Companies: 500, Days: 252}
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	source := flags.String("source", "generated", "where the data comes from: generated or csv")
	folder := flags.String("data", "data", "folder to read, for the csv source")
	sizeFlags(flags, &size)
	port := flags.Int("port", 8080, "port to listen on")
	web := flags.String("web", "web/dist", "folder of built web pages")
	if err := parse(flags, args); err != nil {
		return err
	}
	service, err := newService(*source, *folder, size)
	if err != nil {
		return err
	}
	// Find problems with the data now, not when the first page loads.
	if _, err := service.Overview(context.Background()); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(*web, "index.html")); err != nil {
		fmt.Println("The web pages are not built, so only the API will work. Run: cd web && npm install && npm run build")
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

// sample is the size of the market in the data folder: small, because files are large.
var sample = generate.Options{Seed: 1, Companies: 20, Days: 5}

func save(args []string) error {
	size := sample
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	sizeFlags(flags, &size)
	out := flags.String("out", "generated", "folder to write to")
	if err := parse(flags, args); err != nil {
		return err
	}
	if err := saveMarket(size, *out); err != nil {
		return err
	}
	fmt.Printf("Made-up market saved to %s\n", *out)
	return nil
}

func saveMarket(size generate.Options, folder string) error {
	made, err := generate.New(size)
	if err != nil {
		return err
	}
	if err := csvfolder.New(folder).Copy(context.Background(), made, made); err != nil {
		return err
	}
	return made.SaveAnswerKey(filepath.Join(folder, "answer_key"))
}
