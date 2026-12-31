package cli

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// paneDims is the computed width/height for each of the 4 fixed panes,
// derived by calcPaneDims from the area the panes share.
type paneDims struct {
	agendaWidth, agendaHeight int
	todosWidth, todosHeight   int
	logWidth, logHeight       int
	notesWidth, notesHeight   int
}

// calcPaneDims computes each pane's outer width/height from the w/h they share,
// clamping negative dimensions to 0 (edge case: a resize below the
// panes' minimum layout). Fixed 2x2 grid: agenda/todos share the left
// column, log/notes share the right column.
func calcPaneDims(w, h int) paneDims {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	leftW := w / 2
	rightW := w - leftW
	topH := h / 2
	bottomH := h - topH

	return paneDims{
		agendaWidth: leftW, agendaHeight: topH,
		todosWidth: leftW, todosHeight: bottomH,
		logWidth: rightW, logHeight: topH,
		notesWidth: rightW, notesHeight: bottomH,
	}
}

// tuiMinWidth and tuiMinHeight are the smallest terminal the four panes are
// drawn in. Below this the log and notes panes no longer have room for one
// item and their key help.
const (
	tuiMinWidth  = 60
	tuiMinHeight = 20
)

// tooSmall reports whether the terminal is known to be too small for the
// panes. A model that has not been sized yet is not too small.
func (m *tuiModel) tooSmall() bool {
	sized := m.width > 0 && m.height > 0
	return sized && (m.width < tuiMinWidth || m.height < tuiMinHeight)
}

// handleWindowSize records the terminal's size and lays the view out for it.
func (m *tuiModel) handleWindowSize(msg tea.WindowSizeMsg) tea.Cmd {
	m.width = clampDim(msg.Width)
	m.height = clampDim(msg.Height)
	m.layout()
	return nil
}

// layout divides the terminal between the footer and the four panes. It must
// run after anything that can change the footer's height, not only a resize.
func (m *tuiModel) layout() {
	if m.width == 0 || m.height == 0 || m.tooSmall() {
		return // no panes are drawn; keep their last usable sizes
	}
	m.datePicker.SetWidth(m.width)
	m.textEntry.SetWidth(m.width)

	paneRows := m.height
	if footer := m.footerView(); footer != "" {
		paneRows -= lipgloss.Height(footer)
	}
	dims := calcPaneDims(m.width, paneRows)
	m.agenda.SetSize(dims.agendaWidth, dims.agendaHeight)
	m.todos.SetSize(dims.todosWidth, dims.todosHeight)
	m.log.SetSize(dims.logWidth, dims.logHeight)
	m.notes.SetSize(dims.notesWidth, dims.notesHeight)
}
