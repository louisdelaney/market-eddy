import type { Day } from "../api";
import { formatChange, formatDollars, formatPoints } from "../format";

/** Every value in the charts, as text. */
export function DayTable({ days }: { days: Day[] }) {
  return (
    <details className="card">
      <summary>All days as a table</summary>
      <div className="scroll">
        <table>
          <thead>
            <tr><th scope="col">Date</th><th scope="col">Index</th><th scope="col">Change</th><th scope="col">Profit or loss</th></tr>
          </thead>
          <tbody>
            {days.map(day => (
              <tr key={day.date}>
                <th scope="row">{day.date}</th>
                <td>{formatPoints(day.index)}</td>
                <td>{formatChange(day.change)}</td>
                <td>{formatDollars(day.total)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  );
}
