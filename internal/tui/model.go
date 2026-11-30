// Package tui implements `explain browse`, an interactive terminal browser over
// the same catalog and renderer as the command line. It shows one list of every
// example, filtered by fuzzy search as you type, and never executes them.
package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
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
	Copy  func(text string) tea.Cmd
	Color bool
	Query string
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
	ref   viewport.Model

	width, height int
	hits          []catalog.ExampleHit
	cursor        int
	showRef       bool
	refID         string
	sels          map[string]detect.Selection
	status        string
	statusSeq     int // identifies the latest copy result, so an old timer cannot clear a newer one
}

// New returns a browser listing every example, filtered by env.Query.
func New(env Env) *Model {
	if env.Copy == nil {
		env.Copy = CopyToClipboard
	}
	in := textinput.New()
	in.Prompt = "search: "
	in.Placeholder = "type a command or what you want to do"
	in.SetValue(env.Query)
	in.CursorEnd()
	_ = in.Focus()
	vp := viewport.New()
	vp.SoftWrap = true
	m := &Model{env: env, input: in, ref: vp, sels: map[string]detect.Selection{}, width: 80, height: 24}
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

func (m *Model) Init() tea.Cmd { return textinput.Blink }

// detailRows is the height of the description panel under the list: up to
// three wrapped lines of the highlighted example's description, then its code.
const detailRows = 4

// body is the number of list rows: what is left after the search line, the
// title, the key hints and the description panel.
func (m *Model) body() int { return max(m.height-3-detailRows, 3) }

func (m *Model) layout() {
	m.input.SetWidth(max(m.width-len(m.input.Prompt)-1, 10))
	m.ref.SetWidth(max(m.width-2, 10))
	m.ref.SetHeight(max(m.height-3, 3))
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

// openReference shows the full reference of the highlighted example's command.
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
		text, err := cli.RenderLookup(m.env.Catalog, e, sel, cli.LookupOptions{Details: true, Width: m.ref.Width() - 2, Color: m.env.Color, Heading: m.dim})
		if err != nil {
			m.status = err.Error()
			return
		}
		lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
		for i := range lines {
			lines[i] = "  " + lines[i]
		}
		m.ref.SetContent(strings.Join(lines, "\n") + "\n")
		m.ref.GotoTop()
		m.refID, m.showRef, m.status = e.ID, true, ""
		return
	}
}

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
			m.openReference()
		}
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
	switch msg.String() {
	case "ctrl+c", "ctrl+d":
		return m, tea.Quit
	case "esc", "tab", "q":
		m.showRef = false
	case "ctrl+y", "y":
		return m, m.copySelected()
	case "down", "j", "ctrl+n":
		m.ref.ScrollDown(1)
	case "up", "k", "ctrl+p":
		m.ref.ScrollUp(1)
	case "pgdown", "space", " ":
		m.ref.PageDown()
	case "pgup":
		m.ref.PageUp()
	}
	return m, nil
}

func (m *Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "ctrl+d":
		return m, tea.Quit
	case "enter", "ctrl+y":
		return m, m.copySelected()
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
	case "tab":
		m.openReference()
		return m, nil
	case "esc":
		if m.input.Value() != "" {
			m.input.SetValue("")
			m.refilter()
			return m, nil
		}
		return m, tea.Quit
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
	if selected {
		marker = "▸ "
	}
	line := marker + fit(code, codeW)
	if note != "" {
		rest := max(avail-codeW-2, 0)
		cm := fit("  # "+note, rest+2)
		if m.env.Color {
			cm = lipgloss.NewStyle().Foreground(lipgloss.Green).Render(cm)
		}
		if selected && m.env.Color {
			line = lipgloss.NewStyle().Bold(true).Render(line)
		}
		return line + cm
	}
	if selected && m.env.Color {
		line = lipgloss.NewStyle().Bold(true).Render(line)
	}
	return line
}

// detail returns exactly detailRows lines describing the highlighted example:
// its full description, wrapped (ending in an ellipsis if it needs more than
// three lines), then the first line of its code directly under it, padded with blank
// lines to a fixed height. The code is bold and the
// description green, as in the command line output.
func (m *Model) detail() []string {
	lines := make([]string, detailRows)
	h := m.Selected()
	if h == nil {
		return lines
	}
	desc := h.Description
	if desc == "" {
		desc = h.Short
	}
	text := wrapWords(strings.TrimSpace(desc), max(m.width-2, 10), detailRows-1)
	for i, l := range text {
		l = "# " + l
		if m.env.Color {
			l = lipgloss.NewStyle().Foreground(lipgloss.Green).Render(l)
		}
		lines[i] = l
	}
	code := firstLine(h.Code)
	if m.env.Color {
		code = lipgloss.NewStyle().Bold(true).Render(code)
	}
	lines[len(text)] = code
	return lines
}

// wrapWords wraps s to width columns and returns at most maxLines lines; when
// text is left over the last line ends with an ellipsis.
func wrapWords(s string, width, maxLines int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = w
		case len([]rune(cur))+1+len([]rune(w)) <= width:
			cur += " " + w
		default:
			lines = append(lines, cur)
			cur = w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = strings.TrimRight(fit(lines[maxLines-1], width-1), " ") + "…"
	}
	return lines
}

// View implements tea.Model.
func (m *Model) View() tea.View {
	faint := lipgloss.NewStyle().Faint(true)
	bold := lipgloss.NewStyle().Bold(true)
	clip := lipgloss.NewStyle().MaxWidth(m.width)
	var rows []string
	if m.showRef {
		rows = append(rows, bold.Render("Reference: "+m.refID), m.ref.View())
		footer := faint.Render("↑/↓ or j/k scroll · space/pgdn page · y copy example · tab/esc back · ctrl+c quit")
		if m.status != "" {
			footer = bold.Render(m.status)
		}
		rows = append(rows, clip.Render(footer))
	} else {
		body := m.body()
		first := 0
		if m.cursor >= body {
			first = m.cursor - body + 1
		}
		title := "No examples match. Esc clears the search."
		if len(m.hits) > 0 {
			title = fmt.Sprintf("Examples %d/%d", m.cursor+1, len(m.hits))
		}
		rows = append(rows, m.input.View(), bold.Render(title))
		// Comments line up in one column: as far right as the longest visible
		// command needs, but never past 55% of the width.
		codeW := 0
		for i := first; i < min(first+body, len(m.hits)); i++ {
			codeW = max(codeW, len([]rune(firstLine(m.hits[i].Code)))+2*strings.Count(m.hits[i].Code, "\n"))
		}
		codeW = min(codeW, max((m.width-2)*55/100, 20))
		for i := 0; i < body; i++ {
			r := ""
			if idx := first + i; idx < len(m.hits) {
				r = m.row(m.hits[idx], idx == m.cursor, codeW)
			}
			rows = append(rows, clip.Render(r))
		}
		footer := faint.Render("↑/↓ choose · enter copy · tab full reference · esc clear/quit")
		if m.status != "" {
			footer = bold.Render(m.status)
		}
		rows = append(rows, clip.Render(footer))
		for _, l := range m.detail() {
			rows = append(rows, clip.Render(l))
		}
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
