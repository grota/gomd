package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/grota/gomd/internal/config"
)

// helpRow is one row of a help table: keys or a name, one per line, and
// their description. A row without a description heads a section.
type helpRow struct {
	keys []string
	desc string
}

// keyNames lists a binding's keys as the help shows them:
// "ctrl+d,pgdown" → ["Ctrl+D", "PgDn"].
func keyNames(binding string) []string {
	var names []string
	for _, k := range strings.Split(binding, ",") {
		k = strings.TrimSpace(k)
		switch k {
		case "":
			continue
		case "up":
			k = "↑"
		case "down":
			k = "↓"
		case "left":
			k = "←"
		case "right":
			k = "→"
		case "tab":
			k = "Tab"
		case "shift+tab":
			k = "Shift+Tab"
		case "enter":
			k = "Enter"
		case "esc":
			k = "Esc"
		case "pgup":
			k = "PgUp"
		case "pgdown":
			k = "PgDn"
		case "space":
			k = "Space"
		default:
			if strings.HasPrefix(k, "ctrl+") {
				k = "Ctrl+" + strings.ToUpper(k[5:])
			}
		}
		names = append(names, k)
	}
	return names
}

// keySections lists the key bindings of each help page from helpGlobal to
// helpInteractive.
func (a *App) keySections() [][]helpRow {
	km := a.cfg.Keys
	keys := func(bindings ...string) []string {
		var names []string
		for _, b := range bindings {
			names = append(names, keyNames(b)...)
		}
		return names
	}
	return [][]helpRow{{
		{keys(km.ToggleFocus), "Toggle focus sidebar ↔ content"},
		{keys(km.ToggleSidebar), "Hide / show sidebar"},
		{keys(km.Edit), "Open file in $EDITOR at the shown line or search match"},
		{keys(km.Reload), "Reload file"},
		{keys(km.ThemePicker), "Open theme picker"},
		{keys(km.NavBack), "Navigate back"},
		{keys(km.NavForward), "Navigate forward"},
		{[]string{"Mouse drag"}, "Select content text and copy it"},
		{keys(km.CopyMarkdown), "Copy the selection's markdown source"},
		{keys(km.Help), "Toggle this help"},
		{keys(km.Quit), "Quit"},
	}, {
		{keys(km.SidebarDown), "Select next heading"},
		{keys(km.SidebarUp), "Select previous heading"},
		{keys(km.ScrollHalfDown), "Half page down"},
		{keys(km.ScrollHalfUp), "Half page up"},
		{keys(km.SidebarTop, km.SidebarBottom), "Jump to root / last heading"},
		{keys(km.JumpHigh, km.JumpMid, km.JumpLow), "Top / mid / bottom of visible area"},
		{keys(km.ViewCenter, km.ViewTop, km.ViewBottom), "Center / top / bottom in viewport"},
		{keys(km.SidebarSearch), "Search headings"},
		{keys(km.NextMatch, km.PrevMatch), "Next / previous match"},
	}, {
		{keys(km.ScrollDown), "Scroll down one line"},
		{keys(km.ScrollUp), "Scroll up one line"},
		{keys(km.ScrollHalfDown), "Half page down"},
		{keys(km.ScrollHalfUp), "Half page up"},
		{keys(km.ContentTop, km.ContentBottom), "Jump to top / bottom"},
		{keys(km.ContentSearch), "Search content"},
		{keys(km.ContentNextMatch, km.ContentPrevMatch), "Next / previous match"},
		{keys(km.NodeSelect), "Enter interactive mode"},
		{keys(km.Jump), "Jump mode (EasyMotion labels)"},
	}, {
		{keys(km.NodeNext), "Next node"},
		{keys(km.NodePrev), "Previous node"},
		{keys(km.NodeMode), "Cycle sub-mode (all/code/inline/links)"},
		{keys(km.ScrollHalfDown), "Half page down"},
		{keys(km.ScrollHalfUp), "Half page up"},
		{keys(km.JumpHigh, km.JumpMid, km.JumpLow), "Top / mid / bottom visible node"},
		{keys(km.ViewCenter, km.ViewTop, km.ViewBottom), "Center / top / bottom in viewport"},
		{keys(km.NodeCopy), "Copy to clipboard"},
		{keys(km.NodeOpen), "Open link or markdown file path"},
		{keys(km.NodeExit), "Exit interactive mode"},
	}}
}

// keyColumns returns the widths of the key and description columns, the
// same on every Keys page: the widest key and description.
func (a *App) keyColumns() (keyW, descW int) {
	for _, section := range a.keySections() {
		for _, r := range section {
			for _, k := range r.keys {
				keyW = max(keyW, lipgloss.Width(k))
			}
			descW = max(descW, lipgloss.Width(r.desc))
		}
	}
	return keyW, descW
}

// helpWidth is the help modal's width, border included: the Keys pages'
// natural width, which the Status page wraps to, within the screen.
func (a *App) helpWidth() int {
	keyW, descW := a.keyColumns()
	// table: three borders and a space each side of both cells; modal: its
	// border and a space each side.
	return max(min(keyW+descW+7+4, a.width-4), 20)
}

// helpBodyHeight is how many lines of the help table fit on screen: the
// modal less its border, the two tab lines, the footer and the blank lines.
func (a *App) helpBodyHeight() int {
	return max(a.height-9, 3)
}

// helpBody renders the current help page as a table, one string per line.
func (a *App) helpBody() []string {
	keyW, descW := a.keyColumns()
	var rows []helpRow
	if a.helpTab == helpStatus {
		keyW, descW = 0, 0
		for _, r := range a.statusRows() {
			rows = append(rows, helpRow{[]string{r[0]}, r[1]})
			keyW, descW = max(keyW, lipgloss.Width(r[0])), max(descW, lipgloss.Width(r[1]))
		}
	} else {
		rows = a.keySections()[a.helpTab]
	}
	// The table adds three borders and a space each side of both cells.
	descW = max(min(descW, a.helpWidth()-4-keyW-7), 10)
	return strings.Split(a.helpTable(rows, keyW, descW), "\n")
}

// helpTable draws rows in a bordered table, keys and descriptions wrapped to
// keyW and descW.
func (a *App) helpTable(rows []helpRow, keyW, descW int) string {
	keyStyle := lipgloss.NewStyle().Width(keyW)
	descStyle := lipgloss.NewStyle().Width(descW)
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(a.theme.Border)).
		BorderRow(true).
		StyleFunc(func(row, col int) lipgloss.Style { return lipgloss.NewStyle().Padding(0, 1) })
	for _, r := range rows {
		t.Row(keyStyle.Render(strings.Join(r.keys, "\n")), descStyle.Render(r.desc))
	}
	return t.String()
}

// scrollHelp moves the help page by delta lines, within its length.
func (a *App) scrollHelp(delta int) {
	maxOff := max(len(a.helpBody())-a.helpBodyHeight(), 0)
	a.helpOffset = min(max(a.helpOffset+delta, 0), maxOff)
}

// handleHelpKey scrolls the help, switches its page or closes it.
func (a *App) handleHelpKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k, km := msg.String(), a.cfg.Keys
	half := a.helpBodyHeight() / 2
	switch {
	case config.KeyMatches(k, km.ScrollDown):
		a.scrollHelp(1)
	case config.KeyMatches(k, km.ScrollUp):
		a.scrollHelp(-1)
	case config.KeyMatches(k, km.ScrollHalfDown):
		a.scrollHelp(half)
	case config.KeyMatches(k, km.ScrollHalfUp):
		a.scrollHelp(-half)
	case config.KeyMatches(k, km.ToggleFocus):
		a.helpTab, a.helpOffset = (a.helpTab+1)%helpPages, 0
	case strings.HasPrefix(k, "shift+") && config.KeyMatches(strings.TrimPrefix(k, "shift+"), km.ToggleFocus):
		a.helpTab, a.helpOffset = (a.helpTab+helpPages-1)%helpPages, 0
	default:
		a.mode = ModeNormal
	}
	return a, nil
}

// overlayHelp draws the help over background: the tabs, the visible part
// of the current page and a footer saying how to move around.
func (a *App) overlayHelp(background string) string {
	km := a.cfg.Keys
	active := lipgloss.NewStyle().Bold(true).Foreground(a.theme.Highlight)
	dim := lipgloss.NewStyle().Foreground(a.theme.HeadingN)
	tab := func(t int, label string) string {
		if t == a.helpTab {
			return active.Render("[" + label + "]")
		}
		return dim.Render(" " + label + " ")
	}
	keysTab := func(label string) string {
		if a.helpTab < helpStatus {
			return active.Render("[" + label + "]")
		}
		return dim.Render(" " + label + " ")
	}
	header := "gomd  " + keysTab("Keys") + "  " + tab(helpStatus, "Status") + "\n      "
	if a.helpTab < helpStatus {
		header += tab(helpGlobal, "Global") + " " + tab(helpSidebar, "Sidebar") + " " +
			tab(helpContent, "Content") + " " + tab(helpInteractive, "Interactive")
	}

	body := a.helpBody()
	h := a.helpBodyHeight()
	off := min(a.helpOffset, max(len(body)-h, 0))
	visible := body[off:min(off+h, len(body))]

	first := func(binding string) string { return keyNames(binding)[0] }
	footer := first(km.ToggleFocus) + "/Shift+" + first(km.ToggleFocus) + " page · other keys close"
	if len(body) > h {
		footer = first(km.ScrollDown) + "/" + first(km.ScrollUp) + " or wheel scroll · " + footer +
			fmt.Sprintf(" · %d-%d of %d", off+1, off+len(visible), len(body))
	}

	text := header + "\n\n" + strings.Join(visible, "\n") + "\n\n" + dim.Render(footer)
	return a.overlayModal(background, text, a.helpWidth())
}
