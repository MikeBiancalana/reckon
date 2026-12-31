package cli

import (
	"fmt"
	"os"

	"github.com/MikeBiancalana/reckon/internal/tui/components"
	"github.com/charmbracelet/x/term"
)

// isInteractive reports whether both stdin and stdout are attached to a
// real terminal. Bubbletea's read loop hangs indefinitely on piped or
// redirected stdin, so stdin is the fatal check; stdout is checked too
// since rendering TUI escape sequences into a non-terminal stream produces
// garbled output. A package-level var (mirrors todoNow, todo.go) so tests
// can stub it -- os.Stat can't be faked directly.
var isInteractive = func() bool {
	return isTerminal(os.Stdin) && isTerminal(os.Stdout)
}

// isTerminal asks the terminal driver. The file mode is not enough: /dev/null
// is a character device too.
func isTerminal(f *os.File) bool {
	return term.IsTerminal(f.Fd())
}

// promptGuard is wired into components.PromptGuard (init below) so the
// check runs inside RunPrompt/Wizard.Run itself, not on every command via
// RootCmd.PersistentPreRunE -- most verbs never prompt and shouldn't pay
// for or be blocked by a check that doesn't apply to them.
func promptGuard() error {
	if noInputFlag || !isInteractive() {
		return fmt.Errorf("cannot show an interactive prompt: pass --no-input or run from an interactive terminal")
	}
	return nil
}

func init() {
	components.PromptGuard = promptGuard
}
