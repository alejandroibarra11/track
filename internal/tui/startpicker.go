package tui

import (
	"fmt"
	"time"

	database "github.com/alejandroibarra11/learn-tracker/internal/db"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type phase int

const (
	phasePick phase = iota
	phaseNotes
	phaseDone
)

type item struct{ title, desc string }

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type model_picker struct {
	l                list.Model
	ti               textinput.Model
	et               textinput.Model
	phase            phase
	selected         string
	cancelled        bool
	err              error
	expectedDuration time.Duration
	focusedInput     string // "notes" or "duration"
}

func StartPicker(topics []database.Topic, presetNotes string) (choice string, notes string, expectedDuration time.Duration, cancelled bool, err error) {
	items := make([]list.Item, 0, len(topics))
	for _, topic := range topics {
		items = append(items, list.Item(item{title: topic.Name, desc: topic.Kind}))
	}
	l := list.New(items, list.NewDefaultDelegate(), 40, 12)
	l.Title = "Elige un tema (↑/↓, Enter)"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)

	ti := textinput.New()
	ti.Placeholder = "Notas (opcional). Enter para iniciar"
	ti.CharLimit = 256
	ti.SetValue(presetNotes)
	ti.Prompt = "📝 "
	ti.Focus()

	et := textinput.New()
	et.Placeholder = "Duración esperada en minutos o 'manual'. Enter para iniciar"
	et.CharLimit = 10
	et.Prompt = "⌛ "

	m := model_picker{
		l:            l,
		ti:           ti,
		phase:        phasePick,
		selected:     "",
		cancelled:    true,
		err:          nil,
		et:           et,
		focusedInput: "notes",
	}
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return "", "", 0, true, err
	}

	if finalM, ok := finalModel.(model_picker); ok {
		expectedDuration, _, err := utils.ParseExpectedDurationInput(finalM.et.Value())
		if err != nil {
			return "", "", 0, true, err
		}
		return finalM.selected, finalM.ti.Value(), expectedDuration, finalM.cancelled, finalM.err
	}

	return "", "", 0, true, fmt.Errorf("failed to get final model")

}

func (m model_picker) Init() tea.Cmd { return nil }

func (m model_picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.phase {
		case phasePick:
			switch msg.String() {
			case "q", "esc", "ctrl+c":
				m.cancelled = true
				return m, tea.Quit
			case "enter":
				if it, ok := m.l.SelectedItem().(item); ok {
					m.selected = it.title
					m.cancelled = false
					m.phase = phaseNotes
					return m, m.ti.Focus()
				}
			}
			var cmd tea.Cmd
			m.l, cmd = m.l.Update(msg)
			return m, cmd

		case phaseNotes:
			switch msg.String() {
			case "q", "esc", "ctrl+c":
				m.cancelled = true
				return m, tea.Quit
			case "enter":
				m.cancelled = false
				m.phase = phaseDone
				return m, tea.Quit
			case "tab":
				if m.focusedInput == "notes" {
					m.focusedInput = "duration"
					m.ti.Blur()
					m.et.Focus()
				}
				return m, nil
			case "shift+tab":
				if m.focusedInput == "duration" {
					m.focusedInput = "notes"
					m.et.Blur()
					m.ti.Focus()
				}
				return m, nil
			}
			// Handle input for the currently focused component
			switch m.focusedInput {
			case "notes":
				var cmd tea.Cmd
				m.ti, cmd = m.ti.Update(msg)
				return m, cmd
			case "duration":
				var cmd tea.Cmd
				m.et, cmd = m.et.Update(msg)
				return m, cmd
			}
		}
	}

	// delegar eventos a cada componente según fase
	switch m.phase {
	case phasePick:
		var cmd tea.Cmd
		m.l, cmd = m.l.Update(msg)
		return m, cmd
	case phaseNotes:
		// This should not be reached anymore since we handle it above
		var cmd tea.Cmd
		m.ti, cmd = m.ti.Update(msg)
		return m, cmd
	default:
		return m, tea.Quit
	}
}

var (
	titleS = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	boxS   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2).BorderForeground(lipgloss.Color("14")).Background(lipgloss.Color("235"))
)

func (m model_picker) View() string {
	switch m.phase {
	case phasePick:
		return boxS.Render(titleS.Render("Iniciar sesión")+"\n\n"+m.l.View()) + "\n(q para cancelar)"
	case phaseNotes:
		return boxS.Render(
			titleS.Render(fmt.Sprintf("Tema: %s", m.selected))+"\n\n"+
				m.ti.View()+"\n\n"+
				titleS.Render("Duración esperada")+"\n\n"+
				m.et.View(),
		) + "\n(Enter para iniciar, escribe 'manual' para sin límite, q para cancelar)"
	default:
		return ""
	}
}
