package rag

import (
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type QueryMode string

const (
	QueryAuto     QueryMode = "auto"
	QueryLocalOCR QueryMode = "local_ocr"
	QueryVLM      QueryMode = "vlm"
)

type RetrievalMode string

const (
	RetrievalBM25   RetrievalMode = "bm25"
	RetrievalHybrid RetrievalMode = "hybrid"
)

type Config struct {
	Version               int           `json:"version"`
	Enabled               bool          `json:"enabled"`
	Sources               []string      `json:"sources"`
	QueryMode             QueryMode     `json:"queryMode"`
	RetrievalMode         RetrievalMode `json:"retrievalMode"`
	TopK                  int           `json:"topK"`
	MaxContextChars       int           `json:"maxContextChars"`
	MinScore              float64       `json:"minScore"`
	EmbeddingProfileID    string        `json:"embeddingProfileId,omitempty"`
	EmbeddingModel        string        `json:"embeddingModel,omitempty"`
	EmbeddingEndpointPath string        `json:"embeddingEndpointPath,omitempty"`
	OCRLanguage           string        `json:"ocrLanguage,omitempty"`
}

func DefaultConfig() Config { return normalizeConfig(Config{}) }

func normalizeConfig(c Config) Config {
	if c.Version == 0 {
		c.Version = 1
	}
	if c.QueryMode != QueryLocalOCR && c.QueryMode != QueryVLM {
		c.QueryMode = QueryAuto
	}
	if c.RetrievalMode != RetrievalHybrid {
		c.RetrievalMode = RetrievalBM25
	}
	if c.TopK == 0 {
		c.TopK = 4
	}
	c.TopK = max(1, min(10, c.TopK))
	if c.MaxContextChars == 0 {
		c.MaxContextChars = 3000
	}
	c.MaxContextChars = max(500, min(12000, c.MaxContextChars))
	if c.MinScore <= 0 || math.IsNaN(c.MinScore) || math.IsInf(c.MinScore, 0) {
		c.MinScore = .15
	}
	if c.EmbeddingEndpointPath == "" {
		c.EmbeddingEndpointPath = "/embeddings"
	}
	if c.OCRLanguage == "" {
		c.OCRLanguage = "auto"
	}
	paths := make([]string, 0, len(c.Sources))
	seen := make(map[string]bool)
	for _, path := range c.Sources {
		if strings.TrimSpace(path) == "" {
			continue
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		key := pathKey(abs)
		if !seen[key] {
			paths = append(paths, abs)
			seen[key] = true
		}
	}
	c.Sources = paths
	return c
}

func pathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

type DocumentRecord struct {
	ID         string    `json:"id"`
	Path       string    `json:"path"`
	Title      string    `json:"title"`
	Ext        string    `json:"ext"`
	Size       int64     `json:"size"`
	ModTime    time.Time `json:"modTime"`
	SHA256     string    `json:"sha256"`
	Status     string    `json:"status"`
	ParserUsed string    `json:"parserUsed"`
	ChunkCount int       `json:"chunkCount"`
	ErrorMsg   string    `json:"errorMsg,omitempty"`
}
type Chunk struct {
	ID          string `json:"id"`
	DocID       string `json:"docId"`
	SourcePath  string `json:"sourcePath"`
	SourceTitle string `json:"sourceTitle"`
	Section     string `json:"section,omitempty"`
	ChunkIndex  int    `json:"chunkIndex"`
	Text        string `json:"text"`
	TokenCount  int    `json:"tokenCount"`
}
type SearchResult struct {
	Chunk       Chunk   `json:"chunk"`
	Score       float64 `json:"score"`
	BM25Score   float64 `json:"bm25Score"`
	VectorScore float64 `json:"vectorScore"`
	Snippet     string  `json:"snippet"`
}
type HitSummary struct {
	ChunkID     string  `json:"chunkId"`
	SourceTitle string  `json:"sourceTitle"`
	Section     string  `json:"section,omitempty"`
	Score       float64 `json:"score"`
	Snippet     string  `json:"snippet"`
}
type IndexProgress struct {
	Revision    uint64 `json:"revision"`
	JobID       string `json:"jobId"`
	Stage       string `json:"stage"`
	Current     int    `json:"current"`
	Total       int    `json:"total"`
	CurrentFile string `json:"currentFile,omitempty"`
	Message     string `json:"message,omitempty"`
}
type Status struct {
	Revision        uint64           `json:"revision"`
	Config          Config           `json:"config"`
	Indexing        bool             `json:"indexing"`
	JobID           string           `json:"jobId,omitempty"`
	Generation      uint64           `json:"generation"`
	DocCount        int              `json:"docCount"`
	IndexedDocCount int              `json:"indexedDocCount"`
	ChunkCount      int              `json:"chunkCount"`
	VectorCount     int              `json:"vectorCount"`
	VectorModel     string           `json:"vectorModel,omitempty"`
	OCRAvailable    bool             `json:"ocrAvailable"`
	OCRStatus       string           `json:"ocrStatus"`
	Documents       []DocumentRecord `json:"documents"`
	LastError       string           `json:"lastError,omitempty"`
	UpdatedAt       *time.Time       `json:"updatedAt,omitempty"`
}
type RetrievalOutcome struct {
	Revision         uint64        `json:"revision,omitempty"`
	Generation       uint64        `json:"generation,omitempty"`
	Enabled          bool          `json:"enabled"`
	Used             bool          `json:"used"`
	Degraded         bool          `json:"degraded"`
	DegradeReason    string        `json:"degradeReason,omitempty"`
	ExtractionMethod string        `json:"extractionMethod"`
	RetrievalMode    RetrievalMode `json:"retrievalMode"`
	QueryPreview     string        `json:"queryPreview,omitempty"`
	ElapsedMs        int64         `json:"elapsedMs"`
	Hits             []HitSummary  `json:"hits"`
	ContextBlock     string        `json:"-"`
}
