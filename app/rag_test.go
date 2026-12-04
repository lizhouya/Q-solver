package app

import (
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/rag"
	"Q-Solver/pkg/solution"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRAGWailsMethodsUseIsolatedService(t *testing.T) {
	dir := t.TempDir()
	service, err := rag.NewService(dir, nil, rag.Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	app := &App{ragService: service}
	t.Cleanup(app.closeRAG)
	if cfg := app.GetRAGConfig(); cfg.Enabled || cfg.TopK != 4 {
		t.Fatalf("defaults: %+v", cfg)
	}
	if _, err := app.SetRAGEnabled(true); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "local.md")
	if err := os.WriteFile(path, []byte("# Sorting\nMerge sort uses divide and conquer."), 0600); err != nil {
		t.Fatal(err)
	}
	status, err := app.AddRAGPaths([]string{path})
	if err != nil || !status.Indexing {
		t.Fatalf("add: %+v %v", status, err)
	}
	wait := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for app.GetRAGStatus().Indexing && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		if app.GetRAGStatus().Indexing {
			t.Fatal("index is still active")
		}
	}
	wait()
	hits, err := app.SearchRAGPreview("merge sort")
	if err != nil || len(hits) != 1 || hits[0].Chunk.SourcePath != path {
		t.Fatalf("preview: %+v %v", hits, err)
	}
	cfg := app.GetRAGConfig()
	cfg.Sources = nil
	cfg.TopK = 6
	saved, err := app.SaveRAGConfig(cfg)
	if err != nil || saved.Config.TopK != 6 || len(saved.Config.Sources) != 1 {
		t.Fatalf("save preferences: %+v %v", saved, err)
	}
	removed, err := app.RemoveRAGPath(path)
	if err != nil || removed.Revision <= saved.Revision || removed.Indexing || removed.ChunkCount != 0 {
		t.Fatalf("remove: %+v %v", removed, err)
	}
	hits, err = app.SearchRAGPreview("merge sort")
	if err != nil || len(hits) != 0 {
		t.Fatalf("removed preview: %+v %v", hits, err)
	}
	if cfg := app.GetRAGConfig(); len(cfg.Sources) != 0 {
		t.Fatalf("remove: %+v", cfg)
	}
	if _, err := app.ClearRAGSources(); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RebuildRAGIndex(); err != nil {
		t.Fatal(err)
	}
	wait()
	if status := app.GetRAGStatus(); status.Revision == 0 || status.ChunkCount != 0 || status.Indexing {
		t.Fatalf("status: %+v", status)
	}
	app.closeRAG()
	if _, err := app.SetRAGEnabled(false); !errors.Is(err, errRAGUnavailable) {
		t.Fatalf("after close: %v", err)
	}
}

func TestRAGRetrievalEventOnlyCarriesDesktopMetadata(t *testing.T) {
	data, err := json.Marshal(RAGRetrievalEvent{Epoch: 17, SessionID: "session", RecordID: "record",
		HitCount: 1, RetrievalOutcome: rag.RetrievalOutcome{Used: true, ContextBlock: "private knowledge base context"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"epoch":17`, `"sessionId":"session"`, `"recordId":"record"`, `"used":true`, `"hitCount":1`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing %s in %s", want, data)
		}
	}
	if strings.Contains(string(data), "private knowledge base context") {
		t.Fatal("event includes the prompt context")
	}
	for _, name := range []string{"rag-retrieval-result", "rag-status-updated", "rag-index-progress"} {
		if isSolutionOutputEvent(name) {
			t.Errorf("%s entered the Mobile protocol", name)
		}
	}
}

func TestRAGResolvesLegacyConnectionAtRuntime(t *testing.T) {
	manager := configuredSolveManager(t)
	a := &App{configManager: manager}
	cfg, ok := a.resolveRAGProfile(config.LegacyConnectionProfileID)
	if !ok || cfg.BaseURL != manager.Get().BaseURL || cfg.APIKey != manager.Get().APIKey {
		t.Fatal("legacy connection did not resolve")
	}
	if _, ok := a.resolveRAGProfile("missing-profile"); ok {
		t.Fatal("unknown profile resolved")
	}
}

func TestRAGSolveRetrievesBeforeCallingTheSolver(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"Merge sort divide conquer"}}]}`)
	}))
	defer server.Close()
	manager := configuredSolveManager(t)
	if err := manager.Patch(func(cfg *config.Config) {
		cfg.BaseURL = server.URL
		cfg.KeepContext = true
	}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	service, err := rag.NewService(dir, nil, rag.Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	provider := &modeCaptureProvider{}
	a := &App{configManager: manager, solver: solution.NewSolver(provider), ragService: service}
	t.Cleanup(a.closeRAG)
	path := filepath.Join(dir, "algorithms.md")
	if err := os.WriteFile(path, []byte("# Merge sort\nMerge sort uses divide and conquer."), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := rag.DefaultConfig()
	cfg.Enabled = true
	cfg.QueryMode = rag.QueryVLM
	if _, err := a.SaveRAGConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := a.AddRAGPaths([]string{path}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for a.GetRAGStatus().Indexing && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !service.ShouldRetrieve() {
		t.Fatal("RAG index did not become available")
	}
	run := solveRunRequest{screenshots: []string{"data:image/png;base64,c2NyZWVu"}, mode: SolveModeNormal,
		keepContext: true, normalDomainID: "general-assistant"}
	if !a.solveInternal(context.Background(), 1, run, 0, 0) || len(provider.messages) != 1 {
		t.Fatal("solve failed")
	}
	messages := provider.messages[0]
	parts := messages[len(messages)-1].Parts
	if len(parts) != 2 || !strings.Contains(parts[0].Text, "<KnowledgeBaseContext>") ||
		!strings.Contains(parts[0].Text, "Merge sort uses divide and conquer.") || parts[1].Type != llm.ContentImage {
		t.Fatalf("unexpected sent parts: %+v", parts)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if a.solveInternal(ctx, 2, run, 0, 0) || len(provider.messages) != 1 {
		t.Fatal("cancelled retrieval reached the solver")
	}
}
