package internal

import (
	"bufio"
	"io"
	"log"
	"os"
	"strings"
)

func ProcessWord(s string) string {
	normalized_word := strings.ToLower(s)
	trimmed_word := strings.TrimSpace(normalized_word)
	trimmed_word = strings.Trim(trimmed_word, "$&*[]()\"{}.?,")
	return trimmed_word
}

func FileAnalyzer(f *os.File, fileId int) map[string]map[int][]byte {
	wordCounter := make(map[string]map[int][]byte)
	var offset int64 = 0
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
			break
		}
		parts := strings.Fields(line)
		for part := range parts {
			offset += int64(len(parts[part]))
			processed_word := ProcessWord(parts[part])
			value, _ := wordCounter[processed_word]
			if value == nil {
				value = make(map[int][]byte)
			}
			value[fileId] = append(value[fileId], byte(offset))
			wordCounter[processed_word] = value
		}
	}
	return wordCounter
}
