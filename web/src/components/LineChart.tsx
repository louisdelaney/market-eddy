import { useId, useState, type KeyboardEvent, type PointerEvent } from "react";
import { formatDate, formatMonth } from "../format";
import { axisTicks, linear, monthStarts } from "../scale";
import { useWidth } from "../useWidth";

interface Props {
  title: string;
  dates: string[];
  values: (number | null)[]; // with nothing on days without a price
  height: number;
  formatAxis: (value: number) => string;
  formatValue: (value: number) => string;
  /** Include zero and shade the area between it and the line. */
  fromZero?: boolean;
  selected: number;
  onSelect: (i: number) => void;
}

const margin = { top: 12, right: 16, bottom: 24, left: 56 };

export function LineChart(props: Props) {
  const { title, dates, values, height, formatAxis, formatValue, fromZero, selected, onSelect } = props;
  const [hovered, setHovered] = useState<number>();
  const titleId = useId();
  const [frame, width] = useWidth();
  const last = dates.length - 1;

  const known = values.filter(value => value !== null);
  const range = fromZero || known.length === 0 ? [0, ...known] : known;
  const ticks = axisTicks(Math.min(...range), Math.max(...range), height / 40); // a line about every 40 pixels
  const right = Math.max(width - margin.right, margin.left + 1);
  const bottom = height - margin.bottom;
  const x = linear([0, last], [margin.left, right]);
  const y = linear([ticks[0]!, ticks[ticks.length - 1]!], [bottom, margin.top]);

  // The line breaks where a value is missing.
  const line = values.map((value, i) => (
    value === null ? "" : `${(values[i - 1] ?? null) === null ? "M" : "L"}${x(i).toFixed(1)},${y(value).toFixed(1)}`
  )).join("");
  const months = monthStarts(dates);
  const everyMonth = width / Math.max(months.length, 1) > 44;
  const shown = hovered ?? selected;
  const shownValue = values[shown] ?? null;
  const describe = (value: number | null) => (value === null ? "No price" : formatValue(value));

  const dayAt = (event: PointerEvent<SVGSVGElement>) => {
    const position = event.clientX - event.currentTarget.getBoundingClientRect().left;
    const i = Math.round(((position - margin.left) / (right - margin.left)) * last);
    return Math.min(Math.max(i, 0), last);
  };

  const onKeyDown = (event: KeyboardEvent) => {
    const target = { ArrowLeft: selected - 1, ArrowRight: selected + 1, Home: 0, End: last }[event.key];
    if (target === undefined) return;
    event.preventDefault();
    onSelect(Math.min(Math.max(target, 0), last));
  };

  return (
    <figure className="chart">
      <figcaption>
        <span id={titleId}>{title}</span>
        <span className="readout">
          <strong>{describe(shownValue)}</strong> {formatDate(dates[shown]!)}
        </span>
      </figcaption>
      <div ref={frame}>
        {width > 0 && (
          <svg
            width={width} height={height} tabIndex={0} role="slider" aria-labelledby={titleId}
            aria-valuemin={0} aria-valuemax={last} aria-valuenow={selected}
            aria-valuetext={`${formatDate(dates[selected]!)}: ${describe(values[selected] ?? null)}`}
            onKeyDown={onKeyDown} onPointerMove={event => setHovered(dayAt(event))} onPointerLeave={() => setHovered(undefined)}
            onClick={event => onSelect(dayAt(event as PointerEvent<SVGSVGElement>))}
          >
            {ticks.map(tick => (
              <g key={tick}>
                <line className={fromZero && tick === 0 ? "baseline" : "grid"} x1={margin.left} x2={right} y1={y(tick)} y2={y(tick)} />
                <text x={margin.left - 8} y={y(tick)} dy="0.32em" textAnchor="end">{formatAxis(tick)}</text>
              </g>
            ))}
            {months.filter((_, i) => everyMonth || i % 2 === 0).map(i => (
              <text key={i} x={x(i)} y={height - 6} textAnchor="middle">{formatMonth(dates[i]!)}</text>
            ))}
            {fromZero && <path className="area" d={`${line}L${x(last)},${y(0)}L${x(0)},${y(0)}Z`} />}
            <path className="line" d={line} />
            <line className="crosshair" x1={x(shown)} x2={x(shown)} y1={margin.top} y2={bottom} />
            {shownValue !== null && <circle className="marker" cx={x(shown)} cy={y(shownValue)} r={5} />}
          </svg>
        )}
      </div>
    </figure>
  );
}
