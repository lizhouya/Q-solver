package app

import (
	"Q-Solver/pkg/common"
	"Q-Solver/pkg/config"
	"Q-Solver/pkg/llm"
	"Q-Solver/pkg/logger"
	"Q-Solver/pkg/rag"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var errRAGUnavailable = errors.New("知识库服务不可用")

type RAGRetrievalEvent struct {
	Epoch     uint64 `json:"epoch"`
	SessionID string `json:"sessionId"`
	RecordID  string `json:"recordId"`
	HitCount  int    `json:"hitCount"`
	rag.RetrievalOutcome
}

func (a *App) startRAG() {
	a.ragMu.Lock()
	if a.ragStartup != nil || a.ragClosing {
		a.ragMu.Unlock()
		return
	}
	done := make(chan struct{})
	a.ragStartup = done
	a.ragMu.Unlock()

	go func() {
		defer close(done)
		dir, err := os.UserConfigDir()
		if err != nil {
			logger.Println("RAG：无法获取用户配置目录")
			return
		}
		service, err := rag.NewService(filepath.Join(dir, common.AppName), a.resolveRAGProfile, rag.Callbacks{
			Status:   func(status rag.Status) { a.emitRAGEvent("rag-status-updated", status) },
			Progress: func(progress rag.IndexProgress) { a.emitRAGEvent("rag-index-progress", progress) },
		})
		if err != nil {
			logger.Println("RAG：", err)
		}
		a.ragMu.Lock()
		if a.ragClosing {
			a.ragMu.Unlock()
			_ = service.Close()
			return
		}
		a.ragService = service
		a.ragMu.Unlock()
		a.emitRAGEvent("rag-status-updated", service.Status())
	}()
}
func (a *App) emitRAGEvent(name string, payload any) {
	a.ragMu.RLock()
	active := !a.ragClosing && a.ragService != nil
	a.ragMu.RUnlock()
	if active {
		a.EmitEvent(name, payload)
	}
}
func (a *App) closeRAG() {
	a.ragMu.Lock()
	a.ragClosing = true
	service, done := a.ragService, a.ragStartup
	a.ragService = nil
	a.ragMu.Unlock()
	if service != nil {
		if err := service.Close(); err != nil {
			logger.Println("RAG：", err)
		}
	}
	if done != nil {
		<-done
	}
}
func (a *App) ragServiceForUse() *rag.Service {
	a.ragMu.RLock()
	defer a.ragMu.RUnlock()
	return a.ragService
}
func (a *App) resolveRAGProfile(id string) (config.Config, bool) {
	if a.configManager == nil {
		return config.Config{}, false
	}
	cfg := a.configManager.Get()
	id = strings.TrimSpace(id)
	if id == "" {
		if strings.TrimSpace(cfg.BaseURL) == "" {
			return config.Config{}, false
		}
		return cfg, true
	}
	if id == config.LegacyConnectionProfileID && len(cfg.ConnectionProfiles) == 0 {
		return cfg, true
	}
	profile, ok := config.FindConnectionProfile(cfg, id)
	if !ok {
		return config.Config{}, false
	}
	config.ApplyProfileToActiveConnection(&cfg, profile)
	return cfg, true
}

func (a *App) GetRAGStatus() rag.Status {
	if service := a.ragServiceForUse(); service != nil {
		return service.Status()
	}
	return rag.Status{Config: rag.DefaultConfig(), OCRStatus: "unavailable", Documents: []rag.DocumentRecord{}}
}
func (a *App) GetRAGConfig() rag.Config {
	if service := a.ragServiceForUse(); service != nil {
		return service.Config()
	}
	return rag.DefaultConfig()
}
func (a *App) SaveRAGConfig(cfg rag.Config) (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.SaveConfig(cfg)
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) SetRAGEnabled(enabled bool) (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.SetEnabled(enabled)
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) SelectRAGFiles() ([]string, error) {
	if a.ctx == nil {
		return nil, errRAGUnavailable
	}
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "选择知识库文件",
		Filters: []runtime.FileFilter{{DisplayName: "知识库文件", Pattern: "*.md;*.txt;*.json;*.csv;*.docx;*.pdf"}},
	})
	if paths == nil && err == nil {
		paths = []string{}
	}
	return paths, err
}
func (a *App) SelectRAGDirectory() (string, error) {
	if a.ctx == nil {
		return "", errRAGUnavailable
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择知识库文件夹"})
}
func (a *App) AddRAGPaths(paths []string) (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.AddPaths(paths)
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) RemoveRAGPath(path string) (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.RemovePath(path)
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) ClearRAGSources() (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.ClearSources()
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) RebuildRAGIndex() (rag.Status, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.Rebuild()
	}
	return a.GetRAGStatus(), errRAGUnavailable
}
func (a *App) ParseRAGPDFWithModel(path string) (rag.Status, error) {
	service := a.ragServiceForUse()
	if service == nil || a.configManager == nil {
		return a.GetRAGStatus(), errRAGUnavailable
	}
	cfg := a.configManager.Get()
	provider, err := llm.NewProvider(cfg)
	if err != nil {
		return service.Status(), errors.New("PDF 模型服务不可用")
	}
	return service.ParsePDFWithModel(a.ragContext(), path, provider, cfg.Model)
}
func (a *App) SearchRAGPreview(query string) ([]rag.SearchResult, error) {
	if service := a.ragServiceForUse(); service != nil {
		return service.SearchPreview(a.ragContext(), query)
	}
	return nil, errRAGUnavailable
}
func (a *App) ragContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}
