package music

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"music_player/internal/ui/style"
)

const (
	minWidth  = 80
	minHeight = 24
	reelH     = 4
	bottomH   = 6
	plugX     = 4
	minRightW = 54
	usbAreaW  = 16
	keysAreaW = 26
)

func (m Model) View() string {
	if m.width == 0 {
		return "loading..."
	}
	if m.width < minWidth || m.height < minHeight {
		return fmt.Sprintf("ウィンドウが小さすぎます (%dx%d)\n%dx%d 以上にしてください",
			m.width, m.height, minWidth, minHeight)
	}

	w, h := m.width-2, m.height-2

	topH := h - reelH - bottomH

	if w-2*topH < minRightW {
		topH = (w - minRightW) / 2
	}
	leftW := 2 * topH
	rightW := w - leftW
	lowH := h - topH - reelH // 縮めた分は USB段がもらう

	left := lipgloss.JoinVertical(lipgloss.Left,
		style.Pane(leftW, topH, "", dummyCover(leftW-4, topH-2)),
		style.Pane(leftW, h-topH, "Tracks", m.trackList(leftW)),
	)

	right := lipgloss.JoinVertical(lipgloss.Left,
		style.Pane(rightW, topH, "Wave", ""),
		style.OpenBottomPane(rightW, reelH-1, reel(rightW)),
		style.SocketLine(rightW, plugX, m.plugged),
		m.bottomArea(rightW, lowH),
	)

	return style.Frame(lipgloss.JoinHorizontal(lipgloss.Top, left, right))
}

func dummyCover(w, h int) string {
	var rows []string
	for y := 0; y < h; y++ {
		var b strings.Builder
		for x := 0; x < w/2; x++ {
			if (x+y)%2 == 0 {
				b.WriteString("██")
			} else {
				b.WriteString("  ")
			}
		}
		rows = append(rows, b.String())
	}
	return lipgloss.NewStyle().Foreground(style.Subtle).
		Render(strings.Join(rows, "\n"))
}

func (m Model) visibleRows() int {
	w, h := m.width-2, m.height-2
	topH := h - reelH - bottomH
	if w-2*topH < minRightW {
		topH = (w - minRightW) / 2
	}

	return h - topH - 3
}

func (m Model) trackList(w int) string {
	if len(m.tracks) == 0 {
		return "曲が0件です"
	}

	inner := w - 4
	var rows []string

	end := min(m.offset+m.visibleRows(), len(m.tracks))

	for i := m.offset; i < end; i++ {
		t := m.tracks[i]

		title := t.Title
		if title == "" {
			title = t.Name
		}

		line := ansi.Truncate(title+" - "+t.Artist, inner, "…")

		if i == m.cursor {
			line = selected.Width(inner).Render(line)
		}

		rows = append(rows, line)
	}

	return strings.Join(rows, "\n")
}

func reel(w int) string {
	inner := w - 4

	barW := inner - 10
	done := barW / 3
	bar := "0:00 " +
		strings.Repeat("━", done) + "●" +
		strings.Repeat("─", barW-done-1) +
		" 3:56"

	side := (inner - 2) / 2
	controls := lipgloss.PlaceHorizontal(side, lipgloss.Left, "◀◀") +
		"▮▮" +
		lipgloss.PlaceHorizontal(inner-2-side, lipgloss.Right, "▶▶")

	return bar + "\n" + controls
}

var (
	silver = lipgloss.NewStyle().Foreground(lipgloss.Color("#AEB6BF"))
	shell  = lipgloss.NewStyle().Foreground(style.Accent)
	label  = lipgloss.NewStyle().Foreground(lipgloss.Color("#E6F7F6")).Bold(true)
	grip   = lipgloss.NewStyle().Foreground(style.Subtle)
	ledOn  = lipgloss.NewStyle().Foreground(lipgloss.Color("#7CFFB2")).Bold(true)
	ledOff = lipgloss.NewStyle().Foreground(style.Subtle)

	// 曲リストで選んでいる曲のハイライト
	selected = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#000000")).
			Background(style.Subtle)
)

//	│▪  ▪│      ← 端子（シルバー）
//
// ╭─┴────┴─╮    ← 本体（ミク色）
// │ ●      │    ← アクセスランプ
// │ TECHNO │    ← ラベル
// │░░░░░░░░│    ← グリップ
// ╰────────╯
func (m Model) usbArt() string {
	pad := strings.Repeat(" ", plugX)
	body := strings.Repeat(" ", plugX-2)

	led := ledOff.Render("○")
	if m.plugged && (m.frame/6)%2 == 0 {
		led = ledOn.Render("●")
	}

	name := ansi.Truncate(strings.ToUpper(m.volume), 8, "…")
	name = lipgloss.PlaceHorizontal(8, lipgloss.Center, name)

	side := shell.Render("│")
	return strings.Join([]string{
		pad + silver.Render("│▪  ▪│"),
		body + shell.Render("╭─┴────┴─╮"),
		body + side + " " + led + "      " + side,
		body + side + label.Render(name) + side,
		body + side + grip.Render("░░░░░░░░") + side,
		body + shell.Render("╰────────╯"),
	}, "\n")
}

func (m Model) bottomArea(w, h int) string {
	charaW := w - usbAreaW - keysAreaW

	usb := lipgloss.NewStyle().Width(usbAreaW).Height(h).
		Render(style.Clip(m.usbArt(), h))

	keys := lipgloss.NewStyle().Width(keysAreaW).Height(h).
		Render(style.Clip("\n"+buttons(), h))

	chara := lipgloss.NewStyle().Width(charaW).Height(h).
		Align(lipgloss.Center, lipgloss.Center).
		Foreground(style.Subtle).Render("(chara)")

	return lipgloss.JoinHorizontal(lipgloss.Top, usb, keys, chara)
}

func buttons() string {
	keys := []string{"back", "stop", "next", "menu", "select", "-", "-", "-"}
	var rows []string
	for i := 0; i < 4; i++ {
		rows = append(rows, fmt.Sprintf("[%d] %-7s [%d] %s",
			i+1, keys[i], i+5, keys[i+4]))
	}
	return strings.Join(rows, "\n")
}
