package cli

import (
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/node"
	tea "github.com/charmbracelet/bubbletea"
)

// TestTUICtrlCQuits: ctrl+c quits from every state and writes nothing, while q
// typed into a prompt stays text.
func TestTUICtrlCQuits(t *testing.T) {
	// filterTUIModel leaves the notes pane focused; tab goes on to agenda, todos,
	// log.
	agenda := []string{"tab"}
	todos := []string{"tab", "tab"}
	log := []string{"tab", "tab", "tab"}
	with := func(pane []string, keys ...string) []string {
		return append(append([]string{}, pane...), keys...)
	}
	tooSmall := tea.WindowSizeMsg{Width: 30, Height: 10}

	for _, c := range []struct {
		name   string
		keys   []string
		prompt tuiSubFlowKind
		typed  string // typed once keys have reached the state
		shows  string // on screen in that state
		small  bool
	}{
		{name: "agenda pane", keys: agenda},
		{name: "todos pane", keys: todos},
		{name: "log pane", keys: log},
		{name: "notes pane"},
		{name: "defer date picker", keys: with(agenda, "d"), prompt: subFlowAgendaDefer, typed: "+3q"},
		{name: "deadline date picker", keys: with(agenda, "D"), prompt: subFlowAgendaDeadline, typed: "+3q"},
		{name: "priority prompt", keys: with(agenda, "p"), prompt: subFlowAgendaPriority, typed: "q"},
		{name: "add todo prompt", keys: with(todos, "n"), prompt: subFlowAddTodo, typed: "buy q"},
		{name: "add log prompt", keys: with(log, "n"), prompt: subFlowAddLog, typed: "saw q"},
		{name: "new note prompt", keys: []string{"n"}, prompt: subFlowNewNote, typed: "Faq"},
		{name: "note filter being typed", keys: []string{"/"}, typed: "bet", shows: "Filter: bet"},
		{name: "note filter applied", keys: []string{"/", "b", "down"}, shows: "slug: beta"},
		{name: "links view", keys: []string{"/", "b", "e", "t", "enter"}, shows: "[[gamma]]"},
		{name: "log key help", keys: with(log, "?"), shows: "close help"},
		{name: "too small", shows: "too small", small: true},
		{name: "too small with a prompt open", keys: with(todos, "n"), prompt: subFlowAddTodo, typed: "buy q", shows: "too small", small: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := filterTUIModel(t)
			writeTodoFixture(t, m.vaultDir, node.Mint(), "open", tuiTestDay, "due")
			pinTodoNow(t, tuiTestDay)
			if _, err := m.ix.Reconcile(); err != nil {
				t.Fatal(err)
			}
			sendTUI(t, m, m.loadAgendaCmd()())
			before := snapshotVaultFiles(t, m.vaultDir)

			if c.prompt != subFlowNone {
				// Drops the returned commands: a prompt's are only cursor
				// blinks, which sleep.
				m = pressTUIKeys(t, m, append(c.keys, c.typed)...)
			} else {
				for _, k := range c.keys {
					switch k {
					case "tab":
						sendTUI(t, m, tea.KeyMsg{Type: tea.KeyTab})
					case "enter":
						sendTUI(t, m, tea.KeyMsg{Type: tea.KeyEnter})
					case "down": // accepts a filter without opening a note
						sendTUI(t, m, tea.KeyMsg{Type: tea.KeyDown})
					default:
						typeTUI(t, m, k)
					}
				}
				typeTUI(t, m, c.typed)
			}
			if m.subFlow != c.prompt {
				t.Fatalf("precondition: sub-flow = %d, want %d", m.subFlow, c.prompt)
			}
			if c.typed != "" && c.prompt != subFlowNone && !strings.Contains(m.View(), c.typed) {
				t.Fatalf("typed text %q is not in the prompt:\n%s", c.typed, m.View())
			}
			if c.small {
				sendTUI(t, m, tooSmall)
			}
			if !strings.Contains(m.View(), c.shows) {
				t.Fatalf("precondition: %q is not on screen:\n%s", c.shows, m.View())
			}

			_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			quit := false
			for _, msg := range drainTUICmd(cmd) {
				if _, ok := msg.(tea.QuitMsg); ok {
					quit = true
				}
			}
			if !quit {
				t.Errorf("ctrl+c did not quit")
			}
			if !vaultSnapshotsEqual(before, snapshotVaultFiles(t, m.vaultDir)) {
				t.Errorf("the vault changed")
			}
		})
	}
}
