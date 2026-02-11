package internal

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func searchWord(word string, wordCounter map[string]map[int][]byte) map[int][]byte {
	value, ok := wordCounter[word]
	if !ok {
		return nil
	}
	return value
}

func SearchItem(word string, wordCounter map[string]map[int][]byte, files map[int]string) error {
	results := searchWord(word, wordCounter)
	if results == nil {
		return errors.New("Word not found")
	}
	for fileId, positions := range results {
		filePath := files[fileId]
		f, err := os.OpenFile(filePath, os.O_RDONLY, 0o777)
		if err != nil {
			return err
		}
		go asyncFileSeeking(f, fileId, positions)
	}
	return nil
}

func asyncFileSeeking(f *os.File, fileId int, positions []byte) {
	defer f.Close()
	for position := range positions {
		_, err := f.Seek(int64(positions[position]), io.SeekStart)
		if err != nil {
			log.Fatal(err)
			return
		}
		buffer := make([]byte, 100)
		line, err := f.Read(buffer)
		if err != nil && err != io.EOF {
			log.Fatal(err)
			return
		}
		fmt.Printf("File ID: %v - %s\n", fileId, string(buffer[:line]))
	}
}
