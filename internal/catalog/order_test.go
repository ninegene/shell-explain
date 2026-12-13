package catalog

import (
	"slices"
	"testing"

	"github.com/ninegene/shell-explain/content"
)

func ids(c *Catalog) []string {
	out := make([]string, len(c.Entries))
	for i, e := range c.Entries {
		out[i] = e.ID
	}
	return out
}

func loadFixed(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPopularityWeights(t *testing.T) {
	if got, want := PopularityWeights(), []int{81, 27, 9, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("weights %v, want %v", got, want)
	}
}

func TestShuffleIsReproducibleAPermutation(t *testing.T) {
	a, b := loadFixed(t), loadFixed(t)
	fixed := ids(a)
	a.ShuffleByPopularity(42)
	b.ShuffleByPopularity(42)
	if !slices.Equal(ids(a), ids(b)) {
		t.Error("the same seed gave two different orders")
	}
	if slices.Equal(ids(a), fixed) {
		t.Error("shuffle left the fixed order unchanged")
	}
	sorted := ids(a)
	slices.Sort(sorted)
	want := slices.Clone(fixed)
	slices.Sort(want)
	if !slices.Equal(sorted, want) {
		t.Error("shuffle is not a permutation of the entries")
	}
	// The result must not depend on the order the shuffle starts from.
	b.ShuffleByPopularity(42)
	if !slices.Equal(ids(a), ids(b)) {
		t.Error("shuffling an already shuffled catalog changed the result")
	}
	b.ShuffleByPopularity(43)
	if slices.Equal(ids(a), ids(b)) {
		t.Error("different seeds gave the same order")
	}
}

func TestShuffleFavoursPopularCommands(t *testing.T) {
	c := loadFixed(t)
	overall := 0.0
	for _, e := range c.Entries {
		overall += float64(e.Popularity)
	}
	overall /= float64(len(c.Entries))
	const top, seeds = 20, 40
	sum := 0.0
	firstTier1 := 0
	for seed := uint64(1); seed <= seeds; seed++ {
		c.ShuffleByPopularity(seed)
		for _, e := range c.Entries[:top] {
			sum += float64(e.Popularity)
		}
		if c.Entries[0].Popularity <= 2 {
			firstTier1++
		}
	}
	if avg := sum / (top * seeds); avg > overall-0.8 {
		t.Errorf("average tier of the first %d is %.2f, overall %.2f: popular commands are not favoured enough", top, avg, overall)
	}
	// Rare commands still get a turn: over many seeds some tier 4 or 5 command leads the list.
	rare := false
	for seed := uint64(1); seed <= 2000 && !rare; seed++ {
		c.ShuffleByPopularity(seed)
		rare = c.Entries[0].Popularity >= 4
	}
	if !rare {
		t.Error("no tier 4 or 5 command ever came first in 2000 shuffles")
	}
	if firstTier1 < seeds/2 {
		t.Errorf("only %d of %d shuffles started with a tier 1 or 2 command", firstTier1, seeds)
	}
}

func TestShuffleReordersExampleIndex(t *testing.T) {
	c := loadFixed(t)
	_ = c.FuzzyExamples("", 1) // builds the index in the fixed order
	c.ShuffleByPopularity(7)
	hits := c.FuzzyExamples("", 1)
	if len(hits) != 1 || hits[0].Command != c.Entries[0].ID {
		t.Errorf("example list starts with %+v, want %s", hits, c.Entries[0].ID)
	}
}

func TestShuffleKeepsSearchMatches(t *testing.T) {
	c := loadFixed(t)
	count := len(c.Search("files"))
	c.ShuffleByPopularity(9)
	if got := len(c.Search("files")); got != count || count == 0 {
		t.Errorf("search matched %d commands after the shuffle, %d before", got, count)
	}
}
