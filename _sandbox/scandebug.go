// _sandbox/scandebug/main.go
/*package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
)

func main() {
	basePath := "/run/media/totoneko/"

	entries, err := os.ReadDir(basePath)
	fmt.Println("USBの数:", len(entries), "エラー:", err)

	for _, entry := range entries {
		fmt.Println("USB:", entry.Name(), "フォルダ?", entry.IsDir())
		if !entry.IsDir() {
			continue
		}

		usbRoot := filepath.Join(basePath, entry.Name())
		err := filepath.WalkDir(usbRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Println("  読めない:", path, err)
				return nil
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".flac") {
				return nil
			}

			f, err := os.Open(path)
			if err != nil {
				fmt.Println("  開けない:", path, err)
				return nil
			}
			defer f.Close()

			m, err := tag.ReadFrom(f)
			if err != nil {
				fmt.Println("  タグ読めない:", path, err)
				return nil
			}
			fmt.Println("  OK:", m.Title(), "-", m.Artist())
			return nil
		})
		fmt.Println("WalkDirのエラー:", err)
	}
}*/
