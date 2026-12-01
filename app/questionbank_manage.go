package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"Q-Solver/pkg/questionbank"
)

// RenameQuestionBankSession 修改指定分段的显示名称并立即落盘。
func (a *App) RenameQuestionBankSession(id, name string) (questionbank.SessionInfo, error) {
	b := a.questionBank
	if b == nil {
		return questionbank.SessionInfo{}, fmt.Errorf("题库服务不可用")
	}
	b.mu.Lock()
	if err := a.bankAvailableLocked(); err != nil {
		b.mu.Unlock()
		return questionbank.SessionInfo{}, err
	}
	info, err := b.store.RenameSession(id, name)
	if err == nil {
		b.message = "分段名称已更新"
	}
	b.mu.Unlock()
	if err != nil {
		return questionbank.SessionInfo{}, err
	}
	a.notifyQuestionBank()
	return info, nil
}

// UpdateQuestionBankSessionInfo 修改指定分段的名称、招聘单位、出题方与题目类型并立即落盘。
func (a *App) UpdateQuestionBankSessionInfo(id string, meta questionbank.NextSegmentMeta) (questionbank.SessionInfo, error) {
	b := a.questionBank
	if b == nil {
		return questionbank.SessionInfo{}, fmt.Errorf("题库服务不可用")
	}
	b.mu.Lock()
	if err := a.bankAvailableLocked(); err != nil {
		b.mu.Unlock()
		return questionbank.SessionInfo{}, err
	}
	info, err := b.store.UpdateSessionInfo(id, meta)
	if err == nil {
		b.message = "分段信息已更新"
	}
	b.mu.Unlock()
	if err != nil {
		return questionbank.SessionInfo{}, err
	}
	a.notifyQuestionBank()
	return info, nil
}

// DeleteQuestionBankSession 永久删除已归档的历史分段（需显式确认；严禁删除活动/待恢复分段）。
func (a *App) DeleteQuestionBankSession(id string, confirmed bool) error {
	if !confirmed {
		return fmt.Errorf("请先确认后再删除历史分段")
	}
	b := a.questionBank
	if b == nil {
		return fmt.Errorf("题库服务不可用")
	}
	b.mu.Lock()
	if err := a.bankAvailableLocked(); err != nil {
		b.mu.Unlock()
		return err
	}
	err := b.store.DeleteArchivedSession(id)
	if err == nil {
		b.message = "历史分段已从本地永久删除"
	}
	b.mu.Unlock()
	if err != nil {
		return err
	}
	a.notifyQuestionBank()
	return nil
}

// DeleteQuestionBankRecord 永久删除指定分段中的单条轮次记录（需显式确认），
// 若属于当前活动分段则同步重建模型上下文。
func (a *App) DeleteQuestionBankRecord(sessionID, recordID string, confirmed bool) (questionbank.SessionInfo, error) {
	if !confirmed {
		return questionbank.SessionInfo{}, fmt.Errorf("请先确认后再删除该轮记录")
	}
	a.conversationMu.Lock()
	if a.taskManager != nil && a.taskManager.HasInFlightTask() {
		a.conversationMu.Unlock()
		return questionbank.SessionInfo{}, fmt.Errorf("请等待解题任务完成后再删除轮次记录")
	}
	b := a.questionBank
	if b == nil {
		a.conversationMu.Unlock()
		return questionbank.SessionInfo{}, fmt.Errorf("题库服务不可用")
	}
	b.mu.Lock()
	if err := a.bankAvailableLocked(); err != nil {
		b.mu.Unlock()
		a.conversationMu.Unlock()
		return questionbank.SessionInfo{}, err
	}
	if b.operation == "organizing" || b.operation == "exporting" {
		b.mu.Unlock()
		a.conversationMu.Unlock()
		return questionbank.SessionInfo{}, fmt.Errorf("请等待整理或导出完成后再删除轮次记录")
	}

	info, err := b.store.DeleteRecord(sessionID, recordID)
	if err != nil {
		b.mu.Unlock()
		a.conversationMu.Unlock()
		return questionbank.SessionInfo{}, err
	}

	current, _ := b.store.Snapshot()
	if current != nil && current.ID == info.ID {
		a.invalidateSolveRetryLocked()
		if info.Count == 0 {
			if a.solver != nil {
				a.solver.ClearHistory()
			}
			a.conversationRefs = nil
			a.clearFallbackQuestionTypeLocked()
		} else {
			_ = a.restoreCurrentQuestionBankConversationLocked(b)
		}
	}
	b.message = "已删除该轮记录"
	b.mu.Unlock()
	a.conversationMu.Unlock()

	a.notifyQuestionBank()
	return info, nil
}

// OpenQuestionBankExportDirectory 使用系统文件管理器打开已存在的导出文件夹。
func (a *App) OpenQuestionBankExportDirectory(dir string) error {
	clean := filepath.Clean(strings.TrimSpace(dir))
	if clean == "" || clean == "." {
		return fmt.Errorf("导出路径为空")
	}
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("导出文件夹不存在或无法访问")
	}
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", clean)
	case "darwin":
		cmd = exec.Command("open", clean)
	default:
		cmd = exec.Command("xdg-open", clean)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开导出文件夹: %w", err)
	}
	return nil
}
