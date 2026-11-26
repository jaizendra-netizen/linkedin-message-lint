package main

import (
	"bytes"
	"strings"
	"testing"
)

var def = Options{Max: 300, MaxEmoji: 2, MaxLinks: 0, MaxExclam: 1}

func rules(fs []Finding) string {
	var r []string
	for _, f := range fs {
		r = append(r, f.Rule)
	}
	return strings.Join(r, ",")
}

func TestCleanMessage(t *testing.T) {
	if fs := Lint("Hi Dana, I saw your team is hiring two SDRs. Happy to compare notes on routing leads.", def); len(fs) != 0 {
		t.Fatalf("expected no findings, got %v", fs)
	}
}

func TestLength(t *testing.T) {
	msg := "A" + strings.Repeat("b", 300)
	if r := rules(Lint(msg, def)); r != "length" {
		t.Fatalf("got %q", r)
	}
	if fs := Lint(strings.Repeat("é", 300), Options{Max: 300, MaxEmoji: 2, MaxExclam: 1}); len(fs) > 0 && fs[0].Rule == "length" {
		t.Fatal("must count characters, not bytes")
	}
}

func TestPlaceholders(t *testing.T) {
	for _, m := range []string{"Hi {{first_name}}, hello", "Hi [First Name], hello", "Hi <name>, hello", "Hi %FIRST%, hello", "Hi ${name}, hello"} {
		if !strings.Contains(rules(Lint(m, def)), "placeholder") {
			t.Errorf("not caught: %s", m)
		}
	}
}

func TestSpintax(t *testing.T) {
	if !strings.Contains(rules(Lint("{Hi|Hello} Dana, quick note", def)), "spintax") {
		t.Fatal("spintax not caught")
	}
}

func TestLinksEmojiCapsExclaim(t *testing.T) {
	r := rules(Lint("Great NEWS TODAY!! See https://example.com 🚀🚀🚀", def))
	for _, want := range []string{"links", "emoji", "exclamation", "all-caps"} {
		if !strings.Contains(r, want) {
			t.Errorf("missing %s in %s", want, r)
		}
	}
}

func TestEmptyAndCase(t *testing.T) {
	if rules(Lint("   ", def)) != "empty" {
		t.Fatal("empty")
	}
	if !strings.Contains(rules(Lint("hi Dana", def)), "case") {
		t.Fatal("case")
	}
}

func TestRunExitCounts(t *testing.T) {
	in := strings.NewReader("Hi Dana, nice post.\n\nHi {{name}}, hi\n")
	var out bytes.Buffer
	e, _, total := run(in, &out, def, false)
	if e != 1 || total != 2 || !strings.Contains(out.String(), "line 3") {
		t.Fatalf("e=%d total=%d out=%s", e, total, out.String())
	}
}
