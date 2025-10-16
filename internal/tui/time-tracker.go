package tui

import (
	"github.com/charmbracelet/bubbletea"
)

type TimeTrackerModel struct {
	time string
}

func (m TimeTrackerModel) Init() tea.Cmd { return nil }
