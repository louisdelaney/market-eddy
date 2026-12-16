import { useCallback, useState } from "react";
import type { DataClient, Market } from "../api";
import { Alerts } from "../components/Alerts";
import { AssetDetails } from "../components/AssetDetails";
import { CompanyTable } from "../components/CompanyTable";
import { DayHeader } from "../components/DayHeader";
import { LineChart } from "../components/LineChart";
import { MarketMap } from "../components/MarketMap";
import { Tile } from "../components/Tile";
import { formatDate, formatPercent, formatPoints, formatWhole } from "../format";
import { useLoad } from "../useLoad";

interface Props {
  client: DataClient;
  market: Market;
  selected: number; // which day
  onSelect: (i: number) => void;
}

export function MarketPage({ client, market, selected, onSelect }: Props) {
  const { dates, index } = market;
  const [symbol, setSymbol] = useState(index.symbol);
  const date = dates[selected]!;
  const companies = useLoad(useCallback(signal => client.companies(date, signal), [client, date]));

  const best = extreme(index.changes, (a, b) => a > b);
  const worst = extreme(index.changes, (a, b) => a < b);
  const first = index.closes[0] ?? null;
  const last = index.closes[dates.length - 1] ?? null;
  const selectCompany = (chosen: string) => setSymbol(chosen === symbol ? index.symbol : chosen);

  return (
    <>
      <section className="tiles" aria-label="Summary">
        <Tile
          label={`Index on ${formatDate(dates[dates.length - 1]!)}`} value={last === null ? "No price" : formatPoints(last)}
          note={first !== null && last !== null ? `${formatPercent(last / first - 1)} since ${formatDate(dates[0]!)}` : undefined}
        />
        {best !== undefined && (
          <Tile label="Best day" value={formatPercent(index.changes[best]!)} note={formatDate(dates[best]!)} onSelect={() => onSelect(best)} />
        )}
        {worst !== undefined && (
          <Tile label="Worst day" value={formatPercent(index.changes[worst]!)} note={formatDate(dates[worst]!)} onSelect={() => onSelect(worst)} />
        )}
      </section>

      <section className="card">
        <LineChart
          title="The index" dates={dates} values={index.closes} height={220} selected={selected} onSelect={onSelect}
          formatAxis={formatWhole} formatValue={formatPoints}
        />
      </section>

      <Alerts client={client} dates={dates} selected={selected} onSelectDay={onSelect} symbol={symbol} onSelectSymbol={setSymbol} />

      <section className="card">
        <DayHeader
          dates={dates} selected={selected} onSelect={onSelect}
          facts={[
            ["Index", formatPercent(index.changes[selected] ?? null)],
            ["Companies up", formatWhole(market.rising[selected]!)],
            ["Companies down", formatWhole(market.falling[selected]!)],
            ["Interest rate", formatPercent(market.rates[selected]!).replace("+", "")],
          ]}
        />
        {companies.error && <p role="alert">Could not load the companies. {companies.error}</p>}
        {companies.data && (
          <div className={companies.loading ? "stale" : undefined}>
            <MarketMap
              companies={companies.data} selected={symbol} onSelect={selectCompany}
              sectorChanges={new Map(market.sectors.map(sector => [sector.name, sector.changes[selected] ?? null]))}
            />
          </div>
        )}
      </section>

      <AssetDetails client={client} dates={dates} symbol={symbol} selected={selected} onSelect={onSelect} />
      {companies.data && <CompanyTable companies={companies.data} selected={symbol} onSelect={selectCompany} />}
    </>
  );
}

/** The day whose change beats all the others, ignoring days without one. */
function extreme(changes: (number | null)[], beats: (a: number, b: number) => boolean): number | undefined {
  let found: number | undefined;
  changes.forEach((change, i) => {
    if (change !== null && (found === undefined || beats(change, changes[found]!))) found = i;
  });
  return found;
}
