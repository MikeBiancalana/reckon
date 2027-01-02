package cli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// tuiLogPane returns the Log pane's rows, cut out of the assembled view.
func tuiLogPane(t *testing.T, view string) string {
	t.Helper()
	var rows []string
	for _, row := range strings.Split(view, "\n") {
		if strings.HasPrefix(row, "└") {
			break
		}
		cells := strings.Split(row, "│")
		if len(cells) == 5 {
			rows = append(rows, strings.TrimRight(cells[3], " "))
		}
	}
	if len(rows) == 0 {
		t.Fatalf("no Log pane in view:\n%s", view)
	}
	return strings.Join(rows, "\n")
}

// TestTUIView_LogKeyHelp: the short help says how to get the full help, and the
// full help is wholly on screen, with the selected entry still in view.
func TestTUIView_LogKeyHelp(t *testing.T) {
	sizes := []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 20}, {Width: 120, Height: 40}}
	for _, count := range []int{0, 1, 3, 40} {
		for _, size := range sizes {
			for _, withError := range []bool{false, true} {
				t.Run(fmt.Sprintf("%d entries, %dx%d, error %v", count, size.Width, size.Height, withError), func(t *testing.T) {
					m := applyTUIMsg(t, loadedTUIModel(t, count, "item"), size)
					if withError {
						m = applyTUIMsg(t, m, errMsg{err: errors.New("boom")})
					}
					m = pressTUIKeys(t, m, "tab", "tab")

					// check looks at the view with the help closed or open.
					check := func(keys ...string) {
						t.Helper()
						checkTUIView(t, m, size)
						pane := tuiLogPane(t, m.View())
						for _, k := range keys {
							if !strings.Contains(pane, k) {
								t.Errorf("%q is not in the log pane:\n%s", k, pane)
							}
						}
						if count > 0 {
							entry := m.log.view.SelectedLogEntry().Content
							first, _, _ := strings.Cut(entry, "\n")
							if !strings.Contains(pane, "📝: "+first) {
								t.Errorf("selected entry %q is not in the log pane:\n%s", first, pane)
							}
						}
					}
					short := []string{"q quit", "? more"}
					full := []string{"q quit", "? close help"}
					if count > 0 {
						short = append(short, "↑/k up", "↓/j down")
						full = append(full, "↑/k up", "↓/j down", "g/home", "G/end")
					}
					// The paging keys work, and are listed, only with a second page.
					paged := func() []string {
						if strings.Count(tuiLogPane(t, m.View()), "📝:") == count {
							return nil
						}
						return []string{"→/l/pgdn next page", "←/h/pgup prev page"}
					}

					check(short...)
					before := m.View()
					m = pressTUIKeys(t, m, "?")
					check(full...)
					if count == 40 {
						// Too many to fit, so the paging keys must be listed.
						check("→/l/pgdn next page", "←/h/pgup prev page")
					}
					check(paged()...)
					if count > 1 {
						m = pressTUIKeys(t, m, "j")
						check(full...)
						m = pressTUIKeys(t, m, "G")
						check(full...)
						m = pressTUIKeys(t, m, "g")
					}
					m = pressTUIKeys(t, m, "?")
					if after := m.View(); after != before {
						t.Errorf("view differs after the help closed\nbefore:\n%s\nafter:\n%s", before, after)
					}
				})
			}
		}
	}
}

// TestTUIView_NotesKeyHelp: the notes pane's key help, the only other one, is
// wholly on screen too.
func TestTUIView_NotesKeyHelp(t *testing.T) {
	for _, count := range []int{0, 3, 40} {
		m := loadedTUIModel(t, count, "item")
		m = applyTUIMsg(t, m, errMsg{err: errors.New("boom")})
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 20}, {Width: 120, Height: 40}} {
			view := applyTUIMsg(t, m, size).View()
			var right []string // the right column's text, unwrapped
			for _, row := range strings.Split(view, "\n") {
				if cells := strings.Split(row, "│"); len(cells) == 5 {
					right = append(right, strings.Fields(cells[3])...)
				}
			}
			if want := "ENTER: select /: filter ESC: clear filter"; !strings.Contains(strings.Join(right, " "), want) {
				t.Errorf("%d notes, %dx%d: %q is not on screen:\n%s", count, size.Width, size.Height, want, view)
			}
		}
	}
}
