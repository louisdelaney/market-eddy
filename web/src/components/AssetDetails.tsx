import { useCallback, useEffect, useRef, useState } from "react";
import type { DataClient, OptionPair, Quote } from "../api";
import { formatDate, formatPercent, formatPoints, formatWhole } from "../format";
import { useLoad } from "../useLoad";
import { LineChart } from "./LineChart";

interface Props {
  client: DataClient;
  dates: string[];
  symbol: string;
  selected: number;
  onSelect: (i: number) => void;
}

/** One asset's price over time, and its options on the chosen day. */
export function AssetDetails({ client, dates, symbol, selected, onSelect }: Props) {
  const date = dates[selected]!;
  const asset = useLoad(useCallback(signal => client.asset(symbol, signal), [client, symbol]));
  const options = useLoad(useCallback(signal => client.options(date, symbol, signal), [client, date, symbol]));

  if (asset.error) return <section className="card"><p role="alert">Could not load {symbol}. {asset.error}</p></section>;
  if (!asset.data) return <section className="card"><p>Loading…</p></section>;
  const { name, sector, closes, changes } = asset.data;
  const close = closes[selected] ?? null;

  return (
    <section className={asset.loading ? "card stale" : "card"}>
      <header className="card-header">
        <h2>{name} ({asset.data.symbol})</h2>
        <span>{close === null ? "Did not trade" : `${formatPoints(close)}, ${formatPercent(changes[selected] ?? null)}`} on {formatDate(date)}</span>
      </header>
      {sector !== "" && ( // the page already has a chart of the index
        <LineChart
          title="Closing price" dates={dates} values={closes} height={180} selected={selected} onSelect={onSelect}
          formatAxis={formatWhole} formatValue={formatPoints}
        />
      )}
      {options.error && <p>There are no options to show. {options.error}</p>}
      {options.data && (
        <div className={options.loading ? "stale" : undefined}><OptionTable pairs={options.data} close={close} /></div>
      )}
    </section>
  );
}

function OptionTable({ pairs, close }: { pairs: OptionPair[]; close: number | null }) {
  const expiries = [...new Set(pairs.map(pair => pair.expiry))];
  const [wanted, setWanted] = useState<string>();
  const expiry = wanted && expiries.includes(wanted) ? wanted : expiries[0]!;
  const rows = pairs.filter(pair => pair.expiry === expiry);
  const nearest = close === null ? undefined : rows.reduce((a, b) => (
    Math.abs(b.strike - close) < Math.abs(a.strike - close) ? b : a
  ));

  // Start at the strikes near the price, which are the ones that trade most.
  const table = useRef<HTMLDivElement>(null);
  const current = useRef<HTMLTableRowElement>(null);
  useEffect(() => {
    if (!table.current || !current.current) return;
    table.current.scrollTop = current.current.offsetTop - table.current.clientHeight / 2;
  }, [pairs, expiry]);

  return (
    <>
      <label className="expiry">
        Options that expire on{" "}
        <select value={expiry} onChange={event => setWanted(event.target.value)}>
          {expiries.map(date => <option key={date} value={date}>{formatDate(date)}</option>)}
        </select>
      </label>
      <div className="scroll tall" ref={table}>
        <table className="options">
          <thead>
            <tr><th colSpan={4} scope="colgroup">Calls</th><td /><th colSpan={4} scope="colgroup">Puts</th></tr>
            <tr>
              {quoteHeadings("call")}
              <th scope="col">Strike</th>
              {quoteHeadings("put")}
            </tr>
          </thead>
          <tbody>
            {rows.map(pair => (
              <tr
                key={pair.strike} ref={pair === nearest ? current : undefined}
                className={pair === nearest ? "current" : undefined}
              >
                {quoteCells(pair.call)}
                <th scope="row">{formatPoints(pair.strike)}</th>
                {quoteCells(pair.put)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}

const quoteHeadings = (kind: string) => ["Bid", "Ask", "Volume", "Open interest"].map(heading => (
  <th key={kind + heading} scope="col">{heading}</th>
));

function quoteCells(quote: Quote | null) {
  if (!quote) return <td colSpan={4}>No quote</td>;
  return (
    <>
      <td>{quote.bid === 0 ? "–" : formatPoints(quote.bid)}</td>
      <td>{formatPoints(quote.ask)}</td>
      <td>{formatWhole(quote.volume)}</td>
      <td>{formatWhole(quote.openInterest)}</td>
    </>
  );
}
