package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
)

type Track struct {
	Path   string
	Name   string
	Title  string
	Artist string
	Year   int
	Album  string
}

var Playlist []Track

func RunMusicPlayer() {
	basePath := "/run/media/totoneko/"

	entries, err := os.ReadDir(basePath)
	if err != nil {
		log.Fatal(err)
	}

	if len(entries) == 0 {
		fmt.Println("現在、USBメモリは挿さっていません。")
		return
	}

	// 挿されているUSBの名前をすべて表示する
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("💡 USBを検知しました: %s\n", entry.Name())
			fmt.Printf("Path is %s\n", basePath+entry.Name())

			usbRoot := filepath.Join(basePath, entry.Name())

			err := filepath.WalkDir(usbRoot, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					panic(err)
				}

				if !d.IsDir() && strings.HasSuffix(d.Name(), ".flac") {

					f, err := os.Open(path)

					if err != nil {
						log.Println("failed to open file")
						return nil
					}

					defer f.Close()

					m, err := tag.ReadFrom(f)

					if err != nil {
						log.Printf("タグ情報がありません、スキップします (%s): %v\n", d.Name(), err)
						return nil
					}

					Playlist = append(Playlist, Track{
						Path:   path,
						Name:   d.Name(),
						Title:  m.Title(),
						Artist: m.Artist(),
						Year:   m.Year(),
						Album:  m.Album(),
					})
				}

				return nil
			})

			if err != nil {
				log.Println("ファイル読み込みエラー")
			}

			fmt.Printf("\n合計 %d 曲のFLACを読み込みました！\n", len(Playlist))
			for _, t := range Playlist {
				fmt.Println(t.Title + "-" + t.Artist + ":" + t.Album)
			}

		}
	}
}
