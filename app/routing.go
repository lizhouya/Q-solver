package app

import (
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/logger"
	"fmt"
	"strings"
)

// RoutingModeEvent 推送给前端的模式切换实时快照（仅含脱敏元数据）。
type RoutingModeEvent struct {
	Strategy                     string `json:"strategy"`
	Label                        string `json:"label"`
	PrimaryConnectionProfileID   string `json:"primaryConnectionProfileId,omitempty"`
	PrimaryModel                 string `json:"primaryModel,omitempty"`
	SecondaryConnectionProfileID string `json:"secondaryConnectionProfileId,omitempty"`
	SecondaryModel               string `json:"secondaryModel,omitempty"`
	FallbackConnectionProfileID  string `json:"fallbackConnectionProfileId,omitempty"`
	FallbackModel                string `json:"fallbackModel,omitempty"`
	EffectiveLanes               int    `json:"effectiveLanes"`
}

// OrchestrationDraft 表示「模式编排」子界面提交的独立编排配置。
type OrchestrationDraft struct {
	PrimaryConnectionProfileID   string `json:"primaryConnectionProfileId"`
	PrimaryModel                 string `json:"primaryModel"`
	SecondaryConnectionProfileID string `json:"secondaryConnectionProfileId"`
	SecondaryModel               string `json:"secondaryModel"`
	FallbackConnectionProfileID  string `json:"fallbackConnectionProfileId"`
	FallbackModel                string `json:"fallbackModel"`
	RoutingStrategy              string `json:"routingStrategy"`
	HedgeDelayMs                 int    `json:"hedgeDelayMs"`
	FirstTokenTimeoutMs          int    `json:"firstTokenTimeoutMs"`
}

// SaveOrchestrationResult 返回模式编排独立保存结果。
type SaveOrchestrationResult struct {
	Success    bool                       `json:"success"`
	Connection *ConnectionSettingsView    `json:"connection,omitempty"`
	Routing    *RoutingModeEvent          `json:"routing,omitempty"`
	Error      *ConnectionProfileErrorDTO `json:"error,omitempty"`
}

// SaveOrchestrationSettings 独立保存主/辅/备 (API + 模型) 编排与模式控制，不修改 API 仓库草稿。
func (a *App) SaveOrchestrationSettings(draft OrchestrationDraft) SaveOrchestrationResult {
	if a == nil || a.configManager == nil {
		return SaveOrchestrationResult{Error: connectionProfileError(config.ProfileErrorSaveFailed)}
	}
	strategy, ok := config.NormalizeRoutingStrategy(draft.RoutingStrategy)
	if !ok {
		return SaveOrchestrationResult{Error: &ConnectionProfileErrorDTO{Code: "invalid_strategy", Message: "模型编排模式无效"}}
	}
	var updated config.Config
	var patchErr error
	err := a.configManager.PatchValidated(func(cfg *config.Config) {
		primaryID := strings.TrimSpace(draft.PrimaryConnectionProfileID)
		primaryModel := strings.TrimSpace(draft.PrimaryModel)
		if len(cfg.ConnectionProfiles) > 0 {
			if primaryID == "" {
				primaryID = cfg.ActiveConnectionProfileID
			}
			primaryProfile, found := config.FindConnectionProfile(*cfg, primaryID)
			if !found {
				patchErr = &config.ProfileError{Code: config.ProfileErrorNotFound}
				return
			}
			cfg.ActiveConnectionProfileID = primaryProfile.ID
			if primaryModel == "" {
				primaryModel = config.EffectiveLaneModel(primaryProfile, "")
			}
			cfg.PrimaryModel = primaryModel
			config.ApplyProfileToActiveConnection(cfg, primaryProfile)
		} else if primaryModel != "" {
			cfg.PrimaryModel = primaryModel
			cfg.Model = primaryModel
		}

		cfg.RoutingStrategy = strategy
		cfg.SecondaryConnectionProfileID = strings.TrimSpace(draft.SecondaryConnectionProfileID)
		cfg.SecondaryModel = strings.TrimSpace(draft.SecondaryModel)
		if cfg.SecondaryConnectionProfileID == "" {
			cfg.SecondaryModel = ""
		}
		cfg.FallbackConnectionProfileID = strings.TrimSpace(draft.FallbackConnectionProfileID)
		cfg.FallbackModel = strings.TrimSpace(draft.FallbackModel)
		if cfg.FallbackConnectionProfileID == "" {
			cfg.FallbackModel = ""
		}
		if draft.HedgeDelayMs > 0 {
			cfg.HedgeDelayMs = draft.HedgeDelayMs
		}
		if draft.FirstTokenTimeoutMs > 0 {
			cfg.FirstTokenTimeoutMs = draft.FirstTokenTimeoutMs
		}
		updated = *cfg
	}, func(candidate config.Config) error {
		if patchErr != nil {
			return patchErr
		}
		_, providerErr := llm.NewProvider(candidate)
		return providerErr
	})
	if err != nil {
		return SaveOrchestrationResult{Error: connectionProfileError(connectionProfileErrorCode(err, config.ProfileErrorSaveFailed))}
	}

	view := connectionSettingsView(updated)
	event := buildRoutingModeEvent(updated)
	a.EmitEvent("routing-mode-changed", event)
	return SaveOrchestrationResult{
		Success:    true,
		Connection: &view,
		Routing:    &event,
	}
}

// CycleRoutingMode 按 single -> fallback -> hedged -> race 循环切换模型编排模式，供快捷键与前端调用。
func (a *App) CycleRoutingMode() {
	if a.configManager == nil {
		return
	}
	var updated config.Config
	err := a.configManager.Patch(func(cfg *config.Config) {
		cfg.RoutingStrategy = config.NextRoutingStrategy(cfg.RoutingStrategy)
		updated = *cfg
	})
	if err != nil {
		logger.Printf("轮换模型模式失败: %v", err)
		a.EmitEvent("toast", map[string]string{
			"text": "切换模型模式失败，请检查配置",
			"type": "error",
		})
		return
	}
	a.broadcastRoutingModeChanged(updated)
}

// SetRoutingMode 直接切换到指定模型编排模式并持久化，供前端快速按钮调用。
func (a *App) SetRoutingMode(strategy string) string {
	if a.configManager == nil {
		return "配置管理器未初始化"
	}
	normalized, ok := config.NormalizeRoutingStrategy(strategy)
	if !ok {
		return "无效的模型编排模式"
	}
	var updated config.Config
	err := a.configManager.Patch(func(cfg *config.Config) {
		cfg.RoutingStrategy = normalized
		updated = *cfg
	})
	if err != nil {
		logger.Printf("切换模型模式失败: %v", err)
		return "切换模型模式失败，原配置未修改"
	}
	a.broadcastRoutingModeChanged(updated)
	return ""
}

func buildRoutingModeEvent(cfg config.Config) RoutingModeEvent {
	strategy, _ := config.NormalizeRoutingStrategy(cfg.RoutingStrategy)
	label := config.RoutingStrategyLabel(strategy)
	lanes := countConfiguredRoutingLanes(cfg)
	return RoutingModeEvent{
		Strategy:                     strategy,
		Label:                        label,
		PrimaryConnectionProfileID:   strings.TrimSpace(cfg.ActiveConnectionProfileID),
		PrimaryModel:                 strings.TrimSpace(cfg.Model),
		SecondaryConnectionProfileID: strings.TrimSpace(cfg.SecondaryConnectionProfileID),
		SecondaryModel:               strings.TrimSpace(cfg.SecondaryModel),
		FallbackConnectionProfileID:  strings.TrimSpace(cfg.FallbackConnectionProfileID),
		FallbackModel:                strings.TrimSpace(cfg.FallbackModel),
		EffectiveLanes:               lanes,
	}
}

func (a *App) broadcastRoutingModeChanged(cfg config.Config) {
	payload := buildRoutingModeEvent(cfg)
	a.EmitEvent("routing-mode-changed", payload)

	toastText := fmt.Sprintf("模型模式：%s", payload.Label)
	toastType := "info"
	if payload.Strategy != config.RoutingStrategySingle && payload.EffectiveLanes <= 1 {
		toastText = fmt.Sprintf("模型模式：%s（暂未配置不同的辅/备模型，将仅使用主模型）", payload.Label)
		toastType = "warning"
	}
	a.EmitEvent("toast", map[string]string{
		"text": toastText,
		"type": toastType,
	})
	logger.Printf("模型编排模式已切换为: %s (%s), 有效通道数=%d", payload.Strategy, payload.Label, payload.EffectiveLanes)
}

func countConfiguredRoutingLanes(cfg config.Config) int {
	lanes := 1
	seen := map[string]bool{}
	primaryID := strings.TrimSpace(cfg.ActiveConnectionProfileID)
	primaryModel := strings.TrimSpace(cfg.Model)
	if primaryID != "" || primaryModel != "" {
		seen[config.RouteCandidateKey(primaryID, primaryModel)] = true
	}
	if secID := strings.TrimSpace(cfg.SecondaryConnectionProfileID); secID != "" {
		if prof, ok := config.FindConnectionProfile(cfg, secID); ok {
			model := config.EffectiveLaneModel(prof, cfg.SecondaryModel)
			key := config.RouteCandidateKey(secID, model)
			if model != "" && !seen[key] {
				lanes++
				seen[key] = true
			}
		}
	}
	if fbID := strings.TrimSpace(cfg.FallbackConnectionProfileID); fbID != "" {
		if prof, ok := config.FindConnectionProfile(cfg, fbID); ok {
			model := config.EffectiveLaneModel(prof, cfg.FallbackModel)
			key := config.RouteCandidateKey(fbID, model)
			if model != "" && !seen[key] {
				lanes++
				seen[key] = true
			}
		}
	}
	return lanes
}

func (a *App) handleLLMRouteDecision(decision llm.RouteDecision) {
	if !decision.FallbackUsed && decision.Winner == llm.RouteLanePrimary {
		return
	}
	laneLabel := "主模型"
	switch decision.Winner {
	case llm.RouteLaneSecondary:
		laneLabel = "辅模型"
	case llm.RouteLaneFallback:
		laneLabel = "备用模型"
	}
	target := strings.TrimSpace(decision.ProfileName)
	if decision.Model != "" {
		if target != "" {
			target = fmt.Sprintf("%s / %s", target, decision.Model)
		} else {
			target = decision.Model
		}
	}
	var text string
	switch {
	case decision.Winner == llm.RouteLaneFallback:
		text = fmt.Sprintf("主路异常，已自动回退至备用模型（%s）", target)
	case decision.Strategy == config.RoutingStrategyRace:
		text = fmt.Sprintf("双路竞速：%s率先响应（%s）", laneLabel, target)
	case decision.Strategy == config.RoutingStrategyHedged:
		text = fmt.Sprintf("智能对冲：%s率先响应（%s）", laneLabel, target)
	default:
		text = fmt.Sprintf("已自动切换至%s（%s）", laneLabel, target)
	}
	logger.Println(text)
	a.EmitEvent("toast", map[string]string{
		"text": text,
		"type": "info",
	})
}
