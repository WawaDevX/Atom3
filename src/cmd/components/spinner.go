package components

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type finishMsg struct{}

type loadingModel struct {
	spinner       spinner.Model
	message       string
	showCheckmark bool
	finished      bool
}

func (m loadingModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m loadingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case finishMsg:
		m.finished = true
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m loadingModel) View() string {
	return m.spinner.View() + " " + m.message
}

type LoadingSpinner struct {
	program       *tea.Program
	done          chan struct{}
	message       string
	showCheckmark bool
}

/*
	Spinner component to be used next to messages.

	args:

		message: the message to be displayed
		showCheckmark: whether to show a checkmark at the end of the spinner
	
*/
func StartSpinner(message string, showCheckmark bool) *LoadingSpinner {
	s := spinner.New(
		spinner.WithSpinner(spinner.Spinner{
			Frames: []string{
				"∙∙∙",
				"●∙∙",
				"∙●∙",
				"∙∙●",
				"∙∙∙",
			},
			FPS: 120 * time.Millisecond,
		}),
		spinner.WithStyle(
			lipgloss.NewStyle().Foreground(lipgloss.Color("205")),
		),
	)

	p := tea.NewProgram(loadingModel{
		spinner: s,
		message: message,
	})

	loading := &LoadingSpinner{
		program:       p,
		done:          make(chan struct{}),
		message:       message,
		showCheckmark: showCheckmark,
	}

	go func() {
		defer close(loading.done)
		_, _ = p.Run()

		if showCheckmark {
			fmt.Println(
				lipgloss.NewStyle().
					Foreground(lipgloss.Color("42")).
					Render("✓") + " " + message,
			)
		}
	}()

	return loading
}

/* stop the spinner */
func (s *LoadingSpinner) Stop() {
	s.program.Send(finishMsg{})
	<-s.done
}
