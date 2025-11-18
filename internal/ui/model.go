package ui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type appState int

const (
	stopwatchView       appState = iota // 0
	pomodoroInputView                   // 1
	pomodoroRunningView                 // 2
)

type Model struct {
	state     appState
	isRunning bool
	stopwatch time.Duration
	pomodoro  time.Duration
	textInput textinput.Model
}

func (m Model) Init() tea.Cmd {
	return nil
}
