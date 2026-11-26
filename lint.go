// Package main: lint LinkedIn outreach messages before they go into a sequence.
package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Finding is one problem found in one message.
type Finding struct {
	Severity string `json:"severity"` // error or warn
	Rule     string `json:"rule"`
	Detail   string `json:"detail"`
}

// Options controls the rules.
type Options struct {
	Max       int // maximum characters
	MaxEmoji  int
	MaxLinks  int
	MaxExclam int
}

var (
	placeholderRe = regexp.MustCompile(`\{\{[^}]*\}\}|\[[A-Za-z][A-Za-z _-]{1,30}\]|<[A-Za-z][A-Za-z _-]{1,30}>|%[A-Za-z_]{2,30}%|\$\{[^}]*\}`)
	spintaxRe     = regexp.MustCompile(`\{[^{}|]*\|[^{}]*\}`)
	linkRe        = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+|\b[a-z0-9-]+\.(?:com|io|co|ai|dev|net|org)\b/?\S*`)
	wordRe        = regexp.MustCompile(`[A-Za-z]{4,}`)
)

func isEmoji(r rune) bool {
	return (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) || r == 0x2B50 || r == 0x2B55
}

// Lint checks one message.
func Lint(msg string, o Options) []Finding {
	var f []Finding
	n := utf8.RuneCountInString(msg)
	if strings.TrimSpace(msg) == "" {
		return []Finding{{"error", "empty", "message is empty"}}
	}
	if n > o.Max {
		f = append(f, Finding{"error", "length", fmt.Sprintf("%d characters, limit %d (over by %d)", n, o.Max, n-o.Max)})
	}
	if m := placeholderRe.FindAllString(msg, -1); len(m) > 0 {
		f = append(f, Finding{"error", "placeholder", "unfilled merge field: " + strings.Join(m, " ")})
	}
	if m := spintaxRe.FindAllString(msg, -1); len(m) > 0 {
		f = append(f, Finding{"error", "spintax", "unresolved spintax: " + strings.Join(m, " ")})
	}
	if links := linkRe.FindAllString(msg, -1); len(links) > o.MaxLinks {
		f = append(f, Finding{"warn", "links", fmt.Sprintf("%d link(s), allowed %d", len(links), o.MaxLinks)})
	}
	emoji := 0
	for _, r := range msg {
		if isEmoji(r) {
			emoji++
		}
	}
	if emoji > o.MaxEmoji {
		f = append(f, Finding{"warn", "emoji", fmt.Sprintf("%d emoji, allowed %d", emoji, o.MaxEmoji)})
	}
	if c := strings.Count(msg, "!"); c > o.MaxExclam {
		f = append(f, Finding{"warn", "exclamation", fmt.Sprintf("%d exclamation marks, allowed %d", c, o.MaxExclam)})
	}
	caps := 0
	for _, w := range wordRe.FindAllString(msg, -1) {
		if w == strings.ToUpper(w) {
			caps++
		}
	}
	if caps > 1 {
		f = append(f, Finding{"warn", "all-caps", fmt.Sprintf("%d ALL-CAPS words", caps)})
	}
	if strings.Contains(msg, "  ") || msg != strings.TrimSpace(msg) {
		f = append(f, Finding{"warn", "whitespace", "double spaces or leading/trailing whitespace"})
	}
	if r, _ := utf8.DecodeRuneInString(msg); unicode.IsLower(r) {
		f = append(f, Finding{"warn", "case", "starts with a lower-case letter"})
	}
	return f
}
