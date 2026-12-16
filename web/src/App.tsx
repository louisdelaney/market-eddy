import { useCallback, useEffect, useState } from "react";
import type { DataClient, Market } from "./api";
import { MarketPage } from "./pages/MarketPage";
import { PortfolioPage } from "./pages/PortfolioPage";
import { useLoad } from "./useLoad";

export function App({ client }: { client: DataClient }) {
  const { data: market, error } = useLoad(useCallback(signal => client.market(signal), [client]));
  const page = useHash() === "#portfolio" ? "portfolio" : "market";

  return (
    <main>
      <header className="top">
        <h1>Derivatives analysis</h1>
        <nav>
          <a href="#market" aria-current={page === "market" ? "page" : undefined}>Market</a>
          <a href="#portfolio" aria-current={page === "portfolio" ? "page" : undefined}>Portfolio</a>
        </nav>
      </header>
      {error && <p role="alert">Could not load the market. {error}</p>}
      {!error && !market && <p>Loading…</p>}
      {market && <Pages client={client} market={market} page={page} />}
    </main>
  );
}

/** Both pages share the chosen day, so it stays the same when moving between them. */
function Pages({ client, market, page }: { client: DataClient; market: Market; page: "market" | "portfolio" }) {
  const [selected, setSelected] = useState(market.dates.length - 1);
  return page === "portfolio"
    ? <PortfolioPage client={client} selected={selected} onSelect={setSelected} />
    : <MarketPage client={client} market={market} selected={selected} onSelect={setSelected} />;
}

/** The part of the address after #, which says which page to show. */
function useHash(): string {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const update = () => setHash(window.location.hash);
    window.addEventListener("hashchange", update);
    return () => window.removeEventListener("hashchange", update);
  }, []);
  return hash;
}
