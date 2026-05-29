package main

import (
	"fmt"
	"fuzzytextsearch/search"
)

func main() {
	engine := search.NewEngine()

	// 1. Seed some data
	documents := []search.Document{
		{ID: 1, Text: "The quick brown fox jumps over the lazy dog"},
		{ID: 2, Text: "Golang is an amazing programming language"},
		{ID: 3, Text: "Search engines use an inverted index for performance"},
	}

	for _, doc := range documents {
		engine.Add(doc)
	}

	// 2. Define test cases with spelling errors
	// "gollang" instead of "golang", "lanuage" instead of "language"
	testQueries := []string{"gollang lanuage", "fxx", "indxe"}

	fmt.Println("--- Running Fuzzy Search Test ---")
	for _, query := range testQueries {
		// maxDistance = 2 allows up to 2 typos per word
		results := engine.Search(query, 2) 
		
		fmt.Printf("Query: '%s' -> Matched Doc IDs: %v\n", query, results)
		for _, id := range results {
			for _, doc := range documents {
				if doc.ID == id {
					fmt.Printf("   => [Doc %d]: %s\n", doc.ID, doc.Text)
				}
			}
		}
		fmt.Println()
	}
}