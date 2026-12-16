import { useMemo, useState } from "react";
import type { Company } from "../api";
import { formatPercent } from "../format";
import { treemap, type Box } from "../treemap";
import { useWidth } from "../useWidth";

interface Props {
  companies: Company[];
  sectorChanges: Map<string, number | null>;
  selected: string;
  onSelect: (symbol: string) => void;
}

// The size of a change decides its colour step, from -3 (down a lot) to 3 (up a lot).
const steps = [0.0025, 0.01, 0.025];

export function colourStep(change: number | null): number | "none" {
  if (change === null) return "none";
  const size = steps.filter(step => Math.abs(change) >= step).length;
  return change < 0 ? -size || 0 : size;
}

const headingHeight = 18;

/** Every company as a box: its area is the company's size, and its colour is how it moved. */
export function MarketMap({ companies, sectorChanges, selected, onSelect }: Props) {
  const [frame, width] = useWidth();
  const [pointed, setPointed] = useState<Company>();
  const height = width < 600 ? 640 : 560;
  const sectors = useMemo(() => layOut(companies, width, height), [companies, width, height]);
  const shown = pointed ?? companies.find(company => company.symbol === selected);

  return (
    <figure className="map">
      <figcaption>
        <span className="legend">
          Down 2.5%+
          {[-3, -2, -1, 0, 1, 2, 3].map(step => <i key={step} className={`swatch step${step}`} />)}
          Up 2.5%+
        </span>
        <span className="readout" aria-live="polite">
          {shown
            ? <><strong>{shown.change === null ? "Did not trade" : formatPercent(shown.change)}</strong> {shown.name} ({shown.symbol})</>
            : "Choose a box to see the company"}
        </span>
      </figcaption>
      <div ref={frame}>
        {width > 0 && (
          <svg width={width} height={height} aria-hidden="true" onPointerLeave={() => setPointed(undefined)}>
            {sectors.map(sector => (
              <g key={sector.name}>
                <text className="sector" x={sector.box.x + 2} y={sector.box.y + 13}>
                  {fit(`${sector.name} ${formatPercent(sectorChanges.get(sector.name) ?? null)}`, sector.box.width, 6.6)}
                </text>
                {sector.companies.map(({ company, box }) => (
                  <g
                    key={company.symbol} className={`company step${colourStep(company.change)}`}
                    onClick={() => onSelect(company.symbol)} onPointerEnter={() => setPointed(company)}
                  >
                    {/* The gap between boxes is part of the target, so there are no dead spots. */}
                    <rect className="target" x={box.x} y={box.y} width={box.width} height={box.height} />
                    <rect
                      className={company.symbol === selected ? "selected" : undefined}
                      x={box.x + 1} y={box.y + 1} width={Math.max(box.width - 2, 0)} height={Math.max(box.height - 2, 0)}
                    />
                    {box.width > 40 && box.height > 20 && (
                      <text x={box.x + box.width / 2} y={box.y + box.height / 2} dy={box.height > 34 && box.width > 52 ? "-0.2em" : "0.35em"}>
                        {company.symbol}
                        {box.height > 34 && box.width > 52 && (
                          <tspan x={box.x + box.width / 2} dy="1.25em">{formatPercent(company.change)}</tspan>
                        )}
                      </text>
                    )}
                  </g>
                ))}
              </g>
            ))}
          </svg>
        )}
      </div>
    </figure>
  );
}

/**
 * Gives every sector a box, and divides it between its companies. The server sends companies
 * in the same order every day, which keeps each one in about the same place.
 */
function layOut(companies: Company[], width: number, height: number) {
  const bySector = new Map<string, Company[]>();
  for (const company of companies) {
    if (company.size === null) continue; // not listed yet
    bySector.set(company.sector, [...(bySector.get(company.sector) ?? []), company]);
  }
  const sizes = [...bySector.values()].map(members => members.reduce((sum, company) => sum + company.size!, 0));
  const boxes = treemap(sizes, { x: 0, y: 0, width, height });
  return [...bySector].map(([name, members], i) => {
    const box = boxes[i]!;
    const inside: Box = {
      ...box, y: box.y + headingHeight, width: Math.max(box.width - 4, 0), height: Math.max(box.height - headingHeight - 2, 0),
    };
    const companyBoxes = treemap(members.map(company => company.size!), inside);
    return { name, box, companies: members.map((company, j) => ({ company, box: companyBoxes[j]! })) };
  });
}

/** Shortens text that would be wider than its box. */
function fit(text: string, width: number, perLetter: number): string {
  const letters = Math.floor((width - 6) / perLetter);
  return text.length <= letters ? text : `${text.slice(0, Math.max(letters - 1, 0))}…`;
}
