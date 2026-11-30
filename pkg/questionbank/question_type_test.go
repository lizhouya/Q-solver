package questionbank

import (
	"testing"

	"Q-Solver/pkg/answersummary"
)

func TestStoreQuestionTypeContextPersistsSupersedesAndIsolatesSegments(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	img := shot(t, false)
	emptySnap := &ConversationSnapshot{Version: 1, Quality: ConversationQualityPersisted}

	// Segment A, Round 1: question-type instruction screenshot.
	r1, err := store.BeginWithContext([]string{img}, "m", "gen-solver", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.FinishWithConversationResult(
		r1,
		"> **当前分段题型**：英语口语问答\n> **作答要求**：四六级左右自然表达，双语分段输出。\n\n已记住当前题型。",
		nil, Completed, emptySnap,
	); err != nil {
		t.Fatal(err)
	}

	// Segment A, Round 2: concrete question without repeating the type.
	r2, err := store.BeginWithContext([]string{img}, "m", "gen-solver", false)
	if err != nil {
		t.Fatal(err)
	}
	gotR2 := store.CurrentQuestionTypeContext(r2)
	if gotR2.TypeName != "英语口语问答" || gotR2.Guidance != "四六级左右自然表达，双语分段输出。" {
		t.Fatalf("第 2 轮应继承第 1 轮题型，实际 %+v", gotR2)
	}
	if err = store.FinishWithConversationResult(r2, "**EN:** I prefer silence.\n**ZH:** 我更喜欢安静。", nil, Completed, emptySnap); err != nil {
		t.Fatal(err)
	}

	// Segment A, Round 3: still inherits Round 1 before a new type appears.
	r3, err := store.BeginWithContext([]string{img}, "m", "gen-solver", false)
	if err != nil {
		t.Fatal(err)
	}
	if gotR3 := store.CurrentQuestionTypeContext(r3); gotR3.TypeName != "英语口语问答" {
		t.Fatalf("第 3 轮应持续继承英语口语问答，实际 %+v", gotR3)
	}
	// Round 3 switches to a new question type.
	if err = store.FinishWithConversationResult(
		r3,
		"> **当前分段题型**：不定项选择题\n> **作答要求**：逐项核对多选可能。\n\n已切换题型。",
		nil, Completed, emptySnap,
	); err != nil {
		t.Fatal(err)
	}

	// Segment A, Round 4: superseded by Round 3's new question type.
	r4, err := store.BeginWithContext([]string{img}, "m", "gen-solver", false)
	if err != nil {
		t.Fatal(err)
	}
	if gotR4 := store.CurrentQuestionTypeContext(r4); gotR4.TypeName != "不定项选择题" {
		t.Fatalf("第 4 轮应切换为最新题型不定项选择题，实际 %+v", gotR4)
	}
	// Failed Round 4 must not pollute context; restarting Round 4 still sees Round 3.
	if err = store.Finish(r4, "", Failed); err != nil {
		t.Fatal(err)
	}
	if err = store.RestartRecord(r4, "m", "gen-solver", false); err != nil {
		t.Fatal(err)
	}
	if gotRetry := store.CurrentQuestionTypeContext(r4); gotRetry.TypeName != "不定项选择题" {
		t.Fatalf("重试第 4 轮应继续看到第 3 轮题型，实际 %+v", gotRetry)
	}
	if err = store.FinishWithConversationResult(r4, "选项 A", []answersummary.Item{{Label: "1", Kind: answersummary.KindMultipleChoice, Value: "A", Status: answersummary.StatusReady}}, Completed, emptySnap); err != nil {
		t.Fatal(err)
	}

	segA, _ := store.Snapshot()
	if segA == nil {
		t.Fatal("Segment A 不应为空")
	}

	// Seal Segment A -> Segment B starts with empty question-type context.
	if _, err = store.SealCurrentForNext(); err != nil {
		t.Fatal(err)
	}
	rB1, err := store.BeginWithContext([]string{img}, "m", "gen-solver", false)
	if err != nil {
		t.Fatal(err)
	}
	if gotB1 := store.CurrentQuestionTypeContext(rB1); !gotB1.IsEmpty() {
		t.Fatalf("新分段 B 不得继承分段 A 的题型，实际 %+v", gotB1)
	}
	if err = store.FinishWithConversationResult(
		rB1,
		"> **当前分段题型**：行测资料分析\n> **作答要求**：优先估算速算。\n\n已确认。",
		nil, Completed, emptySnap,
	); err != nil {
		t.Fatal(err)
	}

	// Reactivate Segment A -> restores Segment A's own question type ("不定项选择题"), not Segment B's.
	if _, err = store.ActivateHistoricalSession(segA.ID); err != nil {
		t.Fatal(err)
	}
	if gotBackA := store.CurrentQuestionTypeContext(""); gotBackA.TypeName != "不定项选择题" {
		t.Fatalf("续接回分段 A 应恢复分段 A 自己的题型，实际 %+v", gotBackA)
	}
}
