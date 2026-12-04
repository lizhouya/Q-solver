package rag

import (
	"context"
	"math"
	"sort"
	"strings"
)

type posting struct {
	index     int
	frequency float64
}
type lexicalIndex struct {
	postings map[string][]posting
	lengths  []int
	average  float64
}

func buildLexical(chunks []Chunk) lexicalIndex {
	idx := lexicalIndex{postings: make(map[string][]posting), lengths: make([]int, len(chunks))}
	for i, c := range chunks {
		tokens := tokenize(c.Text)
		idx.lengths[i] = len(tokens)
		idx.average += float64(len(tokens))
		counts := map[string]float64{}
		for _, t := range tokens {
			counts[t]++
		}
		for _, t := range tokenize(c.SourceTitle + " " + c.Section) {
			counts[t] += 1.5
		}
		for term, n := range counts {
			idx.postings[term] = append(idx.postings[term], posting{i, n})
		}
	}
	idx.average = max(1, idx.average/float64(max(1, len(chunks))))
	return idx
}
func (idx lexicalIndex) search(ctx context.Context, chunks []Chunk, query string, minScore float64) []SearchResult {
	scores := make(map[int]float64)
	seen := make(map[string]bool)
	for _, term := range queryTokens(query) {
		if ctx.Err() != nil {
			return nil
		}
		if seen[term] {
			continue
		}
		seen[term] = true
		postings := idx.postings[term]
		idf := math.Log1p((float64(len(chunks)-len(postings)) + .5) / (float64(len(postings)) + .5))
		for _, p := range postings {
			denominator := p.frequency + 1.5*(.25+.75*float64(idx.lengths[p.index])/idx.average)
			scores[p.index] += idf * p.frequency * 2.5 / denominator
		}
	}
	results := make([]SearchResult, 0, len(scores))
	for i, score := range scores {
		if score >= minScore {
			results = append(results, SearchResult{Chunk: chunks[i], Score: score, BM25Score: score, Snippet: shorten(chunks[i].Text, 220)})
		}
	}
	sortResults(results)
	return results
}
func sortResults(results []SearchResult) {
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Chunk.ID < results[j].Chunk.ID
		}
		return results[i].Score > results[j].Score
	})
}
func shorten(s string, n int) string {
	s = strings.TrimSpace(s)
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}
