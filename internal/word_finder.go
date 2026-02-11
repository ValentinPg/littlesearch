package internal

import (
	"errors"
	"io"
	"os"
)

func searchWord(word string, wordCounter map[string]map[int][]byte) map[int][]byte {
	value, ok := wordCounter[word]
	if !ok {
		return nil
	}
	return value
}

func SearchItem(word string, wordCounter map[string]map[int][]byte, f *os.File) ([]string, error) {
	value := searchWord(word, wordCounter)
	if value == nil {
		return nil, errors.New("Word not found")
	}
	positions := value[0]
	lines := make([]string, len(positions))
	for position := range positions {
		_, err := f.Seek(int64(positions[position]), io.SeekStart)
		if err != nil {
			return nil, err
		}
		buffer := make([]byte, 100)
		line, err := f.Read(buffer)
		if err != nil && err != io.EOF {
			return nil, err
		}
		lines = append(lines, string(buffer[:line]))
	}
	return lines, nil
}
