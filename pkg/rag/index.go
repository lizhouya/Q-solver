package rag

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const chunkLimitWarning = "已达到索引分块上限（50000 段）"
const embeddingFallback = "Embedding 服务不可用，已自动回退本地 BM25"

func (s *Service) rebuild(ctx context.Context, job indexJob, cfg Config, old snapshot) (snapshot, string, error) {
	s.progress(job, "scanning", 0, 0, "", "")
	docs, scanErr := scanSources(ctx, cfg.Sources)
	if ctx.Err() != nil {
		return snapshot{}, "", ctx.Err()
	}
	warning := ""
	if errors.Is(scanErr, errScanSources) {
		warning = errScanSources.Error()
	}
	if errors.Is(scanErr, errFileLimit) {
		warning = joinWarning(warning, errFileLimit.Error())
	}
	next := snapshot{Generation: old.Generation + 1, Documents: docs, ModelText: map[string]string{}}
	oldDocs := map[string]DocumentRecord{}
	oldChunks := map[string][]Chunk{}
	for _, doc := range old.Documents {
		oldDocs[doc.ID] = doc
	}
	for _, chunk := range old.Chunks {
		oldChunks[chunk.DocID] = append(oldChunks[chunk.DocID], chunk)
	}
	for i := range docs {
		if err := ctx.Err(); err != nil {
			return snapshot{}, "", err
		}
		doc := &docs[i]
		s.progress(job, "parsing", i+1, len(docs), doc.Path, "")
		if err := ctx.Err(); err != nil {
			return snapshot{}, "", err
		}
		if doc.Status == "skipped" {
			continue
		}
		body, err := readDocument(doc.Path, maxFileSize)
		if err != nil {
			doc.Status = "error"
			doc.ErrorMsg = fmt.Sprintf("无法读取文档: %v", err)
			if errors.Is(err, errReadLimit) {
				doc.Status = "skipped"
				doc.ErrorMsg = "文件超过 64 MiB 上限"
			}
			continue
		}
		doc.SHA256 = hashBytes(body)
		previous := oldDocs[doc.ID]
		if previous.SHA256 == doc.SHA256 {
			text, hasModelText := old.ModelText[doc.ID]
			if hasModelText {
				next.ModelText[doc.ID] = text
			}
			if previous.Status == "indexed" && previous.ErrorMsg == "" && (previous.ParserUsed != "pdf_ocr" || old.ocrLanguage == cfg.OCRLanguage) &&
				previous.ChunkCount <= maxChunks-len(next.Chunks) &&
				previous.ChunkCount == len(oldChunks[doc.ID]) {
				doc.Status = previous.Status
				doc.ParserUsed = previous.ParserUsed
				doc.ChunkCount = previous.ChunkCount
				next.Chunks = append(next.Chunks, oldChunks[doc.ID]...)
				continue
			}
			if hasModelText {
				doc.ParserUsed = "pdf_model"
				addChunks(&next, doc, text)
				continue
			}
		}
		if len(next.Chunks) >= maxChunks {
			doc.Status = "skipped"
			doc.ErrorMsg = chunkLimitWarning
			continue
		}
		var value string
		if doc.Ext == ".pdf" {
			value, err = s.parsePDF(ctx, cfg, doc, body)
		} else {
			value, err = parseText(*doc, body)
		}
		if err != nil {
			doc.Status = "error"
			doc.ErrorMsg = "文档格式无效或内容无法解析"
			if errors.Is(err, errReadLimit) {
				doc.Status = "skipped"
				doc.ErrorMsg = errReadLimit.Error()
			}
			continue
		}
		if doc.Status != "needs_model_parse" {
			addChunks(&next, doc, value)
		}
	}
	warning = joinWarning(warning, s.embedIndex(ctx, job, cfg, old, &next))
	next.ocrLanguage = cfg.OCRLanguage
	err := finalizeSnapshot(ctx, &next)
	return next, warning, err
}
func (s *Service) parsePDF(ctx context.Context, cfg Config, doc *DocumentRecord, body []byte) (string, error) {
	value, sparse, err := extractPDF(body)
	if err != nil {
		return "", err
	}
	if !sparse {
		return value, nil
	}
	ocrCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if ocr, ocrErr := s.ocr.PDF(ocrCtx, body, cfg.OCRLanguage, maxPDFPages); ocrErr == nil && effectiveRunes(ocr) >= 8 {
		doc.ParserUsed = "pdf_ocr"
		return ocr, nil
	}
	if effectiveRunes(value) < 8 {
		doc.Status = "needs_model_parse"
		return "", nil
	}
	return value, nil
}
func addChunks(next *snapshot, doc *DocumentRecord, text string) {
	remaining := maxChunks - len(next.Chunks)
	if remaining <= 0 {
		doc.Status = "skipped"
		doc.ErrorMsg = chunkLimitWarning
		return
	}
	chunks := chunkDocument(*doc, text, remaining+1)
	if len(chunks) > remaining {
		chunks = chunks[:remaining]
		doc.ErrorMsg = chunkLimitWarning
	}
	doc.ChunkCount = len(chunks)
	if doc.ChunkCount == 0 {
		doc.Status = "skipped"
		doc.ErrorMsg = "文档无可提取文本"
		return
	}
	doc.Status = "indexed"
	next.Chunks = append(next.Chunks, chunks...)
}
func joinWarning(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "；" + b
}
func (s *Service) embedIndex(ctx context.Context, job indexJob, cfg Config, old snapshot, next *snapshot) string {
	if cfg.RetrievalMode != RetrievalHybrid || len(next.Chunks) == 0 {
		return ""
	}
	resolvedProfile, resolvedEndpoint, endpointErr := resolveEmbeddingEndpoint(s.resolve, cfg)
	if endpointErr != nil {
		return embeddingFallback
	}
	vectors := diskVectors{
		Model:            cfg.EmbeddingModel,
		ProfileID:        cfg.EmbeddingProfileID,
		EndpointPath:     cfg.EmbeddingEndpointPath,
		ResolvedEndpoint: resolvedEndpoint,
		Values:           map[string][]float32{},
	}
	oldChunks := map[string]Chunk{}
	if old.vectors.matches(cfg, resolvedEndpoint) {
		vectors.Dimension = old.vectors.Dimension
		for _, chunk := range old.Chunks {
			oldChunks[chunk.ID] = chunk
		}
	}
	var missing []Chunk
	for _, chunk := range next.Chunks {
		prior := old.vectors.Values[chunk.ID]
		previous := oldChunks[chunk.ID]
		if previous == chunk && len(prior) == vectors.Dimension && len(prior) > 0 {
			vectors.Values[chunk.ID] = prior
		} else {
			missing = append(missing, chunk)
		}
	}
	for start := 0; start < len(missing); start += embeddingBatch {
		if ctx.Err() != nil {
			return ""
		}
		end := min(start+embeddingBatch, len(missing))
		s.progress(job, "embedding", end, len(missing), "", "")
		input := make([]string, 0, end-start)
		for _, chunk := range missing[start:end] {
			input = append(input, embeddingText(chunk))
		}
		batch, err := embeddingVectorsWithEndpoint(ctx, resolvedProfile, resolvedEndpoint, cfg.EmbeddingModel, input)
		if err != nil {
			return embeddingFallback
		}
		if vectors.Dimension == 0 {
			vectors.Dimension = len(batch[0])
		}
		if vectors.Dimension != len(batch[0]) {
			return embeddingFallback
		}
		for i, vector := range batch {
			vectors.Values[missing[start+i].ID] = vector
		}
	}
	next.vectors = vectors
	return ""
}
func embeddingText(chunk Chunk) string {
	return chunk.SourceTitle + "\n" + chunk.Section + "\n" + chunk.Text
}

func finalizeSnapshot(ctx context.Context, next *snapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	next.lexical = buildLexical(next.Chunks)
	next.UpdatedAt = time.Now()
	return ctx.Err()
}

func pruneSnapshot(old snapshot, sources []string) snapshot {
	covered := sourceCoverage(sources)
	next := snapshot{Generation: old.Generation + 1, UpdatedAt: time.Now(), ocrLanguage: old.ocrLanguage,
		ModelText: make(map[string]string), vectors: old.vectors}
	next.vectors.Values = make(map[string][]float32)
	retained := make(map[string]bool)
	for _, doc := range old.Documents {
		if !covered(doc.Path) {
			continue
		}
		retained[doc.ID] = true
		next.Documents = append(next.Documents, doc)
		if text, ok := old.ModelText[doc.ID]; ok {
			next.ModelText[doc.ID] = text
		}
	}
	for _, chunk := range old.Chunks {
		if !retained[chunk.DocID] {
			continue
		}
		next.Chunks = append(next.Chunks, chunk)
		if vector, ok := old.vectors.Values[chunk.ID]; ok {
			next.vectors.Values[chunk.ID] = vector
		}
	}
	next.lexical = buildLexical(next.Chunks)
	return next
}
