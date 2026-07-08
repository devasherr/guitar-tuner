package visual

import (
	"math"

	tea "github.com/charmbracelet/bubbletea"
)

type StringState struct {
	Label  string
	Note   string
	Cents  float64
	Active bool
}

type model struct {
	strings  []StringState
	selected int
	width    int
	height   int
	quitting bool
}

func InitialModel() model {
	return model{
		strings: []StringState{
			{Label: "E2", Note: "E"},
			{Label: "A2", Note: "A"},
			{Label: "D3", Note: "D"},
			{Label: "G3", Note: "G"},
			{Label: "B3", Note: "B"},
			{Label: "E4", Note: "E"},
		},
		selected: 0,
	}
}

func (m model) Init() tea.Cmd {
	m.strings[m.selected].Active = true
	return nil
}

type TuneMsg struct {
	Index  int
	Cents  float64
	Active bool
}

func clampCents(c float64) float64 {
	return math.Max(-50, math.Min(50, c))
}

func calculateCentsWithOffset(index int, cents float64) float64 {
	offsetMap := map[int]float64{
		0: 82.41, 1: 110, 2: 146, 3: 196, 4: 246.94, 5: 329.63,
	}

	return cents - offsetMap[index]
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit

		case "1", "2", "3", "4", "5", "6":
			m.selected = int(msg.String()[0] - '1')
			for i := range m.strings {
				m.strings[i].Active = i == m.selected
			}
			return m, nil

		case "j", "k":
			if msg.String() == "j" {
				if m.selected < len(m.strings)-1 {
					m.strings[m.selected].Active = false
					m.selected++
					m.strings[m.selected].Active = true
				}
			} else {
				if m.selected > 0 {
					m.strings[m.selected].Active = false
					m.selected--
					m.strings[m.selected].Active = true
				}
			}
		}

	case TuneMsg:
		m.strings[m.selected].Cents = calculateCentsWithOffset(m.selected, msg.Cents)
		return m, nil
	}

	return m, nil
}
