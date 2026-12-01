package questionbank

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"Q-Solver/pkg/llm"
)

type concurrentMockProvider struct {
	delay       time.Duration
	inFlight    atomic.Int32
	maxInFlight atomic.Int32
	started     chan struct{}
	block       chan struct{}
}

func (p *concurrentMockProvider) GenerateContent(ctx context.Context, _ string, messages []llm.Message) (llm.Message, error) {
	cur := p.inFlight.Add(1)
	defer p.inFlight.Add(-1)
	for {
		prev := p.maxInFlight.Load()
		if cur <= prev || p.maxInFlight.CompareAndSwap(prev, cur) {
			break
		}
	}
	if p.started != nil {
		select {
		case p.started <- struct{}{}:
		default:
		}
	}
	if p.block != nil {
		select {
		case <-p.block:
		case <-ctx.Done():
			return llm.Message{}, ctx.Err()
		}
	}
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return llm.Message{}, ctx.Err()
		}
	}
	recordID := extractRecordIDFromMessages(messages)
	payload, _ := json.Marshal(map[string]any{
		"sourceRecordId": recordID,
		"metadataSuggestion": map[string]any{
			"company":    "示例公司",
			"issuer":     "",
			"type":       "行测",
			"reviewNote": "待核对",
		},
		"questions": []map[string]any{{
			"title":           "并发测试题",
			"stem":            "题干 " + recordID,
			"category":        "行测",
			"type":            "单选",
			"options":         []string{"A", "B"},
			"referenceAnswer": "A",
			"knowledgePoints": []string{"测试"},
			"keyPoints":       []string{"要点"},
			"imageIndexes":    []int{1},
			"reviewNote":      "待核对",
		}},
	})
	return llm.Message{Role: "assistant", Content: string(payload)}, nil
}

func (p *concurrentMockProvider) GenerateContentStream(ctx context.Context, messages []llm.Message, _ llm.StreamCallback) (llm.Message, error) {
	return p.GenerateContent(ctx, "", messages)
}

func (p *concurrentMockProvider) GetModels(_ context.Context) ([]string, error) {
	return []string{"mock-model"}, nil
}

func (p *concurrentMockProvider) TestChat(_ context.Context) error {
	return nil
}

func extractRecordIDFromMessages(messages []llm.Message) string {
	for _, msg := range messages {
		if msg.Role != llm.RoleUser {
			continue
		}
		texts := []string{msg.Content}
		for _, part := range msg.Parts {
			if part.Text != "" {
				texts = append(texts, part.Text)
			}
		}
		for _, text := range texts {
			for _, line := range strings.Split(text, "\n") {
				if strings.HasPrefix(line, "记录ID：") {
					return strings.TrimSpace(strings.TrimPrefix(line, "记录ID："))
				}
				if strings.HasPrefix(line, "记录ID: ") {
					return strings.TrimSpace(strings.TrimPrefix(line, "记录ID: "))
				}
			}
		}
	}
	return ""
}

func TestOrganizeSessionBoundedConcurrencyAndMonotonicProgress(t *testing.T) {
	s := bank(t)
	for i := 0; i < 6; i++ {
		add(t, s, Completed)
	}
	snap, _ := s.Snapshot()
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	provider := &concurrentMockProvider{delay: 25 * time.Millisecond}

	var mu sync.Mutex
	var progressSeq []int
	err := s.OrganizeSession(context.Background(), snap.ID, provider, "mock-model", func(p Progress) {
		mu.Lock()
		progressSeq = append(progressSeq, p.Done)
		mu.Unlock()
	})
	if err != nil {
		t.Fatalf("OrganizeSession failed: %v", err)
	}
	if max := provider.maxInFlight.Load(); max < 2 || max > 3 {
		t.Fatalf("expected bounded concurrency in [2, 3], got %d", max)
	}
	if len(progressSeq) != 7 || progressSeq[0] != 0 || progressSeq[6] != 6 {
		t.Fatalf("unexpected progress sequence: %v", progressSeq)
	}
	for i := 1; i < len(progressSeq); i++ {
		if progressSeq[i] < progressSeq[i-1] {
			t.Fatalf("progress not monotonic: %v", progressSeq)
		}
	}
	detail, err := s.SnapshotByID(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range detail.Records {
		if len(rec.Questions) != 1 || rec.OrganizeError != "" {
			t.Fatalf("record %s not organized cleanly: questions=%d err=%q", rec.ID, len(rec.Questions), rec.OrganizeError)
		}
	}
}

func TestOrganizeSessionCancellationPreservesPendingRecords(t *testing.T) {
	s := bank(t)
	for i := 0; i < 4; i++ {
		add(t, s, Completed)
	}
	snap, _ := s.Snapshot()
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	provider := &concurrentMockProvider{
		started: make(chan struct{}, 4),
		block:   make(chan struct{}),
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.OrganizeSession(ctx, snap.ID, provider, "mock-model", nil)
	}()

	<-provider.started
	cancel()
	err := <-errCh
	if err == nil {
		t.Fatal("expected cancellation error")
	}

	detail, err := s.SnapshotByID(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range detail.Records {
		if rec.OrganizeError != "" || rec.OrganizeFailure != nil {
			t.Fatalf("cancelled record %s should remain pending without failure: %q", rec.ID, rec.OrganizeError)
		}
	}
}

func TestRenameSessionAndDeleteArchivedSession(t *testing.T) {
	root := t.TempDir()
	s, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start("单位A", "综合"); err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	first, _ := s.Snapshot()

	if _, err := s.RenameSession(first.ID, "   "); err == nil {
		t.Fatal("expected error when renaming to empty name")
	}
	renamed, err := s.RenameSession(first.ID, "腾讯_研发一面笔试")
	if err != nil {
		t.Fatalf("RenameSession active failed: %v", err)
	}
	if renamed.Name != "腾讯_研发一面笔试" {
		t.Fatalf("unexpected renamed title: %q", renamed.Name)
	}

	// Active session cannot be deleted via DeleteArchivedSession.
	if err := s.DeleteArchivedSession(first.ID); err == nil {
		t.Fatal("expected DeleteArchivedSession to refuse active session")
	}

	// End first session, start a second session, and pause the second by continuing first.
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	second, _ := s.Snapshot()
	if _, err := s.ActivateHistoricalSession(first.ID); err != nil {
		t.Fatal(err)
	}
	// Now second is paused, first is active -> neither can be deleted.
	if err := s.DeleteArchivedSession(first.ID); err == nil {
		t.Fatal("expected DeleteArchivedSession to refuse active continued session")
	}
	if err := s.DeleteArchivedSession(second.ID); err == nil {
		t.Fatal("expected DeleteArchivedSession to refuse paused session")
	}

	// End active (first) so it becomes ended (archived) and can be renamed and deleted.
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	renamedArchived, err := s.RenameSession(first.ID, "腾讯_已归档重命名")
	if err != nil {
		t.Fatalf("RenameSession archived failed: %v", err)
	}
	if renamedArchived.Name != "腾讯_已归档重命名" {
		t.Fatalf("unexpected archived renamed title: %q", renamedArchived.Name)
	}

	// Reload store from disk to verify persistence before delete.
	reloaded, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := reloaded.SnapshotByID(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Name != "腾讯_已归档重命名" {
		t.Fatalf("renamed session did not persist across reload: %q", detail.Name)
	}

	if err := reloaded.DeleteArchivedSession(first.ID); err != nil {
		t.Fatalf("DeleteArchivedSession ended failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "sessions", first.ID)); !os.IsNotExist(err) {
		t.Fatalf("expected deleted session directory to be removed, stat err=%v", err)
	}
	list, err := reloaded.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range list {
		if item.ID == first.ID {
			t.Fatalf("deleted session %s still in list", first.ID)
		}
	}
}

func TestNormalizedExportNamePrefersSessionName(t *testing.T) {
	session := &Session{Name: "腾讯_后端秋招笔试", Company: "单位A"}
	if got := normalizedExportName("", session); got != "腾讯_后端秋招笔试" {
		t.Fatalf("expected session.Name fallback, got %q", got)
	}
	if got := normalizedExportName("手工覆盖.md", session); got != "手工覆盖" {
		t.Fatalf("expected explicit export name without .md suffix, got %q", got)
	}
}

func TestNextSegmentMetaAppliedLazilyAndClearedOnce(t *testing.T) {
	s := bank(t)
	add(t, s, Completed)
	if _, err := s.SealCurrentForNext(); err != nil {
		t.Fatal(err)
	}
	if err := s.SetNextSegmentMeta(NextSegmentMeta{
		Name:    "华为销服英语.md",
		Company: "华为",
		Type:    "英语",
	}); err != nil {
		t.Fatal(err)
	}
	if got := s.NextSegmentMeta(); got.Name != "华为销服英语" || got.Company != "华为" || got.Type != "英语" {
		t.Fatalf("unexpected pending next meta: %+v", got)
	}

	// First record in next segment consumes nextMeta.
	add(t, s, Completed)
	nextSnap, _ := s.Snapshot()
	if nextSnap.Name != "华为销服英语" || !nextSnap.NameCustomized || nextSnap.Company != "华为" || nextSnap.Type != "英语" {
		t.Fatalf("next segment did not inherit preset meta: %+v", nextSnap)
	}
	if !s.NextSegmentMeta().IsEmpty() {
		t.Fatalf("expected nextMeta to be cleared after consumption, got %+v", s.NextSegmentMeta())
	}

	// Third segment should not inherit the cleared meta.
	if _, err := s.SealCurrentForNext(); err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	thirdSnap, _ := s.Snapshot()
	if thirdSnap.Name != "" || thirdSnap.NameCustomized {
		t.Fatalf("third segment unexpectedly inherited old meta: %+v", thirdSnap)
	}
}

func TestDeleteRecordRemovesSingleRoundAndScreenshots(t *testing.T) {
	root := t.TempDir()
	s, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start("华为", "英语"); err != nil {
		t.Fatal(err)
	}
	rec1 := add(t, s, Completed)
	rec2 := add(t, s, Completed)
	rec3 := add(t, s, Completed)
	snap, _ := s.Snapshot()
	rec1Images := append([]string(nil), snap.Records[0].Images...)
	rec2Images := append([]string(nil), snap.Records[1].Images...)

	// Delete only the first (test) round.
	info, err := s.DeleteRecord(snap.ID, rec1)
	if err != nil {
		t.Fatalf("DeleteRecord failed: %v", err)
	}
	if info.Count != 2 {
		t.Fatalf("expected 2 remaining records, got %d", info.Count)
	}

	// Verify persistence across reload, remaining records untouched, and rec1 screenshots cleaned up.
	reloaded, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := reloaded.SnapshotByID(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Records) != 2 || detail.Records[0].ID != rec2 || detail.Records[1].ID != rec3 {
		t.Fatalf("unexpected remaining records: %+v", detail.Records)
	}
	sessionDir := filepath.Join(root, "_记录", snap.ID)
	for _, img := range rec1Images {
		if _, err := os.Stat(filepath.Join(sessionDir, img)); !os.IsNotExist(err) {
			t.Fatalf("expected deleted record image %s to be removed, stat err=%v", img, err)
		}
	}
	for _, img := range rec2Images {
		if _, err := os.Stat(filepath.Join(sessionDir, img)); err != nil {
			t.Fatalf("expected kept record image %s to remain, stat err=%v", img, err)
		}
	}

	// Deleting non-existent record must fail.
	if _, err := reloaded.DeleteRecord(snap.ID, rec1); err == nil {
		t.Fatal("expected error when deleting already-removed record")
	}
}

func TestUpdateSessionInfoAllStatesAndRejectDiscarded(t *testing.T) {
	root := t.TempDir()
	s, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start("旧单位", "综合"); err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	snap, _ := s.Snapshot()

	// Empty name rejected.
	if _, err := s.UpdateSessionInfo(snap.ID, NextSegmentMeta{Name: "   ", Company: "华为"}); err == nil {
		t.Fatal("expected error when name is empty")
	}

	// Update active current session metadata (name + company + issuer + type).
	updated, err := s.UpdateSessionInfo(snap.ID, NextSegmentMeta{
		Name:    "华为销服_综合.md",
		Company: "华为",
		Issuer:  "北森",
		Type:    "综合测评",
	})
	if err != nil {
		t.Fatalf("UpdateSessionInfo active failed: %v", err)
	}
	if updated.Name != "华为销服_综合" || updated.Company != "华为" || updated.Issuer != "北森" || updated.Type != "综合测评" || !updated.NameCustomized {
		t.Fatalf("unexpected updated session info: %+v", updated)
	}

	// Verify persistence across reload.
	reloaded, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := reloaded.SnapshotByID(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "华为销服_综合" || persisted.Company != "华为" || persisted.Issuer != "北森" || persisted.Type != "综合测评" {
		t.Fatalf("updated info not persisted: %+v", persisted)
	}

	// Seal & export, then update metadata again on exported session (empty type falls back to "综合").
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ExportSession(snap.ID, ExportOptions{Name: "华为销服_综合", RawOnly: true}); err != nil {
		t.Fatal(err)
	}
	exportedUpdated, err := s.UpdateSessionInfo(snap.ID, NextSegmentMeta{
		Name:    "华为销服_英语",
		Company: "华为终端",
		Issuer:  "",
		Type:    "",
	})
	if err != nil {
		t.Fatalf("UpdateSessionInfo exported failed: %v", err)
	}
	if exportedUpdated.Name != "华为销服_英语" || exportedUpdated.Company != "华为终端" || exportedUpdated.Issuer != "" || exportedUpdated.Type != "综合" {
		t.Fatalf("unexpected exported updated info: %+v", exportedUpdated)
	}

	// Discarded session must reject UpdateSessionInfo.
	add(t, s, Completed)
	discardedSnap, _ := s.Snapshot()
	if err := s.DiscardCurrent(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateSessionInfo(discardedSnap.ID, NextSegmentMeta{Name: "不允许"}); err == nil || !strings.Contains(err.Error(), "永久只读") {
		t.Fatalf("expected discarded session update to be rejected, got: %v", err)
	}
}

func TestNormalizeOrphanActiveSessionsAndSealNonCurrent(t *testing.T) {
	root := t.TempDir()
	s, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	orphan, _ := s.Snapshot()
	if _, err := s.SealCurrent(); err != nil {
		t.Fatal(err)
	}
	add(t, s, Completed)
	latest, _ := s.Snapshot()

	// Manually simulate legacy orphan Active session on disk (like "华为销服_英语" stuck in active).
	orphanDisk, base, err := s.readSession(orphan.ID)
	if err != nil {
		t.Fatal(err)
	}
	orphanDisk.State = Active
	if err := s.saveSessionLocked(orphanDisk, base, nil); err != nil {
		t.Fatal(err)
	}

	// Non-current Active/Paused session can be sealed directly without changing s.current.
	sealedID, err := s.SealSession(orphan.ID)
	if err != nil || sealedID != orphan.ID {
		t.Fatalf("SealSession on non-current orphan active failed: id=%s err=%v", sealedID, err)
	}
	afterSealOrphan, _ := s.SnapshotByID(orphan.ID)
	curAfterSeal, _ := s.Snapshot()
	if afterSealOrphan.State != Ended || curAfterSeal.ID != latest.ID || curAfterSeal.State != Active {
		t.Fatalf("SealSession mutated unexpected state: orphan=%+v current=%+v", afterSealOrphan, curAfterSeal)
	}

	// Put orphan back to Active with a leftover Running record, reopen latest and normalize.
	orphanDisk.State = Active
	orphanDisk.Records[0].Status = Running
	if err := s.saveSessionLocked(orphanDisk, base, nil); err != nil {
		t.Fatal(err)
	}
	restarted, err := NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := restarted.Open(latest.ID); err != nil {
		t.Fatal(err)
	}
	if err := restarted.NormalizeOrphanActiveSessions(); err != nil {
		t.Fatalf("NormalizeOrphanActiveSessions failed: %v", err)
	}
	normalized, err := restarted.SnapshotByID(orphan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if normalized.State != Paused || normalized.Records[0].Status != Interrupted {
		t.Fatalf("orphan active session not normalized: %+v", normalized)
	}
}
