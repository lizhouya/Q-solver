package llm

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm/protocol"
)

type stubRouteProvider struct {
	streamFn func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error)
	genFn    func(ctx context.Context, model string, messages []Message) (Message, error)
	calls    atomic.Int32
}

func (s *stubRouteProvider) GenerateContentStream(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
	s.calls.Add(1)
	if s.streamFn != nil {
		return s.streamFn(ctx, messages, onChunk)
	}
	return Message{}, nil
}

func (s *stubRouteProvider) GenerateContent(ctx context.Context, model string, messages []Message) (Message, error) {
	s.calls.Add(1)
	if s.genFn != nil {
		return s.genFn(ctx, model, messages)
	}
	return Message{}, nil
}

func (s *stubRouteProvider) GetModels(ctx context.Context) ([]string, error) { return []string{"m"}, nil }
func (s *stubRouteProvider) TestChat(ctx context.Context) error              { return nil }

func makeCandidate(lane RouteLane, id, name, model string, p Provider) RouteCandidate {
	return RouteCandidate{Lane: lane, ProfileID: id, ProfileName: name, Model: model, Provider: p}
}

func TestRouterFallbackOn429And401(t *testing.T) {
	primary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			return Message{}, NewProviderError(ErrorRateLimited, StageSendRequest, protocol.OpenAIChat, errors.New("429"))
		},
	}
	secondary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			return Message{}, NewProviderError(ErrorAuthentication, StageSendRequest, protocol.OpenAIChat, errors.New("401"))
		},
	}
	fallback := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			onChunk(StreamChunk{Type: ChunkThinking, Content: "思考中"})
			onChunk(StreamChunk{Type: ChunkContent, Content: "最终答案：B"})
			return Message{Role: RoleAssistant, Thinking: "思考中", Content: "最终答案：B"}, nil
		},
	}

	var decisions []RouteDecision
	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	fb := makeCandidate(RouteLaneFallback, "p3", "备用模型", "m3", fallback)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, &fb,
		RouterOptions{
			Strategy:     config.RoutingStrategyFallback,
			OnRouteEvent: func(d RouteDecision) { decisions = append(decisions, d) },
		},
	)

	var chunks []StreamChunk
	msg, err := router.GenerateContentStream(context.Background(), []Message{NewUserMessage("q")}, func(c StreamChunk) {
		chunks = append(chunks, c)
	})
	if err != nil {
		t.Fatalf("expected fallback success, got err: %v", err)
	}
	if msg.Content != "最终答案：B" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
	if len(chunks) != 2 || chunks[0].Type != ChunkThinking || chunks[1].Content != "最终答案：B" {
		t.Fatalf("unexpected flushed chunks: %+v", chunks)
	}
	if len(decisions) != 1 || decisions[0].Winner != RouteLaneFallback || !decisions[0].FallbackUsed {
		t.Fatalf("unexpected route decision: %+v", decisions)
	}
}

func TestRouterFallbackOnFirstTokenTimeout(t *testing.T) {
	primary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			<-ctx.Done()
			return Message{}, ctx.Err()
		},
	}
	secondary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			onChunk(StreamChunk{Type: ChunkContent, Content: "辅模型快速回答"})
			return Message{Role: RoleAssistant, Content: "辅模型快速回答"}, nil
		},
	}

	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, nil,
		RouterOptions{
			Strategy:          config.RoutingStrategyFallback,
			FirstTokenTimeout: 40 * time.Millisecond,
		},
	)

	msg, err := router.GenerateContentStream(context.Background(), []Message{NewUserMessage("q")}, nil)
	if err != nil {
		t.Fatalf("expected timeout fallback success, got %v", err)
	}
	if msg.Content != "辅模型快速回答" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
}

func TestRouterRaceSecondaryWinsAndCancelsPrimary(t *testing.T) {
	var primaryCancelled atomic.Bool
	primary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			onChunk(StreamChunk{Type: ChunkThinking, Content: "主路慢思考"})
			select {
			case <-ctx.Done():
				primaryCancelled.Store(true)
				return Message{}, ctx.Err()
			case <-time.After(300 * time.Millisecond):
				onChunk(StreamChunk{Type: ChunkContent, Content: "主路迟到答案"})
				return Message{Role: RoleAssistant, Content: "主路迟到答案"}, nil
			}
		},
	}
	secondary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			time.Sleep(20 * time.Millisecond)
			onChunk(StreamChunk{Type: ChunkContent, Content: "辅路"})
			onChunk(StreamChunk{Type: ChunkContent, Content: "率先完成"})
			return Message{Role: RoleAssistant, Content: "辅路率先完成"}, nil
		},
	}

	var mu sync.Mutex
	var gotChunks []string
	var decision RouteDecision
	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, nil,
		RouterOptions{
			Strategy: config.RoutingStrategyRace,
			OnRouteEvent: func(d RouteDecision) {
				mu.Lock()
				decision = d
				mu.Unlock()
			},
		},
	)

	msg, err := router.GenerateContentStream(context.Background(), []Message{NewUserMessage("q")}, func(c StreamChunk) {
		mu.Lock()
		gotChunks = append(gotChunks, string(c.Type)+":"+c.Content)
		mu.Unlock()
	})
	if err != nil {
		t.Fatalf("race failed: %v", err)
	}
	if msg.Content != "辅路率先完成" {
		t.Fatalf("expected secondary winner, got %q", msg.Content)
	}
	if !primaryCancelled.Load() {
		t.Fatal("expected primary lane context to be cancelled after secondary won")
	}
	if strings.Join(gotChunks, "|") != "content:辅路|content:率先完成" {
		t.Fatalf("winner chunks contaminated by loser: %+v", gotChunks)
	}
	if decision.Winner != RouteLaneSecondary || decision.Strategy != config.RoutingStrategyRace {
		t.Fatalf("unexpected decision: %+v", decision)
	}
}

func TestRouterHedgedSkipsSecondaryWhenPrimaryFast(t *testing.T) {
	primary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			onChunk(StreamChunk{Type: ChunkContent, Content: "主路秒回"})
			return Message{Role: RoleAssistant, Content: "主路秒回"}, nil
		},
	}
	secondary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			return Message{Role: RoleAssistant, Content: "不应被调用"}, nil
		},
	}
	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, nil,
		RouterOptions{
			Strategy:   config.RoutingStrategyHedged,
			HedgeDelay: 120 * time.Millisecond,
		},
	)

	msg, err := router.GenerateContentStream(context.Background(), []Message{NewUserMessage("q")}, nil)
	if err != nil {
		t.Fatalf("hedged fast failed: %v", err)
	}
	if msg.Content != "主路秒回" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
	if secondary.calls.Load() != 0 {
		t.Fatalf("expected secondary not called when primary is fast, got %d calls", secondary.calls.Load())
	}
}

func TestRouterHedgedLaunchesSecondaryOnDelayOrEarlyErrorAndFallsBack(t *testing.T) {
	primary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			return Message{}, NewProviderError(ErrorRateLimited, StageSendRequest, protocol.OpenAIChat, errors.New("429"))
		},
	}
	secondary := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			return Message{}, NewProviderError(ErrorProviderUnavailable, StageSendRequest, protocol.OpenAIChat, errors.New("503"))
		},
	}
	fallback := &stubRouteProvider{
		streamFn: func(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			onChunk(StreamChunk{Type: ChunkContent, Content: "备用兜底成功"})
			return Message{Role: RoleAssistant, Content: "备用兜底成功"}, nil
		},
	}
	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	fb := makeCandidate(RouteLaneFallback, "p3", "备用模型", "m3", fallback)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, &fb,
		RouterOptions{
			Strategy:   config.RoutingStrategyHedged,
			HedgeDelay: 2 * time.Second, // 若未在早错时立刻拉起，单测会明显变慢
		},
	)

	start := time.Now()
	msg, err := router.GenerateContentStream(context.Background(), []Message{NewUserMessage("q")}, nil)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("expected hedged fallback success, got %v", err)
	}
	if msg.Content != "备用兜底成功" {
		t.Fatalf("unexpected content: %q", msg.Content)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("expected early primary error to trigger secondary immediately, took %v", elapsed)
	}
}

func TestRouterNeverFallsBackOnUserCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	primary := &stubRouteProvider{
		streamFn: func(c context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
			cancel()
			<-c.Done()
			return Message{}, c.Err()
		},
	}
	secondary := &stubRouteProvider{}
	fallback := &stubRouteProvider{}

	sec := makeCandidate(RouteLaneSecondary, "p2", "辅模型", "m2", secondary)
	fb := makeCandidate(RouteLaneFallback, "p3", "备用模型", "m3", fallback)
	router := NewRouterProvider(
		makeCandidate(RouteLanePrimary, "p1", "主模型", "m1", primary),
		&sec, &fb,
		RouterOptions{Strategy: config.RoutingStrategyFallback},
	)

	_, err := router.GenerateContentStream(ctx, []Message{NewUserMessage("q")}, nil)
	if err == nil {
		t.Fatal("expected cancel error")
	}
	if secondary.calls.Load() != 0 || fallback.calls.Load() != 0 {
		t.Fatalf("user cancellation must never fallback (secondary=%d fallback=%d)", secondary.calls.Load(), fallback.calls.Load())
	}
}

func TestRouterNonStreamingFallbackAndDeduplication(t *testing.T) {
	cfg := config.NewDefaultConfig()
	p1, _ := config.UpsertConnectionProfile(&cfg, config.ConnectionProfile{
		Name: "P1", BaseURL: "https://api1.example.com/v1", APIProtocol: "openai_chat", Model: "m1",
	})
	config.ApplyProfileToActiveConnection(&cfg, p1)
	p2, _ := config.UpsertConnectionProfile(&cfg, config.ConnectionProfile{
		Name: "P2", BaseURL: "https://api2.example.com/v1", APIProtocol: "openai_chat", Model: "m2",
	})
	cfg.RoutingStrategy = config.RoutingStrategyRace
	cfg.SecondaryConnectionProfileID = p1.ID // 与主连接重复且未改模型，应自动去重
	cfg.FallbackConnectionProfileID = p2.ID

	provider, err := NewRoutedProvider(cfg, nil)
	if err != nil {
		t.Fatalf("NewRoutedProvider failed: %v", err)
	}
	rp, ok := provider.(*RouterProvider)
	if !ok {
		t.Fatalf("expected *RouterProvider, got %T", provider)
	}
	if rp.secondary != nil {
		t.Fatalf("duplicate secondary profile+model should be deduplicated, got %+v", rp.secondary)
	}
	if rp.fallback == nil || rp.fallback.ProfileID != p2.ID {
		t.Fatalf("expected fallback profile %q, got %+v", p2.ID, rp.fallback)
	}

	// 同一 API 接口配不同模型时不应被去重，支持同接口不同模型双路竞速。
	cfg.SecondaryModel = "m1-fast"
	provider2, err := NewRoutedProvider(cfg, nil)
	if err != nil {
		t.Fatalf("NewRoutedProvider same-profile diff-model failed: %v", err)
	}
	rp2, ok := provider2.(*RouterProvider)
	if !ok || rp2.secondary == nil || rp2.secondary.Model != "m1-fast" {
		t.Fatalf("expected same-profile secondary with model m1-fast, got %+v", rp2.secondary)
	}

	// 验证非流式 GenerateContent 自动回退
	primary := &stubRouteProvider{
		genFn: func(ctx context.Context, model string, messages []Message) (Message, error) {
			return Message{}, NewProviderError(ErrorRateLimited, StageSendRequest, protocol.OpenAIChat, nil)
		},
	}
	fb := &stubRouteProvider{
		genFn: func(ctx context.Context, model string, messages []Message) (Message, error) {
			return Message{Role: RoleAssistant, Content: "ok"}, nil
		},
	}
	fbCand := makeCandidate(RouteLaneFallback, "p2", "P2", "m2", fb)
	r := NewRouterProvider(makeCandidate(RouteLanePrimary, "p1", "P1", "m1", primary), nil, &fbCand, RouterOptions{Strategy: config.RoutingStrategyFallback})
	msg, err := r.GenerateContent(context.Background(), "", []Message{NewUserMessage("hi")})
	if err != nil || msg.Content != "ok" {
		t.Fatalf("expected non-stream fallback ok, got msg=%+v err=%v", msg, err)
	}
}
