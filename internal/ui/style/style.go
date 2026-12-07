package style

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	Accent = lipgloss.Color("#ffffff")
	Subtle = lipgloss.Color("#00FEE0")

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Subtle).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().Foreground(Accent).Bold(true)

	frameStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Subtle)
)

func Clip(s string, max int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > max {
		lines = lines[:max]
	}
	return strings.Join(lines, "\n")
}

func Pane(w, h int, title, body string) string {
	innerW := w - paneStyle.GetHorizontalBorderSize()
	innerH := h - paneStyle.GetVerticalBorderSize()

	content := body
	if title != "" {
		content = titleStyle.Render(title) + "\n" + body
	}

	return paneStyle.
		Width(innerW).
		Height(innerH).
		Render(Clip(content, innerH))
}

func OpenBottomPane(w, h int, body string) string {
	s := paneStyle.BorderBottom(false)
	innerW := w - s.GetHorizontalBorderSize()
	innerH := h - s.GetVerticalBorderSize()
	return s.Width(innerW).Height(innerH).Render(Clip(body, innerH))
}

func SocketLine(w, plugX int, lit bool) string {
	b := lipgloss.RoundedBorder()
	frame := lipgloss.NewStyle().Foreground(Subtle)

	socket := frame
	if lit {
		socket = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	}

	return frame.Render(b.BottomLeft+strings.Repeat(b.Bottom, plugX-1)) +
		socket.Render("┬────┬") +
		frame.Render(strings.Repeat(b.Bottom, w-plugX-7)+b.BottomRight)
}

func Frame(body string) string { return frameStyle.Render(body) }
