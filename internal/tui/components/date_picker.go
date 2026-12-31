package components

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	datePickerBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("39")).
				Padding(1, 2)

	datePickerTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("39"))

	datePickerPreviewStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("40")).
				Italic(true)

	datePickerErrorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")).
				Italic(true)

	datePickerHelpStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))
)

// DatePickerSubmitMsg is sent when a valid date is confirmed with Enter.
type DatePickerSubmitMsg struct {
	Date time.Time
}

// DatePickerCancelMsg is sent when the date picker is cancelled with Esc.
type DatePickerCancelMsg struct{}

// DatePicker is a TUI component for selecting dates
type DatePicker struct {
	textInput textinput.Model
	visible   bool
	title     string
	error     string
	preview   string
	width     int

	// submitted/canceled/result back Done()/Result(): result is captured
	// at the moment of a valid Enter, before Hide() clears textInput, so
	// Result() reflects the confirmed date even after the picker hides.
	submitted bool
	canceled  bool
	result    time.Time
}

// NewDatePicker creates a new date picker component
func NewDatePicker(title string) *DatePicker {
	ti := textinput.New()
	ti.Placeholder = "YYYY-MM-DD, t, tm, mon-sun, +3d, +2w"
	ti.CharLimit = 100
	ti.Width = 30

	return &DatePicker{
		textInput: ti,
		visible:   false,
		title:     title,
	}
}

// Show displays the date picker and focuses the input
func (dp *DatePicker) Show() tea.Cmd {
	dp.visible = true
	dp.error = ""
	dp.preview = ""
	dp.submitted = false
	dp.canceled = false
	dp.result = time.Time{}
	dp.textInput.SetValue("")
	return dp.textInput.Focus()
}

// Hide hides the date picker
func (dp *DatePicker) Hide() {
	dp.visible = false
	dp.textInput.Blur()
	dp.error = ""
	dp.preview = ""
	dp.textInput.SetValue("")
}

// IsVisible returns whether the date picker is visible
func (dp *DatePicker) IsVisible() bool {
	return dp.visible
}

// GetValue returns the current input value
func (dp *DatePicker) GetValue() string {
	return dp.textInput.Value()
}

// SetWidth sets the most columns the date picker may take. Zero means no limit.
func (dp *DatePicker) SetWidth(width int) {
	dp.width = width
}

// Init satisfies Prompt[time.Time]. Priming (Show) already happened before
// a DatePicker is handed to RunPrompt/Wizard, so there is nothing to do here.
func (dp *DatePicker) Init() tea.Cmd { return nil }

// Result returns the confirmed date. Only meaningful once Done() reports
// finished.
func (dp *DatePicker) Result() time.Time { return dp.result }

// Done reports whether Update has reached a terminal state.
func (dp *DatePicker) Done() (finished, canceled bool) { return dp.submitted, dp.canceled }

// Update handles Bubble Tea messages
func (dp *DatePicker) Update(msg tea.Msg) (Prompt[time.Time], tea.Cmd) {
	if !dp.visible {
		return dp, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			dp.Hide()
			dp.canceled = true
			return dp, func() tea.Msg {
				return DatePickerCancelMsg{}
			}
		case tea.KeyEnter:
			// Validate and return if valid
			input := dp.textInput.Value()
			if input == "" {
				dp.error = "Please enter a date"
				return dp, nil
			}

			// Try to parse the date
			date, err := ParseRelativeDate(input)
			if err != nil {
				dp.error = "Invalid date: " + err.Error()
				return dp, nil
			}

			// Valid date: capture it before Hide() clears textInput, then
			// self-signal submission.
			dp.result = date
			dp.submitted = true
			dp.Hide()
			return dp, func() tea.Msg {
				return DatePickerSubmitMsg{Date: date}
			}
		}
	}

	// Update text input and refresh preview
	var cmd tea.Cmd
	dp.textInput, cmd = dp.textInput.Update(msg)

	// Update preview based on current input
	dp.updatePreview()

	return dp, cmd
}

// updatePreview updates the preview and error messages based on current input
func (dp *DatePicker) updatePreview() {
	input := dp.textInput.Value()

	if input == "" {
		dp.error = ""
		dp.preview = ""
		return
	}

	// Try to parse the date
	date, err := ParseRelativeDate(input)
	if err != nil {
		dp.error = err.Error()
		dp.preview = ""
		return
	}

	// Valid date - show preview
	dp.error = ""
	description := GetDateDescription(date)
	dp.preview = FormatDate(date) + " (" + description + ")"
}

// View renders the date picker
func (dp *DatePicker) View() string {
	if !dp.visible {
		return ""
	}

	// Build the content
	var content string

	// Title
	content += datePickerTitleStyle.Render(dp.title) + "\n\n"

	// Input field
	content += "Date: " + dp.textInput.View() + "\n"

	// Preview or error
	if dp.error != "" {
		content += datePickerErrorStyle.MaxWidth(dp.messageWidth()).Render("✗ "+dp.error) + "\n"
	} else if dp.preview != "" {
		content += datePickerPreviewStyle.Render("→ "+dp.preview) + "\n"
	} else {
		content += "\n"
	}

	// Help text
	content += "\n"
	content += datePickerHelpStyle.Render("ESC: cancel  ENTER: confirm")

	// Wrap in box
	return datePickerBoxStyle.Render(content)
}

// messageWidth is the room for the error line, which quotes what the user typed
// and so can be any length. Zero means no limit.
func (dp *DatePicker) messageWidth() int {
	if dp.width <= 0 {
		return 0
	}
	return max(1, dp.width-datePickerBoxStyle.GetHorizontalFrameSize())
}

// ParsedDate returns the parsed date from the current input
// Returns error if input is invalid or empty
func (dp *DatePicker) ParsedDate() (time.Time, error) {
	input := dp.textInput.Value()
	if input == "" {
		return time.Time{}, nil
	}
	return ParseRelativeDate(input)
}
