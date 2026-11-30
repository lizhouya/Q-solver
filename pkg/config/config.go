package config

import (
	"Q-Solver/pkg/llm/protocol"
	"Q-Solver/pkg/shortcut"
	"encoding/json"
	"runtime"
)

type ConnectionProfile struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	ProviderID          string            `json:"providerId,omitempty"`
	APIKey              string            `json:"apiKey,omitempty"`
	BaseURL             string            `json:"baseURL"`
	APIProtocol         string            `json:"apiProtocol"`
	EndpointPath        string            `json:"endpointPath,omitempty"`
	ExtraHeaders        map[string]string `json:"extraHeaders,omitempty"`
	ResponseFormat      string            `json:"responseFormat,omitempty"`
	RequestTemplate     string            `json:"requestTemplate,omitempty"`
	ResponseJSONPointer string            `json:"responseJSONPointer,omitempty"`
	AuthHeader          string            `json:"authHeader,omitempty"`
	AuthPrefix          string            `json:"authPrefix,omitempty"`
	Model               string            `json:"model,omitempty"`
	ImportedModels      []string          `json:"importedModels,omitempty"`
}

type Config struct {
	APIKey                       string                         `json:"apiKey,omitempty"`
	BaseURL                      string                         `json:"baseURL,omitempty"`
	ConnectionMode               string                         `json:"connectionMode,omitempty"`
	APIProtocol                  string                         `json:"apiProtocol,omitempty"`
	EndpointPath                 string                         `json:"endpointPath,omitempty"`
	ExtraHeaders                 map[string]string              `json:"extraHeaders,omitempty"`
	ResponseFormat               string                         `json:"responseFormat,omitempty"`
	RequestTemplate              string                         `json:"requestTemplate,omitempty"`
	ResponseJSONPointer          string                         `json:"responseJSONPointer,omitempty"`
	AuthHeader                   string                         `json:"authHeader,omitempty"`
	AuthPrefix                   string                         `json:"authPrefix,omitempty"`
	Model                        string                         `json:"model,omitempty"`
	ActiveConnectionProfileID    string                         `json:"activeConnectionProfileId,omitempty"`
	ConnectionProfiles           []ConnectionProfile            `json:"connectionProfiles,omitempty"`
	RoutingStrategy              string                         `json:"routingStrategy,omitempty"`
	PrimaryModel                 string                         `json:"primaryModel,omitempty"`
	SecondaryConnectionProfileID string                         `json:"secondaryConnectionProfileId,omitempty"`
	SecondaryModel               string                         `json:"secondaryModel,omitempty"`
	FallbackConnectionProfileID  string                         `json:"fallbackConnectionProfileId,omitempty"`
	FallbackModel                string                         `json:"fallbackModel,omitempty"`
	HedgeDelayMs                 int                            `json:"hedgeDelayMs,omitempty"`
	FirstTokenTimeoutMs          int                            `json:"firstTokenTimeoutMs,omitempty"`
	Prompt                    string                         `json:"prompt,omitempty"`
	DomainId                  string                         `json:"domainId,omitempty"` // 行业/岗位选择ID
	Opacity                   float64                        `json:"opacity,omitempty"`
	NoCompression             bool                           `json:"noCompression,omitempty"`
	CompressionQuality        int                            `json:"compressionQuality,omitempty"`
	Sharpening                float64                        `json:"sharpening,omitempty"`
	Grayscale                 bool                           `json:"grayscale,omitempty"`
	KeepContext               bool                           `json:"keepContext,omitempty"`
	InterruptThinking         bool                           `json:"interruptThinking,omitempty"`
	ScreenshotMode            string                         `json:"screenshotMode,omitempty"`
	OutputMode                string                         `json:"outputMode,omitempty"` // desktop | mobile | dual（见 _dev/changes/001）
	ResumePath                string                         `json:"resumePath,omitempty"`
	ResumeContent             string                         `json:"resumeContent,omitempty"`
	Shortcuts                 map[string]shortcut.KeyBinding `json:"shortcuts,omitempty"`

	// 辅助模型（用于总结对话生成问题导图）
	AssistantModel string `json:"assistantModel,omitempty"`

	// 窗口尺寸
	WindowWidth  int `json:"windowWidth,omitempty"`
	WindowHeight int `json:"windowHeight,omitempty"`

	// 主题（light / dark）
	Theme string `json:"theme,omitempty"`
}

const DefaultModel = ""

func NewDefaultConfig() Config {
	return Config{
		APIKey:              "",
		BaseURL:             "https://api.openai.com/v1",
		ConnectionMode:      ConnectionModeDirect,
		APIProtocol:         string(protocol.OpenAIChat),
		EndpointPath:        "/chat/completions",
		ExtraHeaders:        map[string]string{},
		ResponseFormat:      ResponseFormatText,
		RequestTemplate:     "",
		ResponseJSONPointer: "",
		AuthHeader:          "",
		AuthPrefix:          "",
		Model:                        DefaultModel,
		ConnectionProfiles:           []ConnectionProfile{},
		RoutingStrategy:              RoutingStrategySingle,
		SecondaryConnectionProfileID: "",
		FallbackConnectionProfileID:  "",
		HedgeDelayMs:                 DefaultHedgeDelayMs,
		FirstTokenTimeoutMs:          DefaultFirstTokenTimeoutMs,
		ResumePath:          "",
		Prompt:              "",
		DomainId:            "general-assistant", // 默认选择通用的
		Opacity:             1.0,
		KeepContext:         false,
		InterruptThinking:   false,
		ScreenshotMode:      "fullscreen", // 默认全屏截图，确保捕获完整内容
		OutputMode:          "desktop",    // 默认 desktop：仅桌面输出（见 _dev/changes/001）
		NoCompression:       false,        // 保持压缩以减小文件大小
		CompressionQuality:  92,           // 高质量压缩，确保 AI 清晰识别文字
		Sharpening:          0.3,          // 适度锐化，增强文字边缘清晰度
		Grayscale:           false,        // 保持彩色，某些场景颜色有意义
		ResumeContent:       "",

		Shortcuts: getDefaultShortcuts(),

		// 辅助模型
		AssistantModel: "",

		// 窗口尺寸默认值
		WindowWidth:  0,
		WindowHeight: 0,

		// 主题默认值
		Theme: "light",
	}
}

// getDefaultShortcuts 根据平台返回默认快捷键配置
func getDefaultShortcuts() map[string]shortcut.KeyBinding {
	return getDefaultShortcutsForOS(runtime.GOOS)
}

func getDefaultShortcutsForOS(goos string) map[string]shortcut.KeyBinding {
	if goos == "darwin" {
		// macOS 使用简化的快捷键（不依赖 Windows VK 码）
		return map[string]shortcut.KeyBinding{
			"solve":         {ComboID: "Cmd+1", KeyName: "⌘1"},
			"send":          {ComboID: "Cmd+J", KeyName: "⌘J"},
			"send_fast":     {ComboID: "Cmd+Shift+J", KeyName: "⌘⇧J"},
			"cancel_solve":  {ComboID: "Cmd+Shift+X", KeyName: "⌘⇧X"},
			"delete":        {ComboID: "Cmd+D", KeyName: "⌘D"},
			"toggle":        {ComboID: "Cmd+2", KeyName: "⌘2"},
			"clickthrough":  {ComboID: "Cmd+3", KeyName: "⌘3"},
			"toggle_window": {ComboID: "Cmd+4", KeyName: "⌘4"}, // 003：macOS 非目标，仅占位维持 map 一致
			"move_up":       {ComboID: "Cmd+Option+Up", KeyName: "⌘⌥↑"},
			"move_down":     {ComboID: "Cmd+Option+Down", KeyName: "⌘⌥↓"},
			"move_left":     {ComboID: "Cmd+Option+Left", KeyName: "⌘⌥←"},
			"move_right":    {ComboID: "Cmd+Option+Right", KeyName: "⌘⌥→"},
			"scroll_up":          {ComboID: "Cmd+Option+Shift+Up", KeyName: "⌘⌥⇧↑"},
			"scroll_down":        {ComboID: "Cmd+Option+Shift+Down", KeyName: "⌘⌥⇧↓"},
			"cycle_routing_mode": {ComboID: "Cmd+Shift+M", KeyName: "⌘⇧M"},
		}
	}
	// Windows 默认快捷键
	return map[string]shortcut.KeyBinding{
		"screenshot":           {ComboID: "119", KeyName: "F8"},
		"send":                 {ComboID: "74+162", KeyName: "Ctrl+J"},
		"send_fast":            {ComboID: "74+160+162", KeyName: "Ctrl+Shift+J"},
		"cancel_solve":         {ComboID: "88+160+162", KeyName: "Ctrl+Shift+X"},
		"delete":               {ComboID: "68+162", KeyName: "Ctrl+D"},
		"toggle":               {ComboID: "120", KeyName: "F9"},
		"clickthrough":         {ComboID: "121", KeyName: "F10"},
		"toggle_window":        {ComboID: "72+160+162", KeyName: "Ctrl+Shift+H"}, // 003：窗口实体隐藏/恢复
		"move_up":              {ComboID: "38+164", KeyName: "Alt+↑"},
		"move_down":            {ComboID: "40+164", KeyName: "Alt+↓"},
		"move_left":            {ComboID: "37+164", KeyName: "Alt+←"},
		"move_right":           {ComboID: "39+164", KeyName: "Alt+→"},
		"scroll_up":            {ComboID: "33+164", KeyName: "Alt+PgUp"},
		"scroll_down":          {ComboID: "34+164", KeyName: "Alt+PgDn"},
		"clear_mobile_display": {ComboID: "67+160", KeyName: "Shift+C"},
		"start_next_exam":      {ComboID: "78+160+162", KeyName: "Ctrl+Shift+N"},
		"cycle_routing_mode":   {ComboID: "77+160+162", KeyName: "Ctrl+Shift+M"},
	}
}

func migrateDefaultShortcut(cfg *Config, action string, binding shortcut.KeyBinding, explicitlyConfigured bool) {
	if cfg.Shortcuts == nil {
		cfg.Shortcuts = make(map[string]shortcut.KeyBinding)
	}
	if explicitlyConfigured {
		return
	}
	for other, existing := range cfg.Shortcuts {
		if other != action && existing.ComboID != "" && existing.ComboID == binding.ComboID {
			cfg.Shortcuts[action] = shortcut.KeyBinding{}
			return
		}
	}
	cfg.Shortcuts[action] = binding
}

func migrateStartNextExamShortcut(cfg *Config, explicitlyConfigured bool) {
	if runtime.GOOS != "windows" || explicitlyConfigured {
		return
	}
	if cfg.Shortcuts == nil {
		cfg.Shortcuts = make(map[string]shortcut.KeyBinding)
	}

	const action = "start_next_exam"
	defaultBinding := shortcut.KeyBinding{ComboID: "78+160+162", KeyName: "Ctrl+Shift+N"}
	for otherAction, binding := range cfg.Shortcuts {
		if otherAction != action && binding.ComboID == defaultBinding.ComboID {
			cfg.Shortcuts[action] = shortcut.KeyBinding{}
			return
		}
	}
	cfg.Shortcuts[action] = defaultBinding
}

func migrateClearMobileDisplayShortcut(cfg *Config, explicitlyConfigured bool) {
	if runtime.GOOS != "windows" {
		return
	}
	if cfg.Shortcuts == nil {
		cfg.Shortcuts = make(map[string]shortcut.KeyBinding)
	}

	const action = "clear_mobile_display"
	defaultBinding := shortcut.KeyBinding{ComboID: "67+160", KeyName: "Shift+C"}
	currentBinding := cfg.Shortcuts[action]
	if explicitlyConfigured && currentBinding.ComboID != "" && currentBinding.ComboID != defaultBinding.ComboID {
		return
	}

	defaultOwnerExists := false
	for otherAction, binding := range cfg.Shortcuts {
		if otherAction != action && binding.ComboID == defaultBinding.ComboID {
			defaultOwnerExists = true
		}
	}
	if explicitlyConfigured && currentBinding.ComboID == "" && !defaultOwnerExists {
		return
	}

	for otherAction, binding := range cfg.Shortcuts {
		if otherAction != action && binding.ComboID == defaultBinding.ComboID {
			cfg.Shortcuts[otherAction] = shortcut.KeyBinding{}
		}
	}
	cfg.Shortcuts[action] = defaultBinding
}

func (c *Config) ToJSON() string {
	data, _ := json.MarshalIndent(c, "", "  ")
	return string(data)
}

func (c *Config) Validate() error {
	if _, err := c.NormalizedConnectionSettings(); err != nil {
		return err
	}
	if err := ValidateRoutingSettings(*c); err != nil {
		return err
	}
	if c.ScreenshotMode != "" && c.ScreenshotMode != "fullscreen" && c.ScreenshotMode != "window" {
		return &ValidationError{Field: "screenshotMode", Message: "截图模式必须是 'fullscreen' 或 'window'"}
	}
	if c.OutputMode != "" && c.OutputMode != "desktop" && c.OutputMode != "mobile" && c.OutputMode != "dual" {
		return &ValidationError{Field: "outputMode", Message: "输出模式必须是 'desktop' / 'mobile' / 'dual'"}
	}
	if c.Opacity < 0 || c.Opacity > 1 {
		return &ValidationError{Field: "opacity", Message: "透明度必须在 0-1 之间"}
	}
	if c.CompressionQuality < 1 || c.CompressionQuality > 100 {
		return &ValidationError{Field: "compressionQuality", Message: "压缩质量必须在 1-100 之间"}
	}
	return nil
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
