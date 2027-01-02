package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/MikeBiancalana/reckon/internal/config"
	"github.com/MikeBiancalana/reckon/internal/index"
	"github.com/MikeBiancalana/reckon/internal/models"
	"github.com/MikeBiancalana/reckon/internal/tui/components"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// tuiFocus identifies which of the 4 fixed panes currently has keyboard
// focus (tui_keyboard.go's global Tab focus-cycle).
type tuiFocus int

const (
	focusAgenda tuiFocus = iota
	focusTodos
	focusLog
	focusNotes
)

// tuiInputMode gates the keyboard priority chain (tui_keyboard.go): a
// sub-flow capture (agenda d/D/p arg entry) steals key events from the
// focused pane's own normal-mode handling until it completes or is
// cancelled.
type tuiInputMode int

const (
	inputModeNormal tuiInputMode = iota
	inputModeSubFlow
)

// tuiSubFlowKind identifies which text-capture sub-flow (tui_keyboard.go) is
// currently stealing key events, when inputMode is inputModeSubFlow: an
// agenda actuator arg (defer/deadline/priority) or one of the 3 pane
// creation flows (add todo, add log, new note).
type tuiSubFlowKind int

const (
	subFlowNone tuiSubFlowKind = iota
	subFlowAgendaDefer
	subFlowAgendaDeadline
	subFlowAgendaPriority
	subFlowAddTodo
	subFlowAddLog
	subFlowNewNote
)

// tuiModel is the top-level bubbletea model for `rk tui`: a persistent
// 4-pane porcelain over the index (reads) and the unexported CLI verbs
// (writes). All orchestration lives in package cli because the verbs it
// calls are unexported.
type tuiModel struct {
	ix       *index.Index
	cfg      *config.Config
	vaultDir string

	agenda *agendaPane
	todos  *todosPane
	log    *logPane
	notes  *notesPane

	focus     tuiFocus
	inputMode tuiInputMode

	// subFlow/subFlowRef track the in-progress agenda actuator arg capture
	// (d/D/p); datePicker and textEntry are the two widgets those sub-flows
	// drive.
	subFlow    tuiSubFlowKind
	subFlowRef string
	datePicker *components.DatePicker
	textEntry  *components.TextEntryBar

	width  int
	height int

	lastErr error
}

// ─────────────────────────────────────────────────────────────────────────────
// Async result msg types
// ─────────────────────────────────────────────────────────────────────────────

// agendaLoadedMsg carries buildAgenda's result (today.go).
type agendaLoadedMsg struct {
	items    []agendaItem
	warnings []string
}

// todosLoadedMsg carries listDurableTodos+listEphemeralTodos's result
// (todo.go).
type todosLoadedMsg struct {
	items []todoListItem
}

// logLoadedMsg carries loadLogEntries's result (tui_read.go).
type logLoadedMsg struct {
	entries []components.LogEntryRow
}

// notesListLoadedMsg carries listNotes's result (tui_read.go).
type notesListLoadedMsg struct {
	notes []*models.Note
}

// notesLinksLoadedMsg carries loadNotesPaneLinks's result (tui_read.go) for
// one note.
type notesLinksLoadedMsg struct {
	noteID    string
	outgoing  []components.LinkDisplayItem
	backlinks []components.LinkDisplayItem
}

// notesToRows converts listNotes' models.Note rows into the
// components.IndexRow shape NotePicker.Show takes. Only title and slug
// survive with parity; tags/created are folded into Props without
// formatting parity since NotePicker.Description() is display-only here.
func notesToRows(notes []*models.Note) []components.IndexRow {
	rows := make([]components.IndexRow, len(notes))
	for i, n := range notes {
		props := map[string]string{
			"slug": n.Slug,
			"tags": strings.Join(n.Tags, ", "),
		}
		if !n.CreatedAt.IsZero() {
			props["created"] = n.CreatedAt.Format("2006-01-02")
		}
		rows[i] = components.IndexRow{
			ID:    n.ID,
			Title: n.Title,
			Type:  "note",
			Props: props,
		}
	}
	return rows
}

// mutationDoneMsg signals a verb call (addDurableTodo, dispatchTodayAct,
// appendLogEntry, createNote) completed and the index was reconciled; the
// model responds by re-firing the affected pane's load cmd.
type mutationDoneMsg struct {
	kind string
}

// errMsg carries an error from any async load or mutation cmd.
type errMsg struct {
	err error
}

// ─────────────────────────────────────────────────────────────────────────────
// tea.Model
// ─────────────────────────────────────────────────────────────────────────────

// Init batches the 4 initial pane load cmds.
func (m *tuiModel) Init() tea.Cmd {
	return tea.Batch(m.loadAgendaCmd(), m.loadTodosCmd(), m.loadLogCmd(), m.loadNotesListCmd())
}

// Update handles msg, then lays the view out again: a key or a failed load can
// open or close the footer, which changes how many rows the panes get.
func (m *tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		return m, m.handleWindowSize(size)
	}
	model, cmd := m.dispatch(msg)
	m.layout()
	return model, cmd
}

// dispatch is the flat msg.(type) dispatcher for every message except a
// resize: key input (tui_keyboard.go), the 4 panes' async load results,
// mutation completion, errors, and what the embedded widgets send themselves.
func (m *tuiModel) dispatch(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case agendaLoadedMsg:
		items := msg.items
		if items == nil {
			items = []agendaItem{}
		}
		m.agenda.items = items
		m.agenda.reselect()
		return m, nil

	case todosLoadedMsg:
		items := msg.items
		if items == nil {
			items = []todoListItem{}
		}
		m.todos.items = items
		m.todos.reselect()
		return m, nil

	case logLoadedMsg:
		m.log.view.UpdateLogEntries(msg.entries)
		return m, nil

	case notesListLoadedMsg:
		m.notes.notes = msg.notes
		m.notes.picker.Show(notesToRows(msg.notes))
		return m, nil

	case list.FilterMatchesMsg:
		// The picker filters in a command. Its answer belongs to the picker
		// even if the focus has moved on since.
		return m, m.updateNotePicker(msg)

	case components.NotePickerCancelMsg:
		// The picker hides itself on Esc, but the pane has nothing to go back
		// to, so show the whole list again.
		m.notes.picker.Show(notesToRows(m.notes.notes))
		return m, nil

	case components.NotePickerSelectMsg:
		return m, m.selectNoteCmd(msg.NoteSlug)

	case notesLinksLoadedMsg:
		m.notes.links.UpdateLinks(msg.noteID, msg.outgoing, msg.backlinks)
		m.notes.links.SetFocused(true)
		m.notes.mode = notesShowInspect
		return m, nil

	case components.LinkSelectedMsg:
		if msg.NoteID == "" {
			// Unresolved link: nothing to navigate to.
			return m, nil
		}
		m.notes.links.SetLoading(msg.NoteID, true)
		return m, m.loadNotesLinksCmd(msg.NoteID)

	case mutationDoneMsg:
		return m, m.reloadCmdFor(msg.kind)

	case errMsg:
		m.lastErr = msg.err
		return m, nil
	}
	return m, m.updateInputWidget(msg)
}

// updateInputWidget passes msg to the widget that keys currently go to, if it
// is a text input. Inputs answer their own commands (paste, cursor blink) with
// message types this package cannot name.
func (m *tuiModel) updateInputWidget(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	case m.inputMode == inputModeSubFlow:
		switch m.subFlow {
		case subFlowAgendaDefer, subFlowAgendaDeadline:
			var p components.Prompt[time.Time]
			p, cmd = m.datePicker.Update(msg)
			m.datePicker = p.(*components.DatePicker)
		default:
			m.textEntry, cmd = m.textEntry.Update(msg)
		}
	case m.focus == focusNotes && m.notes.mode == notesShowBrowse:
		cmd = m.updateNotePicker(msg)
	}
	return cmd
}

// updateNotePicker passes msg to the notes pane's picker.
func (m *tuiModel) updateNotePicker(msg tea.Msg) tea.Cmd {
	p, cmd := m.notes.picker.Update(msg)
	m.notes.picker = p.(*components.NotePicker)
	return cmd
}

// View renders the 4 panes with the footer below them. It never returns more
// rows or columns than the terminal has: Bubble Tea drops the top rows of a
// view that is too tall.
func (m *tuiModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "" // not sized yet
	}
	if m.tooSmall() {
		msg := fmt.Sprintf("Terminal too small: rk tui needs %dx%d, this is %dx%d. Enlarge it, or press ctrl+c to quit.",
			tuiMinWidth, tuiMinHeight, m.width, m.height)
		return lipgloss.NewStyle().Width(m.width).MaxWidth(m.width).MaxHeight(m.height).Render(msg)
	}

	agendaBox := renderPaneBox("Agenda", m.focus == focusAgenda, m.agenda.width, m.agenda.height, renderAgendaBody(m.agenda))
	todosBox := renderPaneBox("Todos", m.focus == focusTodos, m.todos.width, m.todos.height, renderTodosBody(m.todos))
	logBox := renderPaneBox("Log", m.focus == focusLog, m.log.width, m.log.height, m.log.view.View())
	var notesBody string
	if m.notes.mode == notesShowBrowse {
		notesBody = m.notes.picker.View()
	} else {
		notesBody = m.notes.links.View()
	}
	notesBox := renderPaneBox("Notes", m.focus == focusNotes, m.notes.width, m.notes.height, notesBody)

	left := lipgloss.JoinVertical(lipgloss.Left, agendaBox, todosBox)
	right := lipgloss.JoinVertical(lipgloss.Left, logBox, notesBox)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	if footer := m.footerView(); footer != "" {
		return body + "\n" + footer
	}
	return body
}

// footerView renders what sits below the panes: the open prompt, if any, then
// the last error, if any, on one line.
func (m *tuiModel) footerView() string {
	var parts []string
	if m.inputMode == inputModeSubFlow {
		switch m.subFlow {
		case subFlowAgendaDefer, subFlowAgendaDeadline:
			parts = append(parts, m.datePicker.View())
		case subFlowAgendaPriority, subFlowAddTodo, subFlowAddLog, subFlowNewNote:
			parts = append(parts, m.textEntry.View())
		}
	}
	if m.lastErr != nil {
		parts = append(parts, tuiErrStyle.Render(components.TruncateRow("error: "+m.lastErr.Error(), m.width)))
	}
	return strings.Join(parts, "\n")
}

// ─────────────────────────────────────────────────────────────────────────────
// Load cmd builders (Init + reload-after-mutation): each closure captures
// only *sql.DB/*index.Index and any plain values it needs, never a pointer
// into pane state, so a stale/in-flight load can never write back over
// newer data (async-closure-capture pitfall, docs/REVIEW_PATTERNS.md).
// ─────────────────────────────────────────────────────────────────────────────

func (m *tuiModel) loadAgendaCmd() tea.Cmd {
	db := m.ix.DB()
	today := todoNow().Format("2006-01-02")
	return func() tea.Msg {
		items, warnings, err := buildAgenda(db, today)
		if err != nil {
			return errMsg{err: err}
		}
		return agendaLoadedMsg{items: items, warnings: warnings}
	}
}

func (m *tuiModel) loadTodosCmd() tea.Cmd {
	db := m.ix.DB()
	return func() tea.Msg {
		durItems, err := listDurableTodos(db, false, "")
		if err != nil {
			return errMsg{err: err}
		}
		ephItems, err := listEphemeralTodos(db, false)
		if err != nil {
			return errMsg{err: err}
		}
		items := append(append([]todoListItem{}, durItems...), ephItems...)
		return todosLoadedMsg{items: items}
	}
}

func (m *tuiModel) loadLogCmd() tea.Cmd {
	db := m.ix.DB()
	return func() tea.Msg {
		entries, err := loadLogEntries(db)
		if err != nil {
			return errMsg{err: err}
		}
		return logLoadedMsg{entries: entries}
	}
}

func (m *tuiModel) loadNotesListCmd() tea.Cmd {
	db := m.ix.DB()
	return func() tea.Msg {
		notes, err := listNotes(db)
		if err != nil {
			return errMsg{err: err}
		}
		return notesListLoadedMsg{notes: notes}
	}
}

func (m *tuiModel) loadNotesLinksCmd(noteID string) tea.Cmd {
	db := m.ix.DB()
	return func() tea.Msg {
		outgoing, backlinks, err := loadNotesPaneLinks(db, noteID)
		if err != nil {
			return errMsg{err: err}
		}
		return notesLinksLoadedMsg{noteID: noteID, outgoing: outgoing, backlinks: backlinks}
	}
}

// selectNoteCmd resolves a NotePickerSelectMsg's slug to a note id and fires
// the link-graph load for it.
func (m *tuiModel) selectNoteCmd(slug string) tea.Cmd {
	db := m.ix.DB()
	return func() tea.Msg {
		id, err := resolveNoteIDBySlug(db, slug)
		if err != nil {
			return errMsg{err: err}
		}
		if id == "" {
			return errMsg{err: fmt.Errorf("tui: notes pane: no note found matching slug %q", slug)}
		}
		outgoing, backlinks, err := loadNotesPaneLinks(db, id)
		if err != nil {
			return errMsg{err: err}
		}
		return notesLinksLoadedMsg{noteID: id, outgoing: outgoing, backlinks: backlinks}
	}
}

// reloadCmdFor fires the reload cmd for the pane a mutation just wrote to:
// the agenda actuator sub-flow and the add-todo/add-log/create-note
// keybindings (tui_keyboard.go) all funnel through this same dispatch.
func (m *tuiModel) reloadCmdFor(kind string) tea.Cmd {
	switch kind {
	case "agenda":
		return m.loadAgendaCmd()
	case "todos":
		return m.loadTodosCmd()
	case "log":
		return m.loadLogCmd()
	case "notes":
		return m.loadNotesListCmd()
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// View rendering (plain, no-frills: each pane is a bordered box, the
// focused one highlighted).
// ─────────────────────────────────────────────────────────────────────────────

var (
	tuiPaneStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	tuiFocusedPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("39")).
				Padding(0, 1)

	tuiPaneTitleStyle = lipgloss.NewStyle().Bold(true)

	tuiErrStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

// Cells a pane's frame takes from its outer size.
const (
	paneBorder  = 2 // both sides, in each direction
	panePadding = 2 // left + right
	paneTitle   = 1 // the title row
)

// paneContentDims computes the width/height left for a pane's body once the
// frame renderPaneBox draws (border, padding and title row) is subtracted from
// the pane's outer size. renderPaneBox and each pane wrapper's SetSize
// (tui_panes.go) must agree on it, or an inner widget lays itself out for room
// it does not get.
func paneContentDims(width, height int) (innerW, innerH int) {
	return clampDim(width - paneBorder - panePadding), clampDim(height - paneBorder - paneTitle)
}

// renderPaneBox draws a titled, bordered box of exactly width x height cells,
// styled to indicate whether it currently has focus. A lipgloss style's Width
// includes its padding but not its border, and its Height is a minimum that
// taller content overflows, so content is clipped to fit before it is boxed.
func renderPaneBox(title string, focused bool, width, height int, body string) string {
	style := tuiPaneStyle
	if focused {
		style = tuiFocusedPaneStyle
	}
	bodyW, bodyH := paneContentDims(width, height)
	contentH := bodyH + paneTitle
	content := lipgloss.NewStyle().MaxWidth(bodyW).MaxHeight(contentH).
		Render(tuiPaneTitleStyle.Render(title) + "\n" + body)
	return style.Width(bodyW + panePadding).Height(contentH).Render(content)
}

// renderAgendaBody renders the visible page of the agenda pane's rows.
func renderAgendaBody(p *agendaPane) string {
	if len(p.items) == 0 {
		return "today: nothing due"
	}
	innerW, innerH := paneContentDims(p.width, p.height)
	start, end := components.VisibleRows(p.selected, len(p.items), innerH)
	var rows []string
	for i := start; i < end; i++ {
		it := p.items[i]
		marker := ""
		if it.ReadOnly {
			marker = " [read-only]"
		}
		cursor := components.RowCursor(i == p.selected)
		line := fmt.Sprintf("[%s]%s %s", it.State, marker, it.Title)
		rows = append(rows, cursor+components.TruncateRow(line, innerW-len(cursor)))
	}
	return strings.Join(rows, "\n")
}

// renderTodosBody renders the visible page of the todos pane's subject-only
// rows: the item's Title (or Body as fallback), never the full node body.
func renderTodosBody(p *todosPane) string {
	if len(p.items) == 0 {
		return "todo: no items"
	}
	innerW, innerH := paneContentDims(p.width, p.height)
	start, end := components.VisibleRows(p.selected, len(p.items), innerH)
	var rows []string
	for i := start; i < end; i++ {
		text := p.items[i].Title
		if text == "" {
			text = p.items[i].Body
		}
		cursor := components.RowCursor(i == p.selected)
		rows = append(rows, cursor+components.TruncateRow(text, innerW-len(cursor)))
	}
	return strings.Join(rows, "\n")
}
