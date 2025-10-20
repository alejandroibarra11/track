package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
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
	quit        key.Binding
	newSession  key.Binding
	progress    key.Binding
	milestones  key.Binding
	topicCreate key.Binding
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
			topicCreate: key.NewBinding(
				key.WithKeys("t"),
				key.WithHelp("t", "create topic"),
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
		case key.Matches(msg, m.keys.newSession):
			m.err = StartNewSession(m.tracker)
			return m, tea.Quit
		case key.Matches(msg, m.keys.progress):
			m.err = StartProgressView(m.tracker)
			return m, tea.Quit
		case key.Matches(msg, m.keys.milestones):
			m.err = StartMilestonesView(m.tracker)
			return m, tea.Quit
		case key.Matches(msg, m.keys.topicCreate):
			m.err = StartTopicCreator(m.tracker)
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
	const graphWidth = 60

	for i, duration := range m.menu.WeekSummary {
		// round to 0 decimal places
		data[i] = math.Round(duration.Hours())
	}

	// Create the graph with custom configuration
	graph := asciigraph.Plot(data,
		asciigraph.Height(8),
		asciigraph.Width(graphWidth),
		asciigraph.Caption("Weekly Progress"),
		asciigraph.Precision(0),
	)

	// Add day labels below the graph
	var dayLabelsBuilder strings.Builder
	dayLabelsPadding := 4
	dayLabelsBuilder.WriteString(strings.Repeat(" ", dayLabelsPadding))
	dayPrefixLen := int(math.Floor(float64(graphWidth+dayLabelsPadding) / float64(len(dayNames))))
	if dayPrefixLen < 3 {
		dayPrefixLen = 3
	}
	for _, day := range dayNames {
		dayLabelsBuilder.WriteString(fmt.Sprintf("%-"+strconv.Itoa(dayPrefixLen)+"s", day))
	}

	return graph + "\n" + dayLabelsBuilder.String()
}

func (m model_menu) View() string {
	width := 140 // Fixed width for better table layout
	bgColor := lipgloss.Color("235")
	accentColor := lipgloss.Color("14")
	mutedColor := lipgloss.Color("7")

	// Main container style
	var mainBoxS = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentColor).
		Background(bgColor).
		Padding(0).
		Width(width)

	// Header style
	var headerS = lipgloss.NewStyle().
		Bold(true).
		Foreground(accentColor).
		Background(bgColor).
		Align(lipgloss.Left).
		Padding(0, 3).
		Width(width)
	// Table row style - creates individual rows
	var rowS = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("8")).
		Background(bgColor).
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
		Background(bgColor)

	// Last row (bottom border)

	// Help text style
	var helpS = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")).
		BorderForeground(accentColor).
		Background(bgColor).
		Align(lipgloss.Center).
		Width(width - 4)

	header := headerS.Render("📚 Focus Tracker v0.1")

	// Summary stats
	statBoxWidth := (width / 3) - 4
	if statBoxWidth < 24 {
		statBoxWidth = 24
	}
	statBoxS := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(accentColor).
		Background(bgColor).
		Padding(1, 2).
		MarginRight(2).
		Width(statBoxWidth)
	statTitleS := lipgloss.NewStyle().
		Foreground(accentColor).
		Background(bgColor).
		Bold(true)
	statValueS := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Background(bgColor).
		Bold(true)
	statSecondaryS := lipgloss.NewStyle().
		Foreground(mutedColor).
		Background(bgColor)

	streakInfo := statSecondaryS.Render(fmt.Sprintf("Streak: %d day(s)", m.menu.MenuTimes.WeekStreak))

	todayBox := statBoxS.Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			statTitleS.Render("Today Focus"),
			statValueS.Render(utils.FormatDuration(m.menu.MenuTimes.TotalTodayDuration)),
		),
	)

	weekBox := statBoxS.Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			statTitleS.Render("Week Focus"),
			statValueS.Render(utils.FormatDuration(m.menu.MenuTimes.TotalWeekDuration)),
			streakInfo,
		),
	)

	lastSessionDetails := statSecondaryS.Render("No session completed yet.")
	lastSessionTopic := statSecondaryS.Render("-")
	if last := m.menu.MenuTimes.LastSession; last != nil {
		lastSessionTopic = statValueS.Render(last.Topic)
		endedLabel := "in progress"
		if !last.EndedAt.IsZero() {
			endedLabel = last.EndedAt.Local().Format("Mon 15:04")
		}
		lastSessionDetails = statSecondaryS.Render(fmt.Sprintf("%s • ended %s", utils.FormatDuration(last.Duration), endedLabel))
	}
	lastSessionBox := statBoxS.
		MarginRight(0).
		Render(
			lipgloss.JoinVertical(
				lipgloss.Left,
				statTitleS.Render("Last Session"),
				lastSessionTopic,
				lastSessionDetails,
			),
		)

	summaryRow := firstRowS.Render(
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			todayBox,
			weekBox,
			lastSessionBox,
		),
	)

	// Weekly topics breakdown
	sectionTitleS := lipgloss.NewStyle().
		Foreground(accentColor).
		Background(bgColor).
		Bold(true)
	topicsLines := make([]string, 0, len(m.menu.MenuTimes.WeekTopics))
	for _, topic := range m.menu.MenuTimes.WeekTopics {
		topicsLines = append(topicsLines, fmt.Sprintf("• %s: %s", topic, utils.FormatDuration(m.menu.MenuTimes.WeekSessions[topic])))
	}
	if len(topicsLines) == 0 {
		topicsLines = append(topicsLines, "• No sessions logged yet this week.")
	}
	lineStyle := lipgloss.NewStyle().Background(bgColor)
	for i, line := range topicsLines {
		topicsLines[i] = lineStyle.Render(line)
	}
	listContent := lipgloss.JoinVertical(lipgloss.Left, topicsLines...)
	weekTopicsContent := lipgloss.JoinVertical(
		lipgloss.Left,
		sectionTitleS.Render("Weekly focus by topic"),
		listContent,
		"",
		statSecondaryS.Render("Total: "+utils.FormatDuration(m.menu.MenuTimes.TotalWeekDuration)),
	)

	graphContent := m.generateWeekGraph()
	graphS := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(accentColor).
		Width(width).
		BorderBottom(true).
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false).
		Background(bgColor).
		Padding(1, 2).
		Height(8).
		Width(width)

	graphTitleS := lipgloss.NewStyle().
		Foreground(accentColor).
		Background(bgColor).
		Width(width).
		Align(lipgloss.Left).
		Padding(0, 3).
		Border(lipgloss.NormalBorder()).
		BorderForeground(accentColor).
		BorderBottom(true).
		BorderTop(false).
		BorderLeft(false).
		BorderRight(false).
		Padding(0, 3).
		Align(lipgloss.Left).
		Height(1)

	middleRow := rowS.Copy().
		BorderBottom(true).
		Render(weekTopicsContent)
	// Create table rows
	rows := []string{
		summaryRow,
		middleRow,
		graphTitleS.Render("📊 Weekly progress (Mon - Sun)"),
		graphS.Render(

			graphContent),
	}

	// Join rows with newlines
	tableContent := lipgloss.JoinVertical(lipgloss.Left, rows...)

	helpText := helpS.Render("Shortcuts: [n] new session, [t] create topic, [p] progress, [m] milestones, [q] quit")

	return mainBoxS.Render(
		lipgloss.JoinVertical(lipgloss.Left, header, "", tableContent, "", helpText),
	)
}

// StartNewSession starts a new session flow
func StartNewSession(tracker *core.Tracker) error {
	// Import the start picker from the existing start command
	topics, err := tracker.GetTopics()
	if err != nil {
		return err
	}

	choice, notes, expectedDuration, cancelled, err := StartPicker(topics, "")
	if err != nil {
		return err
	}
	if cancelled && choice == "" {
		return nil
	}
	if err := tracker.StartSession(choice, notes, expectedDuration); err != nil {
		return err
	}

	fmt.Printf("⏱️ Started: %s\n", choice)

	// Show dashboard after starting session (like in start.go)
	activeSession, err := tracker.GetActiveSession()
	if err != nil {
		return err
	}
	_, _, _, _, err = StartDashboard(tracker, activeSession)
	return err
}

// StartProgressView shows a detailed progress view
func StartProgressView(tracker *core.Tracker) error {
	fmt.Println("📊 Progress View - Coming Soon!")
	fmt.Println("This will show detailed analytics and charts.")
	return nil
}

// StartMilestonesView shows milestones management
func StartMilestonesView(tracker *core.Tracker) error {
	fmt.Println("🎯 Milestones View - Coming Soon!")
	fmt.Println("This will show your learning goals and milestones.")
	return nil
}
