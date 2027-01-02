package components

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// TruncateRow renders text as a single row of at most width cells. Line breaks
// become spaces, so one item can never take more than the one row its list
// counted for it. A width of 0 or less does not cut.
func TruncateRow(text string, width int) string {
	return cutLine(oneLine(text), width)
}

// VisibleRows returns the half-open range of a count-row list to draw where
// there is room for rows of them: the page that holds the selected row.
func VisibleRows(selected, count, rows int) (start, end int) {
	if rows <= 0 {
		return 0, 0
	}
	start = selected / rows * rows
	return start, min(start+rows, count)
}

// RowCursor is the marker in front of a list row.
func RowCursor(selected bool) string {
	if selected {
		return "> "
	}
	return "  "
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func cutLine(line string, width int) string {
	if width <= 0 {
		return line
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(line)
}

// listFrame is the terminal size of a full-view list: a header, one row per
// item and a footer. The zero value is a size not yet known, which draws
// everything.
type listFrame struct {
	width, height int
}

func (f *listFrame) resize(msg tea.WindowSizeMsg) {
	f.width, f.height = msg.Width, msg.Height
}

// help is the key line of a list whose space key does action, in the short
// form when the long one would be cut.
func (f listFrame) help(action string) string {
	line := "j/k: move  space/enter: " + action + "  q: quit"
	if f.width > 0 && lipgloss.Width(line) > f.width {
		return "j/k: move  space: " + action + "  q: quit"
	}
	return line
}

// render draws the page of count rows that holds cursor, between header and
// footer, within the frame. row returns one item's line without its cursor
// marker, and must not contain line breaks. Bubble Tea drops the top rows of a
// view taller than the terminal, so the view never has more rows than that.
func (f listFrame) render(header string, count, cursor int, row func(int) string, footer ...string) string {
	start, end := 0, count
	if f.height > 0 {
		start, end = VisibleRows(cursor, count, max(f.height-1-len(footer), 1))
	}

	lines := []string{header}
	if count == 0 {
		lines = append(lines, "(no items)")
	}
	for i := start; i < end; i++ {
		lines = append(lines, RowCursor(i == cursor)+row(i))
	}
	lines = append(lines, footer...)

	// A terminal too short for all three parts loses the top ones.
	if f.height > 0 && len(lines) > f.height {
		lines = lines[len(lines)-f.height:]
	}
	for i := range lines {
		lines[i] = cutLine(lines[i], f.width)
	}
	return strings.Join(lines, "\n")
}
