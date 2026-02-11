package internal

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkFileAnalyzer(b *testing.B) {
	f, err := os.Open("testdata/development.log")
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()

	for b.Loop() {
		f.Seek(0, 0)
		FileAnalyzer(f, 0)
	}
	log.Println("\n--------STATS---------")
	b.ReportAllocs()
}
func TestFileAnalyzer(t *testing.T) {
	f, err := os.Open("testdata/benchmark.log")
	require.Nil(t, err)
	defer f.Close()
	result := FileAnalyzer(f, 0)
	assert.NotNil(t, result["info"])
	assert.NotNil(t, result["debug"])
}
