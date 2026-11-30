package catalog

import (
	"sort"
	"strings"
)

// ExampleHit is one authored example that matched a search query.
type ExampleHit struct {
	Command        string `json:"command"`
	Title          string `json:"title"`
	Implementation string `json:"implementation"`
	Description    string `json:"description"`
	Short          string `json:"short,omitempty"`
	Code           string `json:"code"`

	rank, order int
	hay, lead   string
}

// exampleIndex returns every example with code, in catalog and authored
// order, parsing the Markdown once.
func (c *Catalog) exampleIndex() []ExampleHit {
	c.examplesOnce.Do(func() {
		for _, e := range c.Entries {
			seen := map[string]bool{}
			// Common sections come first so a shared example keeps the "common" label.
			sections := append([]Section(nil), e.Sections...)
			sort.SliceStable(sections, func(i, j int) bool {
				return sections[i].Implementation == "common" && sections[j].Implementation != "common"
			})
			for _, s := range sections {
				if !s.IsExamples() {
					continue
				}
				for _, ex := range ParseExamples(s.Markdown) {
					if ex.Code == "" || seen[ex.Code] {
						continue
					}
					seen[ex.Code] = true
					lead := strings.ToLower(ex.Description + " " + ex.Short)
					c.examples = append(c.examples, ExampleHit{
						Command: e.ID, Title: e.Title, Implementation: s.Implementation,
						Description: ex.Description, Short: ex.Short, Code: ex.Code,
						order: len(c.examples),
						lead:  lead,
						hay:   strings.ToLower(e.ID) + " " + lead + " " + strings.ToLower(ex.Code),
					})
				}
			}
		}
	})
	return c.examples
}

// SearchExamples returns the examples whose command name, description, short
// label and code together contain every word of query, case-insensitively.
// Examples whose description or label contains all the words rank before those
// matching only through the code; ties keep catalog and authored order. A limit
// of zero or less means no limit. Nothing is executed.
func (c *Catalog) SearchExamples(query string, limit int) []ExampleHit {
	terms := strings.Fields(strings.ToLower(query))
	hits := []ExampleHit{}
	if len(terms) == 0 {
		return hits
	}
	for _, h := range c.exampleIndex() {
		all, inLead := true, true
		for _, t := range terms {
			if !strings.Contains(h.hay, t) {
				all = false
				break
			}
			if !strings.Contains(h.lead, t) {
				inLead = false
			}
		}
		if !all {
			continue
		}
		if !inLead {
			h.rank = 1
		}
		hits = append(hits, h)
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		return hits[i].order < hits[j].order
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

// FuzzyExamples returns the examples that match every word of query as a
// fuzzy (in-order, not necessarily adjacent) match against the command name,
// the description or short label, or the code, best matches first; ties keep
// catalog and authored order. An empty query returns every example in that
// order. A limit of zero or less means no limit. Nothing is executed.
func (c *Catalog) FuzzyExamples(query string, limit int) []ExampleHit {
	terms := strings.Fields(strings.ToLower(query))
	index := c.exampleIndex()
	type scored struct {
		hit   ExampleHit
		score int
	}
	var found []scored
	for _, h := range index {
		total := 0
		for _, t := range terms {
			best := -1
			for _, f := range []struct {
				text  string
				bonus int
			}{{strings.ToLower(h.Command), 30}, {h.lead, 10}, {strings.ToLower(h.Code), 0}} {
				if s := fuzzyScore(t, f.text); s >= 0 {
					best = max(best, s+f.bonus)
				}
			}
			if best < 0 {
				total = -1
				break
			}
			total += best
		}
		if total >= 0 {
			found = append(found, scored{h, total})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].score > found[j].score })
	hits := make([]ExampleHit, 0, len(found))
	for _, f := range found {
		hits = append(hits, f.hit)
	}
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

// fuzzyScore scores how well term matches text (both lower case), or returns
// -1 when it does not. A substring match beats a scattered one, and matches at
// the start of a word or early in the text score higher. A scattered match
// must fit in a window of about twice the term's length, so short terms do not
// match unrelated long text.
func fuzzyScore(term, text string) int {
	if term == "" {
		return 0
	}
	if i := strings.Index(text, term); i >= 0 {
		rs := []rune(text[:i])
		score := 200 + 10*len([]rune(term)) - min(len(rs), 60)
		if len(rs) == 0 || !isWordRune(rs[len(rs)-1]) {
			score += 40
		}
		return score
	}
	tr, xr := []rune(term), []rune(text)
	first, last, score, prev := -1, -1, 0, -2
	ti := 0
	for i, r := range xr {
		if ti < len(tr) && r == tr[ti] {
			if first < 0 {
				first = i
			}
			last = i
			score += 10
			if i == prev+1 {
				score += 15
			}
			if i == 0 || !isWordRune(xr[i-1]) {
				score += 10
			}
			prev = i
			ti++
		}
	}
	if ti < len(tr) || last-first+1 > 2*len(tr)+2 {
		return -1
	}
	return score
}

func isWordRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127
}

// FuzzyPositions returns the rune indexes of text (lower case) that match term
// the way FuzzyExamples scores it: the first substring match, or else the
// leftmost in-order letters inside the window fuzzyScore allows. It returns nil
// when term does not match.
func FuzzyPositions(term, text string) []int {
	tr, xr := []rune(term), []rune(text)
	if len(tr) == 0 {
		return nil
	}
	if i := strings.Index(text, term); i >= 0 {
		start := len([]rune(text[:i]))
		pos := make([]int, len(tr))
		for k := range pos {
			pos[k] = start + k
		}
		return pos
	}
	var pos []int
	for i, r := range xr {
		if len(pos) < len(tr) && r == tr[len(pos)] {
			pos = append(pos, i)
		}
	}
	if len(pos) < len(tr) || pos[len(pos)-1]-pos[0]+1 > 2*len(tr)+2 {
		return nil
	}
	return pos
}
