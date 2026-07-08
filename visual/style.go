package visual

import (
	"math"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorFlatFar  = lipgloss.Color("196") // red
	colorFlatMid  = lipgloss.Color("208") // orange
	colorClose    = lipgloss.Color("226") // yellow
	colorInTune   = lipgloss.Color("46")  // green
	colorSharpMid = lipgloss.Color("208")
	colorSharpFar = lipgloss.Color("196")

	colorDim    = lipgloss.Color("240")
	colorActive = lipgloss.Color("39") // cyan-ish
	colorTitle  = lipgloss.Color("213")

	titleStyle = lipgloss.NewStyle().
			Foreground(colorTitle).
			Bold(true).
			MarginBottom(1)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			MarginTop(1)

	trackRuleStyle = lipgloss.NewStyle().Foreground(colorDim)
)

func labelStyle(active bool) lipgloss.Style {
	s := lipgloss.NewStyle().Bold(true).Width(4)
	if active {
		return s.Foreground(colorActive)
	}
	return s.Foreground(colorDim)
}

// maps how far off-pitch a reading is to a color
// so arrow visibly goes from red -> yellow -> green as tuning improves
func colorForCents(cents float64) lipgloss.Color {
	abs := math.Abs(cents)
	switch {
	case abs <= 2:
		return colorInTune
	case abs <= 8:
		return colorClose
	case abs <= 20:
		return colorFlatMid
	default:
		return colorFlatFar
	}
}

func statusStyle(cents float64) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(colorForCents(cents)).Bold(math.Abs(cents) <= 2)
}
