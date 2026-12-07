package music

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"music_player/internal/library"
)

type tickMsg time.Time

type scanMsg []library.Track

func scan() tea.Cmd {
	return func() tea.Msg {
		return scanMsg(library.ScanUsb()) // ← ここで呼ぶ
	}
}

func tick() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type Model struct {
	width, height int

	frame   int
	plugged bool
	volume  string
	tracks  []library.Track

	cursor int
	offset int
}

func New() Model {
	return Model{
		plugged: true,
		volume:  "Techno",
	}
}

func (m Model) Init() tea.Cmd { return tea.Batch(tick(), scan()) }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tickMsg:
		m.frame++
		return m, tick()

	case scanMsg:
		m.tracks = msg

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

			if m.cursor < m.offset {
				m.offset = m.cursor
			}

			return m, nil

		case "down", "j":
			if len(m.tracks)-1 > m.cursor {
				m.cursor++
			}

			if m.cursor >= m.offset+m.visibleRows() {
				m.offset = m.cursor - m.visibleRows() + 1
			}

			return m, nil

		}
	}

	return m, nil
}
