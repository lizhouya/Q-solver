package app

import (
	"os"
	"path/filepath"
	"testing"

	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/questionbank"
)

func TestQuestionBankKeylessLocalProviderAllowed(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)

	a, _, _ := archiveApp(t)
	a.configManager = config.NewConfigManager()
	if err := a.configManager.Patch(func(cfg *config.Config) {
		cfg.ActiveConnectionProfileID = ""
		cfg.ConnectionProfiles = nil
		cfg.BaseURL = "http://127.0.0.1:11434/v1"
		cfg.APIKey = ""
		cfg.Model = "qwen2.5-vl:7b"
	}); err != nil {
		t.Fatal(err)
	}
	cfg, err := a.questionBankExportConfigForLocked(true)
	if err != nil {
		t.Fatalf("expected keyless local config to be accepted, got err: %v", err)
	}
	if cfg.Model != "qwen2.5-vl:7b" || cfg.BaseURL != "http://127.0.0.1:11434/v1" {
		t.Fatalf("unexpected resolved config: %+v", cfg)
	}

	// Missing Model should still fail.
	if err := a.configManager.Patch(func(cfg *config.Config) {
		cfg.BaseURL = "http://127.0.0.1:11434/v1"
		cfg.APIKey = ""
		cfg.Model = ""
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.questionBankExportConfigForLocked(true); err == nil {
		t.Fatal("expected error when model is empty")
	}

	// Missing BaseURL should still fail.
	if err := a.configManager.Patch(func(cfg *config.Config) {
		cfg.BaseURL = ""
		cfg.APIKey = ""
		cfg.Model = "qwen2.5-vl:7b"
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.questionBankExportConfigForLocked(true); err == nil {
		t.Fatal("expected error when BaseURL is empty")
	}
}

func TestOrganizeModelForRoutedProvider(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)

	const p1 = "11111111111111111111111111111111"
	const p2 = "22222222222222222222222222222222"
	cfg := config.NewConfigManager().Get()
	cfg.BaseURL = "http://127.0.0.1:11434/v1"
	cfg.APIProtocol = "openai_chat"
	cfg.Model = "primary-model"
	cfg.RoutingStrategy = config.RoutingStrategyFallback
	cfg.ActiveConnectionProfileID = p1
	cfg.FallbackConnectionProfileID = p2
	cfg.FallbackModel = "fallback-model"
	cfg.ConnectionProfiles = []config.ConnectionProfile{
		{ID: p1, Name: "Primary", APIProtocol: "openai_chat", BaseURL: "http://127.0.0.1:11434/v1", Model: "primary-model"},
		{ID: p2, Name: "Fallback", APIProtocol: "openai_chat", BaseURL: "http://127.0.0.1:11435/v1", Model: "fallback-model"},
	}
	if _, err := cfg.NormalizedConnectionSettings(); err != nil {
		t.Fatalf("NormalizedConnectionSettings failed: %v", err)
	}
	routed, err := llm.NewRoutedProvider(cfg, nil)
	if err != nil {
		t.Fatalf("NewRoutedProvider failed: %v", err)
	}
	if got := organizeModelForProvider(routed, cfg.Model); got != "" {
		t.Fatalf("expected empty model override for RouterProvider so each route uses its own model, got %q", got)
	}

	direct := llm.NewOpenAIAdapter(cfg)
	if got := organizeModelForProvider(direct, cfg.Model); got != "primary-model" {
		t.Fatalf("expected fallback model for non-routed provider, got %q", got)
	}
}

func TestRenameAndDeleteQuestionBankSessionApp(t *testing.T) {
	a, store, img := archiveApp(t)
	id, err := store.Begin([]string{img}, "test-model", "gen-solver")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Finish(id, "answer", questionbank.Completed); err != nil {
		t.Fatal(err)
	}
	snap, _ := store.Snapshot()

	info, err := a.RenameQuestionBankSession(snap.ID, "字节_后端笔试")
	if err != nil {
		t.Fatalf("RenameQuestionBankSession failed: %v", err)
	}
	if info.Name != "字节_后端笔试" {
		t.Fatalf("unexpected name: %q", info.Name)
	}

	// Unconfirmed delete must be rejected.
	if err := a.DeleteQuestionBankSession(snap.ID, false); err == nil {
		t.Fatal("expected DeleteQuestionBankSession(confirmed=false) to fail")
	}

	// Active session delete must be rejected even when confirmed=true.
	if err := a.DeleteQuestionBankSession(snap.ID, true); err == nil {
		t.Fatal("expected DeleteQuestionBankSession on active session to fail")
	}

	// Split session to end it, then delete succeeds.
	if err := a.SplitQuestionBankSegment(); err != nil {
		t.Fatal(err)
	}
	if err := a.DeleteQuestionBankSession(snap.ID, true); err != nil {
		t.Fatalf("DeleteQuestionBankSession on ended session failed: %v", err)
	}
}

func TestOpenQuestionBankExportDirectoryValidation(t *testing.T) {
	a, _, _ := archiveApp(t)
	if err := a.OpenQuestionBankExportDirectory(""); err == nil {
		t.Fatal("expected error for empty directory")
	}
	if err := a.OpenQuestionBankExportDirectory(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("expected error for missing directory")
	}
	filePath := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(filePath, []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenQuestionBankExportDirectory(filePath); err == nil {
		t.Fatal("expected error for file path instead of directory")
	}
}

func TestStartNextExamWithMetaReusedInExportDraft(t *testing.T) {
	a, store, img, _ := nextExamApp(t)

	res, err := a.StartNextExamWithMeta(true, questionbank.NextSegmentMeta{
		Name:    "华为销服英语",
		Company: "华为",
		Type:    "英语口语",
	})
	if err != nil {
		t.Fatalf("StartNextExamWithMeta failed: %v", err)
	}
	if !res.Sealed {
		t.Fatalf("expected previous session to be sealed: %+v", res)
	}
	status := a.GetQuestionBankStatus()
	if status.NextSegment == nil || status.NextSegment.Name != "华为销服英语" {
		t.Fatalf("expected NextSegment preset in status, got %+v", status.NextSegment)
	}

	// Next captured record lazily creates the named segment, which export draft reuses directly.
	nextRecID, err := store.Begin([]string{img}, "test-model", "gen-solver")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Finish(nextRecID, "second answer", questionbank.Completed); err != nil {
		t.Fatal(err)
	}
	draft, err := a.GetQuestionBankExportDraft("")
	if err != nil {
		t.Fatalf("GetQuestionBankExportDraft failed: %v", err)
	}
	if draft.Name != "华为销服英语" || !draft.NameCustomized || draft.Company != "华为" || draft.Type != "英语口语" {
		t.Fatalf("export draft did not reuse next exam naming meta: %+v", draft)
	}
}

func TestDeleteQuestionBankRecordApp(t *testing.T) {
	a, store, img, rec1 := nextExamApp(t)
	rec2, err := store.Begin([]string{img}, "test-model", "gen-solver")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Finish(rec2, "second answer", questionbank.Completed); err != nil {
		t.Fatal(err)
	}
	snap, _ := store.Snapshot()

	// Unconfirmed must be rejected.
	if _, err := a.DeleteQuestionBankRecord(snap.ID, rec1, false); err == nil {
		t.Fatal("expected DeleteQuestionBankRecord(confirmed=false) to fail")
	}

	// Confirmed delete removes only rec1 and preserves rec2.
	info, err := a.DeleteQuestionBankRecord(snap.ID, rec1, true)
	if err != nil {
		t.Fatalf("DeleteQuestionBankRecord failed: %v", err)
	}
	if info.Count != 1 {
		t.Fatalf("expected 1 remaining record, got %d", info.Count)
	}
	after, _ := store.Snapshot()
	if len(after.Records) != 1 || after.Records[0].ID != rec2 {
		t.Fatalf("expected only rec2 to remain, got %+v", after.Records)
	}
}
