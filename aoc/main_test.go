package main

import (
	"testing"
	"time"
)

func TestParsing(t *testing.T) {
	dec7 := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	jun := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		path      string
		now       time.Time
		year, day int
	}{
		{"/x/advent-of-code/2026/day5", dec7, 2026, 5},
		{"/x/advent-of-code/2024/cmd/day13", dec7, 2024, 13},
		{"/x/advent-of-code/2019", dec7, 2019, 0},
		{"/x/advent-of-code", dec7, 2026, 7},
		{"/x/advent-of-code", jun, 2025, 0},
	} {
		if y, d := infer(c.path, c.now); y != c.year || d != c.day {
			t.Errorf("infer(%q) = %d,%d want %d,%d", c.path, y, d, c.year, c.day)
		}
	}

	page := `<p>For example:</p><pre><code>1 &lt; 2
<em>3</em>
</code></pre><pre><code>other</code></pre>`
	if got := clean(exampleRe.FindStringSubmatch(page)[1]); got != "1 < 2\n3\n" {
		t.Errorf("example = %q", got)
	}

	resp := `<main><article><p>That's not the right answer; your answer is <em>too low</em>. <a href="/2026/day/5">[Return]</a></p></article></main>`
	if got := clean(articleRe.FindStringSubmatch(resp)[1]); got != "That's not the right answer; your answer is too low. [Return]" {
		t.Errorf("article = %q", got)
	}

	for in, want := range map[string]string{"session=abc123def456abc123def456abc123def4\n": "abc123def456abc123def456abc123def4", "hello": "", "": ""} {
		if got := parseToken(in); got != want {
			t.Errorf("parseToken(%q) = %q", in, got)
		}
	}

	if got := findAnswer("Part 1: 42\nPart 2: abc\n", "2"); got != "abc" {
		t.Errorf("findAnswer = %q", got)
	}
}
