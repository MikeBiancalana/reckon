package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
)

var errTUITest = errors.New("boom")

// These tests run the commands the model returns, as Bubble Tea does: an
// embedded widget that answers through a command only works if its message
// finds its way back.

// sendTUI delivers msg and everything that follows from it. The one message it
// holds back is the cursor's blink, which schedules the next one for ever.
func sendTUI(t *testing.T, m *tuiModel, msg tea.Msg) {
	t.Helper()
	_, cmd := m.Update(msg)
	for _, follow := range drainTUICmd(cmd) {
		if _, blink := follow.(cursor.BlinkMsg); !blink {
			sendTUI(t, m, follow)
		}
	}
}

func typeTUI(t *testing.T, m *tuiModel, text string) {
	t.Helper()
	for _, r := range text {
		sendTUI(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

// filterTUIModel returns a sized, loaded model with the notes pane focused over
// the notes Alpha, Beta and Gamma. Only Beta links anywhere, to Gamma.
func filterTUIModel(t *testing.T) *tuiModel {
	t.Helper()
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	for _, n := range []struct{ title, body string }{
		{"Alpha", "body"}, {"Beta", "see [[gamma]]"}, {"Gamma", "body"},
	} {
		id := node.Mint()
		writeTestNode(t, vault, "notes/"+strings.ToLower(n.title)+".md", id, "note", n.body,
			"title: "+n.title, "aliases: ["+strings.ToLower(n.title)+"]")
	}
	m, _ := newTUITestModel(t, vault)
	sendTUI(t, m, tuiViewSizes[0])
	for _, msg := range drainTUICmd(m.Init()) {
		sendTUI(t, m, msg)
	}
	for m.focus != focusNotes {
		sendTUI(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

// checkTUINotes fails unless exactly the notes in want are listed.
func checkTUINotes(t *testing.T, m *tuiModel, want ...string) {
	t.Helper()
	view := m.View()
	for _, title := range []string{"Alpha", "Beta", "Gamma"} {
		wanted := false
		for _, w := range want {
			wanted = wanted || w == title
		}
		if got := strings.Contains(view, "slug: "+strings.ToLower(title)); got != wanted {
			t.Errorf("%s listed = %v, want %v:\n%s", title, got, wanted, view)
		}
	}
}

func TestTUINoteFilter(t *testing.T) {
	key := func(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

	t.Run("narrows the list, and enter opens the note shown", func(t *testing.T) {
		m := filterTUIModel(t)
		typeTUI(t, m, "/bet")
		checkTUINotes(t, m, "Beta")
		if !strings.Contains(m.View(), "> Beta") {
			t.Errorf("Beta is not shown as selected:\n%s", m.View())
		}
		sendTUI(t, m, key(tea.KeyEnter))
		if !strings.Contains(m.View(), "[[gamma]]") {
			t.Errorf("enter did not open Beta's links:\n%s", m.View())
		}
	})

	t.Run("deleting the text brings every note back", func(t *testing.T) {
		m := filterTUIModel(t)
		// The pane is tall enough for all three here.
		sendTUI(t, m, tea.WindowSizeMsg{Width: 100, Height: 50})
		typeTUI(t, m, "/bet")
		checkTUINotes(t, m, "Beta")
		for range "bet" {
			sendTUI(t, m, key(tea.KeyBackspace))
		}
		checkTUINotes(t, m, "Alpha", "Beta", "Gamma")
	})

	t.Run("escape drops the filter and keeps the list", func(t *testing.T) {
		m := filterTUIModel(t)
		sendTUI(t, m, tea.WindowSizeMsg{Width: 100, Height: 50})
		typeTUI(t, m, "/bet")
		sendTUI(t, m, key(tea.KeyEsc))
		checkTUINotes(t, m, "Alpha", "Beta", "Gamma")
	})

	t.Run("no match says so and fits", func(t *testing.T) {
		m := filterTUIModel(t)
		typeTUI(t, m, "/zzz")
		for _, size := range tuiViewSizes {
			sendTUI(t, m, size)
			checkTUINotes(t, m)
			checkTUIView(t, m, size)
			if !strings.Contains(m.View(), "No matching notes") {
				t.Errorf("%dx%d: no message for an empty result:\n%s", size.Width, size.Height, m.View())
			}
			// An error line takes a row from the panes.
			sendTUI(t, m, errMsg{err: errTUITest})
			checkTUIView(t, m, size)
			if !strings.Contains(m.View(), "No matching notes") {
				t.Errorf("%dx%d with an error: no message for an empty result:\n%s", size.Width, size.Height, m.View())
			}
			m.lastErr = nil
		}
		sendTUI(t, m, key(tea.KeyBackspace))
		sendTUI(t, m, key(tea.KeyBackspace))
		sendTUI(t, m, key(tea.KeyBackspace))
		if strings.Contains(m.View(), "No matching notes") {
			t.Errorf("message stayed after the text was deleted:\n%s", m.View())
		}
	})
}

// Bubble Tea draws, and may deliver the next key, before a command's answer
// arrives. So these check the view as soon as esc is handled, and again once
// everything it set off has run.
func TestTUINoteEscape(t *testing.T) {
	esc := tea.KeyMsg{Type: tea.KeyEsc}
	down := tea.KeyMsg{Type: tea.KeyDown}
	// escape presses esc, calls check on both views, and returns the model.
	escape := func(t *testing.T, m *tuiModel, check func(t *testing.T)) {
		t.Helper()
		_, cmd := m.Update(esc)
		check(t)
		for _, msg := range drainTUICmd(cmd) {
			sendTUI(t, m, msg)
		}
		check(t)
	}

	t.Run("with no filter changes nothing", func(t *testing.T) {
		m := filterTUIModel(t)
		sendTUI(t, m, down) // away from where a fresh list would start
		before := m.View()
		escape(t, m, func(t *testing.T) {
			t.Helper()
			if got := m.View(); got != before {
				t.Errorf("view changed\nbefore:\n%s\nafter:\n%s", before, got)
			}
		})
		sendTUI(t, m, down)
		if !strings.Contains(m.View(), "> Gamma") {
			t.Errorf("down did not move from Beta to Gamma after esc:\n%s", m.View())
		}
	})

	for name, apply := range map[string][]tea.Msg{
		"clears a filter being typed": nil,
		"clears an applied filter":    {down},
	} {
		t.Run(name, func(t *testing.T) {
			m := filterTUIModel(t)
			sendTUI(t, m, tea.WindowSizeMsg{Width: 100, Height: 50})
			typeTUI(t, m, "/bet")
			for _, msg := range apply {
				sendTUI(t, m, msg)
			}
			checkTUINotes(t, m, "Beta")
			if got, want := m.notes.picker.IsFiltering(), apply == nil; got != want {
				t.Fatalf("precondition: filter still being typed = %v, want %v", got, want)
			}
			escape(t, m, func(t *testing.T) {
				t.Helper()
				checkTUINotes(t, m, "Alpha", "Beta", "Gamma")
				if strings.Contains(m.View(), "Filter:") {
					t.Errorf("filter input still shown:\n%s", m.View())
				}
			})
		})
	}

	t.Run("is described as clearing the filter", func(t *testing.T) {
		m := filterTUIModel(t)
		// Wide enough for the help to be on one row.
		sendTUI(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
		view := m.View()
		if !strings.Contains(view, "ESC: clear filter") || strings.Contains(view, "cancel") {
			t.Errorf("key help does not say what esc does here:\n%s", view)
		}
	})
}

// A text input answers its own commands with messages too. The cursor's blink
// is one that can be watched: each one delivered asks for the next.
func TestTUIInputMessagesReachTheFocusedInput(t *testing.T) {
	for name, keys := range map[string]string{"note filter": "/", "new note prompt": "n", "date prompt": ""} {
		t.Run(name, func(t *testing.T) {
			m := filterTUIModel(t)
			if keys == "" {
				writeTodoFixture(t, m.vaultDir, node.Mint(), "open", tuiTestDay, "due")
				pinTodoNow(t, tuiTestDay)
				if _, err := m.ix.Reconcile(); err != nil {
					t.Fatal(err)
				}
				sendTUI(t, m, m.loadAgendaCmd()())
				sendTUI(t, m, tea.KeyMsg{Type: tea.KeyTab}) // notes -> agenda
				keys = "d"
			}
			// Type one character after opening, which restarts the blink.
			var blinks []tea.Msg
			for _, r := range keys + "a" {
				_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				blinks = drainTUICmd(cmd)
			}
			for _, msg := range blinks {
				if _, ok := msg.(cursor.BlinkMsg); !ok {
					continue
				}
				if _, next := m.Update(msg); next == nil {
					t.Errorf("the blink did not reach the input")
				}
				return
			}
			t.Fatalf("precondition: typing returned no blink, got %#v", blinks)
		})
	}
}
