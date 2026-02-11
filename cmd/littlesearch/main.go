package main

import (
	"fmt"
	"littlesearch/internal"
	"log"
)

func main() {
	files := map[int]string{0: "internal/testdata/benchmark.log"}
	wordCounter := internal.ScanFiles(files)
	for {
		var word string
		fmt.Scanf("%s", &word)
		_, err := internal.SearchItem(word, wordCounter, files)
		if err != nil {
			log.Fatal(err)
		}
	}
}
