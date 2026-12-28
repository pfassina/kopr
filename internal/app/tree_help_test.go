package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestTreeHelpIsCenteredInWindow(t *testing.T) {
	a := App{showTree: true, focused: focusTree}
	a.tree.SetTheme(&a.theme)
	a.tree.SetFocused(true)
	a.tree, _ = a.tree.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})

	minW, minH := a.minWindowSize()
	for _, size := range [][3]int{{minW, minH, 18}, {101, 35, 28}} {
		a.width, a.height, a.cfg.TreeWidth = size[0], size[1], size[2]
		a.tree.SetSize(a.cfg.TreeWidth, a.height-1)
		view := ansi.Strip(a.View())
		for _, label := range []string{
			"Navigate", "Open / Toggle dir", "New note or dir", "Toggle select",
			"Clear selections", "Yank (copy)", "Cut (move)", "Paste",
			"Delete", "Rename note", "Top / Bottom", "Toggle help",
		} {
			if !strings.Contains(view, label) {
				t.Errorf("size %v: missing or wrapped hint %q", size, label)
			}
		}

		top, bottom := -1, -1
		for row, line := range strings.Split(view, "\n") {
			if left, rest, ok := strings.Cut(line, "╭"); ok {
				top = row
				edge, _, found := strings.Cut(rest, "╮")
				if !found || lipgloss.Width(left) != (a.width-lipgloss.Width(edge)-2)/2 {
					t.Errorf("size %v: help not centered: %q", size, line)
				}
			}
			if strings.Contains(line, "╰") {
				bottom = row
			}
		}
		if top < 0 || bottom <= top || top != (a.height-(bottom-top+1))/2 {
			t.Errorf("size %v: help rows %d..%d not centered", size, top, bottom)
		}
	}

	a.tree, _ = a.tree.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if a.tree.ShowingHelp() || strings.Contains(ansi.Strip(a.View()), "Toggle help") {
		t.Error("Escape did not dismiss help")
	}
}
