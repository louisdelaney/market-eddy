# derivatives-analysis

Analysis of a portfolio of derivatives: what it is worth each day and, in time, why.

This is the starting point. It has a made-up market, a made-up portfolio of stock index
options, option pricing, a daily portfolio value and a page to explore it. It does not yet
explain what caused each day's profit or loss.

## Run it

Needs Go 1.22 or later, and Node 22.12 or later for the web pages.

```bash
cd web && npm install && npm run build && cd ..
go run . serve
```

Then open http://127.0.0.1:8080. Only your own computer can connect.

To run the tests:

```bash
go test ./...
npm --prefix web test
```

While working on the web pages, leave `go run . serve` running and use `npm --prefix web run dev`
in another terminal. Changes then show up straight away.

`go run . value` does without the web pages, and saves the daily values to `out/daily.csv`.

## How it fits together

```
 data sources             analysis                    ways to see it
 csvfolder  ─┐                                      ┌─ api ── web (React)
             ├─ MarketSource ─► analysis.Service ───┤
 generate   ─┘  TradeSource     portfolio, pricing  └─ command line
```

The analysis never knows where its data came from, and the web pages never do any analysis.
`main.go` is the only place that connects the parts.

| Folder | Purpose |
|---|---|
| `internal/analysis` | The questions the program can answer, and the interfaces for its data |
| `internal/portfolio` | Trades, positions and the daily value |
| `internal/pricing` | Black-Scholes-Merton prices, checked against textbook examples |
| `internal/market` | Dates, daily prices and the things that can be traded |
| `internal/source/csvfolder` | Data source: a folder of CSV files |
| `internal/generate` | Data source: a made-up year. Also makes the files in `data/` |
| `internal/api` | The analysis as JSON |
| `web` | The React pages |

### Adding a data source

Write a type with these methods, in its own folder under `internal/source`. It can supply
both, or only one.

```go
Days(ctx context.Context) ([]market.Day, error)         // analysis.MarketSource
Trades(ctx context.Context) ([]portfolio.Trade, error)  // analysis.TradeSource
```

Go has no `implements` keyword, so add this line to have the compiler check it:

```go
var _ analysis.MarketSource = YourType{}
```

Then add a case to `service()` in `main.go`. Nothing else changes.

### Adding a kind of derivative

Write a type with the three methods of `market.Instrument`. The portfolio code can then hold
and value it. `market.Option` is the example to follow. The CSV files only have columns for
options, so a data source that can supply the new type is needed too.

## The data

**Everything in `data/` is made up.** It comes from `go run . generate -out data`, and a
test fails if the files and the code stop matching.

| File | Contents |
|---|---|
| `market.csv` | Index level, interest rate and dividend yield for 252 days |
| `options.csv` | Closing price of every listed option, in index points |
| `trades.csv` | The portfolio's trades. A negative quantity is a sale |
| `answer_key.csv` | The hidden volatility, skew and crashes behind the prices |

`answer_key.csv` is for checking results, so the data source interfaces leave it out. Together
with `market.csv` it can rebuild every option price exactly, and a test confirms that.

To use a different made-up year, without saving any files:

```bash
go run . serve -source generated -seed 2
```

In the made-up market, volatility tends to rise when the index falls, low strikes are more
volatile than high ones, and a few sudden falls happen each year. The prices do not allow a
risk-free profit, apart from rounding to the nearest 0.05.

## Simplifications

- One index, and options that can only be exercised at expiry.
- One interest rate for every expiry, and a fixed dividend yield.
- Only monthly options are listed, up to four expiries at a time.
- Closing prices only. There are no bid and ask prices.
- Weekends are the only days off.
- Cash earns no interest.
- An option worth less than 0.025 has a price of 0.

## License

[MIT](LICENSE)
