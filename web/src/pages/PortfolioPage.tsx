import { useCallback } from "react";
import type { DataClient, PortfolioDay, Position } from "../api";
import { DayHeader } from "../components/DayHeader";
import { LineChart } from "../components/LineChart";
import { Tile } from "../components/Tile";
import { formatChange, formatDate, formatDollars, formatPoints, formatShortDollars, formatWhole } from "../format";
import { useLoad } from "../useLoad";

interface Props {
  client: DataClient;
  selected: number; // which day
  onSelect: (i: number) => void;
}

export function PortfolioPage({ client, selected, onSelect }: Props) {
  const { data: days, error } = useLoad(useCallback(signal => client.portfolio(signal), [client]));
  if (error) return <p role="alert">Could not load the portfolio. {error}</p>;
  if (!days) return <p>Loading…</p>;
  return <Portfolio days={days} selected={selected} onSelect={onSelect} />;
}

function Portfolio({ days, selected, onSelect }: { days: PortfolioDay[]; selected: number; onSelect: (i: number) => void }) {
  const best = days.reduce((a, b, i) => (b.change > days[a]!.change ? i : a), 0);
  const worst = days.reduce((a, b, i) => (b.change < days[a]!.change ? i : a), 0);
  const last = days[days.length - 1]!;
  const day = days[selected]!;
  const dates = days.map(({ date }) => date);

  return (
    <>
      <section className="tiles" aria-label="Summary">
        <Tile label={`Profit or loss to ${formatDate(last.date)}`} value={formatDollars(last.total)} />
        <Tile label="Best day" value={formatChange(days[best]!.change)} note={formatDate(days[best]!.date)} onSelect={() => onSelect(best)} />
        <Tile label="Worst day" value={formatChange(days[worst]!.change)} note={formatDate(days[worst]!.date)} onSelect={() => onSelect(worst)} />
      </section>
      <section className="card">
        <LineChart
          title="Profit or loss since the start" dates={dates} values={days.map(({ total }) => total)} height={240} fromZero
          selected={selected} onSelect={onSelect} formatAxis={formatShortDollars} formatValue={formatDollars}
        />
      </section>
      <section className="card">
        <DayHeader
          dates={dates} selected={selected} onSelect={onSelect}
          facts={[
            ["Change that day", formatChange(day.change)], ["Profit or loss so far", formatDollars(day.total)],
            ["Positions", formatDollars(day.value)], ["Cash", formatDollars(day.cash)],
          ]}
        />
        {day.positions.length === 0 ? <p>Nothing was held at the close.</p> : <PositionTable positions={day.positions} />}
      </section>
    </>
  );
}

function PositionTable({ positions }: { positions: Position[] }) {
  return (
    <>
      <div className="scroll">
        <table>
          <thead>
            <tr><th scope="col">Instrument</th><th scope="col">Quantity</th><th scope="col">Price</th><th scope="col">Value</th></tr>
          </thead>
          <tbody>
            {positions.map(position => (
              <tr key={position.instrument}>
                <th scope="row">{position.instrument}</th>
                <td>{formatWhole(position.quantity)}</td>
                <td>{formatPoints(position.price)}{position.stale && "*"}</td>
                <td>{formatDollars(position.value)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {positions.some(position => position.stale) && <p>* The last known price, because there was no quote that day.</p>}
    </>
  );
}
