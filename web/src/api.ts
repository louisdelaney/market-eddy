// The shapes the Go server sends. See internal/api/api.go.

export interface Day {
  date: string; // 2025-01-31
  index: number;
  open: number; // different instruments held
  positions: number; // dollars
  cash: number;
  total: number;
  change: number;
}

export interface Position {
  instrument: string;
  quantity: number; // negative when sold
  price: number; // index points
  value: number; // dollars
}

/** Where the pages get their data. Components never fetch anything themselves. */
export interface DataClient {
  days(signal: AbortSignal): Promise<Day[]>;
  positions(date: string, signal: AbortSignal): Promise<Position[]>;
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
  days: signal => getJSON("/api/days", signal),
  positions: (date, signal) => getJSON(`/api/days/${date}/positions`, signal),
};
