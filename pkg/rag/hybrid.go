package rag

import (
	"context"
	"math"
)

func (v diskVectors) matches(c Config, resolvedEndpoint string) bool {
	return v.Model == c.EmbeddingModel &&
		v.ProfileID == c.EmbeddingProfileID &&
		v.EndpointPath == c.EmbeddingEndpointPath &&
		resolvedEndpoint != "" &&
		v.ResolvedEndpoint == resolvedEndpoint &&
		v.Dimension > 0
}
func cosine(a, b []float32) float64 {
	var dot, normA, normB float64
	for i, v := range a {
		x, y := float64(v), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / math.Sqrt(normA*normB)
}
func fuse(ctx context.Context, s snapshot, lexical []SearchResult, query []float32, minScore float64) []SearchResult {
	vector := make([]SearchResult, 0, len(s.vectors.Values))
	for _, chunk := range s.Chunks {
		if ctx.Err() != nil {
			return nil
		}
		v := s.vectors.Values[chunk.ID]
		if len(v) != len(query) {
			continue
		}
		similarity := cosine(query, v)
		if similarity > 0 && similarity >= minScore {
			vector = append(vector, SearchResult{Chunk: chunk, Score: similarity, VectorScore: similarity, Snippet: shorten(chunk.Text, 220)})
		}
	}
	sortResults(vector)
	ranked := make(map[string]SearchResult, len(lexical)+len(vector))
	// Scale RRF to [0, 1] so the displayed score remains interpretable.
	const scale = 61.0 / 2
	for i, hit := range lexical {
		hit.Score = scale / float64(61+i)
		ranked[hit.Chunk.ID] = hit
	}
	for i, hit := range vector {
		if prior, ok := ranked[hit.Chunk.ID]; ok {
			hit.BM25Score = prior.BM25Score
			hit.Score = prior.Score
		} else {
			hit.Score = 0
		}
		hit.Score += scale / float64(61+i)
		ranked[hit.Chunk.ID] = hit
	}
	results := make([]SearchResult, 0, len(ranked))
	for _, hit := range ranked {
		results = append(results, hit)
	}
	sortResults(results)
	return results
}
