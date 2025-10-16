package tui

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/alejandroibarra11/learn-tracker/internal/core"
	"github.com/alejandroibarra11/learn-tracker/internal/utils"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/guptarohit/asciigraph"
)

type phase_menu int

const (
	phaseMenu phase_menu = iota
)

type menu_key_map struct {
	quit       key.Binding
	newSession key.Binding
	progress   key.Binding
	milestones key.Binding
}

type MenuModel struct {
	MenuTimes   core.MenuTimes
	WeekSummary []time.Duration
}

type model_menu struct {
	phase   phase_menu
	menu    MenuModel
	tracker *core.Tracker
	keys    menu_key_map
	err     error
}

func StartMenu(tracker *core.Tracker) error {

	menuTimes, err := tracker.GetMenuTimes()

	if err != nil {
		return err
	}
	weekSummary, err := tracker.GetTotalWeekSummaryByDay()
	if err != nil {
		return err
	}
	m := model_menu{
		phase: phaseMenu,
		menu: MenuModel{
			MenuTimes:   menuTimes,
			WeekSummary: weekSummary,
		},
		tracker: tracker,
		keys: menu_key_map{
			quit: key.NewBinding(
				key.WithKeys("q", "esc", "ctrl+c"),
				key.WithHelp("q", "quit"),
			),
			newSession: key.NewBinding(
				key.WithKeys("n"),
				key.WithHelp("n", "new session"),
			),
			progress: key.NewBinding(
				key.WithKeys("p"),
				key.WithHelp("p", "progress"),
			),
			milestones: key.NewBinding(
				key.WithKeys("m"),
				key.WithHelp("m", "milestones"),
			),
		},
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	if finalM, ok := finalModel.(model_menu); ok {
		return finalM.err
	}

	return nil
}

func (m model_menu) Init() tea.Cmd {
	return nil
}

func (m model_menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

// generateWeekGraph creates an ASCII graph of daily study hours
func (m model_menu) generateWeekGraph() string {
	// Convert durations to hours for the graph
	data := make([]float64, 7)
	dayNames := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

	for i, duration := range m.menu.WeekSummary {
		// round to 0 decimal places
		data[i] = math.Round(duration.Hours())
	}

	// Create the graph with custom configuration
	graph := asciigraph.Plot(data,
		asciigraph.Height(8),
		asciigraph.Width(60),
		asciigraph.Caption("Weekly Progress"),
		asciigraph.Precision(0),
	)

	// Add day labels below the graph
	dayLabels := ""
	dayLabelsPadding := 4
	dayLabelsPaddingLeft := dayLabelsPadding
	dayLabels += fmt.Sprintf("%-"+strconv.Itoa(dayLabelsPaddingLeft)+"s", "")
	fmt.Println((60 - dayLabelsPadding) / len(dayNames))
	dayPrefixLen := (60 + dayLabelsPadding) / len(dayNames)
	for _, day := range dayNames {
		dayLabels += fmt.Sprintf("%-"+strconv.Itoa(dayPrefixLen)+"s", day)
	}

	return graph + "\n" + dayLabels
}

func (m model_menu) View() string {
	width := 140 // Fixed width for better table layout

	// Main container style
	var mainBoxS = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("14")).
		Background(lipgloss.Color("235")).
		Padding(0).
		Width(width)

	// Header style
	var headerS = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("14")).
		Background(lipgloss.Color("235")).
		Align(lipgloss.Left).
		Padding(0, 3).
		Width(width)
	// Table row style - creates individual rows
	var rowS = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("8")).
		Background(lipgloss.Color("235")).
		BorderLeft(false).
		BorderRight(false).
		Padding(0, 3).
		Width(width)

	// First row (top border)
	var firstRowS = rowS.
		BorderTop(true).
		BorderBottom(true).
		BorderLeft(false).
		BorderRight(false).
		Background(lipgloss.Color("235"))

	// Last row (bottom border)

	// Help text style
	var helpS = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		BorderForeground(lipgloss.Color("14")).
		Align(lipgloss.Center).
		Width(width - 4)

	header := headerS.Render("📚 Focus Tracker v0.1")

	// format time to 8h 10m
	weekTopicsS := lipgloss.NewStyle().
		BorderForeground(lipgloss.Color("14")).
		Width(width).
		BorderLeft(false).
		BorderRight(false).
		Padding(0, 0)

	weekTopicsContent := ""
	for index, topic := range m.menu.MenuTimes.WeekTopics {
		weekTopicsContent += lipgloss.JoinHorizontal(lipgloss.Center, "• "+topic+": ", utils.FormatDuration(m.menu.MenuTimes.WeekSessions[topic]))
		if index < len(m.menu.MenuTimes.WeekTopics)-1 {
			weekTopicsContent += "\n"
		}
	}
	graphContent := m.generateWeekGraph()
	graphS := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("14")).
		Width(width).
		BorderBottom(true).
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false).
		Padding(1, 2).
		Height(8).
		Width(width)

	graphTitleS := lipgloss.NewStyle().
		Foreground(lipgloss.Color("14")).
		Background(lipgloss.Color("235")).
		Width(width).
		Align(lipgloss.Left).
		Padding(0, 3).
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("14")).
		BorderBottom(true).
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false).
		Padding(0, 3).
		Align(lipgloss.Left).
		Height(1)

	weekCompilation := lipgloss.JoinVertical(
		lipgloss.Center,
		weekTopicsS.Render(weekTopicsContent),
		"Total: "+utils.FormatDuration(m.menu.MenuTimes.TotalWeekDuration),
	)

	firstRowContent := weekCompilation
	// Create table rows
	rows := []string{
		firstRowS.Render(firstRowContent),
		graphTitleS.Render("📊 Semana actual (Lunes - Domingo)"),
		graphS.Render(

			graphContent),
	}

	// Join rows with newlines
	tableContent := lipgloss.JoinVertical(lipgloss.Left, rows...)

	helpText := helpS.Render("Shortcuts: [n] new session, [p] progress, [m] millestones [q] quit")

	return mainBoxS.Render(
		lipgloss.JoinVertical(lipgloss.Left, header, "", tableContent, "", helpText),
	)
}
