package library

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
)

type Track struct {
	Path     string
	Name     string
	Title    string
	Artist   string
	Year     int
	Album    string
	Duration uint64
}

func ScanUsb() []Track {
	var Playlist []Track

	basePath := "/run/media/totoneko/"

	entries, err := os.ReadDir(basePath)

	if len(entries) == 0 {
		return Playlist
	}

	if err != nil {
		return nil
	}

	for _, entry := range entries {
		if entry.IsDir() {

			usbRoot := filepath.Join(basePath, entry.Name())

			err := filepath.WalkDir(usbRoot, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					panic(err)
				}

				if !d.IsDir() && strings.HasSuffix(d.Name(), ".flac") {

					f, err := os.Open(path)

					if err != nil {
						return nil
					}

					defer f.Close()

					m, err := tag.ReadFrom(f)

					if err != nil {
						return nil
					}

					musicSec, musicSecErr := getDuration(path)

					if musicSecErr != nil {
						return nil
					}

					Playlist = append(Playlist, Track{
						Path:     path,
						Name:     d.Name(),
						Title:    m.Title(),
						Artist:   m.Artist(),
						Year:     m.Year(),
						Album:    m.Album(),
						Duration: musicSec,
					})
				}

				return nil
			})

			if err != nil {
				return nil
			}

		}
	}

	return Playlist
}
