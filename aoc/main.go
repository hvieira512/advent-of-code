// aoc: download puzzle inputs and submit answers.
//
//	aoc login                                   # saves the session cookie from the clipboard
//	aoc [-y year] [-d day] get                 # creates the day dir with input.txt + example.txt
//	aoc [-y year] [-d day] submit <part> [ans]  # without ans, reads "Part N: X" from stdin
//
// Year/day default to the current directory (e.g. 2026/day5), else today's puzzle.
// Session: AOC_SESSION, else ~/.config/aoc/session (written by `aoc login`).
package main

import (
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// AoC asks automated tools to identify themselves; add your repo/contact here if you want.
const userAgent = "aoc-cli (Go net/http)"

var (
	yearRe    = regexp.MustCompile(`/(\d{4})(?:/|$)`)
	dayRe     = regexp.MustCompile(`/day(\d+)(?:/|$)`)
	exampleRe = regexp.MustCompile(`(?s)<pre><code>(.*?)</code></pre>`)
	articleRe = regexp.MustCompile(`(?s)<article>(.*?)</article>`)
	tagRe     = regexp.MustCompile(`<[^>]+>`)
)

func main() {
	year, day := infer(must(os.Getwd()), time.Now().In(time.FixedZone("EST", -5*3600)))
	flag.IntVar(&year, "y", year, "year")
	flag.IntVar(&day, "d", day, "day")
	flag.Parse()
	args := flag.Args()
	if len(args) == 1 && args[0] == "login" {
		login()
		return
	}
	if len(args) == 0 || day == 0 {
		die("usage: aoc login | aoc [-y year] [-d day] get | submit <part> [answer]")
	}
	base := fmt.Sprintf("https://adventofcode.com/%d/day/%d", year, day)

	switch args[0] {
	case "get":
		dir := dayDir(year, day)
		if in := filepath.Join(dir, "input.txt"); !exists(in) {
			input := must(request("GET", base+"/input", nil))
			check(os.MkdirAll(dir, 0o755))
			check(os.WriteFile(in, []byte(input), 0o644))
		}
		if ex := filepath.Join(dir, "example.txt"); !exists(ex) {
			if m := exampleRe.FindStringSubmatch(must(request("GET", base, nil))); m != nil {
				check(os.WriteFile(ex, []byte(clean(m[1])), 0o644))
			}
		}
		fmt.Println(dir)

	case "submit":
		if len(args) < 2 {
			die("usage: aoc submit <part> [answer]")
		}
		part := args[1]
		var answer string
		if len(args) > 2 {
			answer = args[2]
		} else {
			answer = findAnswer(string(must(io.ReadAll(os.Stdin))), part)
			if answer == "" {
				die("no \"Part " + part + ": X\" line on stdin")
			}
		}
		fmt.Printf("Submitting %d day %d part %s: %s\n", year, day, part, answer)
		form := url.Values{"level": {part}, "answer": {answer}}.Encode()
		resp := must(request("POST", base+"/answer", strings.NewReader(form)))
		msg := resp
		if m := articleRe.FindStringSubmatch(resp); m != nil {
			msg = strings.TrimSpace(clean(m[1]))
		}
		fmt.Println(msg)
		if !strings.Contains(msg, "That's the right answer") {
			os.Exit(1)
		}

	default:
		die("unknown command " + args[0])
	}
}

// infer reads year/day from a path like .../2026/day5 or .../2024/cmd/day3,
// falling back to today's puzzle (day 0 outside December).
func infer(path string, now time.Time) (year, day int) {
	year = now.Year()
	if now.Month() == time.December {
		day = now.Day()
	} else {
		year--
	}
	if m := yearRe.FindAllStringSubmatch(path, -1); m != nil {
		year, _ = strconv.Atoi(m[len(m)-1][1])
		day = 0
	}
	if m := dayRe.FindStringSubmatch(path); m != nil {
		day, _ = strconv.Atoi(m[1])
	}
	return year, day
}

// dayDir finds the repo root (has .git) and uses YEAR/cmd/dayN if YEAR/cmd exists, else YEAR/dayN.
func dayDir(year, day int) string {
	root := must(os.Getwd())
	for !exists(filepath.Join(root, ".git")) {
		if parent := filepath.Dir(root); parent != root {
			root = parent
		} else {
			die("not inside the advent-of-code repo")
		}
	}
	y := filepath.Join(root, strconv.Itoa(year))
	if exists(filepath.Join(y, "cmd")) {
		y = filepath.Join(y, "cmd")
	}
	return filepath.Join(y, "day"+strconv.Itoa(day))
}

// login saves the session cookie from the macOS clipboard, then clears the clipboard.
func login() {
	token := parseToken(string(must(exec.Command("pbpaste").Output())))
	if token == "" {
		die("clipboard doesn't look like an AoC session cookie (expected hex)")
	}
	f := sessionFile()
	check(os.MkdirAll(filepath.Dir(f), 0o700))
	check(os.WriteFile(f, []byte(token+"\n"), 0o600))
	_ = exec.Command("pbcopy").Run() // empty stdin clears the clipboard
	fmt.Println("saved to", f)
}

func parseToken(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "session=")
	if !regexp.MustCompile(`^[0-9a-f]{32,}$`).MatchString(s) {
		return ""
	}
	return s
}

func sessionFile() string { return filepath.Join(must(os.UserHomeDir()), ".config", "aoc", "session") }

func findAnswer(out, part string) string {
	m := regexp.MustCompile(`(?mi)^\s*part\s*` + regexp.QuoteMeta(part) + `\s*:\s*(\S+)`).FindStringSubmatch(out)
	if m == nil {
		return ""
	}
	return m[1]
}

func request(method, u string, body io.Reader) (string, error) {
	session := os.Getenv("AOC_SESSION")
	if session == "" {
		b, _ := os.ReadFile(sessionFile())
		session = strings.TrimSpace(string(b))
	}
	if session == "" {
		return "", fmt.Errorf("no session: copy the adventofcode.com \"session\" cookie and run `aoc login`")
	}
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return "", err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK { // e.g. not unlocked yet or bad session; never write this to input.txt
		return "", fmt.Errorf("%s %s: %s: %s", method, u, resp.Status, strings.TrimSpace(string(b)))
	}
	return string(b), nil
}

func clean(s string) string { return html.UnescapeString(tagRe.ReplaceAllString(s, "")) }

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func must[T any](v T, err error) T { check(err); return v }

func check(err error) {
	if err != nil {
		die(err.Error())
	}
}

func die(msg string) { fmt.Fprintln(os.Stderr, msg); os.Exit(1) }
