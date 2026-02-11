package main

import (
	"fmt"
	"littlesearch/internal"
	"log"
	"os"
)

func main() {
	f, err := os.OpenFile("internal/testdata/benchmark.log", os.O_RDONLY, 0o777)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	wordCounter := internal.FileAnalyzer(f, 0)
	for {
		var word string
		fmt.Scanf("%s", &word)
		lines, err := internal.SearchItem(word, wordCounter, f)
		if err != nil {
			log.Fatal(err)
		}
		for index := range lines {
			fmt.Println(lines[index])
		}

	}
}
