package internal

import (
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileAnalyzer(t *testing.T) {
	f, err := os.Open("testdata/sample_log.txt")
	require.Nil(t, err)
	defer f.Close()
	wordCounter := make(map[string]map[int][]byte)
	var wg sync.WaitGroup
	wg.Add(1)
	result := FileAnalyzer(f, 0, wordCounter, &wg)
	wg.Wait()
	//TODO: Add logic to make this more dinamically generated
	assert.NotNil(t, result["info"])
	assert.NotNil(t, result["warn"])
}

func TestProcessWord(t *testing.T) {
	rawWords := [...]string{"word:", "word;", "word.", "word$", "word]", "word[", "word?", "word&"}
	//TODO: Try not to use a loop
	for i := range rawWords {
		processedWord := ProcessWord(rawWords[i])
		require.Equal(t, "word", processedWord)
	}
}
