import { formatDate } from "../format";

interface Props {
  dates: string[];
  selected: number;
  onSelect: (i: number) => void;
  facts: [label: string, value: string][];
}

/** The chosen day, buttons to move to the next one, and a few facts about it. */
export function DayHeader({ dates, selected, onSelect, facts }: Props) {
  return (
    <>
      <header className="card-header">
        <h2>{formatDate(dates[selected]!)}</h2>
        <div>
          <button type="button" disabled={selected === 0} onClick={() => onSelect(selected - 1)}>Previous day</button>
          <button type="button" disabled={selected === dates.length - 1} onClick={() => onSelect(selected + 1)}>Next day</button>
        </div>
      </header>
      <dl className="facts">
        {facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}
      </dl>
    </>
  );
}
