<template>
  <TopBar @openSettings="openSettingsTab" />

  <div v-if="updateBanner.visible" class="update-banner" role="status">
    <span class="update-banner-text">
      发现新版本 <strong>v{{ updateBanner.latestVersion }}</strong>（当前 v{{ updateBanner.currentVersion }}）
    </span>
    <div class="update-banner-actions">
      <button class="update-banner-btn primary" @click="openReleasePage">前往更新</button>
      <button class="update-banner-btn" @click="updateBanner.visible = false">稍后</button>
    </div>
  </div>

  <WelcomeView v-if="!ui.hasStarted && solution.history.length === 0" />
  <SolveView v-else />

  <ScreenshotDock />
  <SettingsModal />
  <QuestionBankPanel />
  <QuestionBankExportModal />
  <MobileActionConfirm />
  <NextExamConfirm />

  <Teleport to="body">
    <Transition name="overlay-fade">
      <div v-if="ui.showResumeWarning" class="overlay">
        <div class="warn-dialog">
          <div class="warn-icon-wrap">
            <Icon name="alert-triangle" :size="32" class="warn-svg-icon" />
          </div>
          <div class="warn-title">简历尚未解析</div>
          <p class="warn-desc">你已选择简历文件，但还没有解析成 Markdown。继续解题会跳过简历内容，建议先在设置中完成解析。</p>
          <div class="warn-actions">
            <button class="btn btn-ghost" @click="cancelSolve">取消</button>
            <button class="btn btn-accent" @click="continueSolve">继续解题</button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>

  <div id="toast-container">
    <div v-for="(t, i) in ui.toasts" :key="t.id || i" class="toast" :class="[t.type, { show: t.show }]">
      <span class="toast-icon" aria-hidden="true"></span>
      <span>{{ t.text }}</span>
    </div>
  </div>

  <div class="disclaimer">Q-Solver 的回答仅供参考。</div>

  <ResizeHandle />
</template>

<script setup>
import { onMounted, onBeforeUnmount, reactive } from 'vue'
import TopBar from './components/TopBar.vue'
import WelcomeView from './components/WelcomeView.vue'
import SolveView from './components/SolveView.vue'
import ScreenshotDock from './components/ScreenshotDock.vue'
import SettingsModal from './components/SettingsModal.vue'
import QuestionBankPanel from './components/QuestionBankPanel.vue'
import QuestionBankExportModal from './components/QuestionBankExportModal.vue'
import MobileActionConfirm from './components/MobileActionConfirm.vue'
import NextExamConfirm from './components/NextExamConfirm.vue'
import { useQuestionBankStore } from './stores/questionbank'
import { useRAGStore } from './stores/rag'
import ResizeHandle from './components/ResizeHandle.vue'
import Icon from './components/Icon.vue'

import { useUIStore } from './stores/ui'
import { useSettingsStore } from './stores/settings'
import { useSolutionStore } from './stores/solution'
import { useMobileStore } from './stores/mobile'
import { on, off } from './services/events'
import { api } from './services/api'
import { initCodeBlockInteractions } from './utils/markdown-latex'

const ui = useUIStore()
const settingsStore = useSettingsStore()
const solution = useSolutionStore()
const questionBank = useQuestionBankStore()
const rag = useRAGStore()
const mobile = useMobileStore()

function openSettingsTab(tab) {
  settingsStore.openSettings()
  if (typeof tab === 'string' && tab) {
    ui.activeTab = tab
  }
}

const updateBanner = reactive({
  visible: false,
  currentVersion: '',
  latestVersion: '',
  releaseUrl: '',
})

async function openReleasePage() {
  try {
    await api.openUpdateURL(updateBanner.releaseUrl)
  } catch (error) {
    ui.showToast(`打开更新页失败：${error?.message || String(error)}`, 'error', 2500)
  }
}

async function requestMobileClearFromShortcut() {
  if (mobile.busy || mobile.pendingAction) return false
  if (!await mobile.refresh()) return false
  return mobile.requestClear()
}

function cancelSolve() {
  ui.showResumeWarning = false
}

async function continueSolve() {
  ui.showResumeWarning = false
  try {
    await api.confirmSolveWithoutResume()
  } catch (error) {
    ui.showToast(`继续解题失败：${error?.message || String(error)}`, 'error', 3500)
  }
}

onMounted(() => {
  initCodeBlockInteractions()
  questionBank.initialize()
  rag.initialize()
  on('rag-status-updated', (payload) => {
    rag.applyStatus(payload, { syncDraft: !rag.configDirty })
  })
  on('rag-index-progress', (payload) => {
    rag.applyProgress(payload)
  })
  on('rag-retrieval-result', (payload) => {
    rag.applyRetrievalEvent(payload)
  })
  on('question-bank-updated', async () => {
    await questionBank.refresh()
    if (questionBank.visible) await questionBank.loadSessions()
  })
  on('request-clear-mobile-display', requestMobileClearFromShortcut)
  on('request-start-next-exam', questionBank.requestStartNextExam)
  on('routing-mode-changed', (payload) => settingsStore.applyRoutingModeEvent(payload))

  api.getInitStatus().then(s => { ui.initStatus = s })
  on('init-status', (s) => { ui.initStatus = s })

  settingsStore.loadSettings().then(() => {
    settingsStore.resetStatus()
  })

  // 启动 2.5 秒后静默检查 GitHub 新版本，离线或失败不打扰用户
  setTimeout(async () => {
    try {
      const info = await api.checkForUpdate()
      if (info && info.hasUpdate) {
        updateBanner.currentVersion = info.currentVersion || ''
        updateBanner.latestVersion = info.latestVersion || ''
        updateBanner.releaseUrl = info.releaseUrl || ''
        updateBanner.visible = true
      }
    } catch {
      // 静默忽略网络异常
    }
  }, 2500)

  on('key-recorded', (data) => {
    if (data && data.action) {
      const recordedBinding = {
        ...(settingsStore.tempShortcuts[data.action] || {}),
        keyName: data.keyName,
        vkCode: data.comboID,
      }
      delete recordedBinding.comboID
      settingsStore.tempShortcuts[data.action] = recordedBinding
      if (settingsStore.recordingAction === data.action) {
        settingsStore.recordingText = data.keyName
      }
    }
  })

  on('shortcut-error', async (msg) => {
    ui.showToast(msg, 'error', 2000)
    const targetAction = settingsStore.recordingAction
    settingsStore.recordingAction = null
    settingsStore.recordingText = ''
    api.stopRecordingKey()
    if (!targetAction) return
    try {
      if (settingsStore.shortcuts[targetAction]?.keyName) {
        settingsStore.tempShortcuts[targetAction] = JSON.parse(JSON.stringify(settingsStore.shortcuts[targetAction]))
      } else {
        delete settingsStore.tempShortcuts[targetAction]
      }
    } catch (e) {
      console.error('回滚快捷键配置失败', e)
    }
  })

  on('shortcut-saved', (action) => {
    const draft = settingsStore.tempShortcuts[action]
    if (draft) settingsStore.shortcuts[action] = JSON.parse(JSON.stringify(draft))
    if (settingsStore.recordingAction === action) {
      settingsStore.recordingAction = null
      ui.showToast('快捷键已应用；保存全部设置后将在重启后保留', 'success')
    }
  })

  on('user-message', (screenshot) => solution.setUserScreenshot(screenshot))

  on('desktop-solve-event', (event) => {
    if (!solution.handleDesktopSolveEvent(event)) return
    if (event.event === 'request-start') {
      ui.showResumeWarning = false
      rag.clearRoundHit(event.sessionId, event.recordId)
    }
    ui.mainVisible = true
    ui.hasStarted = true
    switch (event.event) {
      case 'request-start':
      case 'solution-stream-start':
        ui.flash('solve')
        settingsStore.statusText = event.mode === 'fast' ? '快速解题中...' : '正在思考...'
        settingsStore.statusIcon = '...'
        break
      case 'solution':
        settingsStore.statusText = '解题完成'
        settingsStore.statusIcon = '✓'
        break
      case 'solution-error':
        settingsStore.statusText = '出错'
        settingsStore.statusIcon = '!'
        break
      case 'solution-cancelled':
        settingsStore.statusText = '已中断'
        settingsStore.statusIcon = '!'
        break
      case 'hidden':
        settingsStore.statusText = event.success ? '已转发到手机端' : '已转发到手机端（出错）'
        settingsStore.statusIcon = event.success ? '📱' : '!'
        break
    }
  })

  on('resume-warning-required', () => {
    ui.showResumeWarning = true
  })

  on('start-solving', proceedWithSolve)

  function proceedWithSolve() {
    solution.errorState.show = false
    ui.flash('solve')
    settingsStore.statusText = '正在思考...'
    settingsStore.statusIcon = '...'
    ui.mainVisible = true
    ui.hasStarted = true
    const s = settingsStore.settings
    if (s.keepContext && solution.history.length > 0 && solution.activeHistoryIndex === 0) {
      solution.isLoading = false
      solution.isAppending = true
      setTimeout(() => {
        const el = document.getElementById('content')
        if (el) el.scrollTop = el.scrollHeight
      }, 50)
    } else {
      solution.isLoading = true
      solution.isAppending = false
    }
  }

  on('toggle-visibility', (isVisibleToCapture) => {
    ui.flash('toggle')
    ui.isStealthMode = isVisibleToCapture
    ui.showToast(isVisibleToCapture ? '隐身模式已开启' : '隐身模式已关闭', isVisibleToCapture ? 'info' : 'success')
  })

  on('solution', (data) => {
    settingsStore.statusText = '解题完成'
    settingsStore.statusIcon = '✓'
    solution.handleSolution(data)
  })

  on('solution-hidden', (info) => {
    // 001 · OutputMode=mobile：桌面不渲染答案，终态仅复位 UI，避免卡 loading
    solution.isLoading = false
    solution.isAppending = false
    solution.isThinking = false
    if (info && info.success) {
      settingsStore.statusText = '已转发到手机端'
      settingsStore.statusIcon = '📱'
    } else {
      settingsStore.statusText = '已转发到手机端（出错）'
      settingsStore.statusIcon = '!'
    }
  })

  on('copy-code', () => {
    const old = settingsStore.statusText
    settingsStore.statusText = '已复制'
    setTimeout(() => (settingsStore.statusText = old), 2000)
  })

  on('click-through-state', (enabled) => {
    ui.isClickThrough = enabled
    const el = document.getElementById('main-interface')
    if (el) el.style.pointerEvents = enabled ? 'none' : 'auto'
  })

  on('scroll-content', (direction) => {
    const el = document.getElementById('content')
    if (!el) return
    el.scrollBy({ top: direction === 'up' ? -50 : 50, behavior: 'smooth' })
  })

  on('solution-stream-start', () => {
    ui.hasStarted = true
    solution.handleStreamStart(settingsStore.settings.keepContext)
  })

  on('solution-stream-chunk', (token) => solution.handleStreamChunk(token))
  on('solution-stream-thinking', (token) => solution.handleThinkingChunk(token))

  on('solution-error', (rawErrMsg, errorDetail) => {
    let title = '请求出错'
    let desc = rawErrMsg || '未知错误'
    const icon = 'x-circle'
    try {
      const errObj = JSON.parse(rawErrMsg)
      if (errObj.message) desc = errObj.message
      if (errObj.statusCode) title = `错误 ${errObj.statusCode}`
    } catch (_) {}
    settingsStore.statusText = '出错'
    settingsStore.statusIcon = '!'
    const detail = solution.normalizeErrorDetail(errorDetail)
    const usedInline = solution.handleInlineError({ title, desc, icon, detail })
    if (!usedInline) {
      Object.assign(solution.errorState, { show: true, title, desc, icon, rawError: rawErrMsg, showDetails: false, detail })
      solution.isLoading = false
      solution.isAppending = false
      solution.shouldOverwriteHistory = true
    }
  })

  on('solution-cancelled', () => {
    settingsStore.statusText = '已中断'
    settingsStore.statusIcon = '!'
    solution.isLoading = false
    solution.isAppending = false
    solution.isThinking = false
  })

  on('require-api-key', () => {
    if (!ui.showSettings) settingsStore.openSettings()
    ui.activeTab = 'api'
    ui.showToast('请先配置 API Key', 'warning')
  })

  on('open-settings', (tab) => {
    if (!ui.showSettings) settingsStore.openSettings()
    if (tab) ui.activeTab = tab
  })

  on('toast', (payload) => {
    if (payload && typeof payload === 'object' && typeof payload.text === 'string') {
      ui.showToast(payload.text, payload.type)
      return
    }
    ui.showToast(payload)
  })

  document.addEventListener('keydown', event => {
    if (
      event.key === 'F12' ||
      (event.ctrlKey && event.shiftKey && event.key === 'I') ||
      (event.ctrlKey && event.shiftKey && event.key === 'J') ||
      (event.ctrlKey && event.key === 'U')
    ) {
      event.preventDefault()
    }
  })
})

onBeforeUnmount(() => {
  off('rag-status-updated')
  off('rag-index-progress')
  off('rag-retrieval-result')
})
</script>

<style scoped>
.overlay {
  position: fixed;
  z-index: var(--z-modal);
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: auto;
  background: var(--surface-overlay);
  backdrop-filter: blur(6px);
}

.warn-dialog {
  background: var(--surface-elevated);
  border-radius: var(--radius-xl);
  padding: var(--sp-8);
  max-width: 380px;
  text-align: center;
  border: 1px solid var(--border-default);
  box-shadow: var(--shadow-xl);
}

.warn-icon-wrap {
  width: 56px;
  height: 56px;
  margin: 0 auto var(--sp-4);
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--warning-bg);
  border-radius: var(--radius-lg);
  border: 1px solid var(--warning-border);
}

.warn-svg-icon { color: var(--color-warning); }
.warn-title {
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
  color: var(--text-primary);
  margin-bottom: var(--sp-2);
}

.warn-desc {
  font-size: var(--text-sm);
  color: var(--text-secondary);
  line-height: var(--leading-relaxed);
  margin-bottom: var(--sp-6);
}

.warn-actions {
  display: flex;
  gap: var(--sp-3);
  justify-content: center;
}

.btn {
  padding: var(--sp-2) var(--sp-5);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
  border: none;
}

.btn-ghost {
  background: var(--surface-card);
  color: var(--text-primary);
  border: 1px solid var(--border-default);
}

.btn-ghost:hover { background: var(--surface-card-hover); }

.btn-accent {
  background: var(--accent);
  color: white;
}

.btn-accent:hover { background: var(--accent-hover); }

.overlay-fade-enter-active { transition: all 0.25s var(--ease-out); }
.overlay-fade-leave-active { transition: all 0.2s ease-in; }
.overlay-fade-enter-from,
.overlay-fade-leave-to { opacity: 0; }
.overlay-fade-enter-from .warn-dialog,
.overlay-fade-leave-to .warn-dialog { transform: scale(0.95) translateY(8px); }

.update-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 6px 12px 0;
  padding: 6px 12px;
  border-radius: var(--radius-md);
  background: var(--surface-card);
  border: 1px solid var(--accent);
  font-size: 12px;
  color: var(--text-primary);
  flex-shrink: 0;
}

.update-banner-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.update-banner-btn {
  padding: 3px 10px;
  border-radius: 6px;
  font-size: 11px;
  cursor: pointer;
  border: 1px solid var(--border-default);
  background: transparent;
  color: var(--text-primary);
}

.update-banner-btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}

.update-banner-btn.primary:hover {
  background: var(--accent-hover);
}

.disclaimer {
  text-align: center;
  font-size: 10px;
  color: var(--text-muted);
  padding: 2px 0 0;
  pointer-events: none;
  user-select: none;
  flex-shrink: 0;
  letter-spacing: 0.3px;
  opacity: 0.7;
}
</style>
