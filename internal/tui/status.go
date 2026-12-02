package tui

import (
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"

	"github.com/grota/gomd/internal/config"
)

// Startup is what gomd found out before the TUI started, shown on the help
// overlay's Status page.
type Startup struct {
	Dark       bool   // the system appearance
	Appearance string // where Dark came from
	Images     string // why images are shown or not
}

// Help overlay pages, switched with Tab.
const (
	helpKeys = iota
	helpStatus
)

// statusRows lists what gomd detected about its environment, and why: one
// name and value per row.
func (a *App) statusRows() [][2]string {
	images := "off: "
	if a.cfg.Images.Enabled {
		images = "on: "
	}
	appearance := a.startup.Appearance
	if a.appearanceReported {
		appearance = "reported by the terminal"
	}
	colours := "not reported yet"
	switch {
	case a.trueColorFrom != "":
		colours = "TrueColor, because " + a.trueColorFrom + " answered at startup"
	case a.colorProfile != "":
		colours = a.colorProfile + ", as bubbletea detected it (TERM=" + os.Getenv("TERM") + ", COLORTERM=" + os.Getenv("COLORTERM") + ")"
	}
	return [][2]string{
		{"Terminal", terminalStatus()},
		{"Images", images + a.startup.Images},
		{"Clipboard", clipboardStatus()},
		{"Appearance", modeName(a.dark) + ", " + appearance},
		{"Theme", a.theme.Name + ", the " + modeName(a.dark) + " theme of " + a.themeSetting.String() +
			" (" + config.FirstKey(a.cfg.Keys.ThemePicker) + " to change)"},
		{"Colours", colours},
		{"tmux", tmuxStatus()},
		{"Editor", editorStatus(os.Getenv("EDITOR"))},
		{"Opener", a.openerStatus()},
	}
}

// warnImagesNotShown says once, in the status bar, why images are not shown
// when they are allowed and the rendered lines hold an image caption
// ("alt 📷 path").
func (a *App) warnImagesNotShown(lines []string) {
	if !a.cfg.Images.Allow || a.cfg.Images.Enabled || a.imagesWarned ||
		!slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "📷") }) {
		return
	}
	a.imagesWarned = true
	a.statusMsg = "Images not shown: " + a.startup.Images + " (" + config.FirstKey(a.cfg.Keys.Help) + " then Tab for details)"
}

// clipboardStatus says how copies reach the clipboard, and why.
func clipboardStatus() string {
	_, why := osc5522Support()
	switch {
	case osc5522Supported():
		return "OSC 5522 with HTML for mouse selections: " + why
	case inTmux():
		return "tmux load-buffer, text only. No OSC 5522: " + why
	}
	return "OSC 52, text only. No OSC 5522: " + why
}

// terminalStatus names the terminal from its startup answers.
func terminalStatus() string {
	t := startTerm
	switch {
	case !t.Answered:
		return "did not answer the startup query"
	case t.BehindTmux() && t.Outer == "":
		return t.Name + ", which did not pass the startup query on to the terminal behind it"
	case t.BehindTmux():
		return t.Outer + ", behind " + t.Name
	case t.Name == "":
		return "answered the startup query without its name"
	}
	return t.Name
}

// tmuxStatus describes the tmux gomd runs in, if any.
var tmuxStatus = sync.OnceValue(func() string {
	if !inTmux() {
		if startTerm.BehindTmux() {
			return "not on this machine; " + startTerm.Name + " stands between gomd and the terminal, so images and OSC 5522 go through its passthrough"
		}
		return "not running inside tmux"
	}
	out, err := exec.Command("tmux", "display", "-p", "#{version}|#{client_termtype}|#{allow-passthrough}").Output()
	f := strings.Split(strings.TrimSpace(string(out)), "|")
	if err != nil || len(f) != 3 {
		return "inside tmux, which did not report its details"
	}
	client := "client terminal " + f[1]
	if f[1] == "" {
		client = "no client attached"
	}
	return "tmux " + f[0] + ", " + client + ", allow-passthrough " + f[2]
})

// editorStatus shows the command e runs for editor ($EDITOR), with FILE and
// N standing for the file and the line.
func editorStatus(editor string) string {
	words := strings.Fields(editor)
	src := "from $EDITOR"
	if len(words) == 0 {
		src = "$EDITOR is not set"
	}
	atLine := editorArgs(words, "FILE", 99)
	if slices.Equal(atLine, editorArgs(words, "FILE", 0)) {
		src += ", line syntax unknown: opens at the top"
	}
	return strings.ReplaceAll(strings.Join(atLine, " "), "99", "N") + " (" + src + ")"
}

// openerArgs returns the command that opens URLs: ui.opener, or the
// system's default.
func (a *App) openerArgs() []string {
	if args := strings.Fields(a.cfg.UI.Opener); len(args) > 0 {
		return args
	}
	if runtime.GOOS == "darwin" {
		return []string{"open"}
	}
	return []string{"xdg-open"}
}

func (a *App) openerStatus() string {
	src := "from ui.opener"
	if strings.TrimSpace(a.cfg.UI.Opener) == "" {
		src = "the default on " + runtime.GOOS
	}
	return strings.Join(a.openerArgs(), " ") + " (" + src + ")"
}

// helpStatusText renders the Status page: names in a column, values wrapped
// to width.
func (a *App) helpStatusText(width int) string {
	rows := a.statusRows()
	nameW := 0
	for _, r := range rows {
		nameW = max(nameW, len(r[0]))
	}
	valueW := max(width-4-nameW-2, 20)
	var lines []string
	for _, r := range rows {
		value := lipgloss.NewStyle().Width(valueW).Render(r[1])
		for i, l := range strings.Split(value, "\n") {
			name := ""
			if i == 0 {
				name = r[0]
			}
			lines = append(lines, "    "+name+strings.Repeat(" ", nameW-len(name)+2)+strings.TrimRight(l, " "))
		}
	}
	return strings.Join(lines, "\n")
}
