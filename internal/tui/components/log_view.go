package components

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/MikeBiancalana/reckon/internal/logger"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	logStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("99")).
			Bold(true)

	focusedLogStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")).
			Bold(true)
)

// LogEntryRow is one row of LogView: an index `log-entry` node
// (internal/node/logparser.go).
type LogEntryRow struct {
	ID        string
	Timestamp time.Time
	Content   string
	EntryType string
}

// LogEntryItem represents a log entry in the list
type LogEntryItem struct {
	entry LogEntryRow
}

func (l LogEntryItem) FilterValue() string { return l.entry.Content }

// LogDelegate handles rendering of log entry items
type LogDelegate struct {
	width int
}

func (d LogDelegate) Height() int                               { return 1 }
func (d LogDelegate) Spacing() int                              { return 0 }
func (d LogDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }

func (d LogDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(LogEntryItem)
	if !ok {
		return
	}

	// Render log entry with icon
	timeStr := item.entry.Timestamp.Format("15:04")
	var icon string
	switch item.entry.EntryType {
	case "meeting":
		icon = "📅"
	case "break":
		icon = "☕"
	default:
		icon = "📝"
	}

	// An entry's body can hold line breaks, but the list gives each item 1 row.
	text := fmt.Sprintf("%s %s: %s", timeStr, icon, strings.Join(strings.Fields(item.entry.Content), " "))

	// Truncate to available width to prevent pane from expanding horizontally
	if d.width > 0 {
		text = lipgloss.NewStyle().MaxWidth(d.width).Render(text)
	}

	// Highlight selected item
	if index == m.Index() {
		text = SelectedStyle.Render(text)
	} else {
		text = logStyle.Render(text)
	}

	fmt.Fprintf(w, "%s", text)
}

// buildLogItems converts log entries into list items.
func buildLogItems(logEntries []LogEntryRow) []list.Item {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("log_view: panic in buildLogItems", "error", r, slog.String("stack", fmt.Sprintf("%v", r)))
		}
	}()

	items := make([]list.Item, 0)

	for _, entry := range logEntries {
		if entry.ID == "" {
			logger.Warn("log_view: skipping log entry with empty ID")
			continue
		}

		items = append(items, LogEntryItem{entry: entry})
	}

	return items
}

// LogView represents the log entries component
type LogView struct {
	list       list.Model
	logEntries []LogEntryRow // keep track of original log entries for state management
	focused    bool
	width      int
	height     int
}

func NewLogView(logEntries []LogEntryRow) *LogView {
	items := buildLogItems(logEntries)

	delegate := LogDelegate{}
	l := list.New(items, delegate, 0, 0)
	l.Title = "Log Entries"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = logStyle
	// The list lays its full help out in columns, and drops or cuts what does
	// not fit a narrow or short pane, so LogView draws the help itself.
	l.SetShowHelp(false)
	// Short enough for both to share a row of the help in a narrow pane.
	l.KeyMap.GoToStart.SetHelp("g/home", "first")
	l.KeyMap.GoToEnd.SetHelp("G/end", "last")

	return &LogView{
		list:       l,
		logEntries: logEntries,
	}
}

// Update handles messages for the log view
func (lv *LogView) Update(msg tea.Msg) (*LogView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if !lv.focused {
			var cmd tea.Cmd
			lv.list, cmd = lv.list.Update(msg)
			return lv, cmd
		}
	}

	var cmd tea.Cmd
	lv.list, cmd = lv.list.Update(msg)
	// The key may have opened or closed the help.
	lv.SetSize(lv.width, lv.height)
	return lv, cmd
}

// View renders the entries, with the key help at the bottom.
func (lv *LogView) View() string {
	help := lv.helpRows()
	body := lv.list.View()
	if len(lv.list.Items()) == 0 {
		body = lipgloss.NewStyle().Width(lv.width).Render("Log Entries\n\nNo log entries yet - press n to add one")
	}
	body = lipgloss.NewStyle().Height(lv.height - len(help)).Render(body)
	return body + "\n" + strings.Join(help, "\n")
}

// helpRows renders the short or full key help, whichever is open, as rows no
// wider than the view. Every key that is enabled is on one of them.
func (lv *LogView) helpRows() []string {
	bindings := lv.list.ShortHelp()
	if lv.list.Help.ShowAll {
		bindings = nil
		for _, group := range lv.list.FullHelp() {
			bindings = append(bindings, group...)
		}
	}

	styles := lv.list.Help.Styles
	separator := styles.ShortSeparator.Render(lv.list.Help.ShortSeparator)
	var rows []string
	row := ""
	for _, b := range bindings {
		if !b.Enabled() {
			continue
		}
		item := styles.ShortKey.Render(b.Help().Key) + " " + styles.ShortDesc.Render(b.Help().Desc)
		switch {
		case row == "":
			row = item
		case lipgloss.Width(row+separator+item) <= lv.width:
			row += separator + item
		default:
			rows = append(rows, row)
			row = item
		}
	}
	return append(rows, row)
}

// unpagedHeight is a list height that no day's log entries fill.
const unpagedHeight = 1 << 20

// titledListRows is the fewest rows the list needs for its title, one entry and
// the page dots.
const titledListRows = 5

// SetSize sets the size of the view. What the view then shows depends only on
// the size, the entries, the cursor and the key help, not on earlier sizes.
func (lv *LogView) SetSize(width, height int) {
	lv.width, lv.height = width, height
	lv.list.SetDelegate(LogDelegate{width: lv.width})

	// The paging keys are enabled, and so listed, only once there is a second
	// page. Their rows then take more room from the list.
	lv.sizeList(unpagedHeight)
	help := len(lv.helpRows())
	lv.fitList(help)
	if paged := len(lv.helpRows()); paged > help {
		lv.fitList(paged)
	}
}

// fitList gives the list the rows that helpRows rows of help leave. A list too
// short for its title and page dots shows entries only.
func (lv *LogView) fitList(helpRows int) {
	rows := lv.height - helpRows
	titled := rows >= titledListRows
	lv.list.SetShowTitle(titled)
	lv.list.SetShowPagination(titled)
	// A blank row separates the entries from the help. It is given up before the
	// title is.
	if rows > titledListRows || (!titled && rows > 1) {
		rows--
	}
	lv.sizeList(max(rows, 1))
}

// sizeList sets the list's height. The list decides whether to keep rows for
// the page dots from the number of pages it had before the call. So start from
// one page. If the entries do not fit on it, the first call at the real height
// makes more pages, and the second makes room for their dots.
func (lv *LogView) sizeList(height int) {
	lv.list.SetSize(lv.width, unpagedHeight)
	if height != unpagedHeight {
		lv.list.SetSize(lv.width, height)
		lv.list.SetSize(lv.width, height)
	}
}

// SetFocused sets whether this component is focused
func (lv *LogView) SetFocused(focused bool) {
	lv.focused = focused
	if focused {
		lv.list.Styles.Title = focusedLogStyle
	} else {
		lv.list.Styles.Title = logStyle
	}
}

// UpdateLogEntries updates the list with new log entries
func (lv *LogView) UpdateLogEntries(logEntries []LogEntryRow) {
	// Preserve cursor position by finding the currently selected log entry ID
	selectedItem := lv.list.SelectedItem()
	var selectedLogEntryID string
	if selectedItem != nil {
		if logItem, ok := selectedItem.(LogEntryItem); ok {
			selectedLogEntryID = logItem.entry.ID
		}
	}

	lv.logEntries = logEntries
	items := buildLogItems(logEntries)
	lv.list.SetItems(items)

	// Restore cursor to the previously selected log entry
	if selectedLogEntryID != "" {
		for i, item := range items {
			if logItem, ok := item.(LogEntryItem); ok && logItem.entry.ID == selectedLogEntryID {
				lv.list.Select(i)
				break
			}
		}
	}

	lv.SetSize(lv.width, lv.height)
}

// SelectedLogEntry returns the currently selected log entry
func (lv *LogView) SelectedLogEntry() *LogEntryRow {
	item := lv.list.SelectedItem()
	if item == nil {
		return nil
	}
	logItem, ok := item.(LogEntryItem)
	if !ok {
		return nil
	}
	// Create a copy and return pointer to it
	entry := logItem.entry
	return &entry
}
