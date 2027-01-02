package cli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/MikeBiancalana/reckon/internal/models"
	"github.com/MikeBiancalana/reckon/internal/node"
	"github.com/MikeBiancalana/reckon/internal/tui/components"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// These tests render the whole assembled `rk tui` view and measure it. When a
// view has more rows than the terminal, Bubble Tea drops rows from the top, so
// a pane that is one row too tall costs the user the first line of the screen.

var tuiViewSizes = []tea.WindowSizeMsg{
	{Width: 80, Height: 24},
	{Width: 100, Height: 30},
	{Width: 120, Height: 40},
	{Width: 200, Height: 50},
	{Width: 60, Height: 20},
	{Width: 61, Height: 21}, // odd in both directions
}

const tuiTestDay = "2026-07-10"

// tuiViewContents names the vaults each size is rendered over.
var tuiViewContents = []struct {
	name  string
	count int
	text  string
}{
	{name: "empty"},
	{name: "more items than fit", count: 60, text: "item"},
	{name: "long lines", count: 3, text: strings.Repeat("a long line of words ", 20)},
	{name: "long unbroken lines", count: 3, text: strings.Repeat("x", 400)},
	{name: "long wide lines", count: 60, text: strings.Repeat("日本語🎉", 60)},
}

// loadedTUIModel builds a vault holding count agenda items, todos, log entries
// and notes, and returns a model that has run its Init loads over it. The model
// has no size yet.
func loadedTUIModel(t *testing.T, count int, text string) *tuiModel {
	t.Helper()
	return loadTUIPanes(t, unloadedTUIModel(t, count, text), count)
}

// unloadedTUIModel builds the same vault, and returns a model that has neither
// a size nor any items.
func unloadedTUIModel(t *testing.T, count int, text string) *tuiModel {
	t.Helper()
	vault, _ := setupQueryVault(t)
	t.Cleanup(resetCLIFlags)
	pinTodoNow(t, tuiTestDay)

	var logDay strings.Builder
	for i := 0; i < count; i++ {
		line := fmt.Sprintf("%02d %s", i, text)
		writeTodoFixture(t, vault, node.Mint(), "open", tuiTestDay, line)
		noteID := node.Mint()
		writeTestNode(t, vault, "notes/"+noteID+".md", noteID, "note", "body",
			"title: \""+line+"\"", "aliases: [note-"+fmt.Sprint(i)+"]")
		fmt.Fprintf(&logDay, "\n## 10:%02d · tester\nid:: %s\n\n%s\nsecond line\n", i%60, node.Mint(), line)
	}
	if count > 0 {
		mustWriteFile(t, dayLogPath(vault, tuiTestDay),
			"---\nid: "+node.Mint()+"\ntype: log-day\n---\n# "+tuiTestDay+"\n"+logDay.String())
	}

	m, _ := newTUITestModel(t, vault)
	return m
}

// loadTUIPanes runs m's Init loads and checks that each pane got count items.
func loadTUIPanes(t *testing.T, m *tuiModel, count int) *tuiModel {
	t.Helper()
	for _, msg := range drainTUICmd(m.Init()) {
		m = applyTUIMsg(t, m, msg)
	}
	if m.lastErr != nil {
		t.Fatalf("precondition: loading the panes failed: %v", m.lastErr)
	}
	if got := len(m.agenda.items); got != count {
		t.Fatalf("precondition: agenda holds %d items, want %d", got, count)
	}
	if got := len(m.notes.notes); got != count {
		t.Fatalf("precondition: notes holds %d items, want %d", got, count)
	}
	if count > 0 && m.log.view.SelectedLogEntry() == nil {
		t.Fatalf("precondition: log pane is empty, want %d entries", count)
	}
	return m
}

// checkTUIFits fails if view has more rows or columns than size.
func checkTUIFits(t *testing.T, view string, size tea.WindowSizeMsg) {
	t.Helper()
	rows := strings.Split(view, "\n")
	if len(rows) > size.Height {
		t.Errorf("%dx%d: view has %d rows, %d more than the terminal", size.Width, size.Height, len(rows), len(rows)-size.Height)
	}
	for i, row := range rows {
		if w := lipgloss.Width(row); w > size.Width {
			t.Errorf("%dx%d: row %d is %d cells wide: %q", size.Width, size.Height, i, w, row)
			return
		}
	}
}

// checkTUIPanes fails unless the rows that reach the terminal hold the top
// border of all four panes, each with its title directly below.
func checkTUIPanes(t *testing.T, view string, size tea.WindowSizeMsg) {
	t.Helper()
	rows := strings.Split(view, "\n")
	if len(rows) > size.Height {
		rows = rows[len(rows)-size.Height:] // what Bubble Tea draws
	}
	want := [][2]string{{"Agenda", "Log"}, {"Todos", "Notes"}}
	for i, row := range rows[:len(rows)-1] {
		if strings.Count(row, "┌") != 2 || strings.Count(row, "┐") != 2 || len(want) == 0 {
			continue
		}
		cells := strings.Split(rows[i+1], "│")
		if len(cells) != 5 || strings.TrimSpace(cells[1]) != want[0][0] || strings.TrimSpace(cells[3]) != want[0][1] {
			t.Errorf("%dx%d: row below a top border = %q, want titles %v", size.Width, size.Height, rows[i+1], want[0])
			return
		}
		want = want[1:]
	}
	for _, titles := range want {
		t.Errorf("%dx%d: no top border and title on screen for panes %v", size.Width, size.Height, titles)
	}
	if t.Failed() {
		t.Logf("%dx%d view:\n%s", size.Width, size.Height, view)
	}
}

func checkTUIView(t *testing.T, m *tuiModel, size tea.WindowSizeMsg) {
	t.Helper()
	view := m.View()
	checkTUIFits(t, view, size)
	checkTUIPanes(t, view, size)
}

func pressTUIKeys(t *testing.T, m *tuiModel, keys ...string) *tuiModel {
	t.Helper()
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		switch k {
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		}
		next, _ := m.Update(msg) // cursor-blink cmds would sleep, so drop them
		m = next.(*tuiModel)
	}
	return m
}

func TestTUIView_FitsTerminal(t *testing.T) {
	for _, c := range tuiViewContents {
		t.Run(c.name, func(t *testing.T) {
			m := loadedTUIModel(t, c.count, c.text)
			for _, size := range tuiViewSizes {
				t.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(t *testing.T) {
					checkTUIView(t, applyTUIMsg(t, m, size), size)
				})
			}
		})
	}
}

func TestTUIView_FitsAfterResize(t *testing.T) {
	large, small := tea.WindowSizeMsg{Width: 200, Height: 50}, tea.WindowSizeMsg{Width: 60, Height: 20}
	for _, c := range tuiViewContents {
		t.Run(c.name, func(t *testing.T) {
			m := applyTUIMsg(t, loadedTUIModel(t, c.count, c.text), large)
			before := m.View()
			for _, size := range []tea.WindowSizeMsg{small, large} {
				m = applyTUIMsg(t, m, size)
				checkTUIView(t, m, size)
			}
			if m.View() != before {
				t.Errorf("view differs after shrinking and growing back\nbefore:\n%s\nafter:\n%s", before, m.View())
			}
		})
	}
}

// TestTUIView_FitsWithPromptOpen opens every prompt and picker, types into it,
// and resizes while it is open.
func TestTUIView_FitsWithPromptOpen(t *testing.T) {
	wide := strings.Repeat("日本語", 40)
	long := strings.Repeat("long words ", 30)
	prompts := []struct {
		name string
		keys []string
	}{
		{"defer date", []string{"d"}},
		{"defer date, valid", []string{"d", "+3d"}},
		{"defer date, long and invalid", []string{"d", long, "enter"}},
		{"deadline, wide and invalid", []string{"D", wide}},
		{"priority", []string{"p", long}},
		{"add todo", []string{"tab", "n"}},
		{"add todo, long", []string{"tab", "n", long}},
		{"add log, wide", []string{"tab", "tab", "n", wide}},
		{"new note", []string{"tab", "tab", "tab", "n", long}},
		{"note filter", []string{"tab", "tab", "tab", "/", long}},
		{"log help", []string{"tab", "tab", "?"}},
	}
	for _, p := range prompts {
		t.Run(p.name, func(t *testing.T) {
			m := loadedTUIModel(t, 60, strings.Repeat("日本語🎉", 60))
			m = applyTUIMsg(t, m, tuiViewSizes[0])
			m = pressTUIKeys(t, m, p.keys...)
			for _, size := range append(tuiViewSizes, tuiViewSizes[0]) {
				m = applyTUIMsg(t, m, size)
				checkTUIView(t, m, size)
			}
			m = pressTUIKeys(t, m, "esc")
			checkTUIView(t, m, tuiViewSizes[0])
		})
	}
}

// TestTUIView_FitsWithNoteLinks covers the notes pane's other mode.
func TestTUIView_FitsWithNoteLinks(t *testing.T) {
	m := loadedTUIModel(t, 3, strings.Repeat("日本語🎉", 60))
	var links notesLinksLoadedMsg
	links.noteID = "note"
	for i := 0; i < 60; i++ {
		link := components.LinkDisplayItem{DisplayText: strings.Repeat("wide 日本語 ", 30), IsResolved: true}
		links.outgoing = append(links.outgoing, link)
		links.backlinks = append(links.backlinks, link)
	}
	m = applyTUIMsg(t, m, links)
	for _, size := range tuiViewSizes {
		m = applyTUIMsg(t, m, size)
		checkTUIView(t, m, size)
	}
}

// noteLinkLine is one line of the note links view that the cursor can be on.
type noteLinkLine struct {
	text   string // what identifies the line on screen
	target string // the note Enter opens from it; empty for a line that is no link
}

// noteLinksFixture returns a load of out outgoing links and back backlinks, and
// the lines it puts under the cursor, from the first to the last.
func noteLinksFixture(out, back int) (notesLinksLoadedMsg, []noteLinkLine) {
	msg := notesLinksLoadedMsg{noteID: "note"}
	lines := []noteLinkLine{{text: fmt.Sprintf("Outgoing Links (%d)", out)}}
	for i := 0; i < out; i++ {
		slug, id := fmt.Sprintf("o-%02d", i), fmt.Sprintf("out-id-%02d", i)
		msg.outgoing = append(msg.outgoing, components.LinkDisplayItem{
			NoteLink: models.NoteLink{TargetSlug: slug, TargetNoteID: id}, DisplayText: "t", IsResolved: true})
		lines = append(lines, noteLinkLine{text: "[[" + slug + "]]", target: id})
	}
	if out == 0 {
		lines = append(lines, noteLinkLine{text: "No outgoing links"})
	}
	lines = append(lines, noteLinkLine{text: fmt.Sprintf("Backlinks (%d)", back)})
	for i := 0; i < back; i++ {
		slug, id := fmt.Sprintf("b-%02d", i), fmt.Sprintf("back-id-%02d", i)
		msg.backlinks = append(msg.backlinks, components.LinkDisplayItem{
			NoteLink:    models.NoteLink{SourceNoteID: id, SourceNote: &models.Note{ID: id, Slug: slug}},
			DisplayText: "t", IsResolved: true})
		lines = append(lines, noteLinkLine{text: "[[" + slug + "]]", target: id})
	}
	if back == 0 {
		lines = append(lines, noteLinkLine{text: "No backlinks"})
	}
	return msg, lines
}

// notesPaneRows returns what each body row of the notes pane shows.
func notesPaneRows(t *testing.T, view string) []string {
	t.Helper()
	var body []string
	inside := false
	for _, row := range strings.Split(view, "\n") {
		cells := strings.Split(row, "│")
		switch {
		case len(cells) == 5 && strings.TrimSpace(cells[3]) == "Notes":
			inside = true
		case inside && len(cells) == 5:
			body = append(body, strings.TrimSpace(cells[3]))
		case inside:
			return body
		}
	}
	t.Fatalf("no notes pane in view:\n%s", view)
	return nil
}

// TestTUIView_SelectedNoteLinkStaysOnScreen walks the cursor down the note
// links view and back up. The selection is marked by colour alone, so the
// selected line is found by counting presses, and Enter confirms the count.
func TestTUIView_SelectedNoteLinkStaysOnScreen(t *testing.T) {
	loaded := loadedTUIModel(t, 1, "item")
	loaded = pressTUIKeys(t, loaded, "tab", "tab", "tab")
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 60, Height: 20}, {Width: 120, Height: 40}} {
		for _, shape := range []struct {
			name      string
			out, back int // how many links of each kind, per step of n
		}{{"outgoing", 1, 0}, {"backlinks", 0, 1}, {"both", 1, 1}} {
			t.Run(fmt.Sprintf("%s, %dx%d", shape.name, size.Width, size.Height), func(t *testing.T) {
				m := applyTUIMsg(t, loaded, size)
				for n := 1; n <= 30; n++ {
					links, lines := noteLinksFixture(n*shape.out, n*shape.back)
					m = applyTUIMsg(t, m, links)
					cursor := 0
					check := func(after string) {
						t.Helper()
						view := m.View()
						checkTUIView(t, m, size)
						if !strings.Contains(view, lines[cursor].text) {
							t.Fatalf("%d links, %s: selected line %d (%q) is not on screen:\n%s",
								n, after, cursor, lines[cursor].text, view)
						}
						rows := notesPaneRows(t, view)
						for _, line := range lines {
							if line.target != "" && !strings.Contains(view, line.text) && rows[len(rows)-1] == "" {
								t.Fatalf("%d links, %s: %s is hidden while the pane has a blank row:\n%s",
									n, after, line.text, view)
							}
						}
						_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
						got := ""
						if cmd != nil {
							got = cmd().(components.LinkSelectedMsg).NoteID
						}
						if got != lines[cursor].target {
							t.Fatalf("%d links, %s: Enter opens %q, want %q", n, after, got, lines[cursor].target)
						}
					}
					check("as loaded")
					// One press more than there is to go, at each end.
					for i := 1; i <= len(lines); i++ {
						m = pressTUIKeys(t, m, "down")
						cursor = min(i, len(lines)-1)
						check(fmt.Sprintf("%d down", i))
					}
					for i := 1; i <= len(lines); i++ {
						m = pressTUIKeys(t, m, "up")
						cursor = max(len(lines)-1-i, 0)
						check(fmt.Sprintf("%d up", i))
					}
					if rows := notesPaneRows(t, m.View()); rows[0] != "Linked Notes" {
						t.Fatalf("%d links: back at the top, the first row is %q, want the heading", n, rows[0])
					}
				}
			})
		}
	}
}

// TestTUIView_ReturnsAfterShrinking: an open prompt or a smaller terminal takes
// rows from the panes. Once they get them back, every pane must show what it
// showed before, wherever its cursor and scroll position were.
func TestTUIView_ReturnsAfterShrinking(t *testing.T) {
	check := func(t *testing.T, m *tuiModel) {
		t.Helper()
		before := m.View()
		m = pressTUIKeys(t, m, "d")
		if m.inputMode != inputModeSubFlow {
			t.Fatalf("precondition: d did not open the date prompt")
		}
		m = pressTUIKeys(t, m, "esc")
		if after := m.View(); after != before {
			t.Errorf("view differs after a prompt opened and closed\nbefore:\n%s\nafter:\n%s", before, after)
		}
		for _, size := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 30, Height: 10}, tuiViewSizes[0]} {
			m = applyTUIMsg(t, m, size)
		}
		if after := m.View(); after != before {
			t.Errorf("view differs after shrinking and growing back\nbefore:\n%s\nafter:\n%s", before, after)
		}
	}
	press := func(t *testing.T, m *tuiModel, key string, times int) *tuiModel {
		for i := 0; i < times; i++ {
			m = pressTUIKeys(t, m, key)
		}
		return m
	}

	for _, count := range []int{1, 2, 5, 8, 12, 30} {
		for _, down := range []int{0, 2, 3, 5, 25} {
			for _, up := range []int{0, 2} {
				t.Run(fmt.Sprintf("%d links, %d down, %d up", count, down, up), func(t *testing.T) {
					m := applyTUIMsg(t, loadedTUIModel(t, 1, "item"), tuiViewSizes[0])
					links := notesLinksLoadedMsg{noteID: "note"}
					for i := 0; i < count; i++ {
						links.outgoing = append(links.outgoing, components.LinkDisplayItem{DisplayText: fmt.Sprintf("L%d", i), IsResolved: true})
					}
					m = applyTUIMsg(t, m, links)
					m = press(t, m, "tab", 3)
					m = press(t, m, "j", down)
					m = press(t, m, "k", up)
					check(t, press(t, m, "tab", 1))
				})
			}
		}
	}

	for _, down := range []int{0, 1, 7, 30, 59} {
		t.Run(fmt.Sprintf("lists, %d down", down), func(t *testing.T) {
			m := applyTUIMsg(t, loadedTUIModel(t, 60, "item"), tuiViewSizes[0])
			for i := 0; i < 4; i++ {
				m = press(t, m, "j", down)
				m = press(t, m, "tab", 1)
			}
			check(t, m)
		})
	}
}

// TestTUIView_ReturnsForEveryCount covers a list that exactly fills its pane:
// one row fewer splits it into two pages, and it must become one page again.
// The size comes before the items, as in the real program.
func TestTUIView_ReturnsForEveryCount(t *testing.T) {
	// The most entries the log pane shows without a second page.
	fullLog := map[tea.WindowSizeMsg]int{
		{Width: 80, Height: 24}:  4,
		{Width: 100, Height: 30}: 7,
		{Width: 120, Height: 40}: 12,
	}
	// Each variant leaves the focus on the agenda, where d opens a prompt.
	variants := []struct {
		name string
		keys []string
	}{
		{"as loaded", nil},
		{"last log entry selected", []string{"tab", "tab", "G", "tab", "tab"}},
		{"last note selected", []string{"tab", "tab", "tab", "G", "tab"}},
		{"log help open", []string{"tab", "tab", "?", "tab", "tab"}},
	}
	for count := 1; count <= 16; count++ {
		for size, full := range fullLog {
			t.Run(fmt.Sprintf("%d items, %dx%d", count, size.Width, size.Height), func(t *testing.T) {
				unloaded := unloadedTUIModel(t, count, "item")
				for _, v := range variants {
					t.Run(v.name, func(t *testing.T) {
						m := newTUIModel(unloaded.ix, unloaded.cfg)
						m = loadTUIPanes(t, applyTUIMsg(t, m, size), count)
						if v.keys == nil && count <= full {
							last := "📝: 00 item" // newest first
							if !strings.Contains(m.View(), last) {
								t.Errorf("%q is not on screen, but the log pane has room for %d entries:\n%s", last, full, m.View())
							}
						}
						m = pressTUIKeys(t, m, v.keys...)
						checkTUIView(t, m, size)
						before := m.View()

						m = pressTUIKeys(t, m, "d")
						if m.inputMode != inputModeSubFlow {
							t.Fatalf("precondition: d did not open the date prompt")
						}
						checkTUIView(t, m, size)
						m = pressTUIKeys(t, m, "esc")
						if after := m.View(); after != before {
							t.Errorf("view differs after a prompt opened and closed\nbefore:\n%s\nafter:\n%s", before, after)
						}

						for _, s := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 30, Height: 10}, size} {
							m = applyTUIMsg(t, m, s)
						}
						if after := m.View(); after != before {
							t.Errorf("view differs after shrinking and growing back\nbefore:\n%s\nafter:\n%s", before, after)
						}
					})
				}
			})
		}
	}
}

func TestTUIView_FitsWithError(t *testing.T) {
	m := loadedTUIModel(t, 60, "item")
	m = applyTUIMsg(t, m, errMsg{err: errors.New("first line " + strings.Repeat("日本語 ", 80) + "\nsecond line")})
	for _, size := range tuiViewSizes {
		m = applyTUIMsg(t, m, size)
		checkTUIView(t, m, size)
		if !strings.Contains(m.View(), "error: first line") {
			t.Errorf("%dx%d: the error is not on screen", size.Width, size.Height)
		}
		withPrompt := pressTUIKeys(t, m, "tab", "n")
		checkTUIView(t, withPrompt, size)
		m = pressTUIKeys(t, withPrompt, "esc", "tab", "tab", "tab")
	}
}

// TestTUIView_SelectedRowStaysOnScreen: a list longer than its pane scrolls.
func TestTUIView_SelectedRowStaysOnScreen(t *testing.T) {
	for _, pane := range []struct {
		name string
		keys []string
	}{{"agenda", nil}, {"todos", []string{"tab"}}} {
		t.Run(pane.name, func(t *testing.T) {
			m := applyTUIMsg(t, loadedTUIModel(t, 60, "item"), tuiViewSizes[0])
			m = pressTUIKeys(t, m, pane.keys...)
			check := func() {
				t.Helper()
				row, title := m.agenda.selected, ""
				if pane.name == "todos" {
					row = m.todos.selected
					title = "> " + m.todos.items[row].Title
				} else {
					title = "> [open] " + m.agenda.items[row].Title
				}
				if !strings.Contains(m.View(), title) {
					t.Fatalf("selected row %d (%q) is not on screen:\n%s", row, title, m.View())
				}
			}
			for i := 0; i < 59; i++ {
				check()
				m = pressTUIKeys(t, m, "j")
			}
			for i := 0; i < 59; i++ {
				check()
				m = pressTUIKeys(t, m, "k")
			}
			check()
		})
	}
}

// TestTUIView_TooSmall: below the minimum the view says so, still fits, and
// ignores keys that would act on panes nobody can see.
func TestTUIView_TooSmall(t *testing.T) {
	m := loadedTUIModel(t, 60, "item")
	for _, size := range []tea.WindowSizeMsg{
		{Width: 59, Height: 20}, {Width: 60, Height: 19}, {Width: 200, Height: 5},
		{Width: 20, Height: 50}, {Width: 10, Height: 3}, {Width: 1, Height: 1},
	} {
		m = applyTUIMsg(t, m, size)
		view := m.View()
		checkTUIFits(t, view, size)
		if size.Width >= 20 && !strings.Contains(view, "too small") {
			t.Errorf("%dx%d: view does not say the terminal is too small: %q", size.Width, size.Height, view)
		}
		if view == "" {
			t.Errorf("%dx%d: view is empty", size.Width, size.Height)
		}
	}

	m = applyTUIMsg(t, m, tea.WindowSizeMsg{Width: 30, Height: 10})
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}); cmd != nil {
		t.Errorf("x acted on an agenda item while the panes were hidden")
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Errorf("ctrl+c did nothing in a terminal that is too small")
	}

	// A half-typed prompt survives the trip through a terminal that is too small.
	m = applyTUIMsg(t, m, tuiViewSizes[0])
	m = pressTUIKeys(t, m, "tab", "n", "half typed")
	m = applyTUIMsg(t, m, tea.WindowSizeMsg{Width: 30, Height: 10})
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Errorf("ctrl+c did nothing with a prompt open in a terminal that is too small")
	}
	m = applyTUIMsg(t, m, tuiViewSizes[0])
	checkTUIView(t, m, tuiViewSizes[0])
	if !strings.Contains(m.View(), "half typed") {
		t.Errorf("typed text was lost:\n%s", m.View())
	}
}
