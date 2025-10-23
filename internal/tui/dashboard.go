package tui

import (
	"fmt"
	"time"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	database "github.com/alejandroibarra11/learn-tracker/internal/db"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gen2brain/beeep"

	"github.com/charmbracelet/lipgloss"
)

type phase_dashboard int

const (
	phaseDashboard phase_dashboard = iota
)

type dashboard_key_map struct {
	quit          key.Binding
	createSession key.Binding
	stopSession   key.Binding
}

type DashboardModel struct {
	loading       bool
	todayMinutes  int
	weekMinutes   int
	streakDays    int
	activeSession *database.Session
	progress      int
	createSession bool
	tStarted      bool
}

func (m *DashboardModel) GetProgressPercentage() float64 {
	if m.activeSession == nil || m.activeSession.ExpectedDuration <= 0 {
		return 0
	}
	currentDuration := time.Since(m.activeSession.StartAt)
	return float64(currentDuration.Minutes()) / float64(m.activeSession.ExpectedDuration.Minutes())
}

type model_dashboard struct {
	phase              phase_dashboard
	selected           string
	cancelled          bool
	err                error
	dashboard          DashboardModel
	progress           progress.Model
	t                  timer.Model
	progressPercentage float64
	tracker            *core.Tracker
	keys               dashboard_key_map
	// timer     timer.Model
}

func StartDashboard(tracker *core.Tracker, activeSession *database.Session) (choice string, notes string, createSession bool, cancelled bool, err error) {
	dashboard := DashboardModel{
		activeSession: activeSession,
		createSession: false,
		tStarted:      false,
	}

	progress := progress.New(progress.WithDefaultGradient())
	progress.Width = 60

	var t timer.Model
	if activeSession != nil && activeSession.ExpectedDuration > 0 {
		restTime := activeSession.ExpectedDuration - time.Since(activeSession.StartAt)
		if restTime < 0 {
			restTime = 0
		}
		t = timer.New(restTime)
	} else {
		t = timer.New(time.Second)
	}

	m := model_dashboard{
		phase:     phaseDashboard,
		selected:  "",
		cancelled: true,
		err:       nil,
		dashboard: dashboard,
		progress:  progress,
		t:         t,
		tracker:   tracker,
		keys: dashboard_key_map{
			quit: key.NewBinding(
				key.WithKeys("q", "esc", "ctrl+c"),
				key.WithHelp("q", "quit"),
			),
			createSession: key.NewBinding(
				key.WithKeys("c"),
				key.WithHelp("c", "create session"),
			),
			stopSession: key.NewBinding(
				key.WithKeys("s"),
				key.WithHelp("s", "stop session"),
			),
		},
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return "", "", false, true, err
	}

	if finalM, ok := finalModel.(model_dashboard); ok {
		return finalM.selected, "", finalM.dashboard.createSession, finalM.cancelled, finalM.err
	}

	return "", "", false, true, fmt.Errorf("failed to get final model")
}

func (m model_dashboard) Init() tea.Cmd {
	return tea.Batch(
		tea.Tick(time.Second, func(t time.Time) tea.Msg {
			return TickMsg{}
		}),
		m.t.Init(),
	)
}

type TickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*1, func(t time.Time) tea.Msg {
		return TickMsg{}
	})
}

func (m model_dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case timer.TickMsg:
		var cmd tea.Cmd
		m.t, cmd = m.t.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		switch m.phase {
		case phaseDashboard:
			switch {
			case key.Matches(msg, m.keys.quit):
				m.cancelled = true
				return m, tea.Quit
			case key.Matches(msg, m.keys.createSession):
				m.dashboard.activeSession = nil
				m.dashboard.createSession = true
				return m, tea.Quit
			case key.Matches(msg, m.keys.stopSession):
				m.dashboard.activeSession = nil
				m.dashboard.createSession = false
				m.tracker.StopLastSession()
				return m, nil
			}
		}

	case TickMsg:
		if m.dashboard.activeSession != nil {
			if m.dashboard.activeSession.ExpectedDuration <= 0 {
				return m, tickCmd()
			}
			progressPercentage := m.dashboard.GetProgressPercentage()
			if progressPercentage >= 1 {
				m.dashboard.activeSession = nil
				m.dashboard.createSession = false
				_ = beeep.Notify("Time Tracker", "Session completed", "")
				m.tracker.StopLastSession()
				var cmd tea.Cmd
				m.t, cmd = m.t.Update(timer.TickMsg{})
				return m, cmd
			}
			m.progressPercentage = progressPercentage
			cmd := m.progress.SetPercent(progressPercentage)
			return m, tea.Batch(tickCmd(), cmd)
		}
	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}
	return m, nil
}

func (m model_dashboard) View() string {
	// Use terminal width instead of fixed width
	width := 100 // Default fallback
	if w := lipgloss.Width(""); w > 0 {
		width = w
	}

	var mainBoxS = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("14")).
		Background(lipgloss.Color("235")).
		Padding(1, 2).
		Width(width)

	var sessionBoxS = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		BorderForeground(lipgloss.Color("14")).
		Background(lipgloss.Color("235")).
		Width(width - 10)

	var headerS = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("14")).
		Align(lipgloss.Left)

	var contentS = lipgloss.NewStyle().
		Align(lipgloss.Left)

	timerView := m.t.View()

	header := headerS.Render("📚 Focus Tracker v0.1")

	var sessionContent string
	if m.dashboard.activeSession != nil {
		elapsed := time.Since(m.dashboard.activeSession.StartAt)
		elapsedMinutes := int(elapsed.Minutes())

		sessionInfo := fmt.Sprintf("🎯 Topic: %s\n", m.dashboard.activeSession.Topic)
		if m.dashboard.activeSession.ExpectedDuration > 0 {
			expectedMinutes := int(m.dashboard.activeSession.ExpectedDuration.Minutes())
			sessionInfo += fmt.Sprintf("⏱️  Expected: %d minutes\n", expectedMinutes)
		} else {
			sessionInfo += "⏱️  Expected: manual (stop with 's')\n"
		}
		sessionInfo += fmt.Sprintf("🕐 Elapsed: %d minutes\n", elapsedMinutes)
		sessionInfo += fmt.Sprintf("📝 Notes: %s\n", m.dashboard.activeSession.Notes)
		if m.dashboard.activeSession.ExpectedDuration > 0 {
			sessionInfo += "\n" + m.progress.View()
			sessionContent = sessionBoxS.Render(contentS.Render(sessionInfo) + "\n\n" + "⏰Rest time: " + timerView)
		} else {
			sessionInfo += "\nManual session in progress. Press 's' to stop when you're done."
			sessionContent = sessionBoxS.Render(contentS.Render(sessionInfo))
		}
	} else {
		sessionContent = sessionBoxS.Render(contentS.Render("No active session, press 'c' to create a new session"))
	}

	switch m.phase {
	case phaseDashboard:
		return mainBoxS.Render(
			header + "\n\n" + sessionContent + "\n\n" +
				lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("Press 'q' to quit, 's' to stop session"),
		)
	}
	return ""
}
