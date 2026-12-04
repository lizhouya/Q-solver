package app

import (
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/shortcut"
	"os"
	"path/filepath"
	"testing"
)

func newTestConfigManagerForRouting(t *testing.T) *config.ConfigManager {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	cm := config.NewConfigManager()
	if err := cm.Load(); err != nil {
		t.Fatalf("load fresh config manager: %v", err)
	}
	return cm
}

func TestAppCycleAndSetRoutingMode(t *testing.T) {
	cm := newTestConfigManagerForRouting(t)
	a := &App{configManager: cm}

	wantOrder := []string{
		config.RoutingStrategyFallback,
		config.RoutingStrategyHedged,
		config.RoutingStrategyRace,
		config.RoutingStrategySingle,
	}
	for _, want := range wantOrder {
		a.CycleRoutingMode()
		if got := cm.Get().RoutingStrategy; got != want {
			t.Fatalf("after CycleRoutingMode got %q, want %q", got, want)
		}
	}

	if errMsg := a.SetRoutingMode("race"); errMsg != "" {
		t.Fatalf("SetRoutingMode(race) failed: %s", errMsg)
	}
	if got := cm.Get().RoutingStrategy; got != config.RoutingStrategyRace {
		t.Fatalf("expected race, got %q", got)
	}
	if errMsg := a.SetRoutingMode("bogus"); errMsg == "" {
		t.Fatal("expected error for invalid routing mode")
	}

	// 验证持久化到了磁盘
	entries, err := os.ReadDir(filepath.Dir(filepath.Join(os.Getenv("APPDATA"), "Q-Solver", "config")))
	if err != nil || len(entries) == 0 {
		t.Fatalf("expected persisted config file, err=%v", err)
	}
}

func TestMobileShortcutHintsIncludesCycleRoutingMode(t *testing.T) {
	hints := mobileShortcutHints(map[string]shortcut.KeyBinding{
		"cycle_routing_mode": {ComboID: "77+160+162", KeyName: "Ctrl+Shift+M"},
	})
	if len(hints) != 1 || hints[0].Label != "切换模型模式" || hints[0].KeyName != "Ctrl+Shift+M" ||
		hints[0].ID != "cycle_routing_mode" || hints[0].Primary {
		t.Fatalf("unexpected mobile hint: %+v", hints)
	}
}

func TestWarehouseSaveDoesNotHijackPrimaryAndOrchestrationSupportsSameAPIDifferentModels(t *testing.T) {
	cm := newTestConfigManagerForRouting(t)
	a := &App{configManager: cm}

	noActivate := false
	// 第一条 API 入库时自动成为主连接
	first := a.SaveConnectionSettings(ConnectionProfileDraft{
		Name:       "OpenRouter",
		ProviderID: "openrouter",
		Models:     []string{"gpt-5.4", "claude-3.7"},
		Activate:   &noActivate,
		Connection: ConnectionDraft{
			ConnectionMode: "direct",
			BaseURL:        "https://openrouter.ai/api/v1",
			APIProtocol:    "openai_chat",
			Model:          "gpt-5.4",
		},
	})
	if !first.Success || first.Profile == nil || len(first.Profile.Models) != 2 {
		t.Fatalf("expected first warehouse save success with 2 models, got %+v", first)
	}

	// 第二条 API 以 activate=false 入库时不得抢占当前主模型
	second := a.SaveConnectionSettings(ConnectionProfileDraft{
		Name:       "DeepSeek",
		ProviderID: "deepseek",
		Models:     []string{"deepseek-chat", "deepseek-reasoner"},
		Activate:   &noActivate,
		Connection: ConnectionDraft{
			ConnectionMode: "direct",
			BaseURL:        "https://api.deepseek.com/v1",
			APIProtocol:    "openai_chat",
			Model:          "deepseek-chat",
		},
	})
	if !second.Success || second.Profile == nil {
		t.Fatalf("expected second warehouse save success, got %+v", second)
	}
	if gotActive := cm.Get().ActiveConnectionProfileID; gotActive != first.Profile.ID {
		t.Fatalf("activate=false must not hijack active primary profile: got %q want %q", gotActive, first.Profile.ID)
	}

	// 在模式编排中把同一 OpenRouter 接口的两个模型分别设为 Primary 与 Secondary，DeepSeek 设为 Fallback
	orch := a.SaveOrchestrationSettings(OrchestrationDraft{
		PrimaryConnectionProfileID:   first.Profile.ID,
		PrimaryModel:                 "gpt-5.4",
		SecondaryConnectionProfileID: first.Profile.ID,
		SecondaryModel:               "claude-3.7",
		FallbackConnectionProfileID:  second.Profile.ID,
		FallbackModel:                "deepseek-chat",
		RoutingStrategy:              config.RoutingStrategyRace,
		HedgeDelayMs:                 2500,
		FirstTokenTimeoutMs:          12000,
	})
	if !orch.Success || orch.Routing == nil {
		t.Fatalf("SaveOrchestrationSettings failed: %+v", orch)
	}
	if orch.Routing.EffectiveLanes != 3 {
		t.Fatalf("expected 3 distinct (profile, model) lanes, got %d", orch.Routing.EffectiveLanes)
	}
	stored := cm.Get()
	if stored.Model != "gpt-5.4" || stored.SecondaryModel != "claude-3.7" || stored.FallbackModel != "deepseek-chat" {
		t.Fatalf("unexpected persisted orchestration models: primary=%q secondary=%q fallback=%q", stored.Model, stored.SecondaryModel, stored.FallbackModel)
	}
}
