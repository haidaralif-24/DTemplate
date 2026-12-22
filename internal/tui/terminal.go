package tui

import (
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
)

func Run() error {
	// Bubble Tea can open a controlling terminal when stdin is redirected.
	// DTemplate requires the caller to provide both terminal streams.
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) || os.Getenv("TERM") == "dumb" {
		return fmt.Errorf("tui requires an interactive terminal on stdin and stdout")
	}
	_, err := tea.NewProgram(newModel(), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout)).Run()
	return err
}

func (*model) Init() tea.Cmd { return nil }

type previewReady int

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.PasteMsg:
		if m.field() != "" && m.options() == nil {
			m.handle("", msg.Content)
		}
	case previewReady:
		if int(msg) == m.previewID {
			m.waiting = false
		}
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+d" {
			key = "ctrl+c"
		}
		if key == "y" && m.confirm != nil && m.waiting {
			return m, nil
		}
		reviewing := m.confirm != nil
		if m.handle(key, msg.Text) {
			return m, tea.Quit
		}
		if !reviewing && m.confirm != nil {
			// Ignore queued keystrokes during the first preview frame. An old
			// timer cannot enable a later preview after Esc and re-entry.
			m.previewID++
			m.waiting = true
			id := previewReady(m.previewID)
			return m, tea.Tick(50*time.Millisecond, func(time.Time) tea.Msg { return id })
		}
	}
	return m, nil
}

func (m *model) View() tea.View {
	v := tea.NewView(m.view())
	v.AltScreen = true
	return v
}
