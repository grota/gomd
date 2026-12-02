package tui

import (
	"bytes"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

// Terminal is what the terminal answered at startup. Behind tmux, which
// answers for itself, a second round of questions goes through passthrough
// to the terminal behind it. The answers arrive the same way over SSH, so
// they do not depend on TERM, terminfo or other environment variables.
type Terminal struct {
	Answered bool   // the terminal (or tmux) answered at all
	Dark     bool   // the system appearance, when DarkOK
	DarkOK   bool   // the colour-scheme report arrived
	Name     string // XTVERSION of what gomd writes to: tmux, when inside it
	Outer    string // behind tmux: XTVERSION of the terminal behind it
	Graphics bool   // the terminal answered the Kitty graphics query with OK
}

// BehindTmux reports whether tmux stands between gomd and the terminal,
// locally or at the other end of an SSH connection.
func (t Terminal) BehindTmux() bool {
	return strings.HasPrefix(t.Name, "tmux")
}

// Display names the terminal that draws gomd: the one behind tmux, if any.
func (t Terminal) Display() string {
	if t.BehindTmux() {
		return t.Outer
	}
	return t.Name
}

// startTerm holds the startup answers, set by SetTerminal before the
// detection functions run.
var startTerm Terminal

// SetTerminal records the startup answers for image, clipboard and
// passthrough detection. Call it before KittySupport.
func SetTerminal(t Terminal) { startTerm = t }

// passthrough reports whether escape sequences for the terminal must be
// wrapped for tmux: inside tmux here, or behind one across SSH.
func passthrough() bool {
	return inTmux() || startTerm.BehindTmux()
}

// Questions sent at startup. The Kitty graphics query asks the terminal to
// check a 1x1 image without storing it; the primary device attributes
// request (CSI c), answered by every terminal, ends each round.
const (
	queryScheme  = "\x1b[?996n"
	queryVersion = "\x1b[>0q"
	queryKitty   = "\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\"
	queryEnd     = "\x1b[c"
	kittyOK      = "\x1b_Gi=31;OK"
)

// QueryTerminal asks the terminal, once, for its appearance, its name and
// version and whether it supports Kitty graphics, waiting up to timeout for
// each round of answers.
func QueryTerminal(timeout time.Duration) Terminal {
	var t Terminal
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return t
	}
	defer tty.Close()
	// Fd() would switch the file to blocking mode and disable the deadline.
	raw, err := tty.SyscallConn()
	if err != nil {
		return t
	}
	var state *term.State
	if raw.Control(func(fd uintptr) { state, err = term.MakeRaw(int(fd)) }) != nil || err != nil {
		return t
	}
	defer raw.Control(func(fd uintptr) { _ = term.Restore(int(fd), state) })

	got, ok := askTerminal(tty, queryScheme+queryVersion+queryKitty+queryEnd, timeout)
	if !ok {
		return t
	}
	t.Answered = true
	t.Dark, t.DarkOK, _ = parseSchemeReply(got)
	t.Name = parseVersionReply(got)
	t.Graphics = bytes.Contains(got, []byte(kittyOK))
	if t.BehindTmux() {
		// tmux drops the Kitty query; ask the terminal behind it.
		t.Graphics = false
		if got, ok := askTerminal(tty, wrapTmuxPassthrough(queryVersion+queryKitty+queryEnd), timeout); ok {
			t.Outer = parseVersionReply(got)
			t.Graphics = bytes.Contains(got, []byte(kittyOK))
		}
	}
	return t
}

// askTerminal writes questions to tty and reads the answers up to the
// device-attributes reply that ends them. ok is false when it did not
// arrive in time.
func askTerminal(tty *os.File, questions string, timeout time.Duration) ([]byte, bool) {
	// Without read deadlines (e.g. a non-pollable tty), a read could block on
	// a terminal that never answers, so do not ask at all.
	if tty.SetReadDeadline(time.Now().Add(timeout)) != nil {
		return nil, false
	}
	if _, err := tty.WriteString(questions); err != nil {
		return nil, false
	}
	var got []byte
	buf := make([]byte, 256)
	for {
		n, err := tty.Read(buf)
		got = append(got, buf[:n]...)
		if _, _, done := parseSchemeReply(got); done {
			return got, true
		}
		if err != nil {
			return got, false
		}
	}
}

// parseVersionReply returns the XTVERSION answer (DCS > | text ST), such as
// "ghostty 1.4.0" or "tmux 3.5a", or "" when there is none.
func parseVersionReply(b []byte) string {
	_, rest, ok := bytes.Cut(b, []byte("\x1bP>|"))
	if !ok {
		return ""
	}
	v, _, ok := bytes.Cut(rest, []byte("\x1b\\"))
	if !ok {
		return ""
	}
	return string(v)
}

// parseSchemeReply scans terminal replies for the colour-scheme report; done
// is true once the device-attributes reply (which follows it) has arrived.
func parseSchemeReply(b []byte) (dark, ok, done bool) {
	switch {
	case bytes.Contains(b, []byte("\x1b[?997;1n")):
		dark, ok = true, true
	case bytes.Contains(b, []byte("\x1b[?997;2n")):
		dark, ok = false, true
	}
	// DA1 reply: CSI ? <params> c, possibly after the 997 reply.
	for rest := b; ; {
		i := bytes.Index(rest, []byte("\x1b[?"))
		if i < 0 {
			return dark, ok, false
		}
		rest = rest[i+3:]
		j := 0
		for j < len(rest) && (rest[j] >= '0' && rest[j] <= '9' || rest[j] == ';') {
			j++
		}
		if j < len(rest) && rest[j] == 'c' {
			return dark, ok, true
		}
	}
}
