package config

import (
	"Q-Solver/pkg/shortcut"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRoutingStrategyCycleAndLabels(t *testing.T) {
	got := []string{
		NextRoutingStrategy(""),
		NextRoutingStrategy(RoutingStrategySingle),
		NextRoutingStrategy(RoutingStrategyFallback),
		NextRoutingStrategy(RoutingStrategyHedged),
		NextRoutingStrategy(RoutingStrategyRace),
	}
	want := []string{
		RoutingStrategyFallback,
		RoutingStrategyFallback,
		RoutingStrategyHedged,
		RoutingStrategyRace,
		RoutingStrategySingle,
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cycle[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if RoutingStrategyLabel(RoutingStrategyRace) != "双路竞速" {
		t.Fatalf("unexpected label for race: %q", RoutingStrategyLabel(RoutingStrategyRace))
	}
}

func TestValidateRoutingSettings(t *testing.T) {
	cfg := NewDefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should validate: %v", err)
	}

	badStrategy := NewDefaultConfig()
	badStrategy.RoutingStrategy = "invalid"
	if err := badStrategy.Validate(); err == nil {
		t.Fatal("expected invalid routingStrategy error")
	}

	badHedge := NewDefaultConfig()
	badHedge.HedgeDelayMs = 100
	if err := badHedge.Validate(); err == nil {
		t.Fatal("expected invalid hedgeDelayMs error")
	}

	badTimeout := NewDefaultConfig()
	badTimeout.FirstTokenTimeoutMs = 1000
	if err := badTimeout.Validate(); err == nil {
		t.Fatal("expected invalid firstTokenTimeoutMs error")
	}
}

func TestDeleteConnectionProfileClearsRoutingReferences(t *testing.T) {
	cfg := NewDefaultConfig()
	p1, err := UpsertConnectionProfile(&cfg, ConnectionProfile{
		Name: "主连接", BaseURL: "https://api.example.com/v1", APIProtocol: "openai_chat", Model: "m1",
	})
	if err != nil {
		t.Fatalf("upsert p1: %v", err)
	}
	ApplyProfileToActiveConnection(&cfg, p1)

	p2, err := UpsertConnectionProfile(&cfg, ConnectionProfile{
		Name: "辅连接", BaseURL: "https://api2.example.com/v1", APIProtocol: "openai_chat", Model: "m2",
	})
	if err != nil {
		t.Fatalf("upsert p2: %v", err)
	}
	p3, err := UpsertConnectionProfile(&cfg, ConnectionProfile{
		Name: "备连接", BaseURL: "https://api3.example.com/v1", APIProtocol: "openai_chat", Model: "m3",
	})
	if err != nil {
		t.Fatalf("upsert p3: %v", err)
	}
	cfg.SecondaryConnectionProfileID = p2.ID
	cfg.FallbackConnectionProfileID = p3.ID

	if err := DeleteConnectionProfile(&cfg, p2.ID); err != nil {
		t.Fatalf("delete p2: %v", err)
	}
	if cfg.SecondaryConnectionProfileID != "" {
		t.Fatalf("expected secondary ref cleared, got %q", cfg.SecondaryConnectionProfileID)
	}
	if cfg.FallbackConnectionProfileID != p3.ID {
		t.Fatalf("fallback ref should remain %q, got %q", p3.ID, cfg.FallbackConnectionProfileID)
	}

	if err := DeleteConnectionProfile(&cfg, p3.ID); err != nil {
		t.Fatalf("delete p3: %v", err)
	}
	if cfg.FallbackConnectionProfileID != "" || cfg.FallbackModel != "" {
		t.Fatalf("expected fallback ref cleared, got %q / %q", cfg.FallbackConnectionProfileID, cfg.FallbackModel)
	}
}

func TestImportedModelsAndPrimaryModelOverride(t *testing.T) {
	cfg := NewDefaultConfig()
	p, err := UpsertConnectionProfile(&cfg, ConnectionProfile{
		Name:           "OpenRouter",
		ProviderID:     "openrouter",
		BaseURL:        "https://openrouter.ai/api/v1",
		APIProtocol:    "openai_chat",
		ImportedModels: []string{" gpt-5.4 ", "claude-3.7", "gpt-5.4", ""},
	})
	if err != nil {
		t.Fatalf("upsert multi-model profile: %v", err)
	}
	if p.ProviderID != "openrouter" {
		t.Fatalf("expected providerId openrouter, got %q", p.ProviderID)
	}
	if p.Model != "gpt-5.4" {
		t.Fatalf("expected first imported model promoted as default model, got %q", p.Model)
	}
	if len(p.ImportedModels) != 2 || p.ImportedModels[0] != "gpt-5.4" || p.ImportedModels[1] != "claude-3.7" {
		t.Fatalf("unexpected importedModels: %+v", p.ImportedModels)
	}

	ApplyProfileToActiveConnection(&cfg, p)
	cfg.PrimaryModel = "claude-3.7"
	ApplyProfileToActiveConnection(&cfg, p)
	if cfg.Model != "claude-3.7" {
		t.Fatalf("expected explicit PrimaryModel preserved on same profile, got %q", cfg.Model)
	}
}

func TestCycleRoutingModeDefaultShortcutAndMigration(t *testing.T) {
	winShortcuts := getDefaultShortcutsForOS("windows")
	if kb, ok := winShortcuts["cycle_routing_mode"]; !ok || kb.ComboID != "77+160+162" || kb.KeyName != "Ctrl+Shift+M" {
		t.Fatalf("unexpected windows cycle_routing_mode shortcut: %+v (ok=%v)", kb, ok)
	}
	macShortcuts := getDefaultShortcutsForOS("darwin")
	if kb, ok := macShortcuts["cycle_routing_mode"]; !ok || kb.ComboID != "Cmd+Shift+M" || kb.KeyName != "⌘⇧M" {
		t.Fatalf("unexpected darwin cycle_routing_mode shortcut: %+v (ok=%v)", kb, ok)
	}

	// 验证历史配置文件未显式包含 cycle_routing_mode 时自动迁移并补全路由默认值。
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config")
	legacy := NewDefaultConfig()
	delete(legacy.Shortcuts, "cycle_routing_mode")
	legacy.RoutingStrategy = ""
	legacy.HedgeDelayMs = 0
	legacy.FirstTokenTimeoutMs = 0
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	enc, err := encrypt(raw)
	if err != nil {
		t.Fatalf("encrypt legacy: %v", err)
	}
	if err := os.WriteFile(cfgPath, enc, 0644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	cm := &ConfigManager{
		config:     NewDefaultConfig(),
		oldConfig:  NewDefaultConfig(),
		configPath: cfgPath,
	}
	if err := cm.Load(); err != nil {
		t.Fatalf("load legacy config: %v", err)
	}
	loaded := cm.Get()
	if loaded.RoutingStrategy != RoutingStrategySingle {
		t.Fatalf("expected default strategy single, got %q", loaded.RoutingStrategy)
	}
	if loaded.HedgeDelayMs != DefaultHedgeDelayMs || loaded.FirstTokenTimeoutMs != DefaultFirstTokenTimeoutMs {
		t.Fatalf("expected default delays %d/%d, got %d/%d", DefaultHedgeDelayMs, DefaultFirstTokenTimeoutMs, loaded.HedgeDelayMs, loaded.FirstTokenTimeoutMs)
	}
	expectedBinding := getDefaultShortcutsForOS(runtime.GOOS)["cycle_routing_mode"]
	if got := loaded.Shortcuts["cycle_routing_mode"]; got != expectedBinding {
		t.Fatalf("expected migrated shortcut %+v, got %+v", expectedBinding, got)
	}

	// 若默认热键已被其他动作占用，迁移时保持未绑定以防冲突。
	conflictCfg := NewDefaultConfig()
	delete(conflictCfg.Shortcuts, "cycle_routing_mode")
	conflictCfg.Shortcuts["send"] = expectedBinding
	raw2, _ := json.Marshal(conflictCfg)
	enc2, _ := encrypt(raw2)
	cfgPath2 := filepath.Join(dir, "config-conflict")
	if err := os.WriteFile(cfgPath2, enc2, 0644); err != nil {
		t.Fatalf("write conflict config: %v", err)
	}
	cm2 := &ConfigManager{config: NewDefaultConfig(), oldConfig: NewDefaultConfig(), configPath: cfgPath2}
	if err := cm2.Load(); err != nil {
		t.Fatalf("load conflict config: %v", err)
	}
	if got := cm2.Get().Shortcuts["cycle_routing_mode"]; got != (shortcut.KeyBinding{}) {
		t.Fatalf("expected empty binding on conflict, got %+v", got)
	}
}
