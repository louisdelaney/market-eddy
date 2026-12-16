# derivatives-analysis

Analysis of a portfolio of stock index options: what it is worth each day and, in time, why.

This is the starting point. It has a made-up market, a made-up portfolio, option pricing
and a daily portfolio value. It does not yet explain what caused each day's profit or loss.

## Run it

Needs Go 1.22 or later. It uses only the standard library, and never needs the internet.

```bash
go run . value
go test ./...
```

`value` reads `data/`, prints a summary and writes the daily values to `out/daily.csv`.

To make up a different year and value it:

```bash
go run . generate -seed 2
go run . value -data generated
```

## The data

**Everything in `data/` is made up.** It comes from `go run . generate -out data`, and a
test fails if the files and the code stop matching.

| File | Contents |
|---|---|
| `market.csv` | Index level, interest rate and dividend yield for 252 days |
| `options.csv` | Closing price of every listed option, in index points |
| `trades.csv` | The portfolio's trades. A negative quantity is a sale |
| `answer_key.csv` | The hidden volatility, skew and crashes behind the prices |

`answer_key.csv` is for checking results, so analysis code should never read it. Together
with `market.csv` it can rebuild every option price exactly, and a test confirms that.

In the made-up market, volatility tends to rise when the index falls, low strikes are more
volatile than high ones, and a few sudden falls happen each year. The prices do not allow a
risk-free profit, apart from rounding to the nearest 0.05.

## Code

| Folder | Purpose |
|---|---|
| `internal/pricing` | Black-Scholes-Merton prices, checked against textbook examples |
| `internal/market` | Dates, contracts and daily market data |
| `internal/portfolio` | Trades and the daily value |
| `internal/generate` | Makes up the market, the trades and the answer key |
| `internal/csvfile` | Reading and writing CSV files |

## Simplifications

- One index, and options that can only be exercised at expiry.
- One interest rate for every expiry, and a fixed dividend yield.
- Only monthly options are listed, up to four expiries at a time.
- Closing prices only. There are no bid and ask prices.
- Weekends are the only days off.
- Cash earns no interest.
- An option worth less than 0.025 has a price of 0.
