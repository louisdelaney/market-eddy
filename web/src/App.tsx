import { useCallback, useState } from "react";
import type { DataClient, Day } from "./api";
import { DayDetails } from "./components/DayDetails";
import { DayTable } from "./components/DayTable";
import { LineChart } from "./components/LineChart";
import { formatChange, formatDate, formatDollars, formatPoints, formatShortDollars, formatWhole } from "./format";
import { useLoad } from "./useLoad";

export function App({ client }: { client: DataClient }) {
  const { data: days, error } = useLoad(useCallback(signal => client.days(signal), [client]));

  return (
    <main>
      <h1>Derivatives analysis</h1>
      {error && <p role="alert">Could not load the portfolio. {error}</p>}
      {!error && !days && <p>Loading…</p>}
      {days?.length === 0 && <p>There is no market data yet.</p>}
      {days && days.length > 0 && <Dashboard client={client} days={days} />}
    </main>
  );
}

function Dashboard({ client, days }: { client: DataClient; days: Day[] }) {
  const [selected, setSelected] = useState(days.length - 1);
  const [hovered, setHovered] = useState<number>();
  const best = days.reduce((a, b, i) => (b.change > days[a]!.change ? i : a), 0);
  const worst = days.reduce((a, b, i) => (b.change < days[a]!.change ? i : a), 0);
  const last = days[days.length - 1]!;
  const dates = days.map(day => day.date);
  const shared = { dates, selected, onSelect: setSelected, hovered, onHover: setHovered };

  return (
    <>
      <section className="tiles" aria-label="Summary">
        <div className="tile">
          <span>Profit or loss to {formatDate(last.date)}</span>
          <strong>{formatDollars(last.total)}</strong>
        </div>
        <DayTile label="Best day" day={days[best]!} onSelect={() => setSelected(best)} />
        <DayTile label="Worst day" day={days[worst]!} onSelect={() => setSelected(worst)} />
      </section>

      <section className="card">
        <LineChart
          {...shared} title="Profit or loss since the start" values={days.map(day => day.total)} height={240}
          formatAxis={formatShortDollars} formatValue={formatDollars} fromZero
        />
        <LineChart
          {...shared} title="Index level" values={days.map(day => day.index)} height={150}
          formatAxis={formatWhole} formatValue={formatPoints}
        />
      </section>

      <DayDetails client={client} days={days} selected={selected} onSelect={setSelected} />
      <DayTable days={days} />
    </>
  );
}

function DayTile({ label, day, onSelect }: { label: string; day: Day; onSelect: () => void }) {
  return (
    <button type="button" className="tile" onClick={onSelect}>
      <span>{label}</span>
      <strong>{formatChange(day.change)}</strong>
      <span>{formatDate(day.date)}</span>
    </button>
  );
}
