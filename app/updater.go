package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// AppVersion 当前应用版本号，可在构建时通过 -ldflags "-X Q-Solver/app.AppVersion=..." 注入。
var AppVersion = "1.2.0"

const (
	defaultUpdateRepoOwner = "Dabuguo9jiaru"
	defaultUpdateRepoName  = "Q-solver-plus"
	defaultReleasesAPIURL  = "https://api.github.com/repos/Dabuguo9jiaru/Q-solver-plus/releases/latest"
	defaultReleasesPageURL = "https://github.com/Dabuguo9jiaru/Q-solver-plus/releases"
)

// UpdateInfo 表示版本检测结果（返回给前端展示更新提醒横幅）。
type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseURL     string `json:"releaseUrl"`
	ReleaseNotes   string `json:"releaseNotes"`
	Error          string `json:"error,omitempty"`
}

type githubReleaseResponse struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

// CheckForUpdate 异步检查 GitHub 最新 Release，失败时静默返回错误字段，不阻断主流程。
func (a *App) CheckForUpdate() UpdateInfo {
	return checkForUpdateFromURL(defaultReleasesAPIURL, AppVersion, 5*time.Second)
}

// OpenUpdateURL 仅允许打开本仓库官方 GitHub Release 页面。
func (a *App) OpenUpdateURL(targetURL string) error {
	clean := strings.TrimSpace(targetURL)
	if clean == "" {
		clean = defaultReleasesPageURL
	}
	allowedPrefix := fmt.Sprintf("https://github.com/%s/%s", defaultUpdateRepoOwner, defaultUpdateRepoName)
	if !strings.HasPrefix(clean, allowedPrefix) {
		return fmt.Errorf("不支持打开非官方更新地址")
	}
	if a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, clean)
	}
	return nil
}

func checkForUpdateFromURL(apiURL, currentVersion string, timeout time.Duration) UpdateInfo {
	cur := normalizeVersion(currentVersion)
	info := UpdateInfo{
		CurrentVersion: cur,
		LatestVersion:  cur,
		HasUpdate:      false,
		ReleaseURL:     defaultReleasesPageURL,
	}

	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("User-Agent", "Q-Solver-Plus-Updater")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		info.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return info
	}

	var release githubReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		info.Error = err.Error()
		return info
	}

	latest := normalizeVersion(release.TagName)
	if latest == "" {
		return info
	}

	info.LatestVersion = latest
	if release.HTMLURL != "" {
		info.ReleaseURL = release.HTMLURL
	}
	notes := strings.TrimSpace(release.Body)
	if len([]rune(notes)) > 200 {
		info.ReleaseNotes = string([]rune(notes)[:199]) + "…"
	} else {
		info.ReleaseNotes = notes
	}
	info.HasUpdate = compareSemVer(latest, cur) > 0
	return info
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

// compareSemVer 比较版本号（a > b 返回 1，a < b 返回 -1，相等返回 0）。
// 正式版（无预发布后缀）高于同主版本号的预发布版（如 1.2.0 > 1.2.0-rc.1）。
func compareSemVer(a, b string) int {
	aCore, aPre := splitPreRelease(normalizeVersion(a))
	bCore, bPre := splitPreRelease(normalizeVersion(b))

	aParts := strings.Split(aCore, ".")
	bParts := strings.Split(bCore, ".")
	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}

	for i := 0; i < maxLen; i++ {
		var ai, bi int
		if i < len(aParts) {
			ai, _ = strconv.Atoi(aParts[i])
		}
		if i < len(bParts) {
			bi, _ = strconv.Atoi(bParts[i])
		}
		if ai > bi {
			return 1
		}
		if ai < bi {
			return -1
		}
	}

	if aPre == "" && bPre != "" {
		return 1
	}
	if aPre != "" && bPre == "" {
		return -1
	}
	return strings.Compare(aPre, bPre)
}

func splitPreRelease(v string) (string, string) {
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		return v[:idx], v[idx+1:]
	}
	return v, ""
}
