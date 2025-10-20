package tui

import (
	"fmt"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type topicPhase int

const (
	phaseName topicPhase = iota
	phaseKind
)

type topicCreatorModel struct {
	phase     topicPhase
	nameInput textinput.Model
	kindInput textinput.Model
	tracker   *core.Tracker
	cancelled bool
	err       error
	keys      topicCreatorKeyMap
}

type topicCreatorKeyMap struct {
	quit    key.Binding
	confirm key.Binding
	next    key.Binding
	prev    key.Binding
}

func StartTopicCreator(tracker *core.Tracker) error {
	// Initialize text inputs
	nameInput := textinput.New()
	nameInput.Placeholder = "Enter topic name (e.g., Go Programming)"
	nameInput.CharLimit = 50
	nameInput.Prompt = "📚 "
	nameInput.Focus()

	kindInput := textinput.New()
	kindInput.Placeholder = "Enter kind (skill, course, book, project)"
	kindInput.CharLimit = 20
	kindInput.Prompt = "🏷️  "
	kindInput.SetValue("skill")

	m := topicCreatorModel{
		phase:     phaseName,
		nameInput: nameInput,
		kindInput: kindInput,
		tracker:   tracker,
		cancelled: true,
		keys: topicCreatorKeyMap{
			quit: key.NewBinding(
				key.WithKeys("q", "esc", "ctrl+c"),
				key.WithHelp("q", "quit"),
			),
			confirm: key.NewBinding(
				key.WithKeys("enter"),
				key.WithHelp("enter", "confirm"),
			),
			next: key.NewBinding(
				key.WithKeys("tab"),
				key.WithHelp("tab", "next"),
			),
			prev: key.NewBinding(
				key.WithKeys("shift+tab"),
				key.WithHelp("shift+tab", "previous"),
			),
		},
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	if finalM, ok := finalModel.(topicCreatorModel); ok {
		return finalM.err
	}

	return nil
}

func (m topicCreatorModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m topicCreatorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			m.cancelled = true
			return m, tea.Quit
		case key.Matches(msg, m.keys.confirm):
			return m.handleConfirm()
		case key.Matches(msg, m.keys.next):
			return m.handleNext()
		case key.Matches(msg, m.keys.prev):
			return m.handlePrevious()
		}
	}

	// Update the focused input
	switch m.phase {
	case phaseName:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case phaseKind:
		m.kindInput, cmd = m.kindInput.Update(msg)
	}

	return m, cmd
}

func (m topicCreatorModel) handleConfirm() (tea.Model, tea.Cmd) {
	if m.phase == phaseKind {
		return m.createTopic()
	}
	return m.handleNext()
}

func (m topicCreatorModel) handleNext() (tea.Model, tea.Cmd) {
	switch m.phase {
	case phaseName:
		m.nameInput.Blur()
		m.kindInput.Focus()
		m.phase = phaseKind
	case phaseKind:
		return m.createTopic()
	}
	return m, nil
}

func (m topicCreatorModel) handlePrevious() (tea.Model, tea.Cmd) {
	switch m.phase {
	case phaseKind:
		m.kindInput.Blur()
		m.nameInput.Focus()
		m.phase = phaseName
	}
	return m, nil
}

func (m topicCreatorModel) createTopic() (tea.Model, tea.Cmd) {
	// Validate inputs
	if m.nameInput.Value() == "" {
		m.err = fmt.Errorf("topic name is required")
		return m, tea.Quit
	}

	// Create the topic
	err := m.tracker.AddTopic(m.nameInput.Value(), m.kindInput.Value())
	if err != nil {
		m.err = err
		return m, tea.Quit
	}

	m.cancelled = false
	fmt.Printf("✅ Topic created: %s (%s)\n", m.nameInput.Value(), m.kindInput.Value())
	return m, tea.Quit
}

func (m topicCreatorModel) View() string {
	width := 60
	bgColor := lipgloss.Color("235")
	accentColor := lipgloss.Color("14")
	mutedColor := lipgloss.Color("8")

	// Main container
	mainBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor).
		Background(bgColor).
		Padding(1, 2).
		Width(width)

	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(accentColor).
		Background(bgColor).
		Align(lipgloss.Center).
		Width(width - 4).
		Render("📚 Create New Topic")

	// Input styles
	inputStyle := lipgloss.NewStyle().
		Background(bgColor).
		Padding(0, 1)

	labelStyle := lipgloss.NewStyle().
		Foreground(accentColor).
		Background(bgColor).
		Bold(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(mutedColor).
		Background(bgColor).
		Align(lipgloss.Center).
		Width(width - 4)

	// Build form content
	var content string

	// Name input
	nameLabel := labelStyle.Render("Topic Name:")
	nameInput := inputStyle.Render(m.nameInput.View())
	if m.phase == phaseName {
		nameInput = lipgloss.NewStyle().Background(lipgloss.Color("236")).Render(nameInput)
	}
	content += fmt.Sprintf("%s\n%s\n\n", nameLabel, nameInput)

	// Kind input
	kindLabel := labelStyle.Render("Kind (skill/course/book/project):")
	kindInput := inputStyle.Render(m.kindInput.View())
	if m.phase == phaseKind {
		kindInput = lipgloss.NewStyle().Background(lipgloss.Color("236")).Render(kindInput)
	}
	content += fmt.Sprintf("%s\n%s\n\n", kindLabel, kindInput)

	// Help text
	helpText := helpStyle.Render("Tab: Next | Shift+Tab: Previous | Enter: Confirm | Q: Quit")

	return mainBox.Render(
		lipgloss.JoinVertical(lipgloss.Center, title, "", content, "", helpText),
	)
}
