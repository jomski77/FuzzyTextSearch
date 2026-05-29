package search

import (
	"math"
	"regexp"
	"strings"
)

// Document represents an item in our search engine.
type Document struct {
	ID   int
	Text string
}

// Engine holds the inverted index and the unique vocabulary.
type Engine struct {
	// Maps a word to a set of Document IDs
	index map[string][]int
	// Stores all unique words to look up spelling alternatives
	vocabulary map[string]bool
}

// NewEngine initializes a new search engine.
func NewEngine() *Engine {
	return &Engine{
		index:      make(map[string][]int),
		vocabulary: make(map[string]bool),
	}
}

// Tokenize cleans up the text and splits it into individual lowercase words.
func tokenize(text string) []string {
	re := regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	cleaned := re.ReplaceAllString(text, "")
	words := strings.Fields(strings.ToLower(cleaned))
	return words
}

// Add adds a document to the search engine index.
func (e *Engine) Add(doc Document) {
	tokens := tokenize(doc.Text)
	for _, token := range tokens {
		e.vocabulary[token] = true

		// Avoid duplicating document IDs for the same word
		if !contains(e.index[token], doc.ID) {
			e.index[token] = append(e.index[token], doc.ID)
		}
	}
}

// Search looks for exact or fuzzy matches and returns a list of unique document IDs.
func (e *Engine) Search(query string, maxDistance int) []int {
	queryTokens := tokenize(query)
	matchedDocs := make(map[int]bool)

	for _, token := range queryTokens {
		// 1. Try exact match first
		if ids, exists := e.index[token]; exists {
			for _, id := range ids {
				matchedDocs[id] = true
			}
			continue
		}

		// 2. Fallback to Fuzzy Matching if no exact match is found
		for vocabWord := range e.vocabulary {
			if levenshtein(token, vocabWord) <= maxDistance {
				for _, id := range e.index[vocabWord] {
					matchedDocs[id] = true
				}
			}
		}
	}

	// Convert map keys to a slice
	result := []int{}
	for id := range matchedDocs {
		result = append(result, id)
	}
	return result
}

// levenshtein calculates the edit distance between two strings.
func levenshtein(a, b string) int {
	f := make([][]int, len(a)+1)
	for i := range f {
		f[i] = make([]int, len(b)+1)
	}

	for i := 0; i <= len(a); i++ {
		f[i][0] = i
	}
	for j := 0; j <= len(b); j++ {
		f[0][j] = j
	}

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				f[i][j] = f[i-1][j-1]
			} else {
				f[i][j] = int(math.Min(float64(f[i-1][j]+1), math.Min(float64(f[i][j-1]+1), float64(f[i-1][j-1]+1))))
			}
		}
	}
	return f[len(a)][len(b)]
}

func contains(slice []int, item int) bool {
	for _, a := range slice {
		if a == item {
			return true
		}
	}
	return false
}
