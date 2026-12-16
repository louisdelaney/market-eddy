import { useCallback } from "react";
import type { DataClient } from "../api";
import { formatDate } from "../format";
import { useLoad } from "../useLoad";

interface Props {
  client: DataClient;
  dates: string[];
  selected: number; // which day
  onSelectDay: (i: number) => void;
  symbol: string;
  onSelectSymbol: (symbol: string) => void;
}

/** What was out of the ordinary on the chosen day, and a way to the next day with alerts. */
export function Alerts({ client, dates, selected, onSelectDay, symbol, onSelectSymbol }: Props) {
  const { data: alerts, error } = useLoad(useCallback(signal => client.alerts(signal), [client]));
  const date = dates[selected]!;
  const today = alerts?.filter(alert => alert.date === date) ?? [];
  const withAlerts = new Set(alerts?.map(alert => alert.date));
  const earlier = dates.findLastIndex((day, i) => i < selected && withAlerts.has(day));
  const later = dates.findIndex((day, i) => i > selected && withAlerts.has(day));

  return (
    <section className="card" aria-labelledby="alerts-title">
      <header className="card-header">
        <h2 id="alerts-title">Alerts on {formatDate(date)}{alerts && ` (${today.length})`}</h2>
        <div>
          <button type="button" disabled={earlier < 0} onClick={() => onSelectDay(earlier)}>Earlier alerts</button>
          <button type="button" disabled={later < 0} onClick={() => onSelectDay(later)}>Later alerts</button>
        </div>
      </header>
      {error && <p role="alert">Could not load the alerts. {error}</p>}
      {!error && !alerts && <p>Loading…</p>}
      {alerts && today.length === 0 && <p>Nothing out of the ordinary.</p>}
      <ul className="alerts">
        {today.map(alert => (
          <li key={alert.symbol || alert.name} className={alert.symbol === symbol ? "current" : undefined}>
            {alert.symbol
              ? <button type="button" className="link" onClick={() => onSelectSymbol(alert.symbol)}>{alert.name} ({alert.symbol})</button>
              : <span>{alert.name} sector</span>}
            <span>{alert.reason}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
