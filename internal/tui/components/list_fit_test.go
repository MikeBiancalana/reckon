package components

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests measure the whole view of the todo browser and the checklist
// runner. Bubble Tea drops rows from the top of a view taller than the
// terminal, and the size reaches a program before or after its items do.

var listSizes = []tea.WindowSizeMsg{
	{Width: 80, Height: 24},
	{Width: 60, Height: 10},
	{Width: 40, Height: 8},
}

// listProgram is one of the two list views, sized but not yet loaded until
// load is called.
type listProgram struct {
	name string
	// load sizes a new view, then gives it one item per text. It returns the
	// functions that send it a message and render it.
	load func(size tea.WindowSizeMsg, texts []string) (send func(tea.Msg), view func() string)
	// header is how the first row begins when there are n items.
	header func(n int) string
}

var listPrograms = []listProgram{
	{
		name: "todo browser",
		load: func(size tea.WindowSizeMsg, texts []string) (func(tea.Msg), func() string) {
			r := NewTodoBrowser("Todos")
			r.Update(size)
			items := make([]TodoItem, len(texts))
			for i, text := range texts {
				items[i] = TodoItem{Title: text}
			}
			r.Show(items, nil)
			return func(msg tea.Msg) { r.Update(msg) }, r.View
		},
		header: func(n int) string { return fmt.Sprintf("Todos  (%d)", n) },
	},
	{
		name: "checklist runner",
		load: func(size tea.WindowSizeMsg, texts []string) (func(tea.Msg), func() string) {
			r := NewChecklistRunner("Deploy")
			r.Update(size)
			items := make([]ChecklistItem, len(texts))
			for i, text := range texts {
				items[i] = ChecklistItem{Text: text}
			}
			r.Show(items, nil)
			return func(msg tea.Msg) { r.Update(msg) }, r.View
		},
		header: func(n int) string { return fmt.Sprintf("Deploy  [0/%d]", n) },
	},
}

var (
	keyDown = tea.KeyMsg{Type: tea.KeyDown}
	keyUp   = tea.KeyMsg{Type: tea.KeyUp}
)

func numberedTexts(n int, suffix string) []string {
	texts := make([]string, n)
	for i := range texts {
		texts[i] = fmt.Sprintf("item %02d%s", i, suffix)
	}
	return texts
}

// checkListView fails the test unless view fits size and holds the header, the
// selected row (none when n is 0) and the key help.
func checkListView(t *testing.T, view string, size tea.WindowSizeMsg, header string, selected, n int) {
	t.Helper()
	rows := strings.Split(view, "\n")
	require.LessOrEqual(t, len(rows), size.Height, "too many rows:\n%s", view)
	for _, row := range rows {
		require.LessOrEqual(t, lipgloss.Width(row), size.Width, "row too wide: %q", row)
	}
	require.Equal(t, header, rows[0], "header:\n%s", view)
	require.Contains(t, rows[len(rows)-1], "q: quit", "key help:\n%s", view)
	require.Contains(t, rows[len(rows)-1], "j/k: move", "key help:\n%s", view)
	if n == 0 {
		require.Contains(t, view, "(no items)")
		return
	}
	var marked []string
	for _, row := range rows {
		if strings.HasPrefix(row, "> ") {
			marked = append(marked, row)
		}
	}
	require.Len(t, marked, 1, "selected row:\n%s", view)
	require.Contains(t, marked[0], fmt.Sprintf("item %02d", selected), "selected row:\n%s", view)
}

// TestListView_FitsWhileMoving walks the cursor to the last item and back.
func TestListView_FitsWhileMoving(t *testing.T) {
	for _, p := range listPrograms {
		for _, size := range listSizes {
			fit := size.Height - 2 // header and key help
			for _, n := range []int{0, 1, fit, fit + 1, 60} {
				t.Run(fmt.Sprintf("%s, %dx%d, %d items", p.name, size.Width, size.Height, n), func(t *testing.T) {
					send, view := p.load(size, numberedTexts(n, ""))
					check := func(selected int) {
						t.Helper()
						checkListView(t, view(), size, p.header(n), selected, n)
					}
					check(0)
					if n == fit {
						for _, text := range numberedTexts(n, "") {
							require.Contains(t, view(), text, "every item fits, so every item shows")
						}
					}
					for i := 1; i < n; i++ {
						send(keyDown)
						check(i)
					}
					for i := n - 2; i >= 0; i-- {
						send(keyUp)
						check(i)
					}
				})
			}
		}
	}
}

// TestListView_Resize shrinks and grows the terminal under a moved cursor.
func TestListView_Resize(t *testing.T) {
	for _, p := range listPrograms {
		for _, down := range []int{0, 7, 30, 59} {
			t.Run(fmt.Sprintf("%s, %d down", p.name, down), func(t *testing.T) {
				first := listSizes[0]
				send, view := p.load(first, numberedTexts(60, ""))
				for i := 0; i < down; i++ {
					send(keyDown)
				}
				before := view()
				for _, size := range []tea.WindowSizeMsg{listSizes[1], listSizes[2], {Width: 120, Height: 40}, first} {
					send(size)
					checkListView(t, view(), size, p.header(60), down, 60)
				}
				assert.Equal(t, before, view(), "back at the first size")
			})
		}
	}
}

// TestListView_CutsLongLines: a long line takes one row, cut at the edge.
func TestListView_CutsLongLines(t *testing.T) {
	texts := map[string]string{
		"words":      strings.Repeat(" long words", 30),
		"unbroken":   strings.Repeat("x", 400),
		"wide":       strings.Repeat("日本語🎉", 60),
		"line break": "\nsecond\tline\r\nthird",
	}
	for _, p := range listPrograms {
		for name, suffix := range texts {
			for _, size := range listSizes {
				t.Run(fmt.Sprintf("%s, %s, %dx%d", p.name, name, size.Width, size.Height), func(t *testing.T) {
					_, view := p.load(size, numberedTexts(60, suffix))
					checkListView(t, view(), size, p.header(60), 0, 60)
					assert.Len(t, strings.Split(view(), "\n"), size.Height, "one row per item")
				})
			}
		}
	}
}

// TestListView_TinyTerminal: below the sizes that have room for everything,
// the view still fits.
func TestListView_TinyTerminal(t *testing.T) {
	for _, p := range listPrograms {
		for _, size := range []tea.WindowSizeMsg{{Width: 1, Height: 1}, {Width: 3, Height: 2}, {Width: 20, Height: 3}} {
			t.Run(fmt.Sprintf("%s, %dx%d", p.name, size.Width, size.Height), func(t *testing.T) {
				_, view := p.load(size, numberedTexts(60, ""))
				rows := strings.Split(view(), "\n")
				assert.LessOrEqual(t, len(rows), size.Height)
				for _, row := range rows {
					assert.LessOrEqual(t, lipgloss.Width(row), size.Width, "row %q", row)
				}
			})
		}
	}
}

// TestChecklistRunner_LastFrameFits: completion and a failed toggle swap the
// key help for another footer, on the frame that stays on the terminal.
func TestChecklistRunner_LastFrameFits(t *testing.T) {
	outcomes := map[string]struct {
		toggle ToggleFunc
		footer string
	}{
		"complete": {
			toggle: func(int) ([]ChecklistItem, bool, error) {
				return make([]ChecklistItem, 60), true, nil
			},
			footer: "✓ Complete!\n",
		},
		"error": {
			toggle: func(int) ([]ChecklistItem, bool, error) {
				return nil, false, errors.New("first\n" + strings.Repeat("long ", 40))
			},
			footer: "error: first long",
		},
	}
	for name, o := range outcomes {
		for _, size := range listSizes {
			t.Run(fmt.Sprintf("%s, %dx%d", name, size.Width, size.Height), func(t *testing.T) {
				r := NewChecklistRunner("Deploy")
				r.Update(size)
				r.Show(make([]ChecklistItem, 60), o.toggle)
				r.Update(tea.KeyMsg{Type: tea.KeyEnter})

				rows := strings.Split(r.View(), "\n")
				assert.LessOrEqual(t, len(rows), size.Height)
				for _, row := range rows {
					assert.LessOrEqual(t, lipgloss.Width(row), size.Width, "row %q", row)
				}
				assert.True(t, strings.HasPrefix(rows[0], "Deploy  ["), "header: %q", rows[0])
				assert.Contains(t, r.View(), "\n> [")
				assert.Contains(t, r.View(), o.footer)
			})
		}
	}
}
