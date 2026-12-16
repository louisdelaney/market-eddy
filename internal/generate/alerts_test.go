package generate

import (
	"context"
	"testing"

	"derivatives-analysis/internal/alerts"
	"derivatives-analysis/internal/market"
	"derivatives-analysis/internal/overview"
)

// The made-up market knows when every crash, sector shock and piece of company news
// happened, so it can score the alerts. Run this with -v to see the score.
func TestAlertsAgainstTheAnswerKey(t *testing.T) {
	type event struct {
		date market.Date
		name string
	}
	var events, raised, correct int
	for seed := range uint64(5) {
		m := newMarket(t, Options{Seed: seed, Companies: 500, Days: 252})
		happened := map[event]bool{}
		for i := 30; i < len(m.days); i++ { // the first weeks have too little history to judge
			date, h := m.days[i].Date, m.hidden[i]
			happened[event{date, indexSymbol}] = h.market.shock
			for j, c := range h.sectors {
				happened[event{date, sectors[j].name}] = c.shock
			}
			for j, c := range h.own {
				happened[event{date, m.companies[j].asset.Symbol}] = c.shock && !h.halted[j]
			}
		}
		for _, shock := range happened {
			if shock {
				events++
			}
		}

		assets, err := m.Assets(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range alerts.Find(overview.Build(assets, m.days)) {
			name := a.Symbol
			if name == "" {
				name = a.Name
			}
			shock, judged := happened[event{a.Date, name}]
			if !judged {
				continue
			}
			raised++
			if shock {
				correct++
			}
		}
	}

	caught, right := float64(correct)/float64(events), float64(correct)/float64(raised)
	t.Logf("caught %d of %d events (%.0f%%); %d of %d alerts were right (%.0f%%)",
		correct, events, 100*caught, correct, raised, 100*right)
	if caught < 0.3 || right < 0.9 {
		t.Error("the alerts have become worse: at least 30% of events should be caught, and 90% of alerts right")
	}
}
