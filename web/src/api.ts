// The shapes the Go server sends. See internal/api/json.go.

/** One asset's history. There is nothing on days when it did not trade. */
export interface Asset {
  symbol: string;
  name: string;
  sector: string; // empty for the index
  closes: (number | null)[];
  changes: (number | null)[]; // 0.01 is a rise of 1%
}

/** Every list has one entry for each day. */
export interface Market {
  dates: string[]; // 2025-01-31
  rates: number[];
  rising: number[]; // companies
  falling: number[];
  index: Asset;
  sectors: { name: string; changes: (number | null)[] }[];
}

/** Something out of the ordinary. Each day's alerts are sent with the most unusual first. */
export interface Alert {
  date: string;
  symbol: string; // empty for a sector
  name: string;
  reason: string;
}

/** One company on one day. It has no close or change if it did not trade. */
export interface Company {
  symbol: string;
  name: string;
  sector: string;
  close: number | null;
  change: number | null;
  size: number | null; // dollars
}

export interface Quote {
  bid: number;
  ask: number;
  volume: number;
  openInterest: number;
}

export interface OptionPair {
  expiry: string;
  strike: number;
  call: Quote | null;
  put: Quote | null;
}

export interface Position {
  instrument: string;
  quantity: number; // negative when sold
  price: number; // points
  value: number; // dollars
  stale: boolean; // the last known price, because there was no quote that day
}

export interface PortfolioDay {
  date: string;
  positions: Position[];
  value: number; // dollars, like the rest
  cash: number;
  total: number;
  change: number;
}

/** Where the pages get their data. Components never fetch anything themselves. */
export interface DataClient {
  market(signal: AbortSignal): Promise<Market>;
  alerts(signal: AbortSignal): Promise<Alert[]>;
  asset(symbol: string, signal: AbortSignal): Promise<Asset>;
  companies(date: string, signal: AbortSignal): Promise<Company[]>;
  options(date: string, symbol: string, signal: AbortSignal): Promise<OptionPair[]>;
  portfolio(signal: AbortSignal): Promise<PortfolioDay[]>;
}

async function getJSON<T>(address: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(address, { signal });
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new Error(body?.error ?? `The server answered with status ${response.status}`);
  }
  return response.json();
}

export const serverClient: DataClient = {
  market: signal => getJSON("/api/market", signal),
  alerts: signal => getJSON("/api/alerts", signal),
  asset: (symbol, signal) => getJSON(`/api/assets/${encodeURIComponent(symbol)}`, signal),
  companies: (date, signal) => getJSON(`/api/days/${date}/companies`, signal),
  options: (date, symbol, signal) => getJSON(`/api/days/${date}/options/${encodeURIComponent(symbol)}`, signal),
  portfolio: signal => getJSON("/api/portfolio", signal),
};
