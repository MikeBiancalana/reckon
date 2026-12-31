// Package spec checks that the design claims in this directory are well formed
// and that every test they cite exists.
package spec

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const repoRoot = "../../.."

var (
	claimRow  = regexp.MustCompile(`^\| ([A-Z]+-\d+) \|`)
	statusRe  = regexp.MustCompile(`^(built|unbuilt|deferred|principle|retired|drift: .+)$`)
	testFunc  = regexp.MustCompile(`(?m)^func ((?:Test|Fuzz)\w+)\(`)
	unescaped = regexp.MustCompile(`([^\\])\|`)
)

type claim struct {
	file, id, text, status string
	checks                 []string
}

func loadClaims(t *testing.T) []claim {
	t.Helper()
	files, err := filepath.Glob("*.md")
	if err != nil {
		t.Fatal(err)
	}
	var claims []claim
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if !claimRow.MatchString(line) {
				continue
			}
			cells := strings.Split(unescaped.ReplaceAllString(line, "$1\x00"), "\x00")
			if len(cells) != 5 {
				t.Errorf("%s: want 4 columns: %s", file, line)
				continue
			}
			c := claim{
				file:   file,
				id:     strings.Trim(cells[0], "| "),
				text:   strings.TrimSpace(cells[1]),
				status: strings.TrimSpace(cells[2]),
			}
			if check := strings.TrimSpace(cells[3]); check != "—" {
				c.checks = strings.Split(check, ", ")
			}
			claims = append(claims, c)
		}
	}
	if len(claims) == 0 {
		t.Fatal("no claims found")
	}
	return claims
}

// testNames maps each test function in the repo to whether it lives in the
// acceptance suite.
func testNames(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, dir := range []string{"cmd", "internal", "tests"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			acceptance := strings.Contains(filepath.ToSlash(path), "tests/acceptance/")
			for _, m := range testFunc.FindAllStringSubmatch(string(raw), -1) {
				names[m[1]] = names[m[1]] || acceptance
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return names
}

func TestClaims(t *testing.T) {
	names := testNames(t)
	seen := map[string]string{}
	type tally struct{ total, built, drift, principle, blackBox, otherTest, unguarded int }
	var sum tally

	for _, c := range loadClaims(t) {
		if prev, dup := seen[c.id]; dup {
			t.Errorf("%s: %s is already used in %s", c.file, c.id, prev)
		}
		seen[c.id] = c.file
		if c.text == "" {
			t.Errorf("%s: %s has no text", c.file, c.id)
		}
		if !statusRe.MatchString(c.status) {
			t.Errorf("%s: %s has status %q; want built, unbuilt, deferred, principle, retired, or \"drift: <why>\"", c.file, c.id, c.status)
		}

		blackBox := false
		for _, name := range c.checks {
			acceptance, ok := names[name]
			if !ok {
				t.Errorf("%s: %s cites %s, which does not exist; fix the name or use —", c.file, c.id, name)
			}
			blackBox = blackBox || acceptance
		}

		sum.total++
		if strings.HasPrefix(c.status, "drift") {
			sum.drift++
			t.Logf("drift     %-8s %s", c.id, strings.TrimPrefix(c.status, "drift: "))
		}
		if c.status == "principle" {
			sum.principle++
		}
		if c.status == "built" {
			sum.built++
			switch {
			case blackBox:
				sum.blackBox++
			case len(c.checks) > 0:
				sum.otherTest++
			default:
				sum.unguarded++
				t.Logf("unguarded %-8s %s", c.id, c.text)
			}
		}
	}
	t.Logf("%d claims: %d built (%d black-box, %d other test, %d unguarded), %d drift, %d principles, %d not built",
		sum.total, sum.built, sum.blackBox, sum.otherTest, sum.unguarded, sum.drift, sum.principle,
		sum.total-sum.built-sum.drift-sum.principle)
}
