<template>
  <Teleport to="body">
    <Transition name="overlay-fade">
      <div
        v-if="questionBank.nextExamPending"
        class="next-exam-overlay"
        role="presentation"
        @click.self="cancel"
        @keydown.esc.stop.prevent="cancel"
      >
        <section
          class="next-exam-dialog"
          role="alertdialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          aria-describedby="next-exam-confirm-description"
        >
          <div class="next-exam-head">
            <div class="next-exam-icon" aria-hidden="true">
              <Icon name="alert-triangle" :size="20" />
            </div>
            <div>
              <h2 :id="titleId">开始下一套笔试</h2>
              <p id="next-exam-confirm-description" class="next-exam-description">
                确认后将封存当前段，并清空桌面历史、未发送截图和模型上下文。
              </p>
            </div>
          </div>

          <div class="next-exam-meta">
            <div class="next-exam-meta-title">
              <strong>下一套命名信息（可选）</strong>
              <span>立即生成已登记空分段，重启不丢失</span>
            </div>
            <label class="next-exam-field">
              <span>套题名称</span>
              <input
                v-model="questionBank.nextExamMeta.name"
                type="text"
                maxlength="120"
                placeholder="例如：华为销服英语 / 字节后端一面（留空则自动编号）"
                :disabled="questionBank.nextExamSubmitting"
                @keydown.enter.prevent="questionBank.confirmStartNextExam"
              />
            </label>
            <div class="next-exam-field-row">
              <label class="next-exam-field">
                <span>招聘单位</span>
                <input
                  v-model="questionBank.nextExamMeta.company"
                  type="text"
                  maxlength="120"
                  placeholder="可选，如：华为"
                  :disabled="questionBank.nextExamSubmitting"
                  @keydown.enter.prevent="questionBank.confirmStartNextExam"
                />
              </label>
              <label class="next-exam-field">
                <span>题目类型</span>
                <input
                  v-model="questionBank.nextExamMeta.type"
                  type="text"
                  maxlength="120"
                  placeholder="可选，如：英语、行测"
                  :disabled="questionBank.nextExamSubmitting"
                  @keydown.enter.prevent="questionBank.confirmStartNextExam"
                />
              </label>
            </div>
          </div>

          <div class="next-exam-rag">
            <div class="next-exam-rag-head">
              <label class="next-exam-rag-toggle">
                <input
                  v-model="localRagEnabled"
                  type="checkbox"
                  :disabled="questionBank.nextExamSubmitting || rag.mutating"
                />
                <strong>本场启用临时知识库（确认开始后生效）</strong>
              </label>
              <label v-if="rag.hasSources" class="next-exam-rag-toggle subtle">
                <input
                  v-model="clearPreviousRag"
                  type="checkbox"
                  :disabled="questionBank.nextExamSubmitting || rag.mutating"
                />
                <span>清空上一场临时知识库（{{ rag.sources.length }} 个路径）</span>
              </label>
              <span class="next-exam-rag-summary">{{ rag.summaryText }}</span>
            </div>
            <div class="next-exam-rag-actions">
              <button
                type="button"
                class="btn-rag-inline"
                :disabled="questionBank.nextExamSubmitting || pickingRag"
                @click="pickExamFiles"
              >{{ pickingRag ? '选择中…' : '添加文件（可多次）' }}</button>
              <button
                type="button"
                class="btn-rag-inline"
                :disabled="questionBank.nextExamSubmitting || pickingRag"
                @click="pickExamDirectory"
              >添加文件夹</button>
              <button
                v-if="pendingImportPaths.length > 0"
                type="button"
                class="btn-rag-inline danger"
                :disabled="questionBank.nextExamSubmitting"
                @click="pendingImportPaths = []"
              >清空待导入</button>
            </div>
            <ul v-if="pendingImportPaths.length > 0" class="next-exam-rag-staged-list">
              <li v-for="p in pendingImportPaths" :key="p" class="next-exam-rag-staged-item">
                <span class="next-exam-rag-staged-name" :title="p">{{ displayPathName(p) }}</span>
                <button
                  type="button"
                  class="next-exam-rag-remove"
                  :disabled="questionBank.nextExamSubmitting"
                  title="移除此待导入路径"
                  @click="removePendingPath(p)"
                >×</button>
              </li>
            </ul>
          </div>

          <div class="next-exam-preserved">
            题库原始记录、归档截图、旧导出和同步端当前显示都会保留，不会被清除。
          </div>
          <p v-if="questionBank.nextExamError" class="next-exam-error" role="alert" aria-live="assertive">
            {{ questionBank.nextExamError }}
          </p>
          <div class="next-exam-actions">
            <button
              type="button"
              class="btn-cancel"
              :disabled="questionBank.nextExamSubmitting"
              @click="cancel"
            >
              取消
            </button>
            <button
              type="button"
              class="btn-confirm"
              :disabled="questionBank.nextExamSubmitting"
              @click="questionBank.confirmStartNextExam"
            >
              {{ questionBank.nextExamSubmitting ? '处理中…' : '确认开始下一套' }}
            </button>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, watch } from 'vue'
import Icon from './Icon.vue'
import { api } from '../services/api'
import { useQuestionBankStore } from '../stores/questionbank'
import { useRAGStore } from '../stores/rag'

const questionBank = useQuestionBankStore()
const rag = useRAGStore()
const titleId = 'next-exam-confirm-title'
const localRagEnabled = ref(false)
const clearPreviousRag = ref(true)
const pendingImportPaths = ref([])
const pickingRag = ref(false)
let cancelledInDialog = false

watch(
  () => questionBank.nextExamPending,
  async (pending, wasPending) => {
    if (pending) {
      cancelledInDialog = false
      localRagEnabled.value = rag.enabled
      clearPreviousRag.value = rag.hasSources
      pendingImportPaths.value = []
      return
    }
    const stagedPaths = [...pendingImportPaths.value]
    const shouldClear = clearPreviousRag.value === true
    pendingImportPaths.value = []
    if (wasPending && !cancelledInDialog && !questionBank.nextExamError) {
      if (shouldClear && rag.hasSources) {
        const cleared = await rag.clearSources({ silentSuccess: true })
        if (!cleared) return
      }
      if (stagedPaths.length > 0) {
        const added = await rag.addPaths(stagedPaths, { autoEnable: false })
        if (!added) return
      }
      const effectiveEnabled = stagedPaths.length > 0
        ? localRagEnabled.value
        : (shouldClear ? false : localRagEnabled.value)
      if (effectiveEnabled !== rag.enabled) {
        await rag.setEnabled(effectiveEnabled)
      }
    }
  },
  { immediate: true },
)

function displayPathName(raw) {
  const parts = String(raw || '').split(/[\\/]+/).filter(Boolean)
  return parts.length > 1 ? `${parts[parts.length - 2]}/${parts[parts.length - 1]}` : (parts[0] || raw)
}

function removePendingPath(target) {
  pendingImportPaths.value = pendingImportPaths.value.filter(item => item !== target)
}

async function pickExamFiles() {
  if (pickingRag.value) return
  pickingRag.value = true
  try {
    const paths = await api.selectRAGFiles()
    if (!Array.isArray(paths) || paths.length === 0) return
    pendingImportPaths.value = Array.from(new Set([...pendingImportPaths.value, ...paths]))
    localRagEnabled.value = true
  } catch (_) {} finally {
    pickingRag.value = false
  }
}

async function pickExamDirectory() {
  if (pickingRag.value) return
  pickingRag.value = true
  try {
    const dir = await api.selectRAGDirectory()
    if (!dir) return
    pendingImportPaths.value = Array.from(new Set([...pendingImportPaths.value, dir]))
    localRagEnabled.value = true
  } catch (_) {} finally {
    pickingRag.value = false
  }
}

function cancel() {
  if (questionBank.nextExamSubmitting) return
  cancelledInDialog = true
  pendingImportPaths.value = []
  questionBank.cancelStartNextExam()
}
</script>

<style scoped>
.next-exam-overlay {
  position: fixed;
  z-index: calc(var(--z-modal) + 20);
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--sp-5);
  background: var(--surface-overlay);
  backdrop-filter: blur(7px);
  pointer-events: auto;
}

.next-exam-dialog {
  width: min(460px, 100%);
  padding: var(--sp-6);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-xl);
  background: var(--surface-popover);
  box-shadow: var(--shadow-xl);
  text-align: left;
}

.next-exam-head {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-3);
}

.next-exam-icon {
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--warning-border);
  border-radius: var(--radius-md);
  background: var(--warning-bg);
  color: var(--color-warning);
}

h2 {
  margin: 0;
  color: var(--text-primary);
  font-size: var(--text-lg);
}

.next-exam-description {
  margin: var(--sp-1) 0 0;
  color: var(--text-secondary);
  font-size: var(--text-xs);
  line-height: 1.55;
}

.next-exam-meta {
  margin-top: var(--sp-4);
  padding: var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.next-exam-meta-title {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--sp-2);
  font-size: var(--text-xs);
}

.next-exam-meta-title strong {
  color: var(--text-primary);
}

.next-exam-meta-title span {
  color: var(--text-muted);
}

.next-exam-field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--sp-2);
}

.next-exam-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.next-exam-field input {
  width: 100%;
  box-sizing: border-box;
  padding: 7px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-sm);
}

.next-exam-field input:focus {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.next-exam-preserved {
  margin-top: var(--sp-3);
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  color: var(--text-muted);
  font-size: var(--text-xs);
  line-height: 1.55;
}

.next-exam-error {
  margin: var(--sp-3) 0 0;
  padding: var(--sp-3);
  border: 1px solid var(--error-border);
  border-radius: var(--radius-md);
  background: var(--error-bg);
  color: var(--color-error);
  font-size: var(--text-xs);
  line-height: 1.6;
}

.next-exam-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--sp-2);
  margin-top: var(--sp-4);
}

.next-exam-actions button {
  padding: var(--sp-2) var(--sp-5);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  cursor: pointer;
}

.btn-cancel {
  border: 1px solid var(--border-default);
  background: var(--surface-card);
  color: var(--text-primary);
}

.btn-confirm {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: var(--text-inverse, #fff);
}

.next-exam-rag {
  margin-top: var(--sp-3);
  padding: var(--sp-2-5, 10px) var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.next-exam-rag-head {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.next-exam-rag-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--text-xs);
  color: var(--text-primary);
  cursor: pointer;
}

.next-exam-rag-toggle input {
  accent-color: var(--accent);
}

.next-exam-rag-summary {
  font-size: 11px;
  color: var(--text-muted);
  line-height: 1.4;
}

.next-exam-rag-pending {
  font-size: 11px;
  color: var(--accent);
  line-height: 1.4;
}

.next-exam-rag-toggle.subtle {
  color: var(--text-secondary);
  font-weight: var(--weight-medium);
}

.next-exam-rag-staged-list {
  list-style: none;
  margin: 0;
  padding: 0;
  max-height: 92px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.next-exam-rag-staged-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 3px 8px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  font-size: 11px;
  color: var(--text-secondary);
}

.next-exam-rag-staged-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--font-mono);
}

.next-exam-rag-remove {
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 13px;
  line-height: 1;
  padding: 0 3px;
  cursor: pointer;
}

.next-exam-rag-remove:hover:not(:disabled) {
  color: var(--color-error);
}

.next-exam-rag-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.btn-rag-inline {
  padding: 4px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: 11px;
  font-weight: var(--weight-medium);
  cursor: pointer;
}

.btn-rag-inline:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-rag-inline.danger {
  border-color: var(--error-border);
  color: var(--color-error);
}

.btn-rag-inline:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.next-exam-actions button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
</style>
