<template>
  <div id="main-interface" class="main-interface" :class="{ visible: ui.mainVisible }">
    <!-- Left Panel - History -->
    <div class="left-panel" id="history-list" :class="{ collapsed: isHistoryCollapsed }">
      <div class="panel-header">
        <span v-if="!isHistoryCollapsed" class="panel-title">历史记录</span>
        <button class="toggle-btn" @click="isHistoryCollapsed = !isHistoryCollapsed"
          :title="isHistoryCollapsed ? '展开' : '收起'">
          <Icon :name="isHistoryCollapsed ? 'panel-right' : 'panel-left'" :size="14" />
        </button>
      </div>
      <div class="history-content" v-show="!isHistoryCollapsed">
        <div v-if="solution.historyEntries.length === 0" class="history-empty">
          <Icon name="file" :size="20" class="empty-icon" />
          <span class="empty-text">暂无记录</span>
        </div>
        <HistoryItem v-for="(entry, idx) in solution.historyEntries" :key="entry.key"
          :summary="entry.summary"
          :time="entry.time"
          :isActive="solution.isHistoryEntrySelected(entry)"
          :isFirst="idx === 0"
          :isWritable="entry.parent.isWritable === true"
          :deletable="!(entry.parent.isWritable && (solution.isLoading || solution.isAppending || solution.isThinking))"
          :roundDeletable="!isEntryBusy(entry)"
          :roundLabel="entry.roundLabel"
          @select="solution.selectHistoryEntry(entry)"
          @delete="solution.deleteHistory(entry.sessionIndex)"
          @delete-round="handleDeleteRound(entry)"
          @export-image="solution.exportImage(entry.sessionIndex)" />
      </div>
    </div>

    <!-- Right Panel - Content -->
    <div class="right-panel">
      <!-- Persistent Segment Header (visible for both empty and populated segments) -->
      <div v-if="activeSessionHeader" class="session-header-wrap">
        <div v-if="solution.currentHistoryItem?.contextWarning" class="context-warning" role="status">
          {{ solution.currentHistoryItem.contextWarning }}
        </div>
        <div class="session-heading">
          <div class="session-heading-copy">
            <div class="session-heading-main">
              <strong>{{ activeSessionHeader.name }}</strong>
              <span
                v-if="activeSegmentQuestionType"
                class="segment-type-badge"
                :title="activeSegmentQuestionType.guidance ? `当前分段题型记忆：${activeSegmentQuestionType.typeName}\n作答要求：${activeSegmentQuestionType.guidance}` : `当前分段题型记忆：${activeSegmentQuestionType.typeName}`"
              >
                题型记忆：{{ activeSegmentQuestionType.typeName }}
              </span>
              <span class="session-state-tag">{{ activeSessionHeader.isWritable ? '后台当前分段' : '只读查看' }}</span>
              <span class="session-count-tag">
                {{ activeSessionHeader.count > 0 ? `${activeSessionHeader.count} 次提交` : '0 次提交 · 待首题写入' }}
              </span>
            </div>
            <div v-if="activeSessionMetaChips.length" class="session-meta-row">
              <span v-for="chip in activeSessionMetaChips" :key="chip" class="session-meta-chip">{{ chip }}</span>
            </div>
          </div>
          <div class="session-actions">
            <button
              v-if="canEditActiveSessionMeta"
              type="button"
              class="session-action-btn"
              :disabled="questionBank.busy"
              title="编辑分段名称、招聘单位、出题方与题目类型"
              @click="toggleSessionEdit"
            >
              <Icon name="edit" :size="13" />
              <span>编辑信息</span>
            </button>
            <template v-if="activeSessionHeader.isWritable">
              <button
                type="button"
                class="session-action-btn"
                :class="{ busy: questionBank.busy }"
                :disabled="!questionBank.canExportCurrent || questionBank.busy"
                :title="segmentExportTitle"
                @click="questionBank.exportCurrent"
              >
                <Icon :name="questionBank.busy ? 'loader' : 'download'" :size="13" :spinning="questionBank.busy" />
                <span>{{ segmentExportLabel }}</span>
              </button>
              <button
                v-if="questionBank.canEndCurrent"
                type="button"
                class="session-action-btn"
                :disabled="questionBank.busy"
                title="封存当前段；下一次解题会自动建立新段"
                @click="questionBank.splitCurrent"
              >
                <Icon name="check-circle" :size="13" />
                <span>结束本段</span>
              </button>
              <button
                type="button"
                class="session-action-btn session-action-accent"
                :class="{ busy: questionBank.nextExamSubmitting }"
                :disabled="questionBank.busy || questionBank.nextExamPending || questionBank.nextExamSubmitting"
                title="封存当前段并清理本机运行态，准备开始下一套笔试"
                @click="questionBank.requestStartNextExam"
              >
                <Icon name="refresh" :size="13" :spinning="questionBank.nextExamSubmitting" />
                <span>{{ questionBank.nextExamSubmitting ? '切换中…' : '开始下一套' }}</span>
              </button>
            </template>
            <template v-else-if="activeSessionHeader.sessionId">
              <button
                type="button"
                class="session-action-btn session-action-accent"
                :disabled="questionBank.busy || Boolean(questionBank.continueSessionWorking)"
                title="恢复此历史分段为当前活动段"
                @click="questionBank.continueSession(activeSessionHeader.sessionId)"
              >
                <span>{{ questionBank.continueSessionWorking === activeSessionHeader.sessionId ? '切换中…' : '继续此分段' }}</span>
              </button>
              <button
                type="button"
                class="session-action-btn"
                :disabled="questionBank.busy"
                title="导出当前查看的这一历史分段"
                @click="questionBank.exportSession(activeSessionHeader.sessionId)"
              >
                <Icon name="download" :size="13" />
                <span>导出此分段</span>
              </button>
            </template>
          </div>
        </div>

        <div v-if="editingSessionMeta" class="session-edit-bar">
          <div class="session-edit-grid">
            <label class="session-edit-field session-edit-field-wide">
              <span>分段名称（必填）</span>
              <input
                v-model="sessionMetaForm.name"
                type="text"
                maxlength="120"
                placeholder="例如：华为销服_综合"
                :disabled="questionBank.busy"
                @keydown.enter.prevent="submitSessionEdit"
                @keydown.esc.stop.prevent="cancelSessionEdit"
              />
            </label>
            <label class="session-edit-field">
              <span>招聘单位</span>
              <input
                v-model="sessionMetaForm.company"
                type="text"
                maxlength="120"
                placeholder="可选，如：华为"
                :disabled="questionBank.busy"
                @keydown.enter.prevent="submitSessionEdit"
                @keydown.esc.stop.prevent="cancelSessionEdit"
              />
            </label>
            <label class="session-edit-field">
              <span>出题方</span>
              <input
                v-model="sessionMetaForm.issuer"
                type="text"
                maxlength="120"
                placeholder="可选，如：牛客/北森"
                :disabled="questionBank.busy"
                @keydown.enter.prevent="submitSessionEdit"
                @keydown.esc.stop.prevent="cancelSessionEdit"
              />
            </label>
            <label class="session-edit-field">
              <span>题目类型</span>
              <input
                v-model="sessionMetaForm.type"
                type="text"
                maxlength="120"
                placeholder="可选，如：英语、综合测评"
                :disabled="questionBank.busy"
                @keydown.enter.prevent="submitSessionEdit"
                @keydown.esc.stop.prevent="cancelSessionEdit"
              />
            </label>
          </div>
          <div class="session-edit-actions">
            <button type="button" class="session-action-btn session-action-accent" :disabled="questionBank.busy || !sessionMetaForm.name.trim()" @click="submitSessionEdit">保存</button>
            <button type="button" class="session-action-btn" :disabled="questionBank.busy" @click="cancelSessionEdit">取消</button>
          </div>
        </div>
      </div>

      <!-- Empty state -->
      <EmptyState v-if="solution.historyEntries.length === 0 && !solution.isLoading && !solution.errorState.show"
        :shortcut="settingsStore.solveShortcut"
        :sendShortcut="settingsStore.sendShortcut"
        :segmentName="activeSessionHeader?.name || ''"
        :segmentMetaText="activeSessionMetaChips.join(' · ')" />

      <!-- Error state -->
      <ErrorView v-else-if="solution.errorState.show"
        :errorState="solution.errorState"
        :can-retry="activeRound?.canRetry === true"
        :busy="solution.solveControlBusy"
        @retry="retryRound(activeRound)" />

      <!-- Loading state (initial) -->
      <div v-else-if="solution.isViewingStreamTarget && solution.isLoading && !solution.isThinking && solution.currentRounds.length <= 1 && !hasAnyContent" class="loading-state">
        <LoadingView />
        <SolveControls
          :mode="activeRound?.mode || solution.currentSolveMode"
          :running="true"
          :cancelling="activeRound?.status === 'cancelling'"
          :busy="solution.solveControlBusy"
          :cancel-shortcut="settingsStore.cancelSolveShortcut"
          @cancel="cancelCurrentSolve"
        />
      </div>

      <!-- Content area -->
      <div v-else id="content" class="content-area md-body">
        <template v-for="(round, idx) in solution.currentRounds" :key="round.recordId || round.localId || idx">
          <div class="chat-round">
            <RoundScreenshots
              :round="round"
              :scope-key="roundScopeKey(round, idx)"
              @load="solution.loadRoundImage"
            />
            <!-- RAG retrieval summary -->
            <div v-if="roundRagHit(round)" class="rag-round-chip">
              <button
                type="button"
                class="rag-round-chip-btn"
                :class="{ degraded: roundRagHit(round).degraded }"
                @click="rag.toggleRoundHitExpand(roundRagKey(round, idx))"
              >
                <span>{{ formatRagRoundLabel(roundRagHit(round)) }}</span>
                <Icon
                  v-if="roundRagHit(round).hits.length > 0"
                  :name="rag.expandedHitKeys[roundRagKey(round, idx)] ? 'chevron-up' : 'chevron-down'"
                  :size="12"
                />
              </button>
              <div
                v-if="rag.expandedHitKeys[roundRagKey(round, idx)] && roundRagHit(round).hits.length > 0"
                class="rag-round-hit-list"
              >
                <div v-for="(h, hIdx) in roundRagHit(round).hits" :key="h.chunkId || hIdx" class="rag-round-hit-item">
                  <div class="rag-round-hit-meta">
                    <strong>{{ h.sourceTitle }}</strong>
                    <span v-if="h.section">· {{ h.section }}</span>
                    <span class="rag-round-hit-score">{{ Number(h.score || 0).toFixed(2) }}</span>
                  </div>
                  <p class="rag-round-hit-snippet">{{ h.snippet }}</p>
                </div>
              </div>
            </div>
            <!-- Thinking chain -->
            <ThinkingBlock
              v-if="round.thinking"
              :thinking="round.thinking"
              :isActive="solution.isViewingStreamTarget && solution.isThinking && idx === solution.currentRounds.length - 1"
              :isStalled="solution.isViewingStreamTarget && solution.isThinkingStalled && idx === solution.currentRounds.length - 1"
              :statusText="(solution.isViewingStreamTarget && solution.isThinking && idx === solution.currentRounds.length - 1) ? solution.thinkingStatusText : (round.thinkingStatus || 'Reasoning Process')"
            />

            <!-- AI response -->
            <div class="ai-response"
              v-html="(solution.isViewingStreamTarget && idx === solution.currentRounds.length - 1 && solution.streamingHtml) ? solution.streamingHtml : solution.renderMarkdown(round.aiResponse)">
            </div>

            <!-- Streaming cursor -->
            <span v-if="solution.isViewingStreamTarget && idx === solution.currentRounds.length - 1 && solution.streamingHtml && !solution.isLoading" class="stream-cursor">▍</span>

            <!-- Inline error -->
            <div v-if="round.error" class="inline-error">
              <Icon :name="round.error.icon || 'x-circle'" :size="18" class="inline-error-icon" />
              <div class="inline-error-content">
                <div class="inline-error-title">{{ round.error.title }}</div>
                <div class="inline-error-desc">{{ round.error.desc }}</div>
                <ErrorDiagnostics :detail="round.error.detail" />
              </div>
            </div>

            <SolveControls
              :mode="round.mode || 'normal'"
              :running="isRoundRunning(round, idx)"
              :cancelling="round.status === 'cancelling'"
              :cancelled="round.status === 'cancelled'"
              :can-retry="round.canRetry === true"
              :busy="solution.solveControlBusy"
              :interruption="round.interruption"
              :cancel-shortcut="settingsStore.cancelSolveShortcut"
              @retry="retryRound(round)"
              @cancel="cancelCurrentSolve"
            />

            <!-- Action bar (only for completed rounds with content) -->
            <ActionBar
              v-if="round.status === 'completed' && round.aiResponse && !(solution.isViewingStreamTarget && solution.isLoading) && !(solution.isViewingStreamTarget && idx === solution.currentRounds.length - 1 && solution.streamingHtml)"
              :content="round.aiResponse"
              :answer-items="round.answerItems || []"
              :answer-copy-text="round.answerCopyText || ''"
              :model="round.model || settingsStore.settings.model"
            />
          </div>
        </template>

        <!-- Neural pill loader (loading, no thinking yet) -->
        <div v-if="solution.isViewingStreamTarget && solution.isLoading && !solution.isThinking" class="neural-pill-loader">
          <div class="pill-track">
            <span class="pill-bar"></span>
            <span class="pill-bar"></span>
            <span class="pill-bar"></span>
          </div>
          <span class="pill-text">AI is thinking...</span>
        </div>

        <!-- Append loading (additional round) -->
        <div v-if="solution.isViewingStreamTarget && solution.isAppending && !solution.isThinking" class="append-loading">
          <div class="ai-orb">
            <div class="ai-orb-inner"></div>
          </div>
          <span class="append-text">AI 正在回复</span>
          <div class="wave-dots"><span></span><span></span><span></span></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onBeforeUnmount } from 'vue'
import { api } from '../services/api'
import { useSolutionStore } from '../stores/solution'
import { useQuestionBankStore } from '../stores/questionbank'
import { useRAGStore } from '../stores/rag'
import { useSettingsStore } from '../stores/settings'
import { useUIStore } from '../stores/ui'
import Icon from './Icon.vue'
import HistoryItem from './HistoryItem.vue'
import EmptyState from './EmptyState.vue'
import ErrorView from './ErrorView.vue'
import ErrorDiagnostics from './ErrorDiagnostics.vue'
import LoadingView from './LoadingView.vue'
import ThinkingBlock from './ThinkingBlock.vue'
import ActionBar from './ActionBar.vue'
import RoundScreenshots from './RoundScreenshots.vue'
import SolveControls from './SolveControls.vue'
import { extractActiveQuestionType } from '../utils/bilingual-markdown'

const solution = useSolutionStore()
const questionBank = useQuestionBankStore()
const rag = useRAGStore()
const settingsStore = useSettingsStore()

function roundRagKey(round, idx) {
  return `${activeSessionHeader.value?.sessionId || 'live'}::${round?.recordId || round?.localId || idx}`
}

function roundRagHit(round) {
  const hit = rag.getRoundHit(round, activeSessionHeader.value?.sessionId || '')
  if (!hit || (!hit.used && !hit.degraded)) return null
  return hit
}

function formatRagRoundLabel(hit) {
  if (!hit) return ''
  const methodMap = { local_ocr: '本地OCR', vlm: 'VLM提词', none: '' }
  const method = methodMap[hit.extractionMethod] || ''
  if (hit.degraded && !hit.used) {
    return `知识库已降级：${hit.degradeReason || '未命中，已常规作答'}`
  }
  const parts = [`知识库命中 ${hit.hitCount} 条`]
  if (method) parts.push(method)
  if (hit.elapsedMs > 0) parts.push(`${hit.elapsedMs}ms`)
  if (hit.degraded && hit.degradeReason) parts.push(`降级:${hit.degradeReason}`)
  return parts.join(' · ')
}
const ui = useUIStore()

const editingSessionMeta = ref(false)
const sessionMetaForm = reactive({ name: '', company: '', issuer: '', type: '' })

const activeSessionHeader = computed(() => {
  const item = solution.currentHistoryItem
  const statusSession = questionBank.status.session
  if (item) {
    const matched = statusSession && item.sessionId && statusSession.id === item.sessionId ? statusSession : null
    const company = matched ? (matched.company || '') : (item.company || '')
    const issuer = matched ? (matched.issuer || '') : (item.issuer || '')
    const rawType = matched ? (matched.type || '') : (item.type || '')
    const fallbackTitle = [company, issuer, rawType && rawType !== '综合' ? rawType : ''].filter(Boolean).join('_')
    const name = (matched?.name || item.name || fallbackTitle || '解题会话')
    const count = Math.max(item.rounds?.length || 0, Number(matched?.count || 0))
    return {
      sessionId: item.sessionId || '',
      name,
      company,
      issuer,
      type: rawType,
      count,
      isWritable: item.isWritable === true,
      state: matched?.state || item.state || '',
    }
  }
  if (statusSession && ['active', 'paused'].includes(statusSession.state)) {
    const fallbackTitle = [statusSession.company, statusSession.issuer, statusSession.type && statusSession.type !== '综合' ? statusSession.type : ''].filter(Boolean).join('_')
    return {
      sessionId: statusSession.id || '',
      name: statusSession.name || fallbackTitle || '笔试题库',
      company: statusSession.company || '',
      issuer: statusSession.issuer || '',
      type: statusSession.type || '',
      count: Number(statusSession.count || 0),
      isWritable: true,
      state: statusSession.state,
    }
  }
  return null
})

const activeSessionMetaChips = computed(() => {
  const header = activeSessionHeader.value
  if (!header) return []
  const chips = []
  if (header.company) chips.push(`单位：${header.company}`)
  if (header.issuer) chips.push(`出题方：${header.issuer}`)
  if (header.type && header.type !== '综合') chips.push(`题型：${header.type}`)
  return chips
})

const canEditActiveSessionMeta = computed(() => Boolean(
  activeSessionHeader.value?.sessionId &&
  activeSessionHeader.value.sessionId !== 'live' &&
  activeSessionHeader.value.state !== 'discarded'
))

function releaseInlineEditFocus() {
  if (!ui.showSettings && !questionBank.visible && !questionBank.exportVisible && !questionBank.nextExamPending) {
    api.removeFocus().catch(() => {})
  }
}

function toggleSessionEdit() {
  if (editingSessionMeta.value) {
    cancelSessionEdit()
    return
  }
  const header = activeSessionHeader.value
  if (!header?.sessionId) return
  sessionMetaForm.name = header.name || ''
  sessionMetaForm.company = header.company || ''
  sessionMetaForm.issuer = header.issuer || ''
  sessionMetaForm.type = header.type && header.type !== '综合' ? header.type : ''
  editingSessionMeta.value = true
  api.restoreFocus().catch(() => {})
}

function cancelSessionEdit() {
  const wasEditing = editingSessionMeta.value
  editingSessionMeta.value = false
  sessionMetaForm.name = ''
  sessionMetaForm.company = ''
  sessionMetaForm.issuer = ''
  sessionMetaForm.type = ''
  if (wasEditing) {
    releaseInlineEditFocus()
  }
}

onBeforeUnmount(() => {
  if (editingSessionMeta.value) {
    editingSessionMeta.value = false
    releaseInlineEditFocus()
  }
})

async function submitSessionEdit() {
  const header = activeSessionHeader.value
  if (!header?.sessionId || !sessionMetaForm.name.trim()) return
  const ok = await questionBank.updateSessionInfo(header.sessionId, {
    name: sessionMetaForm.name,
    company: sessionMetaForm.company,
    issuer: sessionMetaForm.issuer,
    type: sessionMetaForm.type,
  })
  if (ok) cancelSessionEdit()
}

watch(() => activeSessionHeader.value?.sessionId, () => {
  cancelSessionEdit()
})

function isEntryBusy(entry) {
  if (!entry) return true
  if (entry.round?.status === 'running') return true
  return Boolean(entry.parent?.isWritable && (solution.isLoading || solution.isAppending || solution.isThinking))
}

async function handleDeleteRound(entry) {
  if (!entry || isEntryBusy(entry)) return
  if (entry.sessionId && entry.recordId) {
    const ok = await questionBank.deleteRecord(entry.sessionId, entry.recordId, true)
    if (ok && solution.historyEntries.length === 0) {
      ui.hasStarted = false
    }
    return
  }
  solution.removeRound(entry)
  if (solution.historyEntries.length === 0) {
    ui.hasStarted = false
  }
  ui.showToast('已删除该轮记录', 'success')
}

const isHistoryCollapsed = ref(false)
const activeRound = computed(() => solution.currentRounds?.[0] || null)
const activeSegmentQuestionType = computed(() => extractActiveQuestionType(solution.currentHistoryItem?.rounds))

const segmentExportLabel = computed(() => {
  if (questionBank.status.organizing) {
    if (questionBank.status.operation === 'exporting') return '导出中…'
    const done = questionBank.status.progress?.done || 0
    const total = questionBank.status.progress?.total || 0
    return total > 0 ? `整理中 ${done}/${total}` : '整理中…'
  }
  if (questionBank.exportLoading) return '准备导出…'
  return '导出题库'
})

const segmentExportTitle = computed(() => {
  if (questionBank.busy) return segmentExportLabel.value
  if (!questionBank.canExportCurrent) return '当前没有可导出的题库分段'
  return '确认名称、位置和本次是否调用模型后导出当前分段'
})

function isRoundRunning(round, idx) {
  return solution.isViewingStreamTarget &&
    idx === solution.currentRounds.length - 1 &&
    ['running', 'waiting', 'thinking', 'streaming', 'cancelling'].includes(round?.status)
}

async function retryRound(round) {
  const success = await solution.retryRound(round)
  if (!success) ui.showToast('重试失败，请稍后再试', 'error')
}

async function cancelCurrentSolve() {
  const success = await solution.cancelCurrentSolve()
  if (!success) ui.showToast('中断失败，请稍后再试', 'error')
}

function roundScopeKey(round, idx) {
  const item = solution.currentHistoryItem
  const sessionKey = item?.sessionId || item?.id || solution.activeHistoryIndex
  return `${sessionKey}:${Number(item?.epoch || 0)}:${round?.recordId || idx}`
}

// Check if there's any content in the current rounds
const hasAnyContent = computed(() => {
  const rounds = solution.currentRounds
  if (!rounds || rounds.length === 0) return false
  return rounds.some(r => r.aiResponse || r.thinking)
})
</script>

<style scoped>
/* ========================================
   SolveView Layout
   ======================================== */
.main-interface {
  flex: 1;
  display: flex;
  gap: var(--sp-3);
  min-height: 0;
  padding: 0 var(--sp-2) var(--sp-2);
  pointer-events: auto;
  opacity: 0;
  transform: translateY(6px);
  transition: opacity 0.35s var(--ease-out), transform 0.35s var(--ease-out);
}
.main-interface.visible {
  opacity: 1;
  transform: translateY(0);
}

/* ---- Left Panel ---- */
.left-panel {
  width: 200px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: rgba(
    var(--app-bg-r, 12),
    var(--app-bg-g, 12),
    var(--app-bg-b, 16),
    var(--app-panel-a, 0.50)
  );
  backdrop-filter: blur(16px);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-subtle);
  overflow: hidden;
  transition: width 0.25s var(--ease-out), opacity 0.25s ease, background-color var(--duration-base) ease;
}
.left-panel.collapsed {
  width: 44px;
}
.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--sp-3);
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
}
.panel-title {
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  color: var(--text-primary);
  white-space: nowrap;
}
.toggle-btn {
  width: 26px;
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}
.toggle-btn:hover {
  background: var(--surface-card-hover);
  color: var(--text-primary);
}
.history-content {
  flex: 1;
  overflow-y: auto;
  padding: var(--sp-2);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.history-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--sp-8) var(--sp-4);
  color: var(--text-muted);
  gap: var(--sp-2);
}
.empty-icon { opacity: 0.5; }
.empty-text { font-size: var(--text-xs); }

/* ---- Right Panel ---- */
.right-panel {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-lg);
  overflow: hidden;
}

/* ---- Content Area ---- */
.loading-state {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: var(--sp-5);
}
.loading-state :deep(.solve-controls) {
  width: min(100%, 460px);
  align-self: center;
}
.content-area {
  flex: 1;
  overflow-y: auto;
  padding: var(--sp-5);
  container-type: inline-size;
  container-name: answer-pane;
}
@media (max-width: 720px) {
  .main-interface {
    gap: var(--sp-2);
    padding: 0 var(--sp-1-5) var(--sp-1-5);
  }
  .left-panel:not(.collapsed) {
    width: 164px;
  }
  .content-area {
    padding: var(--sp-3);
  }
  .session-header-wrap {
    padding: var(--sp-2-5) var(--sp-3) 0;
  }
  .session-edit-grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 520px) {
  .content-area {
    padding: var(--sp-2-5);
  }
  .ai-response {
    font-size: var(--text-sm);
    line-height: var(--leading-relaxed);
  }
}
.context-warning { margin-bottom: var(--sp-2-5); padding: var(--sp-2-5) var(--sp-3); border: 1px solid var(--warning-border); border-radius: var(--radius-md); background: var(--warning-bg); color: var(--color-warning); font-size: var(--text-xs); }
.session-header-wrap { flex-shrink: 0; padding: var(--sp-3) var(--sp-5) 0; }
.session-heading { display: flex; align-items: flex-start; justify-content: space-between; flex-wrap: wrap; gap: var(--sp-2) var(--sp-3); padding-bottom: var(--sp-3); border-bottom: 1px solid var(--border-subtle); }
.session-heading-copy { display: flex; flex-direction: column; gap: 6px; min-width: 0; flex: 1; }
.session-heading-main { display: flex; align-items: center; flex-wrap: wrap; gap: var(--sp-2); min-width: 0; }
.session-heading-main strong { font-size: var(--text-base); color: var(--text-primary); overflow-wrap: anywhere; }
.session-state-tag, .session-count-tag { color: var(--text-muted); font-size: var(--text-xs); white-space: nowrap; }
.session-count-tag { padding: 1px 7px; border-radius: var(--radius-full); background: var(--surface-card); border: 1px solid var(--border-subtle); }
.session-meta-row { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.session-meta-chip { padding: 2px 8px; border-radius: var(--radius-full); background: var(--surface-card); border: 1px solid var(--border-subtle); color: var(--text-secondary); font-size: var(--text-xs); line-height: 1.4; }
.session-edit-bar { margin-top: var(--sp-2-5); padding: var(--sp-3); border: 1px solid var(--accent-border); border-radius: var(--radius-md); background: var(--surface-card); display: flex; flex-direction: column; gap: var(--sp-2-5); }
.session-edit-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--sp-2); }
.session-edit-field { display: flex; flex-direction: column; gap: 4px; font-size: var(--text-xs); color: var(--text-secondary); min-width: 0; }
.session-edit-field-wide { grid-column: 1 / -1; }
.session-edit-field input { width: 100%; box-sizing: border-box; padding: 6px 9px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-input); color: var(--text-primary); font-size: var(--text-xs); }
.session-edit-field input:focus { outline: 2px solid var(--accent); outline-offset: 1px; }
.session-edit-actions { display: flex; justify-content: flex-end; gap: 6px; }
.session-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.session-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-card);
  color: var(--text-secondary);
  font-size: var(--text-xs);
  font-weight: var(--weight-medium);
  cursor: pointer;
  white-space: nowrap;
  transition: all var(--duration-fast) ease;
}
.session-action-btn:hover:not(:disabled) {
  background: var(--surface-card-hover);
  color: var(--text-primary);
  border-color: var(--border-strong, var(--border-default));
}
.session-action-btn.session-action-accent {
  border-color: var(--accent-border);
  background: var(--accent-muted);
  color: var(--accent);
}
.session-action-btn.session-action-accent:hover:not(:disabled) {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}
.session-action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.session-action-btn.busy {
  color: var(--accent);
  cursor: wait;
  opacity: 0.8;
}
.segment-type-badge {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 2px 9px;
  border-radius: var(--radius-full);
  background: var(--accent-muted);
  border: 1px solid var(--accent-border);
  color: var(--accent-hover);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  line-height: 1.4;
}

/* Text shadow for high transparency readability */
.ai-response,
.md-body {
  text-shadow: 0 0 10px rgba(var(--app-bg-r, 12), var(--app-bg-g, 12), var(--app-bg-b, 16), var(--text-shadow-a, 0));
}

/* ---- Chat Round ---- */
.chat-round {
  margin-bottom: var(--sp-2);
}

/* AI response */
.ai-response {
  line-height: var(--leading-loose);
  color: var(--text-primary);
  font-size: var(--text-base);
}

/* Streaming cursor */
.stream-cursor {
  color: var(--accent);
  font-weight: var(--weight-bold);
  animation: cursorBlink 0.8s step-end infinite;
  font-size: var(--text-lg);
  line-height: 1;
  vertical-align: text-bottom;
}
@keyframes cursorBlink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0; }
}

/* ---- Inline error ---- */
.inline-error {
  display: flex;
  gap: var(--sp-3);
  align-items: flex-start;
  padding: var(--sp-4);
  background: var(--error-bg);
  border: 1px solid var(--error-border);
  border-radius: var(--radius-md);
  margin-top: var(--sp-3);
}
.inline-error-icon {
  color: var(--color-error);
  flex-shrink: 0;
  margin-top: 1px;
}
.inline-error-title {
  font-size: var(--text-sm);
  font-weight: var(--weight-bold);
  color: var(--color-error);
  margin-bottom: var(--sp-1);
}
.inline-error-desc {
  font-size: var(--text-xs);
  color: var(--text-secondary);
  line-height: var(--leading-normal);
}

/* ---- Neural Pill Loader ---- */
.neural-pill-loader {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-3) var(--sp-5);
  margin: var(--sp-4) 0;
  background: var(--surface-card);
  border-radius: var(--radius-full);
  border: 1px solid var(--border-subtle);
  width: fit-content;
}
.pill-track {
  display: flex;
  gap: 3px;
}
.pill-bar {
  width: 3px;
  height: 14px;
  background: var(--accent);
  border-radius: 2px;
  animation: pillWave 0.8s ease-in-out infinite;
}
.pill-bar:nth-child(2) { animation-delay: 0.1s; }
.pill-bar:nth-child(3) { animation-delay: 0.2s; }
@keyframes pillWave {
  0%,100% { transform: scaleY(0.5); opacity: 0.4; }
  50% { transform: scaleY(1); opacity: 1; }
}
.pill-text {
  font-size: var(--text-sm);
  color: var(--text-secondary);
  font-weight: var(--weight-semibold);
}

/* ---- Append Loading ---- */
.append-loading {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-4) 0;
  margin: var(--sp-3) 0;
}
.ai-orb {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--accent-muted);
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--accent-border);
}
.ai-orb-inner {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--accent);
  animation: orbPulse 1.5s ease-in-out infinite;
}
@keyframes orbPulse {
  0%,100% { transform: scale(0.8); opacity: 0.5; }
  50% { transform: scale(1.1); opacity: 1; }
}
.append-text {
  font-size: var(--text-sm);
  color: var(--text-secondary);
  font-weight: var(--weight-semibold);
}
.wave-dots {
  display: flex;
  gap: 3px;
}
.wave-dots span {
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: var(--accent);
  animation: waveDot 1s ease-in-out infinite;
}
.wave-dots span:nth-child(2) { animation-delay: 0.15s; }
.wave-dots span:nth-child(3) { animation-delay: 0.3s; }
@keyframes waveDot {
  0%,60%,100% { transform: translateY(0); }
  30% { transform: translateY(-4px); }
}
.rag-round-chip {
  margin-bottom: var(--sp-2);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.rag-round-chip-btn {
  align-self: flex-start;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: var(--radius-full);
  border: 1px solid var(--success-border);
  background: var(--success-bg);
  color: var(--color-success);
  font-size: 11px;
  font-weight: var(--weight-semibold);
  cursor: pointer;
}
.rag-round-chip-btn.degraded {
  border-color: var(--warning-border);
  background: var(--warning-bg);
  color: var(--color-warning);
}
.rag-round-hit-list {
  padding: 8px 10px;
  border-radius: var(--radius-md);
  border: 1px solid var(--border-subtle);
  background: var(--surface-card);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.rag-round-hit-item {
  font-size: 11px;
}
.rag-round-hit-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--text-primary);
}
.rag-round-hit-score {
  margin-left: auto;
  font-family: var(--font-mono);
  color: var(--accent);
}
.rag-round-hit-snippet {
  margin: 2px 0 0;
  color: var(--text-secondary);
  line-height: 1.45;
  white-space: pre-wrap;
}
</style>
