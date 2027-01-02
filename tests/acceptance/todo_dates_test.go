//go:build acceptance

package acceptance

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// todoFiles returns the contents of every durable todo in the vault.
func todoFiles(t *testing.T, v *vault) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(v.dir, "todos", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(raw))
	}
	return out
}

// dateLine returns the value of a date field in a todo file.
func dateLine(t *testing.T, content, field string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^` + field + `: (.*)$`).FindStringSubmatch(content)
	if m == nil {
		t.Fatalf("no %s: line in\n%s", field, content)
	}
	return m[1]
}

// TestTodo_AddAndEditAcceptTheSameDates: whatever date `todo edit` takes for a
// flag, `todo add` takes too and stores the same value; whatever one refuses,
// both refuse without writing.
func TestTodo_AddAndEditAcceptTheSameDates(t *testing.T) {
	t.Parallel()
	const dayFmt = "2006-01-02"

	accepted := []struct {
		field, input string
		days         int // offset from today; ignored for a literal date
	}{
		{field: "scheduled", input: "2031-03-04"},
		{field: "scheduled", input: "tomorrow", days: 1},
		{field: "scheduled", input: "next-week", days: 7},
		{field: "deadline", input: "2031-03-04"},
	}
	for _, c := range accepted {
		t.Run("accept "+c.field+" "+c.input, func(t *testing.T) {
			t.Parallel()
			// rk's day is UTC; allow for midnight passing during the run.
			want := func() string {
				if c.days == 0 {
					return c.input
				}
				return time.Now().UTC().AddDate(0, 0, c.days).Format(dayFmt)
			}
			check := func(v *vault, before string) {
				t.Helper()
				got := dateLine(t, todoFiles(t, v)[0], c.field)
				if got != before && got != want() {
					t.Errorf("%s: %s, want %s", c.field, got, want())
				}
			}

			added := newVault(t)
			before := want()
			added.run(t, "todo", "add", "x", "--"+c.field, c.input)
			check(added, before)

			edited := newVault(t)
			id := edited.runJSON(t, "todo", "add", "x")["id"].(string)
			before = want()
			edited.run(t, "todo", "edit", id, "--"+c.field, c.input)
			check(edited, before)
		})
	}

	refused := map[string]struct {
		inputs []string
		forms  []string
	}{
		"scheduled": {
			inputs: []string{"t", "today", "tm", "+3d", "fri", "2031-3-4", "2031-02-30", " tomorrow", "garbage", "", " "},
			forms:  []string{"YYYY-MM-DD", "tomorrow", "next-week"},
		},
		"deadline": {
			inputs: []string{"t", "today", "tomorrow", "next-week", "+1w", "2031-3-4", "2031-02-30", "garbage", "", " "},
			forms:  []string{"YYYY-MM-DD"},
		},
	}
	for field, c := range refused {
		for _, input := range c.inputs {
			t.Run("refuse "+field+" "+input, func(t *testing.T) {
				t.Parallel()
				requireRefusal := func(v *vault, args ...string) {
					t.Helper()
					_, stderr, err := v.runErr(args...)
					var exit *exec.ExitError
					if !errors.As(err, &exit) || exit.ExitCode() != 1 {
						t.Fatalf("rk %q: err = %v, want exit 1", args, err)
					}
					for _, s := range append([]string{"--" + field}, c.forms...) {
						if !strings.Contains(stderr, s) {
							t.Errorf("rk %q: stderr does not name %q:\n%s", args, s, stderr)
						}
					}
				}

				empty := newVault(t)
				requireRefusal(empty, "todo", "add", "x", "--"+field, input)
				entries, err := os.ReadDir(empty.dir)
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) != 0 {
					t.Errorf("refused add wrote to the vault: %v", entries)
				}

				v := newVault(t)
				id := v.runJSON(t, "todo", "add", "x")["id"].(string)
				before := todoFiles(t, v)[0]
				requireRefusal(v, "todo", "edit", id, "--"+field, input)
				if after := todoFiles(t, v)[0]; after != before {
					t.Errorf("refused edit changed the todo:\n%s", after)
				}
			})
		}
	}
}

// TestTodo_AddedForTodayShowsInToday: a todo added with today's date, in each
// form that can name today, is on the agenda.
func TestTodo_AddedForTodayShowsInToday(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"scheduled", "deadline"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			v := newVault(t)
			id := v.runJSON(t, "todo", "add", "x", "--"+field, time.Now().UTC().Format("2006-01-02"))["id"].(string)
			if out := v.run(t, "today"); !strings.Contains(out, id) {
				t.Errorf("rk today does not list %s:\n%s", id, out)
			}
		})
	}
}

// TestTodo_DateHelpNamesAcceptedForms: both verbs document what they take.
func TestTodo_DateHelpNamesAcceptedForms(t *testing.T) {
	t.Parallel()
	v := newVault(t)
	for _, verb := range []string{"add", "edit"} {
		help := v.run(t, "todo", verb, "--help")
		for flag, forms := range map[string][]string{
			"--scheduled": {"YYYY-MM-DD", "tomorrow", "next-week"},
			"--deadline":  {"YYYY-MM-DD"},
		} {
			line := regexp.MustCompile(`(?m)^\s+` + flag + ` .*$`).FindString(help)
			for _, form := range forms {
				if !strings.Contains(line, form) {
					t.Errorf("todo %s --help: %s line does not name %q: %q", verb, flag, form, line)
				}
			}
		}
	}
}
