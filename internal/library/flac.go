package library

import (
	"fmt"
	"io"
	"os"
)

func getDuration(path string) (uint64, error) {
	file, err := os.Open(path)

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	defer file.Close()

	buff := make([]byte, 4)
	_, _ = io.ReadFull(file, buff)

	for {
		header := make([]byte, 4)
		_, _ = io.ReadFull(file, header)

		isLast := header[0]>>7 == 1
		blockType := header[0] & 0x7F
		length := int(header[1])<<16 | int(header[2])<<8 | int(header[3])

		data := make([]byte, length)
		_, _ = io.ReadFull(file, data)

		if blockType == 0 {
			a := int(data[10])
			b := int(data[11])
			c := int(data[12])

			a = a << 12
			b = b << 4
			c = c >> 4

			sampleRate := a | b | c

			d := uint64(data[13] & 0x0F)
			e := uint64(data[14])
			f := uint64(data[15])
			g := uint64(data[16])
			h := uint64(data[17])

			d = d << 32
			e = e << 24
			f = f << 16
			g = g << 8

			totalSamples := d | e | f | g | h

			seconds := totalSamples / uint64(sampleRate)
			//fmt.Printf("%d:%02d\n", seconds/60, seconds%60)
			return seconds, nil
		}

		/*
			if blockType == 0 {
				sampleRate := int(data[10])<<12 | int(data[11])<<4 | int(data[12])>>4

				totalSamples := uint64(data[13]&0x0F)<<32 |
					uint64(data[14])<<24 |
					uint64(data[15])<<16 |
					uint64(data[16])<<8 |
					uint64(data[17])

				seconds := totalSamples / uint64(sampleRate)

				fmt.Println("サンプリングレート:", sampleRate)
				fmt.Println("総サンプル数:", totalSamples)
				fmt.Printf("長さ: %d:%02d\n", seconds/60, seconds%60)
			}
		*/

		if isLast {
			break
		}
	}

	return 0, nil

}
