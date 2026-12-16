import { useEffect, useId, useRef, useState, type KeyboardEvent, type PointerEvent } from "react";
import { formatDate, formatMonth } from "../format";
import { axisTicks, linear, monthStarts } from "../scale";

interface Props {
  title: string;
  dates: string[];
  values: number[];
  height: number;
  formatAxis: (value: number) => string;
  formatValue: (value: number) => string;
  /** Include zero and shade the area between it and the line. */
  fromZero?: boolean;
  selected: number;
  onSelect: (i: number) => void;
  /** Shared between charts, so that pointing at one shows the same day on the others. */
  hovered: number | undefined;
  onHover: (i: number | undefined) => void;
}

const margin = { top: 12, right: 16, bottom: 24, left: 56 };

export function LineChart(props: Props) {
  const { title, dates, values, height, formatAxis, formatValue, fromZero, selected, onSelect, hovered, onHover } = props;
  const titleId = useId();
  const [frame, width] = useWidth();
  const last = dates.length - 1;

  const range = fromZero ? [0, ...values] : values;
  const ticks = axisTicks(Math.min(...range), Math.max(...range), height / 40); // a line about every 40 pixels
  const right = Math.max(width - margin.right, margin.left + 1);
  const bottom = height - margin.bottom;
  const x = linear([0, last], [margin.left, right]);
  const y = linear([ticks[0]!, ticks[ticks.length - 1]!], [bottom, margin.top]);

  const line = values.map((value, i) => `${i === 0 ? "M" : "L"}${x(i).toFixed(1)},${y(value).toFixed(1)}`).join("");
  const months = monthStarts(dates);
  const everyMonth = width / Math.max(months.length, 1) > 44;
  const shown = hovered ?? selected;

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
    <figure className={fromZero ? "chart" : "chart context"}>
      <figcaption>
        <span id={titleId}>{title}</span>
        <span className="readout">
          <strong>{formatValue(values[shown]!)}</strong> {formatDate(dates[shown]!)}
        </span>
      </figcaption>
      <div ref={frame}>
        {width > 0 && (
          <svg
            width={width} height={height} tabIndex={0} role="slider" aria-labelledby={titleId}
            aria-valuemin={0} aria-valuemax={last} aria-valuenow={selected}
            aria-valuetext={`${formatDate(dates[selected]!)}: ${formatValue(values[selected]!)}`}
            onKeyDown={onKeyDown} onPointerMove={event => onHover(dayAt(event))} onPointerLeave={() => onHover(undefined)}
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
            <circle className="marker" cx={x(shown)} cy={y(values[shown]!)} r={5} />
          </svg>
        )}
      </div>
    </figure>
  );
}

/** Measures an element, so the chart can be drawn at its real size and text never stretches. */
function useWidth() {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) => setWidth(Math.floor(entry!.contentRect.width)));
    observer.observe(ref.current!);
    return () => observer.disconnect();
  }, []);
  return [ref, width] as const;
}
