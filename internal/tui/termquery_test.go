package tui

import "testing"

func TestParseSchemeReply(t *testing.T) {
	cases := []struct {
		in             string
		dark, ok, done bool
	}{
		{"\x1b[?997;1n\x1b[?1;2c", true, true, true},
		{"\x1b[?997;2n\x1b[?62;4c", false, true, true},
		{"\x1b[?1;2c", false, false, true}, // no 2031 support
		{"\x1b[?997;2n", false, true, false},
		{"\x1b[?997;1n\x1b[?1;", true, true, false},
	}
	for _, c := range cases {
		dark, ok, done := parseSchemeReply([]byte(c.in))
		if dark != c.dark || ok != c.ok || done != c.done {
			t.Errorf("%q: got dark=%v ok=%v done=%v", c.in, dark, ok, done)
		}
	}
}

func TestParseVersionReply(t *testing.T) {
	for in, want := range map[string]string{
		"\x1bP>|tmux next-3.9\x1b\\\x1b[?1;2c":   "tmux next-3.9",
		"\x1b[?997;1n\x1bP>|kitty(0.45.0)\x1b\\": "kitty(0.45.0)",
		"\x1b[?62;22c":                           "",
		"\x1bP>|cut off":                         "",
	} {
		if got := parseVersionReply([]byte(in)); got != want {
			t.Errorf("parseVersionReply(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestKittyFromAnswers(t *testing.T) {
	for _, c := range []struct {
		term Terminal
		ok   bool
		why  string
	}{
		{Terminal{Answered: true, Name: "tmux next-3.9", Outer: "ghostty 1.4.0-arch1", Graphics: true}, true,
			"ghostty 1.4.0-arch1 answered the Kitty graphics query through tmux next-3.9 passthrough"},
		{Terminal{Answered: true, Name: "tmux 3.5a"}, false,
			"tmux 3.5a did not pass the startup query on to the terminal: is allow-passthrough on?"},
		{Terminal{Answered: true, Name: "kitty(0.45.0)", Graphics: true}, true, "kitty(0.45.0) answered the Kitty graphics query"},
		{Terminal{Answered: true, Name: "WezTerm 20240203", Graphics: true}, false,
			"WezTerm 20240203 answers the Kitty graphics query but is not known to draw its Unicode placeholders"},
		{Terminal{Answered: true, Name: "foot(1.20)"}, false, "foot(1.20) did not answer the Kitty graphics query"},
		{Terminal{Answered: true}, false, "the terminal did not answer the Kitty graphics query"},
	} {
		ok, why := kittyFromAnswers(c.term)
		if ok != c.ok || why != c.why {
			t.Errorf("%+v: got %v %q, want %v %q", c.term, ok, why, c.ok, c.why)
		}
	}
}

func TestPassthroughBehindRemoteTmux(t *testing.T) {
	t.Setenv("TMUX", "")
	defer SetTerminal(Terminal{})
	SetTerminal(Terminal{Answered: true, Name: "ghostty 1.4.0"})
	if passthrough() {
		t.Error("passthrough without tmux")
	}
	SetTerminal(Terminal{Answered: true, Name: "tmux next-3.9", Outer: "ghostty 1.4.0"})
	if !passthrough() {
		t.Error("no passthrough behind a tmux across SSH")
	}
}
