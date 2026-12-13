package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// updateHintMsg carries the result of the background update check.
type updateHintMsg string

// checkUpdate starts the check off the UI goroutine (Bubble Tea runs commands
// in their own goroutine), so the list is never delayed by it. With no
// UpdateHint there is no command at all.
func (m *Model) checkUpdate() tea.Cmd {
	hint := m.env.UpdateHint
	if hint == nil {
		return nil
	}
	return func() tea.Msg { return updateHintMsg(hint()) }
}

// updateSuffix is the faint hint appended to the list's title row. It is left
// out when it would not fit, so narrow terminals keep the title.
func (m *Model) updateSuffix(title string) string {
	if m.updateHint == "" {
		return ""
	}
	text := "  · " + m.updateHint + " (details after you quit)"
	if lipgloss.Width(title)+lipgloss.Width(text) > m.width {
		return ""
	}
	return lipgloss.NewStyle().Faint(true).Render(text)
}
