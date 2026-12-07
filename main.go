// package main

// func main() {
// 	RunMusicPlayer()
// }

package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"

	"music_player/internal/ui/music"
)

func main() {
	p := tea.NewProgram(music.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
