package visual

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const trackWidth = 120

func centsToCol(cents float64) float64 {
	ratio := (cents + 50) / 100 // 0..1
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return ratio * float64(trackWidth-1)
}

func renderTrack(cents float64, active bool) string {
	col := int(math.Round(centsToCol(cents)))
	center := trackWidth / 2

	rule := make([]rune, trackWidth)
	for i := range rule {
		rule[i] = '─'
	}
	rule[center] = '┆'

	ruleColor := colorDim
	if active {
		ruleColor = lipgloss.Color("245")
	}
	ruleStyled := lipgloss.NewStyle().Foreground(ruleColor)

	left := ruleStyled.Render("├" + string(rule[:col]))
	right := ruleStyled.Render(string(rule[col+1:]) + "┤")

	arrowStyle := lipgloss.NewStyle().Foreground(colorForCents(cents)).Bold(true)
	arrow := arrowStyle.Render("▲")
	if !active {
		arrow = lipgloss.NewStyle().Foreground(colorDim).Render("▲")
	}

	return left + arrow + right
}

func statusText(cents float64, active bool) string {
	if !active {
		return lipgloss.NewStyle().Foreground(colorDim).Render("· idle")
	}
	abs := math.Abs(cents)
	switch {
	case abs <= 2:
		return statusStyle(cents).Render("in tune")
	case cents < 0:
		return statusStyle(cents).Render(fmt.Sprintf("%.0f¢ flat", abs))
	default:
		return statusStyle(cents).Render(fmt.Sprintf("%.0f¢ sharp", abs))
	}
}

func renderStringRow(s StringState, selected bool) string {
	label := labelStyle(s.Active || selected).Render(fmt.Sprintf(" %-3s", s.Label))
	track := renderTrack(s.Cents, s.Active)
	status := lipgloss.NewStyle().Width(11).Render(statusText(s.Cents, s.Active))
	return label + " " + track + "  " + status
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("🎸  Guitar Tuner") + "\n")

	for i, s := range m.strings {
		b.WriteString(renderStringRow(s, i == m.selected))
		b.WriteString("\n")
	}

	b.WriteString(helpStyle.Render("input 1-6 to select a string, or use j and k to move up and down"))
	return b.String()
}
