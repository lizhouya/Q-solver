package shortcut

import (
	"Q-Solver/pkg/logger"
	"fmt"
	"maps"
	"runtime"
)

type Service struct {
	manager           *Manager
	delegate          ServiceDelegate
	triggerDispatcher *serialActionDispatcher
}

// SubscribeFunc 配置变更订阅函数类型
type SubscribeFunc func(callback func(shortcuts map[string]KeyBinding))

func NewService(delegate ServiceDelegate, initialShortcuts map[string]KeyBinding, subscribe SubscribeFunc) *Service {
	s := &Service{
		manager:  NewManager(),
		delegate: delegate,
	}
	s.triggerDispatcher = newSerialActionDispatcher(s.handleTrigger)
	s.manager.OnTrigger = s.enqueueTrigger
	s.manager.OnRecord = s.handleRecord
	s.manager.OnRecordingComplete = s.handleRecordingComplete
	s.manager.OnError = func(msg string) {}

	// 初始化快捷键
	maps.Copy(s.manager.Shortcuts, initialShortcuts)

	// 自注册配置变更回调
	subscribe(func(shortcuts map[string]KeyBinding) {
		maps.Copy(s.manager.Shortcuts, shortcuts)
		logger.Println("快捷键配置已更新")
	})

	return s
}

func (s *Service) Start() {
	s.triggerDispatcher.Start()
	s.manager.Start()
}

func (s *Service) Stop() {
	s.manager.Stop()
	s.triggerDispatcher.Stop()
}

func (s *Service) GetShortcuts() map[string]KeyBinding {
	return s.manager.Shortcuts
}

func (s *Service) SetShortcuts(shortcuts map[string]KeyBinding) {
	maps.Copy(s.manager.Shortcuts, shortcuts)
}

func (s *Service) StartRecording(action string) {
	// macOS 不支持热键录制
	if runtime.GOOS == "darwin" {
		s.delegate.EmitEvent("toast", "macOS 不支持自定义快捷键，请使用预设快捷键")
		return
	}
	s.manager.StartRecording(action)
}

func (s *Service) StopRecording() {
	s.manager.StopRecording()
}

func (s *Service) enqueueTrigger(action string) {
	if !s.triggerDispatcher.Enqueue(action) {
		logger.Printf("忽略快捷键动作：调度器未运行: %s", action)
	}
}

func (s *Service) handleTrigger(action string) {
	switch action {
	case "screenshot":
		logger.Println("触发截图")
		s.delegate.TriggerScreenshot()
	case "send":
		logger.Println("触发发送")
		s.delegate.TriggerSend()
	case "send_fast":
		logger.Println("触发快速解题")
		s.delegate.EmitEvent("toast", map[string]string{
			"text": "快捷键已触发：快速解题",
			"type": "info",
		})
		s.delegate.TriggerQuickSend()
	case "cancel_solve":
		logger.Println("触发中断解题")
		if !s.delegate.CancelRunningTask() {
			s.delegate.EmitEvent("toast", map[string]string{
				"text": "当前没有正在进行的解题",
				"type": "info",
			})
		}
	case "delete":
		logger.Println("触发删除截图")
		s.delegate.EmitEvent("toast", map[string]string{
			"text": "快捷键已触发：删除截图",
			"type": "info",
		})
		s.delegate.TriggerDeleteScreenshot()
	case "toggle":
		logger.Println("切换可见性")
		s.delegate.ToggleVisibility()
	case "toggle_window":
		// 003 Phase 2：切换窗口实体可见性（Ctrl+Shift+H）。
		// 与 F9 toggle（GhostMode 防录屏隐身）正交，互不影响。
		// HWND 为空等失败仅记录日志，安全降级（不 panic / 不退出）。
		logger.Println("切换窗口可见性")
		if _, err := s.delegate.ToggleWindowVisible(); err != nil {
			logger.Printf("切换窗口可见性失败: %v", err)
		}
	case "clickthrough":
		logger.Println("切换鼠标穿透")
		enabled, err := s.delegate.ToggleClickThrough()
		if err != nil {
			logger.Printf("切换鼠标穿透失败: %v", err)
			s.delegate.EmitEvent("toast", map[string]string{
				"text": "鼠标穿透切换失败",
				"type": "error",
			})
			return
		}
		if enabled {
			s.delegate.EmitEvent("toast", map[string]string{
				"text": "鼠标穿透：已开启",
				"type": "success",
			})
		} else {
			s.delegate.EmitEvent("toast", map[string]string{
				"text": "鼠标穿透：已关闭",
				"type": "info",
			})
		}
	case "move_up":
		s.delegate.MoveWindow(0, -10)
	case "move_down":
		s.delegate.MoveWindow(0, 10)
	case "move_left":
		s.delegate.MoveWindow(-10, 0)
	case "move_right":
		s.delegate.MoveWindow(10, 0)
	case "scroll_up":
		s.delegate.ScrollContent("up")
	case "scroll_down":
		s.delegate.ScrollContent("down")
	case "clear_mobile_display":
		s.delegate.EmitEvent("request-clear-mobile-display")
	case "start_next_exam":
		s.delegate.EmitEvent("request-start-next-exam")
	case "cycle_routing_mode":
		if cycler, ok := s.delegate.(interface{ CycleRoutingMode() }); ok {
			cycler.CycleRoutingMode()
		} else {
			s.delegate.EmitEvent("request-cycle-routing-mode")
		}
	}
}

func (s *Service) handleRecord(action string, keyName string, comboID string) {
	s.delegate.EmitEvent("key-recorded", map[string]string{
		"action":  action,
		"keyName": keyName,
		"comboID": comboID,
	})
	logger.Printf("快捷键录制预览: %s -> %s->%s\n", action, keyName, comboID)
}

func (s *Service) handleRecordingComplete(action string, keyName string, comboID string) {
	for act, binding := range s.manager.Shortcuts {
		if binding.ComboID == comboID && act != action {
			s.delegate.EmitEvent("shortcut-error", fmt.Sprintf("快捷键冲突：该组合键已被“%s”占用，请重新输入", act))
			logger.Printf("快捷键录制失败，冲突: %s -> %s\n", action, keyName)
			return
		}
	}

	s.manager.Shortcuts[action] = KeyBinding{
		ComboID: comboID,
		KeyName: keyName,
	}
	s.delegate.EmitEvent("shortcut-saved", action)
	logger.Printf("快捷键录制完成: %s -> %s->%s\n", action, keyName, comboID)
}
