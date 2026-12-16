import { useState } from "react";
import type { Company } from "../api";
import { formatPercent, formatPoints, formatShortDollars } from "../format";

const most = 100; // rows at once, so that thousands of companies stay quick

interface Props {
  companies: Company[];
  selected: string;
  onSelect: (symbol: string) => void;
}

/** Every company as text, with a way to find one. */
export function CompanyTable({ companies, selected, onSelect }: Props) {
  const [search, setSearch] = useState("");
  const wanted = search.trim().toLowerCase();
  const found = companies.filter(company => (
    `${company.symbol} ${company.name} ${company.sector}`.toLowerCase().includes(wanted)
  ));

  return (
    <details className="card">
      <summary>Find a company</summary>
      <input
        type="search" placeholder="Name, symbol or sector" aria-label="Search companies"
        value={search} onChange={event => setSearch(event.target.value)}
      />
      <p>{found.length > most ? `The first ${most} of ${found.length} companies` : `${found.length} companies`}</p>
      <div className="scroll tall">
        <table>
          <thead>
            <tr>
              <th scope="col">Company</th><th scope="col">Sector</th><th scope="col">Size</th>
              <th scope="col">Close</th><th scope="col">Change</th>
            </tr>
          </thead>
          <tbody>
            {found.slice(0, most).map(company => (
              <tr key={company.symbol} className={company.symbol === selected ? "current" : undefined}>
                <th scope="row">
                  <button type="button" className="link" onClick={() => onSelect(company.symbol)}>
                    {company.name} ({company.symbol})
                  </button>
                </th>
                <td>{company.sector}</td>
                <td>{company.size === null ? "–" : formatShortDollars(company.size)}</td>
                <td>{company.close === null ? "Did not trade" : formatPoints(company.close)}</td>
                <td>{formatPercent(company.change)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  );
}
