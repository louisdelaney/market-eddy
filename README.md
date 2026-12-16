# derivatives-analysis

Analysis of a whole stock and options market, day by day.

This is the starting point. It has a made-up market of 500 companies with options on all of
them, pages to explore it, and alerts for anything unusual. It shows what happened, but does
not yet explain it.

## Run it

Needs Go 1.22 or later, and Node 22.12 or later for the web pages.

```bash
cd web && npm install && npm run build && cd ..
go run . serve
```

Then open http://127.0.0.1:8080. Only your own computer can connect, and nothing needs the
internet once the packages are installed.

To run the tests:

```bash
go test ./...
npm --prefix web test
```

While working on the web pages, leave `go run . serve` running and use `npm --prefix web run dev`
in another terminal. Changes then show up straight away.

## The made-up market

**Nothing here is real.** The market is made up when the program starts, and the same seed
always gives the same market.

```bash
go run . serve -companies 5000 -seed 2
```

| Companies | Option quotes a day | Time to make one day |
|---|---|---|
| 500 (the default) | about 430,000 | 0.1 seconds |
| 5,000 | about 4.3 million | 2 seconds |

It is meant to look like the data a real provider would supply:

- Each company's price moves with the market, with its sector, and for its own reasons.
- Volatility rises when the market falls. There are crashes, sector shocks and company news.
- Options have a bid, an ask, a volume and an open interest. Many hardly trade, and the less
  they trade, the wider apart the bid and ask are.
- Index options are priced from the companies in the index, so the two agree with each other.
- There are holidays, weekly expiries, and companies that are halted and have no price.

Because the market is made up, the reason for every move is known. `go run . generate` saves
the market as CSV files with an `answer_key` folder that lists those reasons. It is only for
checking results, so data sources leave it out.

## Alerts

There is one rule so far: raise an alert when something moves far more than it usually does.
Companies are compared with their sector, and sectors with the index, so a market crash gives
one alert and not five hundred. It is plain arithmetic, and every alert says why it was raised.

Because the causes are known, the alerts can be scored:

```bash
go test ./internal/generate -run Alerts -v
```

About 94% of alerts match a real cause, but they catch only about 36% of the causes. Smaller
events are hidden among ordinary moves, and finding more of them without raising false alarms is
the hard part.

## How it fits together

```
 data sources             analysis                       ways to see it
 generate   ─┐                                         ┌─ market page
             ├─ MarketSource ─► analysis.Service ─ api ┤
 csvfolder  ─┘  TradeSource     overview, alerts,      └─ portfolio page
                                portfolio
```

The analysis never knows where its data came from, and the web pages never do any analysis.
`main.go` is the only place that connects the parts.

| Folder | Purpose |
|---|---|
| `internal/analysis` | The questions the program can answer, and the interfaces for its data |
| `internal/overview` | How every company and sector moved each day |
| `internal/alerts` | Rules that find anything unusual |
| `internal/portfolio` | What a set of trades holds and is worth each day |
| `internal/pricing` | Black-Scholes-Merton prices, checked against textbook examples |
| `internal/market` | Assets, dates, quotes and options |
| `internal/generate` | Data source: the made-up market |
| `internal/source/csvfolder` | Data source: a folder of CSV files |
| `internal/source/sourcetest` | Tests that any data source should pass |
| `internal/api` | The analysis as JSON |
| `web` | The React pages |

### Adding a data source, such as real data

1. Write a type with the methods of `analysis.MarketSource`, in its own folder under
   `internal/source`. Add `analysis.TradeSource` if it has trades too.

   ```go
   Assets(ctx context.Context) ([]market.Asset, error)
   Days(ctx context.Context) ([]market.Day, error)
   Quotes(ctx context.Context, date market.Date, symbols ...string) (market.Quotes, error)
   ```

2. Go has no `implements` keyword, so add this line to have the compiler check it:

   ```go
   var _ analysis.MarketSource = YourType{}
   ```

3. Call `sourcetest.CheckMarket` from a test. It finds common mistakes, such as days out of
   order, rates given as 4 instead of 0.04, or a bid above the ask.
4. Add a case to `newService` in `main.go`. Nothing else changes.

Leave out whatever is missing. The analysis copes with companies that did not trade and
options without a quote. Closing prices must be adjusted for share splits.

The `data` folder is a small example of the CSV format: 20 companies for 5 days.

```bash
go run . serve -source csv
```

Check the license before using real prices. Most exchanges do not allow them to be shared, so
they should never be committed to this repository.

### Adding an alert

Write a function that takes the market overview and returns alerts, and add it to the `checks`
list in `internal/alerts`. The page shows whatever it finds.

### Adding a kind of derivative

Write a type with the methods of `market.Instrument`. The portfolio can then hold it. Use
`market.Option` as the example. A data source that can supply it is needed too, because the
CSV files only have columns for options.

## Where it is simpler than a real market

- Every option can only be exercised at expiry. Real options on companies can be exercised
  early.
- Dividends are paid continuously, and there is one interest rate for every expiry.
- Companies never join or leave the market, split their shares or merge.
- Only closing prices and quotes, with nothing from during the day.

## License

[MIT](LICENSE)
