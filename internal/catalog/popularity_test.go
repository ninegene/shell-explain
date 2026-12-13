package catalog

import (
	"slices"
	"strings"
	"testing"

	"github.com/ninegene/shell-explain/content"
)

func TestPopularityOrderTiesAreAlphabetical(t *testing.T) {
	es := []Entry{
		{Metadata: Metadata{ID: "zeta", Popularity: 1}},
		{Metadata: Metadata{ID: "beta", Popularity: 3}},
		{Metadata: Metadata{ID: "alpha", Popularity: 3}},
		{Metadata: Metadata{ID: "mid", Popularity: 2}},
	}
	slices.SortFunc(es, ComparePopularity)
	var got []string
	for _, e := range es {
		got = append(got, e.ID)
	}
	if want := "zeta mid alpha beta"; strings.Join(got, " ") != want {
		t.Errorf("order %v, want %s", got, want)
	}
}

func TestEveryCommandHasRankAndLoadSortsByIt(t *testing.T) {
	c, err := Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	for i, e := range c.Entries {
		if e.Popularity < MinPopularity || e.Popularity > MaxPopularity {
			t.Errorf("%s: popularity %d out of range", e.ID, e.Popularity)
		}
		if i > 0 && ComparePopularity(c.Entries[i-1], e) >= 0 {
			t.Errorf("%s follows %s out of order", e.ID, c.Entries[i-1].ID)
		}
	}
	// The default example list starts with the most popular command's examples.
	hits := c.FuzzyExamples("", 1)
	if len(hits) != 1 || hits[0].Command != c.Entries[0].ID {
		t.Errorf("default example list starts with %+v, want %s", hits, c.Entries[0].ID)
	}
}

func TestPopularityValidation(t *testing.T) {
	for _, tc := range []struct {
		line string
		ok   bool
	}{{"popularity: 1\n", true}, {"popularity: 5\n", true}, {"popularity: 0\n", false}, {"popularity: 6\n", false}, {"popularity: -1\n", false}, {"", false}} {
		src := "---\nschema_version: 1\nid: demo\ntitle: demo\nsummary: Fixture.\ntags: [test]\nimplementations: [upstream]\nupdated: 2026-12-12\n" + tc.line + "references:\n  - https://example.org/m\n---\n"
		// Only the front matter matters here; a body error means validation passed.
		_, err := Parse([]byte(src))
		bad := err != nil && strings.Contains(err.Error(), "popularity") || err != nil && strings.Contains(err.Error(), "cannot unmarshal")
		if tc.ok == bad {
			t.Errorf("%q: ok=%v, err=%v", tc.line, tc.ok, err)
		}
	}
}
