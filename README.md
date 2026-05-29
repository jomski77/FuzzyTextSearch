# FuzzyTextSearch

A lightweight Go-based fuzzy text search demo that builds an inverted index and performs fuzzy matching using Levenshtein edit distance.

## Overview

This repository demonstrates a small search engine implementation in Go that:

- indexes documents by tokenized words
- supports exact word matches
- falls back to fuzzy matching for typos and near-miss queries
- returns matching document IDs for each query

## Features

- `search.Engine` stores an inverted index of tokens to document IDs
- tokenization cleans punctuation and normalizes text to lowercase
- documents are seeded in `main.go` for a quick demo
- fuzzy search is implemented using `levenshtein` distance

## Repository Structure

- `main.go` - application entrypoint and sample usage
- `search/engine.go` - search engine implementation, tokenization, indexing, and fuzzy search logic
- `go.mod` - Go module definition for the project

## Requirements

- Go 1.26 or later

## Installation

```bash
cd /home/jom/go/FuzzyTextSearch
go mod tidy
```

## Usage

Run the example application directly:

```bash
go run .
```

Expected output:

```text
--- Running Fuzzy Search Test ---
Query: 'gollang lanuage' -> Matched Doc IDs: [2]
   => [Doc 2]: Golang is an amazing programming language

Query: 'fxx' -> Matched Doc IDs: [1 3]
   => [Doc 1]: The quick brown fox jumps over the lazy dog
   => [Doc 3]: Search engines use an inverted index for performance

Query: 'indxe' -> Matched Doc IDs: [3]
   => [Doc 3]: Search engines use an inverted index for performance
```

## Customization

To add more documents, update the `documents` slice in `main.go`.

To adjust fuzzy matching sensitivity, change the `maxDistance` parameter passed to `engine.Search(query, maxDistance)`.

## Notes

This example is intended for learning and prototyping. It is not optimized for large datasets or production use.
