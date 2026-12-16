interface Props {
  label: string;
  value: string;
  note?: string;
  onSelect?: () => void;
}

/** One headline number. It is a button if there is something to select. */
export function Tile({ label, value, note, onSelect }: Props) {
  const content = (
    <>
      <span>{label}</span>
      <strong>{value}</strong>
      {note && <span>{note}</span>}
    </>
  );
  return onSelect
    ? <button type="button" className="tile" onClick={onSelect}>{content}</button>
    : <div className="tile">{content}</div>;
}
