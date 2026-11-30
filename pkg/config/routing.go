package config

import (
	"strings"
)

const (
	RoutingStrategySingle   = "single"
	RoutingStrategyFallback = "fallback"
	RoutingStrategyHedged   = "hedged"
	RoutingStrategyRace     = "race"

	DefaultHedgeDelayMs        = 3000
	MinHedgeDelayMs            = 500
	MaxHedgeDelayMs            = 30000
	DefaultFirstTokenTimeoutMs = 15000
	MinFirstTokenTimeoutMs     = 3000
	MaxFirstTokenTimeoutMs     = 120000
)

var RoutingStrategyOrder = []string{
	RoutingStrategySingle,
	RoutingStrategyFallback,
	RoutingStrategyHedged,
	RoutingStrategyRace,
}

// NormalizeRoutingStrategy 校验并归一化模型编排模式；空值视为 single。
func NormalizeRoutingStrategy(value string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return RoutingStrategySingle, true
	}
	for _, candidate := range RoutingStrategyOrder {
		if normalized == candidate {
			return candidate, true
		}
	}
	return "", false
}

// NextRoutingStrategy 按 single -> fallback -> hedged -> race -> single 循环返回下一模式。
func NextRoutingStrategy(current string) string {
	normalized, ok := NormalizeRoutingStrategy(current)
	if !ok {
		return RoutingStrategySingle
	}
	for index, candidate := range RoutingStrategyOrder {
		if candidate == normalized {
			return RoutingStrategyOrder[(index+1)%len(RoutingStrategyOrder)]
		}
	}
	return RoutingStrategySingle
}

// RoutingStrategyLabel 返回面向界面的中文模式名称。
func RoutingStrategyLabel(strategy string) string {
	normalized, _ := NormalizeRoutingStrategy(strategy)
	switch normalized {
	case RoutingStrategyFallback:
		return "主备回退"
	case RoutingStrategyHedged:
		return "智能对冲"
	case RoutingStrategyRace:
		return "双路竞速"
	default:
		return "仅主模型"
	}
}

// ApplyRoutingDefaults 补齐多模型编排缺省值并清理引用空白。
func ApplyRoutingDefaults(cfg *Config) {
	if cfg == nil {
		return
	}
	if strings.TrimSpace(cfg.RoutingStrategy) == "" {
		cfg.RoutingStrategy = RoutingStrategySingle
	} else {
		cfg.RoutingStrategy = strings.ToLower(strings.TrimSpace(cfg.RoutingStrategy))
	}
	cfg.PrimaryModel = strings.TrimSpace(cfg.PrimaryModel)
	cfg.SecondaryConnectionProfileID = strings.TrimSpace(cfg.SecondaryConnectionProfileID)
	cfg.SecondaryModel = strings.TrimSpace(cfg.SecondaryModel)
	cfg.FallbackConnectionProfileID = strings.TrimSpace(cfg.FallbackConnectionProfileID)
	cfg.FallbackModel = strings.TrimSpace(cfg.FallbackModel)
	if cfg.HedgeDelayMs == 0 {
		cfg.HedgeDelayMs = DefaultHedgeDelayMs
	}
	if cfg.FirstTokenTimeoutMs == 0 {
		cfg.FirstTokenTimeoutMs = DefaultFirstTokenTimeoutMs
	}
}

// EffectiveLaneModel 返回槽位实际应调用的模型名：优先显式覆盖，其次连接默认模型，再次已导入首模型。
func EffectiveLaneModel(profile ConnectionProfile, overrideModel string) string {
	if trimmed := strings.TrimSpace(overrideModel); trimmed != "" {
		return trimmed
	}
	if trimmed := strings.TrimSpace(profile.Model); trimmed != "" {
		return trimmed
	}
	if len(profile.ImportedModels) > 0 {
		return strings.TrimSpace(profile.ImportedModels[0])
	}
	return ""
}

// RouteCandidateKey 返回用于通道去重的复合键（同一 API 接口配不同模型可并发竞速）。
func RouteCandidateKey(profileID, model string) string {
	return strings.TrimSpace(profileID) + "\x00" + strings.ToLower(strings.TrimSpace(model))
}

// ValidateRoutingSettings 校验编排模式与延迟/超时阈值。
func ValidateRoutingSettings(cfg Config) error {
	if _, ok := NormalizeRoutingStrategy(cfg.RoutingStrategy); !ok {
		return &ValidationError{
			Field:   "routingStrategy",
			Message: "模型编排模式必须是 'single' / 'fallback' / 'hedged' / 'race'",
		}
	}
	if cfg.HedgeDelayMs != 0 && (cfg.HedgeDelayMs < MinHedgeDelayMs || cfg.HedgeDelayMs > MaxHedgeDelayMs) {
		return &ValidationError{
			Field:   "hedgeDelayMs",
			Message: "智能对冲延迟必须在 500-30000 毫秒之间",
		}
	}
	if cfg.FirstTokenTimeoutMs != 0 && (cfg.FirstTokenTimeoutMs < MinFirstTokenTimeoutMs || cfg.FirstTokenTimeoutMs > MaxFirstTokenTimeoutMs) {
		return &ValidationError{
			Field:   "firstTokenTimeoutMs",
			Message: "首字超时阈值必须在 3000-120000 毫秒之间",
		}
	}
	return nil
}

// ConfigFromConnectionProfile 将已保存连接配置还原为可直接构造 Provider 的 Config。
func ConfigFromConnectionProfile(profile ConnectionProfile) Config {
	return connectionConfigFromProfile(profile)
}
