package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ninegene/shell-explain/content"
	"github.com/ninegene/shell-explain/internal/catalog"
	"github.com/ninegene/shell-explain/internal/detect"
)

func newModel(t *testing.T, copied *[]string) *Model {
	t.Helper()
	c, err := catalog.Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	m := New(Env{
		Catalog: c,
		Select: func(e *catalog.Entry) (detect.Selection, error) {
			return detect.Selection{Implementation: "common"}, nil
		},
		Copy: func(text string) tea.Cmd {
			*copied = append(*copied, text)
			return nil
		},
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return m
}

func typeText(m *Model, s string) {
	for _, r := range s {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func press(m *Model, code rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: code})
	return cmd
}

func TestEmptyQueryListsEveryExample(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	want := m.env.Catalog.FuzzyExamples("", 0)
	if len(m.Examples()) != len(want) || len(want) == 0 {
		t.Fatalf("listed %d examples, want %d", len(m.Examples()), len(want))
	}
}

func TestTypingFuzzyFiltersExamples(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "tar")
	want := m.env.Catalog.FuzzyExamples("tar", 0)
	if len(want) == 0 || len(m.Examples()) != len(want) {
		t.Fatalf("list has %d examples, fuzzy search found %d", len(m.Examples()), len(want))
	}
	if m.Selected().Command != "tar" {
		t.Fatalf("first match is %q, want tar", m.Selected().Command)
	}
	// Letters that are not adjacent still match.
	m2 := newModel(t, &copied)
	typeText(m2, "extrct")
	if len(m2.Examples()) == 0 {
		t.Fatal("a fuzzy query should find examples")
	}
}

func TestEnterCopiesExactExampleCode(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "tar")
	first, second := m.hits[0].Code, m.hits[1].Code
	press(m, tea.KeyEnter)
	if len(copied) != 1 || copied[0] != first {
		t.Fatalf("copied %q, want %q", copied, first)
	}
	press(m, tea.KeyDown)
	m.Update(tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl})
	if len(copied) != 2 || copied[1] != second {
		t.Fatalf("copied %q, want the second example %q", copied, second)
	}
}

func TestSingleColumnView(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "grep")
	view := m.View().Content
	if strings.Contains(view, "│") || strings.Contains(view, "Commands ") {
		t.Fatalf("view should be one column:\n%s", view)
	}
	if !strings.Contains(view, "Examples 1/") || !strings.Contains(view, "▸ ") {
		t.Fatalf("view lacks the example list and marker:\n%s", view)
	}
}

func TestTabOpensReferenceAndEscReturns(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "tar")
	id := m.Selected().Command
	press(m, tea.KeyTab)
	if !m.showRef || !strings.Contains(m.View().Content, "Reference: "+id) {
		t.Fatalf("tab should open the reference of %s:\n%s", id, m.View().Content)
	}
	press(m, tea.KeyEscape)
	if m.showRef || m.input.Value() != "tar" {
		t.Fatal("esc should close the reference and keep the search")
	}
}

func TestEscapeClearsThenQuits(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "tar")
	if cmd := press(m, tea.KeyEscape); cmd != nil || m.input.Value() != "" {
		t.Fatal("first esc should clear the search without quitting")
	}
	if len(m.Examples()) != len(m.env.Catalog.FuzzyExamples("", 0)) {
		t.Fatal("clearing the search should list every example again")
	}
	cmd := press(m, tea.KeyEscape)
	if cmd == nil {
		t.Fatal("esc on an empty search should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("esc returned %T, want tea.QuitMsg", cmd())
	}
}

func TestNoMatchAndNarrowWindow(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	typeText(m, "zzqqxx")
	if m.Selected() != nil || !strings.Contains(m.View().Content, "No examples match") {
		t.Fatal("nonsense query should show the empty state")
	}
	press(m, tea.KeyEnter)
	if len(copied) != 0 {
		t.Fatal("nothing should be copied with no match")
	}
	m.input.SetValue("")
	m.refilter()
	for _, size := range [][2]int{{20, 8}, {1, 1}, {200, 60}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		_ = m.View()
		press(m, tea.KeyTab)
		_ = m.View()
		press(m, tea.KeyEscape)
	}
}

func TestPagingKeepsCursorInRange(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	press(m, tea.KeyPgDown)
	if m.cursor != m.body() {
		t.Fatalf("cursor %d after one page, want %d", m.cursor, m.body())
	}
	for range 5000 {
		press(m, tea.KeyPgDown)
	}
	if m.cursor != len(m.hits)-1 {
		t.Fatalf("cursor %d, want last %d", m.cursor, len(m.hits)-1)
	}
	press(m, tea.KeyPgUp)
	press(m, tea.KeyUp)
	if m.cursor < 0 {
		t.Fatal("cursor went negative")
	}
}

func TestDescriptionIsShownInFullBelowTheList(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	typeText(m, "find")
	h := m.Selected()
	words := strings.Fields(h.Description)
	view := m.View().Content
	lines := strings.Split(view, "\n")
	if len(lines) != 20 {
		t.Fatalf("view has %d rows, want the window height 20", len(lines))
	}
	panel := strings.Join(lines[len(lines)-detailRows:], " ")
	for _, w := range words {
		if !strings.Contains(panel, w) {
			t.Fatalf("description word %q missing from the panel %q", w, panel)
		}
	}
	if !strings.Contains(panel, strings.TrimSpace(firstLine(h.Code))) {
		t.Fatalf("panel should end with the example code, got %q", panel)
	}
}

func TestWrapWordsEllipsis(t *testing.T) {
	got := wrapWords("one two three four five six seven eight nine ten", 10, 2)
	if len(got) != 2 || !strings.HasSuffix(got[1], "…") {
		t.Fatalf("got %q", got)
	}
}

func TestCodeFollowsDescriptionWithoutBlankLines(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	typeText(m, "find")
	rows := m.detail()
	if len(rows) != detailRows || !strings.HasPrefix(rows[0], "# ") {
		t.Fatalf("panel %q", rows)
	}
	// A one-line description is followed at once by the code, then padding.
	if rows[1] != firstLine(m.Selected().Code) || rows[2] != "" || rows[3] != "" {
		t.Fatalf("code should sit right under a one-line description: %q", rows)
	}
}

func TestCopyResultGivesWayToKeyHints(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	_, cmd := m.Update(copiedMsg{how: "pbcopy"})
	if cmd == nil || !strings.Contains(m.View().Content, "Copied to pbcopy") {
		t.Fatal("the copy result should be shown with a timer to clear it")
	}
	// A second copy starts a new timer; the first timer must not clear it.
	first := m.statusSeq
	m.Update(copiedMsg{how: "pbcopy"})
	m.Update(clearStatusMsg{first})
	if !strings.Contains(m.View().Content, "Copied to pbcopy") {
		t.Fatal("a stale timer cleared a newer copy result")
	}
	m.Update(clearStatusMsg{m.statusSeq})
	view := m.View().Content
	if strings.Contains(view, "Copied to") || !strings.Contains(view, "enter copy") {
		t.Fatalf("key hints should return after the timer:\n%s", view)
	}
}
