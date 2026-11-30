package llm

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"Q-Solver/pkg/config"
	"Q-Solver/pkg/logger"
)

// RouteLane 标识模型路由通道角色。
type RouteLane string

const (
	RouteLanePrimary   RouteLane = "primary"
	RouteLaneSecondary RouteLane = "secondary"
	RouteLaneFallback  RouteLane = "fallback"
)

// RouteCandidate 表示一个可执行的模型通道。
type RouteCandidate struct {
	Lane        RouteLane
	ProfileID   string
	ProfileName string
	Model       string
	Provider    Provider
}

// RouteDecision 描述一次解题请求的最终路由胜出结果（仅含脱敏元数据）。
type RouteDecision struct {
	Strategy     string      `json:"strategy"`
	Winner       RouteLane   `json:"winner"`
	ProfileID    string      `json:"profileId,omitempty"`
	ProfileName  string      `json:"profileName,omitempty"`
	Model        string      `json:"model,omitempty"`
	FallbackUsed bool        `json:"fallbackUsed"`
	FailedLanes  []RouteLane `json:"failedLanes,omitempty"`
}

// RouterOptions 控制多模型路由行为。
type RouterOptions struct {
	Strategy          string
	HedgeDelay        time.Duration
	FirstTokenTimeout time.Duration
	OnRouteEvent      func(RouteDecision)
}

// RouterProvider 是原生 Go 多模型路由器，支持主/辅双路与备用兜底编排。
type RouterProvider struct {
	primary           RouteCandidate
	secondary         *RouteCandidate
	fallback          *RouteCandidate
	strategy          string
	hedgeDelay        time.Duration
	firstTokenTimeout time.Duration
	onRouteEvent      func(RouteDecision)
}

// NewRouterProvider 构造多模型路由 Provider。
func NewRouterProvider(primary RouteCandidate, secondary, fallback *RouteCandidate, opts RouterOptions) *RouterProvider {
	strategy, ok := config.NormalizeRoutingStrategy(opts.Strategy)
	if !ok {
		strategy = config.RoutingStrategySingle
	}
	hedgeDelay := opts.HedgeDelay
	if hedgeDelay <= 0 {
		hedgeDelay = time.Duration(config.DefaultHedgeDelayMs) * time.Millisecond
	}
	firstTokenTimeout := opts.FirstTokenTimeout
	if firstTokenTimeout < 0 {
		firstTokenTimeout = 0
	}
	return &RouterProvider{
		primary:           primary,
		secondary:         secondary,
		fallback:          fallback,
		strategy:          strategy,
		hedgeDelay:        hedgeDelay,
		firstTokenTimeout: firstTokenTimeout,
		onRouteEvent:      opts.OnRouteEvent,
	}
}

// NewRoutedProvider 根据完整配置构建单路或多路路由 Provider。
func NewRoutedProvider(cfg config.Config, onRoute func(RouteDecision)) (Provider, error) {
	primaryProvider, err := NewProvider(cfg)
	if err != nil {
		return nil, err
	}
	strategy, ok := config.NormalizeRoutingStrategy(cfg.RoutingStrategy)
	if !ok || strategy == config.RoutingStrategySingle {
		return primaryProvider, nil
	}

	primaryID := strings.TrimSpace(cfg.ActiveConnectionProfileID)
	primaryName := "主模型"
	primaryModel := strings.TrimSpace(cfg.Model)
	if primaryID != "" {
		if prof, found := config.FindConnectionProfile(cfg, primaryID); found {
			if strings.TrimSpace(prof.Name) != "" {
				primaryName = prof.Name
			}
			if primaryModel == "" {
				primaryModel = config.EffectiveLaneModel(prof, cfg.PrimaryModel)
			}
		}
	}
	primary := RouteCandidate{
		Lane:        RouteLanePrimary,
		ProfileID:   primaryID,
		ProfileName: primaryName,
		Model:       primaryModel,
		Provider:    primaryProvider,
	}

	seen := map[string]bool{}
	if primaryID != "" || primaryModel != "" {
		seen[config.RouteCandidateKey(primaryID, primaryModel)] = true
	}

	var secondary *RouteCandidate
	if secID := strings.TrimSpace(cfg.SecondaryConnectionProfileID); secID != "" {
		if cand := buildRouteCandidate(cfg, secID, cfg.SecondaryModel, RouteLaneSecondary); cand != nil {
			key := config.RouteCandidateKey(cand.ProfileID, cand.Model)
			if !seen[key] {
				secondary = cand
				seen[key] = true
			}
		}
	}

	var fallback *RouteCandidate
	if fbID := strings.TrimSpace(cfg.FallbackConnectionProfileID); fbID != "" {
		if cand := buildRouteCandidate(cfg, fbID, cfg.FallbackModel, RouteLaneFallback); cand != nil {
			key := config.RouteCandidateKey(cand.ProfileID, cand.Model)
			if !seen[key] {
				fallback = cand
				seen[key] = true
			}
		}
	}

	if secondary == nil && fallback == nil {
		return primaryProvider, nil
	}

	hedgeMs := cfg.HedgeDelayMs
	if hedgeMs <= 0 {
		hedgeMs = config.DefaultHedgeDelayMs
	}
	firstTokenMs := cfg.FirstTokenTimeoutMs
	if firstTokenMs <= 0 {
		firstTokenMs = config.DefaultFirstTokenTimeoutMs
	}

	return NewRouterProvider(primary, secondary, fallback, RouterOptions{
		Strategy:          strategy,
		HedgeDelay:        time.Duration(hedgeMs) * time.Millisecond,
		FirstTokenTimeout: time.Duration(firstTokenMs) * time.Millisecond,
		OnRouteEvent:      onRoute,
	}), nil
}

func buildRouteCandidate(cfg config.Config, profileID, modelOverride string, lane RouteLane) *RouteCandidate {
	profile, ok := config.FindConnectionProfile(cfg, profileID)
	if !ok {
		return nil
	}
	resolvedModel := config.EffectiveLaneModel(profile, modelOverride)
	if strings.TrimSpace(profile.BaseURL) == "" || resolvedModel == "" {
		return nil
	}
	laneCfg := config.ConfigFromConnectionProfile(profile)
	laneCfg.Model = resolvedModel
	provider, err := NewProvider(laneCfg)
	if err != nil {
		logger.Printf("跳过无效路由通道 (%s/%s): %v", lane, profile.Name, err)
		return nil
	}
	return &RouteCandidate{
		Lane:        lane,
		ProfileID:   profile.ID,
		ProfileName: profile.Name,
		Model:       resolvedModel,
		Provider:    provider,
	}
}

func (r *RouterProvider) GetModels(ctx context.Context) ([]string, error) {
	return r.primary.Provider.GetModels(ctx)
}

func (r *RouterProvider) TestChat(ctx context.Context) error {
	return r.primary.Provider.TestChat(ctx)
}

func (r *RouterProvider) GenerateContent(ctx context.Context, model string, messages []Message) (Message, error) {
	if strings.TrimSpace(model) != "" || r.strategy == config.RoutingStrategySingle {
		return r.primary.Provider.GenerateContent(ctx, model, messages)
	}
	chain := r.sequentialChain()
	var failed []RouteLane
	var lastErr error
	for idx, cand := range chain {
		if ctx.Err() != nil {
			return Message{}, ClassifyProviderError(ctx.Err(), StageReadResponse, "")
		}
		msg, err := cand.Provider.GenerateContent(ctx, "", messages)
		if err == nil && strings.TrimSpace(msg.Content) != "" {
			r.notifyRoute(RouteDecision{
				Strategy:     r.strategy,
				Winner:       cand.Lane,
				ProfileID:    cand.ProfileID,
				ProfileName:  cand.ProfileName,
				Model:        cand.Model,
				FallbackUsed: idx > 0,
				FailedLanes:  failed,
			})
			return msg, nil
		}
		if err == nil {
			err = NewProviderError(ErrorEmptyResponse, StageValidateResponse, "", nil)
		}
		if isParentCancelled(ctx, err) {
			return Message{}, err
		}
		failed = append(failed, cand.Lane)
		lastErr = err
		logger.Printf("非流式路由通道 %s (%s) 失败，准备切换下一候选: %v", cand.Lane, cand.Model, err)
	}
	return Message{}, lastErr
}

func (r *RouterProvider) GenerateContentStream(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
	if ctx.Err() != nil {
		return Message{}, ClassifyProviderError(ctx.Err(), StageStreamResponse, "")
	}
	switch r.strategy {
	case config.RoutingStrategySingle:
		return r.primary.Provider.GenerateContentStream(ctx, messages, onChunk)
	case config.RoutingStrategyFallback:
		return r.runSequentialStream(ctx, r.sequentialChain(), messages, onChunk, nil)
	case config.RoutingStrategyRace:
		if r.secondary != nil {
			return r.runParallelStream(ctx, false, messages, onChunk)
		}
		return r.runSequentialStream(ctx, r.sequentialChain(), messages, onChunk, nil)
	case config.RoutingStrategyHedged:
		if r.secondary != nil {
			return r.runParallelStream(ctx, true, messages, onChunk)
		}
		return r.runSequentialStream(ctx, r.sequentialChain(), messages, onChunk, nil)
	default:
		return r.primary.Provider.GenerateContentStream(ctx, messages, onChunk)
	}
}

func (r *RouterProvider) sequentialChain() []RouteCandidate {
	chain := []RouteCandidate{r.primary}
	if r.secondary != nil {
		chain = append(chain, *r.secondary)
	}
	if r.fallback != nil {
		chain = append(chain, *r.fallback)
	}
	return chain
}

func (r *RouterProvider) runSequentialStream(
	parentCtx context.Context,
	chain []RouteCandidate,
	messages []Message,
	onChunk StreamCallback,
	priorFailed []RouteLane,
) (Message, error) {
	failed := append([]RouteLane(nil), priorFailed...)
	var lastErr error

	for idx, cand := range chain {
		if parentCtx.Err() != nil {
			return Message{}, ClassifyProviderError(parentCtx.Err(), StageStreamResponse, "")
		}
		hasNext := idx < len(chain)-1
		msg, committed, err := r.executeSingleBufferedStream(parentCtx, cand, hasNext, messages, onChunk)
		if err == nil {
			r.notifyRoute(RouteDecision{
				Strategy:     r.strategy,
				Winner:       cand.Lane,
				ProfileID:    cand.ProfileID,
				ProfileName:  cand.ProfileName,
				Model:        cand.Model,
				FallbackUsed: len(failed) > 0,
				FailedLanes:  failed,
			})
			return msg, nil
		}
		// 若该通道已向前端吐出正文，不再拼接其他模型内容，避免回答错乱。
		if committed || isParentCancelled(parentCtx, err) {
			return Message{}, err
		}
		failed = append(failed, cand.Lane)
		lastErr = err
		logger.Printf("路由通道 %s (%s) 在首字前失败，尝试回退: %v", cand.Lane, cand.Model, err)
	}

	if lastErr == nil {
		return Message{}, NewProviderError(ErrorResponseFailed, StageStreamResponse, "", nil)
	}
	return Message{}, lastErr
}

func (r *RouterProvider) executeSingleBufferedStream(
	parentCtx context.Context,
	cand RouteCandidate,
	armFirstTokenTimeout bool,
	messages []Message,
	onChunk StreamCallback,
) (Message, bool, error) {
	laneCtx, laneCancel := context.WithCancel(parentCtx)
	defer laneCancel()

	var timedOut atomic.Bool
	var timerMu sync.Mutex
	var firstTokenTimer *time.Timer
	stopTimer := func() {
		timerMu.Lock()
		if firstTokenTimer != nil {
			firstTokenTimer.Stop()
			firstTokenTimer = nil
		}
		timerMu.Unlock()
	}
	defer stopTimer()

	if armFirstTokenTimeout && r.firstTokenTimeout > 0 {
		timerMu.Lock()
		firstTokenTimer = time.AfterFunc(r.firstTokenTimeout, func() {
			timedOut.Store(true)
			laneCancel()
		})
		timerMu.Unlock()
	}

	var buffered []StreamChunk
	committed := false

	msg, err := cand.Provider.GenerateContentStream(laneCtx, messages, func(chunk StreamChunk) {
		if committed {
			forwardChunk(onChunk, chunk)
			return
		}
		buffered = append(buffered, chunk)
		if isSubstantiveContentChunk(chunk) {
			committed = true
			stopTimer()
			for _, item := range buffered {
				forwardChunk(onChunk, item)
			}
			buffered = nil
		}
	})

	stopTimer()
	if err != nil {
		if timedOut.Load() && parentCtx.Err() == nil {
			return Message{}, committed, NewProviderError(ErrorTimeout, StageStreamResponse, "", context.DeadlineExceeded)
		}
		return Message{}, committed, err
	}
	if strings.TrimSpace(msg.Content) == "" {
		return Message{}, committed, NewProviderError(ErrorEmptyResponse, StageValidateResponse, "", nil)
	}
	if !committed {
		committed = true
		for _, item := range buffered {
			forwardChunk(onChunk, item)
		}
		buffered = nil
	}
	return msg, committed, nil
}

type parallelLaneResult struct {
	idx       int
	candidate RouteCandidate
	msg       Message
	err       error
	won       bool
}

func (r *RouterProvider) runParallelStream(
	parentCtx context.Context,
	hedged bool,
	messages []Message,
	onChunk StreamCallback,
) (Message, error) {
	candidates := [2]RouteCandidate{r.primary, *r.secondary}
	hasFallback := r.fallback != nil

	var mu sync.Mutex
	winnerIdx := -1
	var cancels [2]context.CancelFunc
	var started [2]bool
	var notifiedWinner bool

	winnerClaimed := make(chan struct{})
	var winnerClaimOnce sync.Once
	markWinnerClaimed := func() {
		winnerClaimOnce.Do(func() { close(winnerClaimed) })
	}

	primaryFailedEarly := make(chan struct{})
	var primaryFailOnce sync.Once
	markPrimaryFailedEarly := func() {
		primaryFailOnce.Do(func() { close(primaryFailedEarly) })
	}

	resultsCh := make(chan parallelLaneResult, 2)
	var wg sync.WaitGroup

	launchLane := func(idx int) {
		mu.Lock()
		if started[idx] || winnerIdx != -1 || parentCtx.Err() != nil {
			mu.Unlock()
			return
		}
		started[idx] = true
		laneCtx, laneCancel := context.WithCancel(parentCtx)
		cancels[idx] = laneCancel
		mu.Unlock()

		cand := candidates[idx]
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer laneCancel()

			var timedOut atomic.Bool
			var timerMu sync.Mutex
			var firstTokenTimer *time.Timer
			stopTimer := func() {
				timerMu.Lock()
				if firstTokenTimer != nil {
					firstTokenTimer.Stop()
					firstTokenTimer = nil
				}
				timerMu.Unlock()
			}
			defer stopTimer()

			// 仅当存在备用兜底通道时在并行阶段启用首字超时看门狗，避免无兜底时误杀慢思考模型。
			if r.firstTokenTimeout > 0 && hasFallback {
				timerMu.Lock()
				firstTokenTimer = time.AfterFunc(r.firstTokenTimeout, func() {
					timedOut.Store(true)
					laneCancel()
				})
				timerMu.Unlock()
			}

			var buffered []StreamChunk
			var wonByThisLane bool

			msg, err := cand.Provider.GenerateContentStream(laneCtx, messages, func(chunk StreamChunk) {
				var toFlush []StreamChunk
				var direct bool
				var cancelOther context.CancelFunc
				var shouldNotify bool

				mu.Lock()
				switch winnerIdx {
				case idx:
					direct = true
				case -1:
					buffered = append(buffered, chunk)
					if isSubstantiveContentChunk(chunk) {
						winnerIdx = idx
						wonByThisLane = true
						stopTimer()
						toFlush = buffered
						buffered = nil
						other := 1 - idx
						cancelOther = cancels[other]
						if !notifiedWinner {
							notifiedWinner = true
							shouldNotify = true
						}
						markWinnerClaimed()
					}
				default:
					// 已有胜出通道，丢弃败者晚到 chunk。
				}
				mu.Unlock()

				if cancelOther != nil {
					cancelOther()
				}
				if shouldNotify {
					r.notifyRoute(RouteDecision{
						Strategy:     r.strategy,
						Winner:       cand.Lane,
						ProfileID:    cand.ProfileID,
						ProfileName:  cand.ProfileName,
						Model:        cand.Model,
						FallbackUsed: idx != 0,
					})
				}
				if direct {
					forwardChunk(onChunk, chunk)
					return
				}
				for _, item := range toFlush {
					forwardChunk(onChunk, item)
				}
			})

			stopTimer()

			if err == nil && strings.TrimSpace(msg.Content) == "" {
				err = NewProviderError(ErrorEmptyResponse, StageValidateResponse, "", nil)
			}
			if err != nil && timedOut.Load() && parentCtx.Err() == nil {
				err = NewProviderError(ErrorTimeout, StageStreamResponse, "", context.DeadlineExceeded)
			}

			// 兼容非流式 Provider（如 custom_json）：未触发 ChunkContent 但直接返回有效正文。
			if err == nil && !wonByThisLane {
				var toFlush []StreamChunk
				var cancelOther context.CancelFunc
				var shouldNotify bool

				mu.Lock()
				if winnerIdx == -1 {
					winnerIdx = idx
					wonByThisLane = true
					toFlush = buffered
					buffered = nil
					other := 1 - idx
					cancelOther = cancels[other]
					if !notifiedWinner {
						notifiedWinner = true
						shouldNotify = true
					}
					markWinnerClaimed()
				}
				mu.Unlock()

				if cancelOther != nil {
					cancelOther()
				}
				if shouldNotify {
					r.notifyRoute(RouteDecision{
						Strategy:     r.strategy,
						Winner:       cand.Lane,
						ProfileID:    cand.ProfileID,
						ProfileName:  cand.ProfileName,
						Model:        cand.Model,
						FallbackUsed: idx != 0,
					})
				}
				for _, item := range toFlush {
					forwardChunk(onChunk, item)
				}
			}

			if err != nil && idx == 0 && !wonByThisLane {
				markPrimaryFailedEarly()
			}

			resultsCh <- parallelLaneResult{
				idx:       idx,
				candidate: cand,
				msg:       msg,
				err:       err,
				won:       wonByThisLane,
			}
		}()
	}

	launchLane(0)
	if !hedged {
		launchLane(1)
	} else {
		hedgeTimer := time.NewTimer(r.hedgeDelay)
		select {
		case <-parentCtx.Done():
			hedgeTimer.Stop()
		case <-winnerClaimed:
			hedgeTimer.Stop()
		case <-primaryFailedEarly:
			hedgeTimer.Stop()
			launchLane(1)
		case <-hedgeTimer.C:
			launchLane(1)
		}
	}

	wg.Wait()
	close(resultsCh)

	var winnerRes *parallelLaneResult
	var primaryErr, secondaryErr error
	var failedLanes []RouteLane

	for res := range resultsCh {
		if res.won {
			copied := res
			winnerRes = &copied
			continue
		}
		if res.err != nil {
			failedLanes = append(failedLanes, res.candidate.Lane)
			if res.idx == 0 {
				primaryErr = res.err
			} else {
				secondaryErr = res.err
			}
		}
	}

	if winnerRes != nil {
		if winnerRes.err != nil {
			return Message{}, winnerRes.err
		}
		return winnerRes.msg, nil
	}

	if parentCtx.Err() != nil {
		return Message{}, ClassifyProviderError(parentCtx.Err(), StageStreamResponse, "")
	}

	// 两路均在首字前失败：若有备用兜底通道，执行最终回退。
	if r.fallback != nil {
		logger.Printf("主/辅双路均在首字前失败，进入备用模型兜底 (%s)", r.fallback.Model)
		return r.runSequentialStream(parentCtx, []RouteCandidate{*r.fallback}, messages, onChunk, failedLanes)
	}

	if primaryErr != nil {
		return Message{}, primaryErr
	}
	if secondaryErr != nil {
		return Message{}, secondaryErr
	}
	return Message{}, NewProviderError(ErrorResponseFailed, StageStreamResponse, "", nil)
}

func (r *RouterProvider) notifyRoute(decision RouteDecision) {
	if r.onRouteEvent != nil {
		r.onRouteEvent(decision)
	}
}

func isSubstantiveContentChunk(chunk StreamChunk) bool {
	return chunk.Type == ChunkContent && strings.TrimSpace(chunk.Content) != ""
}

func forwardChunk(onChunk StreamCallback, chunk StreamChunk) {
	if onChunk != nil {
		onChunk(chunk)
	}
}

func isParentCancelled(parentCtx context.Context, err error) bool {
	if parentCtx != nil && parentCtx.Err() != nil {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	var providerErr *ProviderError
	return errors.As(err, &providerErr) && providerErr != nil && providerErr.Code == ErrorCancelled
}
