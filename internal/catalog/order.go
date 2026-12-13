package catalog

import (
	"math"
	"math/rand/v2"
	"slices"
	"sync"
)

// PopularityWeight is how likely a tier is to appear early in a shuffled list:
// 81 for tier 1 (most used), then 27, 9, 3 and 1 for tier 5 (rare). Every step
// down divides the weight by three. See docs/command-popularity.md.
func PopularityWeight(popularity int) int {
	w := 1
	for p := min(max(popularity, MinPopularity), MaxPopularity); p < MaxPopularity; p++ {
		w *= 3
	}
	return w
}

// PopularityWeights lists the weight of tiers MinPopularity..MaxPopularity, in
// order. It is exported in the website catalog so the site uses the same
// numbers as the CLI.
func PopularityWeights() []int {
	w := make([]int, 0, MaxPopularity-MinPopularity+1)
	for p := MinPopularity; p <= MaxPopularity; p++ {
		w = append(w, PopularityWeight(p))
	}
	return w
}

// ShuffleByPopularity reorders c.Entries into a random order in which popular
// commands tend to come first: a weighted shuffle (Efraimidis–Spirakis), where
// each entry gets the key -ln(u)/weight, u uniform in (0,1], and entries are
// sorted by ascending key. Between two commands, the chance that the first comes
// first is its weight over the sum of both weights (tier 1 against tier 2: 3 in 4).
//
// The result depends only on the seed, not on the current order of c.Entries,
// so the same seed always gives the same list. Call it before any search: it
// also discards the example index so example results follow the new order.
// Search relevance is unaffected; only default order and ties change.
func (c *Catalog) ShuffleByPopularity(seed uint64) {
	slices.SortStableFunc(c.Entries, ComparePopularity)
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	keys := make(map[string]float64, len(c.Entries))
	for _, e := range c.Entries {
		u := 1 - rng.Float64() // (0, 1]
		keys[e.ID] = -math.Log(u) / float64(PopularityWeight(e.Popularity))
	}
	slices.SortStableFunc(c.Entries, func(a, b Entry) int {
		switch ka, kb := keys[a.ID], keys[b.ID]; {
		case ka < kb:
			return -1
		case ka > kb:
			return 1
		}
		return 0
	})
	c.examples, c.examplesOnce = nil, sync.Once{}
}
