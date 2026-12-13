// Package tui implements `explain browse`, an interactive terminal browser over
// the same catalog and renderer as the command line. It shows one list of every
// example, filtered by fuzzy search as you type, and never executes them.
package tui

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ninegene/shell-explain/internal/catalog"
	"github.com/ninegene/shell-explain/internal/cli"
	"github.com/ninegene/shell-explain/internal/detect"
)

// Env is what the browser needs from the rest of the program.
type Env struct {
	Catalog *catalog.Catalog
	// Select chooses the documentation for a command; it must not start processes.
	Select func(e *catalog.Entry) (detect.Selection, error)
	// Copy returns the command that puts text on the clipboard.
	Copy func(text string) tea.Cmd
	// Open returns the command that opens a web link in the browser.
	Open  func(url string) tea.Cmd
	Color bool
	Query string
	// UpdateHint, when set, runs once in the background and returns a short
	// hint such as "update available: v0.3.0", or "" for none. See update.go.
	UpdateHint func() string
}

// statusDuration is how long a copy result replaces the key hints.
const statusDuration = 2 * time.Second

// clearStatusMsg removes the copy result shown for sequence number seq.
type clearStatusMsg struct{ seq int }

// Model is the Bubble Tea model for the browser. There is one list; the full
// reference for the highlighted example's command replaces it while open.
type Model struct {
	env   Env
	input textinput.Model

	width, height int
	hits          []catalog.ExampleHit
	cursor        int
	showRef       bool
	refID         string
	refLines      []string // rendered reference, one entry per screen line
	refPlain      []string // the same lines without color codes, for searching
	refEx         []int    // per line: index into refExamples, or -1
	refExamples   []catalog.Example
	refCur        int // the selected line
	refTop        int // first line on screen
	refSearching  bool
	refSearch     textinput.Model
	refQuery      string
	refDir        int    // +1 for "/", -1 for "?"
	searching     bool   // the list's search prompt has the keyboard
	committed     string // the search kept when the prompt was last closed with enter
	sels          map[string]detect.Selection
	status        string
	updateHint    string // set by the background update check, see update.go
	statusSeq     int    // identifies the latest copy result, so an old timer cannot clear a newer one
}

// New returns a browser listing every example, filtered by env.Query.
func New(env Env) *Model {
	if env.Copy == nil {
		env.Copy = CopyToClipboard
	}
	if env.Open == nil {
		env.Open = OpenURL
	}
	in := textinput.New()
	in.Prompt = "search: "
	in.Placeholder = "a command, or what you want to do"
	in.SetValue(env.Query)
	in.CursorEnd()
	in.Blur()
	m := &Model{env: env, input: in, refSearch: textinput.New(), refDir: 1, sels: map[string]detect.Selection{}, width: 80, height: 24}
	m.committed = env.Query
	m.layout()
	m.refilter()
	return m
}

// Selected returns the highlighted example, if any.
func (m *Model) Selected() *catalog.ExampleHit {
	if m.cursor < 0 || m.cursor >= len(m.hits) {
		return nil
	}
	return &m.hits[m.cursor]
}

// Examples returns the code of every listed example, in order.
func (m *Model) Examples() []string {
	codes := make([]string, len(m.hits))
	for i, h := range m.hits {
		codes[i] = h.Code
	}
	return codes
}

func (m *Model) Init() tea.Cmd { return tea.Batch(textinput.Blink, m.checkUpdate()) }

// body is the number of list rows: what is left after the search line, the
// title and the key hints.
func (m *Model) body() int { return max(m.height-3, 3) }

func (m *Model) layout() {
	m.input.SetWidth(max(m.width-len(m.input.Prompt)-1, 10))
	m.refSearch.SetWidth(max(m.width-2, 10))
}

// refilter lists the examples that fuzzy-match the query, best first.
func (m *Model) refilter() {
	m.hits = m.env.Catalog.FuzzyExamples(strings.TrimSpace(m.input.Value()), 0)
	m.cursor = 0
}

func (m *Model) move(delta int) {
	if len(m.hits) == 0 {
		return
	}
	m.cursor = min(max(m.cursor+delta, 0), len(m.hits)-1)
	m.status = ""
}

func (m *Model) copySelected() tea.Cmd {
	h := m.Selected()
	if h == nil {
		m.status = "No example to copy"
		return nil
	}
	m.status = "Copying…"
	return m.env.Copy(h.Code)
}

// refHeight is the number of reference lines on screen: the title and the
// bottom row (key hints or the search prompt) take the other two.
func (m *Model) refHeight() int { return max(m.height-2, 1) }

// openReference shows the full reference of the highlighted example's command
// with the selected line on that example.
func (m *Model) openReference() {
	h := m.Selected()
	if h == nil {
		return
	}
	for i := range m.env.Catalog.Entries {
		e := &m.env.Catalog.Entries[i]
		if e.ID != h.Command {
			continue
		}
		sel, ok := m.sels[e.ID]
		if !ok {
			var err error
			if sel, err = m.env.Select(e); err != nil {
				m.status = "Cannot select documentation for " + e.ID + ": " + err.Error()
				return
			}
			m.sels[e.ID] = sel
		}
		text, err := cli.RenderLookup(m.env.Catalog, e, sel, cli.LookupOptions{Details: true, Width: max(m.width-2, 10), Color: m.env.Color, Heading: m.dim})
		if err != nil {
			m.status = err.Error()
			return
		}
		m.refLines = strings.Split(strings.TrimRight(text, "\n"), "\n")
		m.refPlain = make([]string, len(m.refLines))
		for i, l := range m.refLines {
			m.refPlain[i] = ansiRE.ReplaceAllString(l, "")
		}
		m.refExamples = nil
		for _, sec := range sectionsOf(e, sel) {
			m.refExamples = append(m.refExamples, sec.Examples()...)
		}
		m.refExamples = slices.DeleteFunc(m.refExamples, func(x catalog.Example) bool { return x.Code == "" })
		// Tie each example to the lines that show its code, in order.
		m.refEx = make([]int, len(m.refLines))
		for i := range m.refEx {
			m.refEx[i] = -1
		}
		m.refCur, m.refTop, m.refSearching = 0, 0, false
		from := 0
		for n, ex := range m.refExamples {
			want := strings.TrimSpace(firstLine(ex.Code))
			for j := from; j < len(m.refPlain); j++ {
				if !strings.Contains(m.refPlain[j], want) {
					continue
				}
				span := strings.Count(ex.Code, "\n") + 1
				for k := j; k < min(j+span, len(m.refEx)); k++ {
					m.refEx[k] = n
				}
				if ex.Code == h.Code && m.refCur == 0 {
					m.refCur = j
				}
				from = j + span
				break
			}
		}
		m.refID, m.showRef, m.status = e.ID, true, ""
		m.refShow()
		return
	}
}

// centerTop returns the first visible row that puts row cur in the middle of
// a window of height rows over total rows, without scrolling past either end.
func centerTop(cur, height, total int) int {
	return min(max(cur-height/2, 0), max(total-height, 0))
}

// refShow keeps the selected line in the middle of the screen.
func (m *Model) refShow() {
	m.refCur = min(max(m.refCur, 0), max(len(m.refLines)-1, 0))
	m.refTop = centerTop(m.refCur, m.refHeight(), len(m.refLines))
}

func (m *Model) refMove(delta int) {
	m.refCur += delta
	m.status = ""
	m.refShow()
}

var urlRE = regexp.MustCompile(`https?://[^\s<>"']+`)

// refURL returns the first web link on the selected line, or "".
func (m *Model) refURL() string {
	if m.refCur < 0 || m.refCur >= len(m.refPlain) {
		return ""
	}
	u := urlRE.FindString(m.refPlain[m.refCur])
	return strings.TrimRight(u, ".,;:)]")
}

// copyRefLine copies the example whose code is on the selected line; on any
// other line it does nothing.
func (m *Model) copyRefLine() tea.Cmd {
	if m.refCur < 0 || m.refCur >= len(m.refEx) || m.refEx[m.refCur] < 0 {
		return nil
	}
	m.status = "Copying…"
	return m.env.Copy(m.refExamples[m.refEx[m.refCur]].Code)
}

// refFind moves the selected line to the next line in direction dir (from the
// selected one, wrapping around) that contains the last search text. A search
// is case-insensitive unless it contains a capital letter, like less -i.
func (m *Model) refFind(dir int) {
	q := m.refQuery
	if q == "" {
		m.status = "No previous search"
		return
	}
	fold := q == strings.ToLower(q)
	hit := func(i int) bool {
		if fold {
			return strings.Contains(strings.ToLower(m.refPlain[i]), q)
		}
		return strings.Contains(m.refPlain[i], q)
	}
	n := len(m.refPlain)
	total := 0
	for i := range n {
		if hit(i) {
			total++
		}
	}
	prefix := "/"
	if m.refDir < 0 {
		prefix = "?"
	}
	if total == 0 {
		m.status = "Pattern not found: " + q
		return
	}
	for k := 1; k <= n; k++ {
		if i := ((m.refCur+dir*k)%n + n) % n; hit(i) {
			m.refCur = i
			pos := 0
			for j := 0; j <= i; j++ {
				if hit(j) {
					pos++
				}
			}
			m.status = fmt.Sprintf("%s%s  line %d of %d matching", prefix, q, pos, total)
			m.refShow()
			return
		}
	}
}

// startSearch opens the search prompt: "/" looks forward, "?" backward.
func (m *Model) startSearch(dir int) tea.Cmd {
	m.refDir, m.refSearching, m.status = dir, true, ""
	m.refSearch.Prompt = "/"
	if dir < 0 {
		m.refSearch.Prompt = "?"
	}
	m.refSearch.SetValue("")
	return m.refSearch.Focus()
}

func sectionsOf(e *catalog.Entry, sel detect.Selection) []catalog.Section {
	sections, err := e.Select(sel.Implementation, "")
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(sections, func(s catalog.Section) bool { return !s.HasExamples() })
}

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

func (m *Model) dim(s string) string {
	if m.env.Color {
		return lipgloss.NewStyle().Faint(true).Render(s)
	}
	return s
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		if m.showRef {
			// Render again for the new width, but stay on the line the reader
			// was on (the line numbers can change when the text wraps again).
			cur, searching := m.refCur, m.refSearching
			m.openReference()
			m.refCur, m.refSearching = cur, searching
			m.refShow()
		}
		return m, nil
	case updateHintMsg:
		m.updateHint = string(msg)
		return m, nil
	case copiedMsg:
		if msg.err != nil {
			m.status = "Copy failed: " + msg.err.Error()
		} else {
			m.status = "Copied to " + msg.how
		}
		// Show the result briefly, then bring the key hints back.
		m.statusSeq++
		seq := m.statusSeq
		return m, tea.Tick(statusDuration, func(time.Time) tea.Msg { return clearStatusMsg{seq} })
	case openedMsg:
		if msg.err != nil {
			m.status = "Cannot open " + msg.url + ": " + msg.err.Error()
		} else {
			m.status = "Opened " + msg.url
		}
		m.statusSeq++
		seq := m.statusSeq
		return m, tea.Tick(statusDuration, func(time.Time) tea.Msg { return clearStatusMsg{seq} })
	case clearStatusMsg:
		if msg.seq == m.statusSeq {
			m.status = ""
		}
		return m, nil
	case tea.KeyPressMsg:
		if m.showRef {
			return m.refKey(msg)
		}
		return m.key(msg)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) refKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if m.refSearching {
		switch k {
		case "ctrl+c", "ctrl+d":
			return m, tea.Quit
		case "esc":
			m.refSearching = false
			return m, nil
		case "enter":
			m.refSearching = false
			if v := m.refSearch.Value(); v != "" {
				m.refQuery = v
			}
			m.refFind(m.refDir)
			return m, nil
		}
		var cmd tea.Cmd
		m.refSearch, cmd = m.refSearch.Update(msg)
		return m, cmd
	}
	switch k {
	case "ctrl+c", "ctrl+d":
		return m, tea.Quit
	case "esc", "tab", "q", "backspace":
		m.showRef = false
		m.status = ""
	case "y", "ctrl+y":
		return m, m.copyRefLine()
	case "/":
		return m, m.startSearch(1)
	case "?":
		return m, m.startSearch(-1)
	case "n":
		m.refFind(m.refDir)
	case "N":
		m.refFind(-m.refDir)
	case "enter":
		// Enter opens the link on the selected line; elsewhere it moves down.
		if url := m.refURL(); url != "" {
			m.status = "Opening " + url + "…"
			return m, m.env.Open(url)
		}
		m.refMove(1)
	case "down", "j", "ctrl+n":
		m.refMove(1)
	case "up", "k", "ctrl+p":
		m.refMove(-1)
	case "pgdown", "space", " ", "f":
		m.refMove(m.refHeight())
	case "pgup", "b":
		m.refMove(-m.refHeight())
	case "g", "home":
		m.refMove(-len(m.refLines))
	case "G", "end":
		m.refMove(len(m.refLines))
	}
	return m, nil
}

func (m *Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	switch k {
	case "ctrl+c", "ctrl+d":
		return m, tea.Quit
	case "ctrl+y":
		return m, m.copySelected()
	case "tab":
		m.endSearch(true)
		m.openReference()
		return m, nil
	case "ctrl+n", "down":
		m.move(1)
		return m, nil
	case "ctrl+p", "up":
		m.move(-1)
		return m, nil
	case "pgdown":
		m.move(m.body())
		return m, nil
	case "pgup":
		m.move(-m.body())
		return m, nil
	}
	if m.searching {
		switch k {
		case "enter":
			m.endSearch(true)
			return m, nil
		case "esc":
			m.endSearch(false)
			return m, nil
		}
		before := m.input.Value()
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if m.input.Value() != before {
			m.status = ""
			m.refilter()
		}
		return m, cmd
	}
	// Browsing: every letter is a command, so nothing is typed by accident.
	switch k {
	case "/", "?":
		m.searching, m.status = true, ""
		m.input.Prompt = k
		return m, m.input.Focus()
	case "y":
		return m, m.copySelected()
	case "j", "space", " ":
		if k == "j" {
			m.move(1)
		} else {
			m.move(m.body())
		}
	case "k":
		m.move(-1)
	case "g", "home":
		m.move(-len(m.hits))
	case "G", "end":
		m.move(len(m.hits))
	case "esc":
		if m.committed != "" {
			m.committed = ""
			m.input.SetValue("")
			m.refilter()
			return m, nil
		}
		return m, tea.Quit
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// endSearch closes the search prompt. With keep, the words typed stay as the
// filter; without, the filter goes back to what it was before the prompt.
func (m *Model) endSearch(keep bool) {
	if !m.searching {
		return
	}
	m.searching = false
	m.input.Blur()
	if keep {
		m.committed = strings.TrimSpace(m.input.Value())
		return
	}
	m.input.SetValue(m.committed)
	m.refilter()
}

// row lays out one example on one line: its first code line, then its short
// label (or description) as a dim comment.
func (m *Model) row(h catalog.ExampleHit, selected bool, codeW int) string {
	code := firstLine(h.Code)
	if strings.Contains(h.Code, "\n") {
		code += " …"
	}
	note := h.Short
	if note == "" {
		note = firstSentence(h.Description)
	}
	avail := m.width - 2
	if note == "" {
		codeW = avail
	}
	marker := "  "
	base := lipgloss.NewStyle()
	comment := lipgloss.NewStyle().Foreground(lipgloss.Green)
	if selected {
		// The selected row is one reverse-video bar across the screen.
		marker = selMarker
		base = base.Bold(true).Reverse(true)
		comment = base
	}
	line := m.styled(marker, base, false) + m.styled(fit(code, codeW), base, true)
	if note != "" {
		rest := max(avail-codeW-2, 0)
		cm := fit("  # "+note, rest+2)
		line += m.styled(cm, comment, true)
	}
	return line
}

// selMarker marks the selected row in the list and the reference.
const selMarker = "▶ "

// maxUseCaseLines is the most code lines a use-case row shows; a longer
// command ends in an ellipsis line.
const maxUseCaseLines = 4

// stacked reports whether a hit is drawn as comment lines above its commands:
// every use case, and every example of a page that has use cases.
func stacked(h catalog.ExampleHit) bool {
	return h.Question != "" || (h.Stacked && strings.TrimSpace(h.Description) != "")
}

// comment returns the comment lines of a stacked hit, each starting with "# ".
// A long description breaks over several lines.
func (m *Model) comment(h catalog.ExampleHit) []string {
	text := h.Question
	if text == "" {
		text = strings.TrimSuffix(strings.TrimSpace(h.Description), ":")
	}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(catalog.Plain(text, max(m.width-4, 20)), "\n"), "\n") {
		out = append(out, "# "+l)
	}
	return out
}

// rowHeight is the number of screen lines a hit takes: one for a plain
// example, and for a stacked hit its comment lines, up to maxUseCaseLines of
// code and a blank line after it.
func (m *Model) rowHeight(h catalog.ExampleHit) int {
	if !stacked(h) {
		return 1
	}
	return len(m.comment(h)) + min(strings.Count(h.Code, "\n")+1, maxUseCaseLines) + 1
}

// stackedRow lays out a hit as its comment, then its code, then a blank line.
// The comment keeps the comment color and is never highlighted; the selection
// is the reverse-video bar over the command lines, with the marker on the
// first of them.
func (m *Model) stackedRow(h catalog.ExampleHit, selected bool) []string {
	avail := m.width - 2
	pad := "  "
	comment := lipgloss.NewStyle().Foreground(lipgloss.Green)
	code := lipgloss.NewStyle()
	if selected {
		code = code.Bold(true).Reverse(true)
	}
	lines := strings.Split(h.Code, "\n")
	if len(lines) > maxUseCaseLines {
		lines = append(lines[:maxUseCaseLines-1], "…")
	}
	var out []string
	for _, l := range m.comment(h) {
		out = append(out, m.styled(pad, comment, false)+m.styled(fit(l, avail), comment, true))
	}
	for i, l := range lines {
		marker := pad
		if selected && i == 0 {
			marker = selMarker
		}
		out = append(out, m.styled(marker, code, false)+m.styled(fit(l, avail), code, true))
	}
	return append(out, "")
}

// window returns the first hit to draw so the selected hit is fully on screen
// and, where there is room, in the middle of body lines.
func (m *Model) window(body int) int {
	n := len(m.hits)
	if n == 0 {
		return 0
	}
	mixed := false
	for _, h := range m.hits {
		if stacked(h) {
			mixed = true
			break
		}
	}
	if !mixed {
		return centerTop(m.cursor, body, n)
	}
	cur := m.rowHeight(m.hits[m.cursor])
	before := max(body-cur, 0) / 2
	first, total, above := m.cursor, cur, 0
	for first > 0 && above+m.rowHeight(m.hits[first-1]) <= before {
		first--
		above += m.rowHeight(m.hits[first])
		total += m.rowHeight(m.hits[first])
	}
	for end := m.cursor + 1; end < n && total+m.rowHeight(m.hits[end]) <= body; end++ {
		total += m.rowHeight(m.hits[end])
	}
	for first > 0 && total+m.rowHeight(m.hits[first-1]) <= body {
		first--
		total += m.rowHeight(m.hits[first])
	}
	return first
}

// terms are the words of the list search.
func (m *Model) terms() []string { return strings.Fields(strings.ToLower(m.input.Value())) }

// Matches are reverse video, except on the selected row, which is reversed
// already: there they are bold and underlined.
var (
	highlight    = lipgloss.NewStyle().Reverse(true)
	highlightSel = lipgloss.NewStyle().Bold(true).Underline(true)
)

// styled renders text in base and, when marks is set, shows the letters the
// search words match in reverse video. Without color it returns text as is.
func (m *Model) styled(text string, base lipgloss.Style, marks bool) string {
	if !m.env.Color {
		return text
	}
	rs := []rune(text)
	if !marks || len(m.terms()) == 0 {
		return base.Render(text)
	}
	lower := []rune(strings.ToLower(text))
	if len(lower) != len(rs) {
		return base.Render(text)
	}
	on := make([]bool, len(rs))
	for _, t := range m.terms() {
		for _, i := range catalog.FuzzyPositions(t, string(lower)) {
			on[i] = true
		}
	}
	var b strings.Builder
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && on[j] == on[i] {
			j++
		}
		if on[i] {
			hl := highlight
			if base.GetReverse() {
				hl = highlightSel
			}
			b.WriteString(base.Inherit(hl).Render(string(rs[i:j])))
		} else {
			b.WriteString(base.Render(string(rs[i:j])))
		}
		i = j
	}
	return b.String()
}

// bar draws line (which may carry color codes; plain is the same text without
// them) as a reverse-video bar across the whole width. Without color the
// line is returned as it is, so the marker alone shows the selection.
func (m *Model) bar(line, plain string) string {
	if !m.env.Color {
		return line
	}
	pad := max(m.width-2-len([]rune(plain)), 0)
	// Color codes inside the line may switch reverse video off; turn it on
	// again after each one.
	line = ansiRE.ReplaceAllStringFunc(line, func(seq string) string { return seq + "\x1b[7m" })
	return "\x1b[7m" + line + strings.Repeat(" ", pad) + "\x1b[0m"
}

// highlightLine shows every occurrence of query in a line that may carry color
// codes in reverse video, keeping its colors. The match is case-insensitive
// when fold is set. The line's visible text is unchanged.
func highlightLine(line, query string, fold, selected bool) string {
	start, stop := "\x1b[7m", "\x1b[27m"
	if selected {
		start, stop = "\x1b[1;4m", "\x1b[22;24m"
	}
	if query == "" {
		return line
	}
	plain := []rune(ansiRE.ReplaceAllString(line, ""))
	qr := []rune(query)
	if fold {
		plain, qr = []rune(strings.ToLower(string(plain))), []rune(strings.ToLower(query))
	}
	// Find the rune ranges of the matches.
	in := make([]bool, len(plain))
	any := false
	for i := 0; i+len(qr) <= len(plain); {
		if string(plain[i:i+len(qr)]) == string(qr) {
			for k := i; k < i+len(qr); k++ {
				in[k] = true
			}
			any = true
			i += len(qr)
			continue
		}
		i++
	}
	if !any {
		return line
	}
	var b strings.Builder
	p, on := 0, false
	for i := 0; i < len(line); {
		if loc := ansiAt.FindStringIndex(line[i:]); loc != nil && loc[0] == 0 {
			b.WriteString(line[i : i+loc[1]])
			if on {
				b.WriteString("\x1b[7m") // the sequence may have reset the style
			}
			i += loc[1]
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		if p < len(in) && in[p] != on {
			on = in[p]
			if on {
				b.WriteString(start)
			} else {
				b.WriteString(stop)
			}
		}
		b.WriteRune(r)
		i += size
		p++
	}
	if on {
		b.WriteString(stop)
	}
	return b.String()
}

var ansiAt = regexp.MustCompile("^\\x1b\\[[0-9;]*m")

// View implements tea.Model.
func (m *Model) View() tea.View {
	faint := lipgloss.NewStyle().Faint(true)
	bold := lipgloss.NewStyle().Bold(true)
	clip := lipgloss.NewStyle().MaxWidth(m.width)
	var rows []string
	if m.showRef {
		rows = append(rows, bold.Render("Reference: "+m.refID))
		for i := 0; i < m.refHeight(); i++ {
			idx, r := m.refTop+i, ""
			if idx < len(m.refLines) {
				line := m.refLines[idx]
				if m.env.Color {
					line = highlightLine(line, m.refQuery, m.refQuery == strings.ToLower(m.refQuery), idx == m.refCur)
				}
				r = "  " + line
				if idx == m.refCur {
					r = m.bar(selMarker+line, m.refPlain[idx])
				}
			}
			rows = append(rows, clip.Render(r))
		}
		hint := "↑/↓ move · / ? search · n/N next/prev · space page · backspace/esc back"
		if m.refCur < len(m.refEx) && m.refEx[m.refCur] >= 0 {
			hint = "y copy this example · " + hint
		} else if m.refURL() != "" {
			hint = "enter open link · " + hint
		}
		footer := faint.Render(hint)
		switch {
		case m.refSearching:
			footer = m.refSearch.View()
		case m.status != "":
			footer = bold.Render(m.status)
		}
		rows = append(rows, clip.Render(footer))
	} else {
		body := m.body()
		first := m.window(body)
		title := "No examples match. Esc clears the search."
		if len(m.hits) > 0 {
			title = fmt.Sprintf("Examples %d/%d", m.cursor+1, len(m.hits))
		}
		top := faint.Render("press / or ? to search the examples")
		switch {
		case m.searching:
			top = m.input.View()
		case m.committed != "":
			top = "search: " + bold.Render(m.committed)
		}
		rows = append(rows, clip.Render(top), bold.Render(title)+m.updateSuffix(title))
		// Comments line up in one column: as far right as the longest visible
		// command needs, but never past 55% of the width.
		codeW := 0
		for i := first; i < min(first+body, len(m.hits)); i++ {
			if !stacked(m.hits[i]) {
				codeW = max(codeW, len([]rune(firstLine(m.hits[i].Code)))+2*strings.Count(m.hits[i].Code, "\n"))
			}
		}
		codeW = min(codeW, max((m.width-2)*55/100, 20))
		var lines []string
		for idx := first; idx < len(m.hits) && len(lines) < body; idx++ {
			h := m.hits[idx]
			if stacked(h) {
				if len(lines)+m.rowHeight(h) > body && idx != first {
					break
				}
				lines = append(lines, m.stackedRow(h, idx == m.cursor)...)
				continue
			}
			lines = append(lines, m.row(h, idx == m.cursor, codeW))
		}
		for i := 0; i < body; i++ {
			r := ""
			if i < len(lines) {
				r = lines[i]
			}
			rows = append(rows, clip.Render(r))
		}
		footer := faint.Render("↑/↓ choose · / ? search · tab full reference · y copy · esc clear/quit")
		if m.searching {
			footer = faint.Render("type to narrow the list · ↑/↓ choose · enter keep · esc cancel · tab full reference")
		}
		if m.status != "" {
			footer = bold.Render(m.status)
		}
		rows = append(rows, clip.Render(footer))
	}
	v := tea.NewView(strings.Join(rows, "\n"))
	v.AltScreen = true
	return v
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// firstSentence returns the description up to its first full stop, on one line.
func firstSentence(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i]
	}
	return strings.TrimSuffix(s, ".")
}

// Run starts the browser on the terminal and returns when the user quits.
func Run(env Env) error {
	_, err := tea.NewProgram(New(env)).Run()
	return err
}

// fit truncates s to width columns (with an ellipsis) and pads it with spaces,
// so list rows never wrap.
func fit(s string, width int) string {
	r := []rune(s)
	if len(r) > width {
		r = append(r[:max(width-1, 0)], '…')
	}
	return string(r) + strings.Repeat(" ", max(width-len(r), 0))
}
