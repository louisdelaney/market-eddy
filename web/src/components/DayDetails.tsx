import { useCallback } from "react";
import type { DataClient, Day, Position } from "../api";
import { formatChange, formatDate, formatDollars, formatPoints, formatWhole } from "../format";
import { useLoad } from "../useLoad";

interface Props {
  client: DataClient;
  days: Day[];
  selected: number;
  onSelect: (i: number) => void;
}

/** What the portfolio held at the close of one day. */
export function DayDetails({ client, days, selected, onSelect }: Props) {
  const day = days[selected]!;
  const { data: positions, error, loading } = useLoad(
    useCallback(signal => client.positions(day.date, signal), [client, day.date]),
  );

  return (
    <section className="card" aria-labelledby="day-title">
      <header className="day-header">
        <h2 id="day-title">{formatDate(day.date)}</h2>
        <div>
          <button type="button" disabled={selected === 0} onClick={() => onSelect(selected - 1)}>Previous day</button>
          <button type="button" disabled={selected === days.length - 1} onClick={() => onSelect(selected + 1)}>Next day</button>
        </div>
      </header>
      <dl className="day-facts">
        <div><dt>Change that day</dt><dd>{formatChange(day.change)}</dd></div>
        <div><dt>Profit or loss so far</dt><dd>{formatDollars(day.total)}</dd></div>
        <div><dt>Positions</dt><dd>{formatDollars(day.positions)}</dd></div>
        <div><dt>Cash</dt><dd>{formatDollars(day.cash)}</dd></div>
        <div><dt>Index</dt><dd>{formatPoints(day.index)}</dd></div>
      </dl>
      {error && <p role="alert">Could not load the positions. {error}</p>}
      {positions && (
        <div className={loading ? "scroll stale" : "scroll"}>
          {positions.length === 0 ? <p>Nothing was held at the close.</p> : <PositionTable positions={positions} />}
        </div>
      )}
    </section>
  );
}

function PositionTable({ positions }: { positions: Position[] }) {
  return (
    <table>
      <caption>Positions at the close</caption>
      <thead>
        <tr><th scope="col">Instrument</th><th scope="col">Quantity</th><th scope="col">Price</th><th scope="col">Value</th></tr>
      </thead>
      <tbody>
        {positions.map(position => (
          <tr key={position.instrument}>
            <th scope="row">{position.instrument}</th>
            <td>{formatWhole(position.quantity)}</td>
            <td>{formatPoints(position.price)}</td>
            <td>{formatDollars(position.value)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
