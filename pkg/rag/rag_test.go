package rag

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
)

func writeFixture(t *testing.T, dir, name string, body []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func waitIndex(t *testing.T, s *Service) Status {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		status := s.Status()
		if !status.Indexing {
			return status
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("index did not finish")
	return Status{}
}
func fakeService(t *testing.T, resolver ProfileResolver) *Service {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{dir: t.TempDir(), cfg: DefaultConfig(), resolve: resolver, ocr: &fakeOCR{}, ctx: ctx, cancel: cancel}
	t.Cleanup(func() { s.Close() })
	return s
}

type fakeOCR struct {
	warm  bool
	image string
	pdf   string
	calls int
}

func (f *fakeOCR) Probe(context.Context, string) (ocrCapabilities, error) {
	return ocrCapabilities{}, nil
}
func (f *fakeOCR) Warm() bool   { return f.warm }
func (f *fakeOCR) Close() error { return nil }
func (f *fakeOCR) Image(ctx context.Context, _ string, _ string, _ bool) (string, error) {
	f.calls++
	return f.image, ctx.Err()
}
func (f *fakeOCR) PDF(ctx context.Context, _ []byte, _ string, _ int) (string, error) {
	return f.pdf, ctx.Err()
}

type fakeVLM struct {
	calls   int
	message []llm.Message
	text    string
}

func (f *fakeVLM) GenerateContent(ctx context.Context, _ string, m []llm.Message) (llm.Message, error) {
	f.calls++
	f.message = m
	return llm.NewAssistantMessage(f.text), ctx.Err()
}
func (*fakeVLM) GenerateContentStream(context.Context, []llm.Message, llm.StreamCallback) (llm.Message, error) {
	panic("unexpected stream")
}
func (*fakeVLM) GetModels(context.Context) ([]string, error) { return nil, nil }
func (*fakeVLM) TestChat(context.Context) error              { return nil }

func TestConfigDefaultsAndBounds(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Version != 1 || cfg.Enabled || cfg.Sources == nil || cfg.QueryMode != QueryAuto || cfg.RetrievalMode != RetrievalBM25 ||
		cfg.TopK != 4 || cfg.MaxContextChars != 3000 || cfg.MinScore != .15 || cfg.EmbeddingEndpointPath != "/embeddings" || cfg.OCRLanguage != "auto" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg = normalizeConfig(Config{TopK: -1, MaxContextChars: 13000})
	if cfg.TopK != 1 || cfg.MaxContextChars != 12000 {
		t.Fatalf("unexpected clamp: %+v", cfg)
	}
}

func TestEmbeddingDoesNotFollowRedirects(t *testing.T) {
	var redirected atomic.Bool
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		redirected.Store(true)
	}))
	defer destination.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	cfg := DefaultConfig()
	cfg.EmbeddingProfileID = "profile"
	cfg.EmbeddingModel = "model"
	_, err := embeddingVectors(context.Background(), func(string) (config.Config, bool) {
		return config.Config{BaseURL: server.URL, APIKey: "test-value"}, true
	}, cfg, []string{"query"})
	if err == nil || redirected.Load() {
		t.Fatalf("redirect followed=%v, err=%v", redirected.Load(), err)
	}
}

func TestSparsePDFUsesLocalOCROnly(t *testing.T) {
	s := fakeService(t, nil)
	s.ocr.(*fakeOCR).pdf = "Scanned document matching the OCR query."
	path := writeFixture(t, t.TempDir(), "scan.pdf", pdfFixture(t, "", false))
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	status := waitIndex(t, s)
	if status.IndexedDocCount != 1 || status.Documents[0].ParserUsed != "pdf_ocr" {
		t.Fatalf("OCR fallback: %+v", status)
	}
}
func TestTokenizationChunkBoundariesAndBM25(t *testing.T) {
	tokens := tokenize("parseHTTP_Response 二叉树")
	for _, want := range []string{"parsehttp_response", "parse", "http", "response", "二叉", "叉树", "树"} {
		if !slices.Contains(tokens, want) {
			t.Errorf("missing %q in %v", want, tokens)
		}
	}
	if !slices.Equal(queryTokens("二叉树"), []string{"二叉", "叉树"}) || !slices.Equal(queryTokens("树"), []string{"树"}) {
		t.Fatal("incorrect CJK query terms")
	}
	doc := DocumentRecord{ID: "a", Title: "算法"}
	body := "## 第 1 题\n" + strings.Repeat("二叉树的遍历采用递归算法。", 90) + "\n## 第 2 题\n动态规划"
	chunks := chunkDocument(doc, body, 100)
	if len(chunks) < 3 || chunks[0].Section != "第 1 题" || chunks[len(chunks)-1].Section != "第 2 题" {
		t.Fatalf("invalid sections: %#v", chunks)
	}
	for _, chunk := range chunks {
		if utf8.RuneCountInString(chunk.Text) > 550 {
			t.Fatal("chunk exceeds window")
		}
	}
	idx := buildLexical(chunks)
	candidates := idx.search(context.Background(), chunks, "动态规划", .15)
	if len(candidates) != 1 || candidates[0].Chunk.Section != "第 2 题" {
		t.Fatalf("unexpected candidates: %#v", candidates)
	}
	if hits := idx.search(context.Background(), chunks, "动态规划", 100); len(hits) != 0 {
		t.Fatal("score floor ignored")
	}
}
func TestParserFormatsAndLimits(t *testing.T) {
	var docx bytes.Buffer
	archive := zip.NewWriter(&docx)
	entry, err := archive.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(entry, `<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>标题</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>表格</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>`)
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ext  string
		body []byte
		want string
	}{
		{".txt", []byte("text"), "text"},
		{".md", []byte("## Heading"), "## Heading"},
		{".json", []byte(`{"text":"value"}`), `"text": "value"`},
		{".csv", []byte("a,\"b,c\""), "a | b,c"},
		{".docx", docx.Bytes(), "标题\n表格"},
	} {
		got, err := parseText(DocumentRecord{Ext: tc.ext}, tc.body)
		if err != nil || !strings.Contains(got, tc.want) {
			t.Errorf("%s: %q, %v", tc.ext, got, err)
		}
	}
	if _, err := boundedRead(strings.NewReader("12345"), 4); err != errReadLimit {
		t.Fatalf("read limit: %v", err)
	}
	if _, err := parseBoundedJSON([]byte(`{"a":{"b":{"c":"1234567890"}}}`), 12); err != errReadLimit {
		t.Fatalf("expected bounded JSON limit error, got %v", err)
	}
	if _, err := parseBoundedJSON([]byte(`{"a":1`), 1024); err == nil {
		t.Fatal("expected error for truncated JSON")
	}
	v := diskVectors{Model: "m", ProfileID: "", EndpointPath: "/embeddings", ResolvedEndpoint: "https://a.example/v1/embeddings", Dimension: 3}
	if !v.matches(Config{EmbeddingModel: "m", EmbeddingProfileID: "", EmbeddingEndpointPath: "/embeddings"}, "https://a.example/v1/embeddings") {
		t.Fatal("expected resolved endpoint match")
	}
	if v.matches(Config{EmbeddingModel: "m", EmbeddingProfileID: "", EmbeddingEndpointPath: "/embeddings"}, "https://b.example/v1/embeddings") {
		t.Fatal("expected resolved endpoint mismatch when active baseURL changes")
	}
}
func pdfFixture(t *testing.T, stream string, deflate bool) []byte {
	t.Helper()
	var content bytes.Buffer
	filter := ""
	if deflate {
		writer := zlib.NewWriter(&content)
		io.WriteString(writer, stream)
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		filter = "/Filter /FlateDecode"
	} else {
		content.WriteString(stream)
	}
	return []byte(fmt.Sprintf("%%PDF-1.5\n1 0 obj\n<< /Type /Page >>\nendobj\n2 0 obj\n<< /Length %d %s >>\nstream\n%s\nendstream\nendobj\n", content.Len(), filter, content.Bytes()))
}
func TestPDFTextStreams(t *testing.T) {
	for _, deflate := range []bool{false, true} {
		file := pdfFixture(t, `BT (Binary \(search\)) Tj [(tree) -150 (walk)] TJ <FEFF4E2D6587> Tj ET`, deflate)
		value, sparse, err := extractPDF(file)
		if err != nil || sparse || !strings.Contains(value, "Binary (search) tree walk 中文") {
			t.Fatalf("PDF failed: %q %v %v", value, sparse, err)
		}
	}
}
func TestScanLimitsAndIgnoredDirectories(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{".git", "node_modules", "__pycache__", ".hidden"} {
		path := filepath.Join(root, dir)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, path, "ignored.md", []byte("ignored"))
	}
	visible := writeFixture(t, root, "visible.md", []byte("visible"))
	large := writeFixture(t, root, "large.md", nil)
	if err := os.Truncate(large, maxFileSize+1); err != nil {
		t.Fatal(err)
	}
	deep := root
	for i := 0; i < maxDepth+1; i++ {
		deep = filepath.Join(deep, "dir")
	}
	if err := os.MkdirAll(deep, 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, deep, "deep.txt", nil)
	docs, err := scanSources(context.Background(), []string{root, visible})
	if err != nil || len(docs) != 2 || docs[0].Status != "skipped" || docs[0].ErrorMsg != "文件超过 64 MiB 上限" || docs[1].Path != visible {
		t.Fatalf("scan: %+v %v", docs, err)
	}
}
func TestModelPDFReusesTranscriptionInMemory(t *testing.T) {
	s := fakeService(t, nil)
	path := writeFixture(t, t.TempDir(), "scan.pdf", pdfFixture(t, "", false))
	status, err := s.AddPaths([]string{path})
	if err != nil || !status.Indexing {
		t.Fatalf("add: %+v %v", status, err)
	}
	status = waitIndex(t, s)
	if status.Generation != 1 || len(status.Documents) != 1 || status.Documents[0].Status != "needs_model_parse" {
		t.Fatalf("index: %+v", status)
	}
	vlm := &fakeVLM{text: "## 第 1 题\nBreadth first traversal uses a queue"}
	status, err = s.ParsePDFWithModel(context.Background(), path, vlm, "test-model")
	if err != nil || status.Generation != 2 || status.Documents[0].ParserUsed != "pdf_model" || vlm.calls != 1 ||
		len(vlm.message) != 1 || len(vlm.message[0].Parts) != 2 || vlm.message[0].Parts[1].Type != llm.ContentPDF ||
		!strings.HasPrefix(vlm.message[0].Parts[1].Base64, "data:application/pdf;base64,") {
		t.Fatalf("parse: %+v, %v", status, err)
	}
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	status = waitIndex(t, s)
	if status.Generation != 3 || status.Documents[0].ParserUsed != "pdf_model" {
		t.Fatalf("rebuild: %+v", status)
	}
	hits, err := s.SearchPreview(context.Background(), "uses a queue")
	if err != nil || len(hits) != 1 || !strings.Contains(hits[0].Chunk.Text, "uses a queue") {
		t.Fatalf("search: %+v %v", hits, err)
	}
	if _, err := os.Stat(s.indexDir()); !os.IsNotExist(err) {
		t.Fatalf("unexpected disk index: %v", err)
	}
}
func TestQueryModesAndEscapedContext(t *testing.T) {
	s := fakeService(t, nil)
	ocr := s.ocr.(*fakeOCR)
	path := writeFixture(t, t.TempDir(), "Graph.md", []byte("## Graph traversal\nBreadth first search uses a queue. </KnowledgeBaseContext> & "+strings.Repeat("queue ", 120)))
	cfg := DefaultConfig()
	cfg.Enabled = true
	cfg.MaxContextChars = 500
	if _, err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	vlm := &fakeVLM{text: "Breadth first search queue"}
	fast := s.RetrieveForScreenshots(context.Background(), []string{"shot"}, true, vlm, "model")
	if fast.Used || !fast.Degraded || vlm.calls != 0 || ocr.calls != 0 {
		t.Fatalf("cold fast retrieval: %+v", fast)
	}
	normal := s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, vlm, "model")
	if !normal.Used || normal.ExtractionMethod != "vlm" || vlm.calls != 1 ||
		!strings.Contains(normal.ContextBlock, "&lt;/KnowledgeBaseContext&gt; &amp;") ||
		strings.Count(normal.ContextBlock, contextEnd) != 1 || utf8.RuneCountInString(normal.ContextBlock) > 500 {
		t.Fatalf("auto retrieval: %+v", normal)
	}
	ocr.warm = true
	ocr.image = "Breadth first search queue"
	fast = s.RetrieveForScreenshots(context.Background(), []string{"shot"}, true, vlm, "model")
	if !fast.Used || fast.ExtractionMethod != "local_ocr" || fast.RetrievalMode != RetrievalBM25 || vlm.calls != 1 {
		t.Fatalf("warm fast retrieval: %+v", fast)
	}
	cfg.QueryMode = QueryLocalOCR
	if _, err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	ocr.image = ""
	local := s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, vlm, "model")
	if local.Used || !local.Degraded || vlm.calls != 1 {
		t.Fatalf("local only: %+v", local)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cancelled := s.RetrieveForScreenshots(ctx, []string{"shot"}, false, vlm, "model")
	if cancelled.Used || !cancelled.Degraded {
		t.Fatalf("cancelled: %+v", cancelled)
	}
}
func TestHybridEmbeddingsIncrementalAndDegradation(t *testing.T) {
	var requests atomic.Int32
	var fail atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/v1/embeddings" || r.Header.Get("X-Test-Key") != "Token test-value" || r.Header.Get("X-Route") != "test" {
			t.Errorf("incorrect embedding request path or headers")
		}
		if fail.Load() {
			w.WriteHeader(502)
			return
		}
		var req struct{ Input []string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		data := make([]map[string]any, len(req.Input))
		for i := range data {
			data[len(data)-1-i] = map[string]any{"index": i, "embedding": []float32{1, 0}}
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer server.Close()
	resolve := func(string) (config.Config, bool) {
		return config.Config{BaseURL: server.URL + "/v1", APIKey: "test-value",
			AuthHeader: "X-Test-Key", AuthPrefix: "Token ", ExtraHeaders: map[string]string{"X-Route": "test"}}, true
	}
	s := fakeService(t, resolve)
	ocr := s.ocr.(*fakeOCR)
	ocr.warm = true
	ocr.image = "Breadth first search"
	cfg := DefaultConfig()
	cfg.Enabled = true
	cfg.RetrievalMode = RetrievalHybrid
	cfg.EmbeddingModel = "model"
	cfg.EmbeddingProfileID = "profile"
	path := writeFixture(t, t.TempDir(), "note.txt", []byte("Breadth first search uses a queue."))
	if _, err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	status := waitIndex(t, s)
	if status.VectorCount != 1 || requests.Load() != 1 {
		t.Fatalf("hybrid index: %+v requests=%d", status, requests.Load())
	}
	if _, err := s.Rebuild(); err != nil {
		t.Fatal(err)
	}
	if status = waitIndex(t, s); status.VectorCount != 1 || requests.Load() != 1 {
		t.Fatalf("vectors were not reused: %+v", status)
	}
	if _, err := os.Stat(s.indexDir()); !os.IsNotExist(err) {
		t.Fatalf("unexpected disk index: %v", err)
	}
	settings, err := os.ReadFile(filepath.Join(s.dir, "rag-settings.json"))
	if err != nil || bytes.Contains(settings, []byte("test-value")) {
		t.Fatal("configured credential leaked")
	}
	out := s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, nil, "")
	if !out.Used || out.Degraded || out.RetrievalMode != RetrievalHybrid {
		t.Fatalf("hybrid retrieval: %+v", out)
	}
	fail.Store(true)
	out = s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, nil, "")
	if !out.Used || !out.Degraded || out.RetrievalMode != RetrievalBM25 {
		t.Fatalf("hybrid fallback: %+v", out)
	}
	before := requests.Load()
	out = s.RetrieveForScreenshots(context.Background(), []string{"shot"}, true, nil, "")
	if !out.Used || out.RetrievalMode != RetrievalBM25 || requests.Load() != before {
		t.Fatalf("fast requested remote embeddings: %+v", out)
	}
}

func receiveRAG[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for RAG operation")
		var zero T
		return zero
	}
}

func legacyIndexFixture(t *testing.T, dir string) {
	t.Helper()
	indexDir := filepath.Join(dir, "rag-index")
	if err := os.MkdirAll(indexDir, 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, indexDir, "index.json", []byte("{}"))
	writeFixture(t, indexDir, "vectors.json", []byte("{}"))
}

func assertNoDiskIndex(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "rag-index")); !os.IsNotExist(err) {
		t.Fatalf("legacy index still exists: %v", err)
	}
}

func TestExamKBStartupAndClosePurgeLegacyIndex(t *testing.T) {
	dir := t.TempDir()
	legacy := DefaultConfig()
	legacy.Enabled, legacy.TopK, legacy.QueryMode = true, 7, QueryVLM
	legacy.Sources = []string{writeFixture(t, dir, "legacy.txt", []byte("legacy private text"))}
	if err := writeJSON(dir, "rag-settings.json", legacy); err != nil {
		t.Fatal(err)
	}
	legacyIndexFixture(t, dir)
	s, err := NewService(dir, nil, Callbacks{})
	t.Cleanup(func() { _ = s.Close() })
	if err != nil {
		t.Fatal(err)
	}
	assertNoDiskIndex(t, dir)
	status := s.Status()
	if len(status.Config.Sources) != 0 || status.ChunkCount != 0 || status.Config.TopK != 7 ||
		status.Config.QueryMode != QueryVLM || !status.Config.Enabled {
		t.Fatalf("startup: %+v", status)
	}

	if _, err := s.AddPaths(legacy.Sources); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	if _, err := s.SaveConfig(legacy); err != nil {
		t.Fatal(err)
	}
	var persisted map[string]json.RawMessage
	if err := readJSON(filepath.Join(dir, "rag-settings.json"), &persisted); err != nil {
		t.Fatal(err)
	}
	if _, exists := persisted["sources"]; exists {
		t.Fatal("saved settings contain sources")
	}
	assertNoDiskIndex(t, dir)
	legacyIndexFixture(t, dir)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	assertNoDiskIndex(t, dir)
	if status = s.Status(); status.ChunkCount != 0 || len(status.Config.Sources) != 0 {
		t.Fatalf("close: %+v", status)
	}
}

func TestExamKBActiveRebuildCoalescesPathAndPreferenceChanges(t *testing.T) {
	s := fakeService(t, nil)
	firstScan := make(chan IndexProgress, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	var scans, completions []uint64
	s.callbacks.Progress = func(progress IndexProgress) {
		switch progress.Stage {
		case "scanning":
			scans = append(scans, progress.Revision)
			if len(scans) == 1 {
				firstScan <- progress
				<-release
			}
		case "done":
			completions = append(completions, progress.Revision)
		}
	}
	root := t.TempDir()
	first := writeFixture(t, root, "first.txt", []byte("first exam topic"))
	second := writeFixture(t, root, "second.txt", []byte("second exam topic"))
	third := writeFixture(t, root, "third.txt", []byte("third exam topic"))
	start, err := s.AddPaths([]string{first})
	if err != nil {
		t.Fatal(err)
	}
	if event := receiveRAG(t, firstScan); event.Revision != start.Revision || event.JobID != start.JobID {
		t.Fatalf("initial progress: %+v", event)
	}
	for _, path := range []string{second, third} {
		if _, err := s.AddPaths([]string{first, path}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := DefaultConfig()
	cfg.TopK, cfg.OCRLanguage = 8, "en-US"
	if _, err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	latest, err := s.Rebuild()
	if err != nil || latest.Revision <= start.Revision || len(latest.Config.Sources) != 3 {
		t.Fatalf("queued status: %+v %v", latest, err)
	}
	unblock()
	final := waitIndex(t, s)
	if final.Revision != latest.Revision || final.IndexedDocCount != 3 || final.Config.TopK != 8 ||
		!slices.Equal(scans, []uint64{start.Revision, latest.Revision}) ||
		!slices.Equal(completions, []uint64{latest.Revision}) {
		t.Fatalf("final: %+v, scans: %v, completions: %v", final, scans, completions)
	}
}

func TestExamKBRemovePrunesBeforeReconciliation(t *testing.T) {
	s := fakeService(t, nil)
	s.ocr.(*fakeOCR).image = "unique removed exam material"
	root := t.TempDir()
	dir := filepath.Join(root, "retained")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	kept := writeFixture(t, dir, "kept.txt", []byte("independent retained vocabulary"))
	removed := writeFixture(t, root, "removed.txt", []byte("unique removed exam material"))
	if _, err := s.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddPaths([]string{dir, kept, removed}); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	// The directory source still covers the file after its explicit entry is removed.
	status, err := s.RemovePath(kept)
	if err != nil || status.IndexedDocCount != 2 {
		t.Fatalf("overlapping source removal: %+v %v", status, err)
	}
	waitIndex(t, s)
	scanning := make(chan IndexProgress, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	s.mu.Lock()
	s.index.ModelText = map[string]string{hashString(kept): "retained", hashString(removed): "removed"}
	s.index.vectors.Values = map[string][]float32{hashString(kept) + "-0": {1}, hashString(removed) + "-0": {2}}
	s.mu.Unlock()
	s.callbacks.Progress = func(progress IndexProgress) {
		if progress.Stage == "scanning" {
			scanning <- progress
			<-release
		}
	}
	status, err = s.RemovePath(removed)
	if err != nil || !status.Indexing || status.DocCount != 1 || status.ChunkCount != 1 || status.VectorCount != 1 ||
		status.Documents[0].Path != kept {
		t.Fatalf("remove: %+v %v", status, err)
	}
	receiveRAG(t, scanning)
	s.mu.RLock()
	modelText := s.index.ModelText
	s.mu.RUnlock()
	if len(modelText) != 1 || modelText[hashString(kept)] != "retained" {
		t.Fatalf("pruned model text: %v", modelText)
	}
	assertRemoved := func() {
		t.Helper()
		hits, err := s.SearchPreview(context.Background(), "unique removed exam material")
		out := s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, nil, "")
		if err != nil || len(hits) != 0 || len(out.Hits) != 0 || out.ContextBlock != "" || out.Used {
			t.Fatalf("removed knowledge returned: %+v %+v %v", hits, out, err)
		}
	}
	assertRemoved()
	if err := os.Remove(kept); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	unblock()
	if final := waitIndex(t, s); final.LastError != "部分知识库路径无法扫描" {
		t.Fatalf("scan warning: %+v", final)
	}
	assertRemoved()
}

type blockedPDFOCR struct {
	fakeOCR
	started  chan struct{}
	canceled chan struct{}
}

func (o *blockedPDFOCR) PDF(ctx context.Context, _ []byte, _ string, _ int) (string, error) {
	close(o.started)
	<-ctx.Done()
	close(o.canceled)
	return "", ctx.Err()
}

func TestExamKBClearCancelsRebuildAndKeepsPreferences(t *testing.T) {
	s := fakeService(t, nil)
	ocr := &blockedPDFOCR{started: make(chan struct{}), canceled: make(chan struct{})}
	s.ocr = ocr
	cfg := DefaultConfig()
	cfg.TopK, cfg.QueryMode, cfg.Enabled = 9, QueryVLM, true
	if _, err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	path := writeFixture(t, t.TempDir(), "notes.txt", []byte("active exam material"))
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	legacyIndexFixture(t, s.dir)
	pdf := writeFixture(t, t.TempDir(), "scan.pdf", pdfFixture(t, "", false))
	active, err := s.AddPaths([]string{pdf})
	if err != nil {
		t.Fatal(err)
	}
	receiveRAG(t, ocr.started)
	status, err := s.ClearSources()
	if err != nil || status.Revision <= active.Revision || status.Indexing || status.JobID != "" || status.ChunkCount != 0 ||
		len(status.Config.Sources) != 0 || status.LastError != "" {
		t.Fatalf("clear: %+v %v", status, err)
	}
	assertNoDiskIndex(t, s.dir)
	var persisted Config
	if err := readJSON(filepath.Join(s.dir, "rag-settings.json"), &persisted); err != nil ||
		persisted.TopK != cfg.TopK || persisted.QueryMode != cfg.QueryMode || !persisted.Enabled {
		t.Fatalf("preferences: %+v %v", persisted, err)
	}
	receiveRAG(t, ocr.canceled)
	s.workers.Wait()
	if final := s.Status(); final.Revision != status.Revision || final.ChunkCount != 0 || final.LastError != "" {
		t.Fatalf("cancelled rebuild published: %+v", final)
	}
}

func TestExamKBClearPurgeErrorStillClearsMemory(t *testing.T) {
	s := fakeService(t, nil)
	path := writeFixture(t, t.TempDir(), "notes.txt", []byte("exam material"))
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	dir := s.dir
	s.dir = filepath.Join(dir, "\x00")
	defer func() { s.dir = dir }()
	status, err := s.ClearSources()
	if err == nil || !strings.Contains(err.Error(), "清理本地索引缓存失败") || status.ChunkCount != 0 || len(status.Config.Sources) != 0 {
		t.Fatalf("clear with disk error: %+v %v", status, err)
	}
}

func TestExamKBInFlightRetrievalDropsClearedOrRemovedHits(t *testing.T) {
	for _, clear := range []bool{true, false} {
		t.Run(fmt.Sprintf("clear=%t", clear), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"data":[{"index":0,"embedding":[1,0]}]}`)
			}))
			defer server.Close()
			entered := make(chan struct{}, 2)
			release := make(chan struct{})
			var releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			var calls atomic.Int32
			s := fakeService(t, func(string) (config.Config, bool) {
				if call := calls.Add(1); call == 2 || call == 3 {
					entered <- struct{}{}
					<-release
				}
				return config.Config{BaseURL: server.URL, APIKey: "fixture"}, true
			})
			defer unblock()
			s.ocr.(*fakeOCR).image = "unique removed exam material"
			cfg := DefaultConfig()
			cfg.Enabled, cfg.RetrievalMode, cfg.EmbeddingModel = true, RetrievalHybrid, "fixture"
			if _, err := s.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			path := writeFixture(t, t.TempDir(), "exam.txt", []byte("unique removed exam material"))
			if _, err := s.AddPaths([]string{path}); err != nil {
				t.Fatal(err)
			}
			if status := waitIndex(t, s); status.VectorCount != 1 {
				t.Fatalf("hybrid setup: %+v", status)
			}
			preview := make(chan []SearchResult, 1)
			solve := make(chan RetrievalOutcome, 1)
			go func() {
				hits, _ := s.SearchPreview(context.Background(), "unique removed exam material")
				preview <- hits
			}()
			go func() {
				solve <- s.RetrieveForScreenshots(context.Background(), []string{"shot"}, false, nil, "")
			}()
			receiveRAG(t, entered)
			receiveRAG(t, entered)
			var err error
			if clear {
				_, err = s.ClearSources()
			} else {
				// Leave another source registered so the revision check must validate against a pruned KB.
				if _, err = s.AddPaths([]string{filepath.Join(t.TempDir(), "missing.txt")}); err != nil {
					t.Fatal(err)
				}
				_, err = s.RemovePath(path)
			}
			if err != nil {
				t.Fatal(err)
			}
			unblock()
			if hits := receiveRAG(t, preview); len(hits) != 0 {
				t.Fatalf("stale preview: %+v", hits)
			}
			if out := receiveRAG(t, solve); out.Used || out.ContextBlock != "" || len(out.Hits) != 0 {
				t.Fatalf("stale solve context: %+v", out)
			}
		})
	}
}

type blockedPDFModel struct {
	fakeVLM
	started chan struct{}
}

func (v *blockedPDFModel) GenerateContent(ctx context.Context, _ string, _ []llm.Message) (llm.Message, error) {
	close(v.started)
	<-ctx.Done()
	return llm.NewAssistantMessage("obsolete transcription"), nil
}

func TestExamKBRemoveCancelsModelPDF(t *testing.T) {
	s := fakeService(t, nil)
	path := writeFixture(t, t.TempDir(), "scan.pdf", pdfFixture(t, "", false))
	if _, err := s.AddPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	waitIndex(t, s)
	model := &blockedPDFModel{started: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		_, err := s.ParsePDFWithModel(context.Background(), path, model, "test-model")
		done <- err
	}()
	receiveRAG(t, model.started)
	if _, err := s.RemovePath(path); err != nil {
		t.Fatal(err)
	}
	if err := receiveRAG(t, done); err != nil {
		t.Fatal(err)
	}
	if status := s.Status(); status.ChunkCount != 0 || status.LastError != "" || status.Indexing {
		t.Fatalf("obsolete model result: %+v", status)
	}
}

func TestExamKBCapacityAndChineseDiagnostics(t *testing.T) {
	if maxFiles != 2000 || maxChunks != 50000 || maxFileSize != 64<<20 || maxTextBytes != 32<<20 {
		t.Fatal("unexpected KB capacities")
	}
	root := t.TempDir()
	for i := 0; i <= maxFiles; i++ {
		writeFixture(t, root, fmt.Sprintf("%04d.txt", i), nil)
	}
	s := fakeService(t, nil)
	if _, err := s.AddPaths([]string{root}); err != nil {
		t.Fatal(err)
	}
	status := waitIndex(t, s)
	if status.DocCount != maxFiles || status.LastError != "已达到最大文件数上限（2000 份），其余文件已跳过" ||
		status.Documents[0].ErrorMsg != "文档无可提取文本" {
		t.Fatalf("file cap: %d %q", status.DocCount, status.LastError)
	}
	capped := snapshot{Chunks: make([]Chunk, maxChunks)}
	var doc DocumentRecord
	addChunks(&capped, &doc, "one more chunk")
	if doc.Status != "skipped" || doc.ErrorMsg != "已达到索引分块上限（50000 段）" {
		t.Fatalf("chunk cap: %+v", doc)
	}
	if _, err := parseText(DocumentRecord{Ext: ".txt"}, make([]byte, maxTextBytes+1)); err == nil ||
		err.Error() != "文档内容超过读取上限" {
		t.Fatalf("text limit: %v", err)
	}
}
