package tui

import (
	"regexp"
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

// search types words into the list's search prompt and keeps them.
func search(m *Model, words string) {
	typeText(m, "/")
	typeText(m, words)
	press(m, tea.KeyEnter)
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
	search(m, "tar")
	want := m.env.Catalog.FuzzyExamples("tar", 0)
	if len(want) == 0 || len(m.Examples()) != len(want) {
		t.Fatalf("list has %d examples, fuzzy search found %d", len(m.Examples()), len(want))
	}
	if m.Selected().Command != "tar" {
		t.Fatalf("first match is %q, want tar", m.Selected().Command)
	}
	// Letters that are not adjacent still match.
	m2 := newModel(t, &copied)
	search(m2, "extrct")
	if len(m2.Examples()) == 0 {
		t.Fatal("a fuzzy query should find examples")
	}
}

func TestYAndCtrlYCopyExactExampleCode(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "tar")
	first, second := m.hits[0].Code, m.hits[1].Code
	typeText(m, "y") // browsing, so y is a command, not search text
	if m.input.Value() != "tar" {
		t.Fatalf("y must not be typed into the search: %q", m.input.Value())
	}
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
	search(m, "grep")
	view := m.View().Content
	if strings.Contains(view, "│") || strings.Contains(view, "Commands ") {
		t.Fatalf("view should be one column:\n%s", view)
	}
	if !strings.Contains(view, "Examples 1/") || !strings.Contains(view, "▶ ") {
		t.Fatalf("view lacks the example list and marker:\n%s", view)
	}
}

func TestTabOpensReferenceAndBackspaceOrEscReturns(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "tar")
	id := m.Selected().Command
	press(m, tea.KeyEnter) // enter no longer opens anything in the list
	if m.showRef {
		t.Fatal("enter must not open the reference; tab does")
	}
	press(m, tea.KeyTab)
	if !m.showRef || !strings.Contains(m.View().Content, "Reference: "+id) {
		t.Fatalf("tab should open the reference of %s:\n%s", id, m.View().Content)
	}
	press(m, tea.KeyBackspace)
	if m.showRef || m.input.Value() != "tar" {
		t.Fatal("backspace should close the reference and keep the search")
	}
	press(m, tea.KeyTab)
	press(m, tea.KeyEscape)
	if m.showRef {
		t.Fatal("esc should close the reference too")
	}
}

func TestSlashAndQuestionMarkOpenTheSearchPrompt(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	all := len(m.Examples())
	typeText(m, "grep") // browsing: letters are commands and change nothing
	if len(m.Examples()) != all || m.input.Value() != "" || m.searching {
		t.Fatal("letters must not search while browsing")
	}
	for _, key := range []string{"/", "?"} {
		typeText(m, key)
		if !m.searching || m.input.Prompt != key {
			t.Fatalf("%s should open the search prompt", key)
		}
		typeText(m, "tar")
		if len(m.Examples()) >= all || m.Selected().Command != "tar" {
			t.Fatalf("typing in the prompt should narrow the list to tar: %d", len(m.Examples()))
		}
		press(m, tea.KeyEscape) // cancel: back to the full list
		if m.searching || len(m.Examples()) != all {
			t.Fatalf("esc in the prompt should restore the earlier list (%d of %d)", len(m.Examples()), all)
		}
	}
	// Enter keeps the search, esc then clears it, a second esc quits.
	typeText(m, "/")
	typeText(m, "tar")
	press(m, tea.KeyEnter)
	if m.searching || m.committed != "tar" || len(m.Examples()) >= all {
		t.Fatal("enter should keep the search")
	}
	if !strings.Contains(ansiRE.ReplaceAllString(m.View().Content, ""), "search: tar") {
		t.Fatalf("the kept search should be shown:\n%s", m.View().Content)
	}
	// Tab straight from the prompt opens the reference.
	typeText(m, "/")
	typeText(m, "gre")
	press(m, tea.KeyTab)
	if !m.showRef || m.searching {
		t.Fatal("tab in the prompt should keep the search and open the reference")
	}
}

func TestEscapeClearsThenQuits(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "tar")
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
	search(m, "zzqqxx")
	if m.Selected() != nil || !strings.Contains(m.View().Content, "No examples match") {
		t.Fatal("nonsense query should show the empty state")
	}
	typeText(m, "y")
	press(m, tea.KeyTab)
	if len(copied) != 0 || m.showRef {
		t.Fatal("nothing should be copied or opened with no match")
	}
	m.input.SetValue("")
	m.committed = ""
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
	if strings.Contains(view, "Copied to") || !strings.Contains(view, "tab full reference") {
		t.Fatalf("key hints should return after the timer:\n%s", view)
	}
}

// openTar searches for tar, opens the reference and returns the model.
func openTar(t *testing.T, copied *[]string) *Model {
	t.Helper()
	m := newModel(t, copied)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	search(m, "tar")
	press(m, tea.KeyTab)
	if !m.showRef {
		t.Fatal("tab should open the reference")
	}
	return m
}

func TestReferenceStartsOnTheChosenExampleAndYCopiesIt(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	want := m.refExamples[m.refEx[m.refCur]].Code
	if want != m.hits[0].Code {
		t.Fatalf("selected line holds %q, want the chosen example %q", want, m.hits[0].Code)
	}
	if !strings.Contains(m.View().Content, "▶ ") || !strings.Contains(m.View().Content, "y copy this example") {
		t.Fatalf("selected-line marker or copy hint missing:\n%s", m.View().Content)
	}
	m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if len(copied) != 1 || copied[0] != want {
		t.Fatalf("copied %q, want %q", copied, want)
	}
}

func TestYDoesNothingOutsideExamples(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	if m.refCur != 0 || m.refEx[0] >= 0 {
		t.Fatalf("line 0 should be plain text (cursor %d)", m.refCur)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd != nil || len(copied) != 0 || m.status != "" {
		t.Fatalf("y on a non-example line must do nothing: copied %q status %q", copied, m.status)
	}
	if strings.Contains(m.View().Content, "y copy this example") {
		t.Fatal("the copy hint should only show on example lines")
	}
}

func TestReferenceCursorMovesAndScrolls(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 8})
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	for range 30 {
		m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	}
	if m.refCur != 30 || m.refCur < m.refTop || m.refCur >= m.refTop+m.refHeight() {
		t.Fatalf("cursor %d outside the window starting at %d", m.refCur, m.refTop)
	}
	m.Update(tea.KeyPressMsg{Code: 'G', Text: "G"})
	if m.refCur != len(m.refLines)-1 {
		t.Fatalf("G should select the last line, got %d", m.refCur)
	}
}

func TestReferenceSearchForwardBackward(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	if !m.refSearching || !strings.Contains(m.View().Content, "/") {
		t.Fatal("/ should open the search prompt")
	}
	typeText(m, "EXTRACT") // a capital letter makes the search case-sensitive
	press(m, tea.KeyEnter)
	if m.refSearching || !strings.Contains(m.status, "Pattern not found") {
		t.Fatalf("capitalised word should not match, status %q", m.status)
	}
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	typeText(m, "extract")
	press(m, tea.KeyEnter)
	first := m.refCur
	if first == 0 || !strings.Contains(strings.ToLower(m.refPlain[first]), "extract") {
		t.Fatalf("search should select a line with the text, got line %d %q", first, m.refPlain[first])
	}
	m.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	second := m.refCur
	m.Update(tea.KeyPressMsg{Code: 'N', Text: "N"})
	if second == first || m.refCur != first {
		t.Fatalf("n then N should return to the first match (%d, %d, %d)", first, second, m.refCur)
	}
	// "?" searches backward: from the second match it lands on the first.
	m.refCur = second
	m.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	typeText(m, "extract")
	press(m, tea.KeyEnter)
	if m.refCur != first {
		t.Fatalf("? from line %d should reach the earlier match %d, got %d", second, first, m.refCur)
	}
	// Esc cancels the prompt without leaving the reference.
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	press(m, tea.KeyEscape)
	if m.refSearching || !m.showRef {
		t.Fatal("esc in the search prompt should only close the prompt")
	}
}

func TestEnterOnLinkLineOpensIt(t *testing.T) {
	var copied, opened []string
	m := newModel(t, &copied)
	m.env.Open = func(url string) tea.Cmd { opened = append(opened, url); return nil }
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	search(m, "tar")
	press(m, tea.KeyTab)
	// A line without a link: enter only moves down, and opens nothing.
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	press(m, tea.KeyEnter)
	if len(opened) != 0 || m.refCur != 1 {
		t.Fatalf("enter on plain text opened %q or did not move (cursor %d)", opened, m.refCur)
	}
	line := -1
	for i, l := range m.refPlain {
		if strings.HasPrefix(l, "https://") {
			line = i
			break
		}
	}
	if line < 0 {
		t.Fatal("tar reference should list a link")
	}
	m.refCur = line
	m.refShow()
	if !strings.Contains(m.View().Content, "enter open link") {
		t.Fatal("the hint should offer to open the link")
	}
	press(m, tea.KeyEnter)
	if len(opened) != 1 || opened[0] != m.refPlain[line] || m.refCur != line {
		t.Fatalf("opened %q, want %q on line %d (cursor %d)", opened, m.refPlain[line], line, m.refCur)
	}
	// A link with trailing text and punctuation opens without the punctuation.
	m.refPlain[line] = "More:  https://example.org/a/b."
	if got := m.refURL(); got != "https://example.org/a/b" {
		t.Fatalf("refURL = %q", got)
	}
	m.Update(openedMsg{url: "https://example.org"})
	if !strings.Contains(m.View().Content, "Opened https://example.org") {
		t.Fatal("the result should be shown")
	}
}

func TestHighlightLine(t *testing.T) {
	got := highlightLine("\x1b[32mfoo Bar baz\x1b[0m bar", "bar", true, false)
	want := "\x1b[32mfoo \x1b[7mBar\x1b[27m baz\x1b[0m \x1b[7mbar\x1b[27m"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if highlightLine("foo Bar", "bar", false, false) != "foo Bar" {
		t.Fatal("a case-sensitive search must not match different case")
	}
	if ansiRE.ReplaceAllString(highlightLine("a\x1b[1mbc\x1b[0md", "bc", false, false), "") != "abcd" {
		t.Fatal("highlighting must not change the visible text")
	}
}

func TestListSearchHighlightsMatches(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.env.Color = true
	others := func() string { // every row except the selected one
		var rows []string
		for _, l := range strings.Split(m.View().Content, "\n") {
			if !strings.HasPrefix(ansiRE.ReplaceAllString(l, ""), "▶ ") {
				rows = append(rows, l)
			}
		}
		return strings.Join(rows, "\n")
	}
	if strings.Contains(others(), "\x1b[7m") {
		t.Fatal("nothing should be highlighted without a search")
	}
	search(m, "tar")
	if !strings.Contains(others(), "\x1b[7m") {
		t.Fatal("matching letters should be highlighted in reverse video")
	}
	m.env.Color = false
	if regexp.MustCompile("\x1b\\[[0-9;]*7m").MatchString(m.View().Content) {
		t.Fatal("no reverse video without color")
	}
}

func TestReferenceSearchHighlightsMatches(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.env.Color = true
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	search(m, "tar")
	press(m, tea.KeyTab)
	before := m.View().Content
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	typeText(m, "archive")
	press(m, tea.KeyEnter)
	view := m.View().Content
	// The match is on the selected line, which is a reverse-video bar already,
	// so there it is bold and underlined.
	if strings.Contains(before, "archive\x1b[22;24m") || !strings.Contains(view, "\x1b[1;4m") || !strings.Contains(view, "\x1b[22;24m") {
		t.Fatalf("search text should be highlighted after the search:\n%s", view)
	}
}

func TestSelectedLineStaysInTheMiddle(t *testing.T) {
	for _, c := range []struct{ cur, h, total, want int }{
		{0, 10, 100, 0},   // at the top it cannot be centered
		{5, 10, 100, 0},   // just below the middle of the first screen
		{50, 10, 100, 45}, // in the middle of the content: row 5 of 10
		{99, 10, 100, 90}, // at the end it cannot be centered
		{3, 10, 4, 0},     // content shorter than the window
	} {
		if got := centerTop(c.cur, c.h, c.total); got != c.want {
			t.Errorf("centerTop(%d, %d, %d) = %d, want %d", c.cur, c.h, c.total, got, c.want)
		}
	}
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	for range 30 {
		m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	}
	if got := m.refCur - m.refTop; got != m.refHeight()/2 {
		t.Fatalf("reference line is %d rows from the top, want the middle (%d)", got, m.refHeight()/2)
	}
	// The same in the list.
	m.showRef = false
	m.cursor = 40
	view := strings.Split(m.View().Content, "\n")
	row := -1
	for i, l := range view {
		if strings.HasPrefix(l, "▶ ") {
			row = i - 2 // below the search line and the title
		}
	}
	// List rows have different heights (a use case is a comment plus its
	// commands), so the selection is centered by lines and lands within a row or
	// two of the exact middle. Which rows sit above it depends on the catalog, so
	// check the middle half of the window instead of one exact row.
	if body := m.body(); row < body/4 || row > body*3/4 {
		t.Fatalf("list selection is on row %d, want the middle half of the %d rows", row, body)
	}
}

func TestSelectedLineIsAFullWidthBar(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.env.Color = true
	m.Update(tea.WindowSizeMsg{Width: 70, Height: 20})
	m.openReference() // render again with color
	selected := 0
	for _, l := range strings.Split(m.View().Content, "\n") {
		plain := ansiRE.ReplaceAllString(l, "")
		if !strings.HasPrefix(plain, "▶ ") {
			continue
		}
		selected++
		if !strings.HasPrefix(l, "\x1b[7m") || !strings.HasSuffix(l, "\x1b[0m") || len([]rune(plain)) != 70 {
			t.Fatalf("the selected line should be a reverse-video bar 70 columns wide: %q (%d)", l, len([]rune(plain)))
		}
	}
	if selected != 1 {
		t.Fatalf("%d selected lines, want 1", selected)
	}
	// Colors inside the line must not end the bar.
	got := (&Model{env: Env{Color: true}, width: 20}).bar("▶ a\x1b[0mb", "ab")
	if got != "\x1b[7m▶ a\x1b[0m\x1b[7mb"+strings.Repeat(" ", 16)+"\x1b[0m" {
		t.Fatalf("bar = %q", got)
	}
	// The list's selected row is reversed across the whole width too.
	m.showRef = false
	for _, l := range strings.Split(m.View().Content, "\n") {
		if plain := ansiRE.ReplaceAllString(l, ""); strings.HasPrefix(plain, "▶ ") {
			if !strings.Contains(l, "7m") || len([]rune(plain)) != 70 {
				t.Fatalf("list row %q (%d columns)", l, len([]rune(plain)))
			}
		}
	}
}

func TestResizeKeepsTheSelectedReferenceLine(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	for range 12 {
		m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	}
	want := m.refCur
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if !m.showRef || m.refCur != want {
		t.Fatalf("resize moved the selected line from %d to %d (reference open: %v)", want, m.refCur, m.showRef)
	}
}

func TestResizeKeepsTheReferenceSearchPromptOpen(t *testing.T) {
	var copied []string
	m := openTar(t, &copied)
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	typeText(m, "arch")
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	if !m.refSearching || m.refSearch.Value() != "arch" {
		t.Fatalf("resize closed the search prompt (open %v, text %q)", m.refSearching, m.refSearch.Value())
	}
	press(m, tea.KeyEnter)
	if m.refQuery != "arch" {
		t.Fatalf("the search typed before the resize should still run, got %q", m.refQuery)
	}
}

func TestUseCaseRowShowsQuestionAndCommands(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "git create repo")
	sel := m.Selected()
	if sel == nil || sel.Question == "" {
		t.Fatalf("selected %+v, want a use case", sel)
	}
	view := m.View().Content
	for _, want := range []string{"How do I create a Git repo?", "mkdir my-repo", "cd my-repo", "git init"} {
		if !strings.Contains(view, want) {
			t.Errorf("view lacks %q:\n%s", want, view)
		}
	}
	if got := strings.Count(view, "\n") + 1; got != m.height {
		t.Errorf("view has %d lines, want the %d of the window", got, m.height)
	}
}

func TestUseCaseWindowKeepsSelectionOnScreen(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "git")
	for i := 0; i < len(m.hits); i++ {
		m.cursor = i
		first := m.window(m.body())
		lines := 0
		for j := first; j <= i; j++ {
			lines += m.rowHeight(m.hits[j])
		}
		if lines > m.body() && first != i {
			t.Fatalf("selected hit %d is below the window (first %d, %d lines for %d)", i, first, lines, m.body())
		}
	}
}

func TestUseCaseQuestionIsCommentColored(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.env.Color = true
	search(m, "git create repo")
	if m.hits[0].Question == "" {
		t.Fatalf("first hit %+v, want a use case", m.hits[0])
	}
	m.cursor = 1 // select another row, so the first use case is drawn unselected
	var question, command string
	for _, l := range strings.Split(m.View().Content, "\n") {
		plain := strings.TrimSpace(ansiRE.ReplaceAllString(l, ""))
		switch {
		case strings.HasPrefix(plain, "# "+m.hits[0].Question):
			question = l
		case plain == "git init":
			command = l
		}
	}
	if !strings.Contains(question, "\x1b[32m") {
		t.Errorf("question line %q should be green like example comments", question)
	}
	if strings.Contains(command, "\x1b[32m") {
		t.Errorf("command line %q should not be green", command)
	}
}

func TestSelectedUseCaseHighlightsOnlyItsCommands(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.env.Color = true
	search(m, "git create repo")
	sel := m.Selected()
	if sel == nil || sel.Question == "" {
		t.Fatalf("selected %+v, want a use case", sel)
	}
	reversed := func(l string) bool { return regexp.MustCompile("\x1b\\[[0-9;]*7m").MatchString(l) }
	var question, first, other string
	for _, l := range strings.Split(m.View().Content, "\n") {
		plain := ansiRE.ReplaceAllString(l, "")
		switch {
		case strings.Contains(plain, sel.Question):
			question = l
		case strings.Contains(plain, "mkdir my-repo"):
			first = l
		case strings.Contains(plain, "git init"):
			other = l
		}
	}
	if strings.Contains(question, "▶") || reversed(question) {
		t.Errorf("question line %q should be neither marked nor reversed", question)
	}
	if !strings.Contains(first, "▶") || !reversed(first) {
		t.Errorf("first command line %q should carry the marker and the bar", first)
	}
	if strings.Contains(other, "▶") || !reversed(other) {
		t.Errorf("later command line %q should be in the bar without a marker", other)
	}
}

func TestPlainGitExampleIsStackedWithItsComment(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	search(m, "git inside repository scripts")
	sel := m.Selected()
	if sel == nil || sel.Question != "" || !sel.Stacked {
		t.Fatalf("selected %+v, want a plain example of a page with use cases", sel)
	}
	lines := strings.Split(m.View().Content, "\n")
	for i, l := range lines {
		if strings.Contains(l, "git rev-parse --is-inside-work-tree") {
			if !strings.HasPrefix(l, "▶ ") || i == 0 || !strings.HasPrefix(strings.TrimSpace(lines[i-1]), "# Ask whether you are inside a repository") {
				t.Fatalf("command line %q should follow its comment line %q", l, lines[i-1])
			}
			return
		}
	}
	t.Fatalf("view lacks the command:\n%s", m.View().Content)
}

func TestStackedCommentBreaksLongDescriptions(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	m.width = 40
	h := catalog.ExampleHit{Description: "Give a command a short name with a command alias; here `st` stands for `status`, set for this one call with `-c`:", Code: "git st", Stacked: true}
	got := m.comment(h)
	if len(got) < 2 {
		t.Fatalf("comment %q should break over several lines", got)
	}
	for _, l := range got {
		if !strings.HasPrefix(l, "# ") || len([]rune(l)) > m.width-2 {
			t.Errorf("comment line %q should start with # and fit the width", l)
		}
	}
}

func TestUpdateHintAppearsOnlyWhenKnownAndNeverBlocks(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	if cmd := m.Init(); cmd == nil {
		t.Fatal("Init should return the blink command")
	}
	if strings.Contains(m.View().Content, "update available") {
		t.Fatal("no hint without a check")
	}
	// A check that never finishes must not block Init, Update or View.
	block := make(chan struct{})
	defer close(block)
	m.env.UpdateHint = func() string { <-block; return "update available: v9.9.9" }
	m.Init() // returns commands without running them
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if strings.Contains(m.View().Content, "v9.9.9") {
		t.Fatal("hint shown before the check finished")
	}
	// The result arrives as a message.
	m.env.UpdateHint = func() string { return "update available: v0.3.0" }
	msg := m.checkUpdate()()
	m.Update(msg)
	if !strings.Contains(m.View().Content, "update available: v0.3.0") {
		t.Fatalf("hint missing:\n%s", m.View().Content)
	}
	// An empty result (current, offline, opted out) shows nothing.
	m.Update(updateHintMsg(""))
	if strings.Contains(m.View().Content, "update available") {
		t.Fatal("empty hint should clear")
	}
	// Narrow terminals keep the title and drop the hint.
	m.Update(updateHintMsg("update available: v0.3.0"))
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 20})
	if strings.Contains(m.View().Content, "update available") {
		t.Fatal("hint should be dropped when it does not fit")
	}
}

func TestDefaultListFollowsPopularityOrder(t *testing.T) {
	var copied []string
	m := newModel(t, &copied)
	// Before any search text, examples are grouped by command in the catalog's
	// popularity order (tier, then name).
	var order []string
	for _, h := range m.hits {
		if len(order) == 0 || order[len(order)-1] != h.Command {
			order = append(order, h.Command)
		}
	}
	rank := map[string]int{}
	for _, e := range m.env.Catalog.Entries {
		rank[e.ID] = e.Popularity
	}
	for i := 1; i < len(order); i++ {
		a, b := order[i-1], order[i]
		if rank[a] > rank[b] || rank[a] == rank[b] && a > b {
			t.Fatalf("%s listed before %s", a, b)
		}
	}
	if rank[order[0]] != 1 {
		t.Errorf("list starts with tier %d command %s", rank[order[0]], order[0])
	}
}
