<template>
  <Teleport to="body">
    <Transition name="qb-export-fade">
      <div
        v-if="bank.exportVisible"
        class="qb-export-overlay"
        @keydown.esc.stop.prevent="bank.closeExport"
      >
        <section
          ref="dialog"
          class="qb-export-dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="qb-export-title"
          tabindex="-1"
        >
          <header class="qb-export-header">
            <div class="qb-export-header-copy">
              <div class="qb-export-title-row">
                <h2 id="qb-export-title">导出题库</h2>
                <span v-if="!bank.exportLoading" class="qb-export-pill">
                  {{ bank.exportDraft.count }} 次提交 · {{ formatTime(bank.exportDraft.startedAt) }}
                </span>
              </div>
              <p>复用当前分段命名，导出前可随时修改；取消不会封存或调用模型。</p>
            </div>
            <button
              class="qb-icon-button"
              type="button"
              aria-label="关闭导出窗口"
              :disabled="bank.exportSubmitting"
              @click="bank.closeExport"
            >
              <Icon name="x" :size="18" />
            </button>
          </header>

          <div v-if="bank.exportLoading" class="qb-export-loading" role="status">
            <Icon name="loader" :size="20" spinning />
            <span>正在读取分段信息…</span>
          </div>

          <form v-else class="qb-export-form" @submit.prevent="bank.submitExport">
            <div class="qb-export-scroll">
              <!-- 1. 题库名称（复用分段命名，次要字段可折叠） -->
              <section class="qb-export-block">
                <label class="qb-field">
                  <span class="qb-field-heading">
                    <strong>题库名称</strong>
                    <span class="qb-heading-links">
                      <button
                        v-if="bank.exportNameEdited"
                        type="button"
                        class="qb-link-button"
                        :disabled="formLocked"
                        @click="bank.restoreAutomaticExportName"
                      >恢复自动命名</button>
                      <button
                        type="button"
                        class="qb-link-button"
                        :disabled="formLocked"
                        @click="showMetaFields = !showMetaFields"
                      >{{ showMetaFields ? '收起单位 / 题型' : '编辑单位 / 出题方 / 题型' }}</button>
                    </span>
                  </span>
                  <input
                    :value="bank.exportDraft.name"
                    maxlength="120"
                    placeholder="例如：华为销服英语"
                    :disabled="formLocked"
                    @input="bank.setExportName($event.target.value)"
                  />
                </label>

                <div v-if="!showMetaFields" class="qb-meta-chips">
                  <span v-if="bank.exportDraft.company">单位：{{ bank.exportDraft.company }}</span>
                  <span v-if="bank.exportDraft.issuer">出题方：{{ bank.exportDraft.issuer }}</span>
                  <span>题型：{{ bank.exportDraft.type || '综合笔试' }}</span>
                </div>

                <div v-show="showMetaFields" class="qb-field-grid qb-field-grid-three">
                  <label class="qb-field">
                    <span>招聘单位（可选）</span>
                    <input
                      :value="bank.exportDraft.company"
                      maxlength="120"
                      placeholder="不明确时可留空"
                      :disabled="formLocked"
                      @input="bank.setExportCompany($event.target.value)"
                    />
                  </label>
                  <label class="qb-field">
                    <span>出题方（可选）</span>
                    <input
                      :value="bank.exportDraft.issuer"
                      maxlength="120"
                      placeholder="例如：测评机构"
                      :disabled="formLocked"
                      @input="bank.setExportIssuer($event.target.value)"
                    />
                  </label>
                  <label class="qb-field">
                    <span>题目类型</span>
                    <input
                      :value="bank.exportDraft.type"
                      maxlength="120"
                      placeholder="例如：行测、编程与算法"
                      :disabled="formLocked"
                      @input="bank.setExportType($event.target.value)"
                    />
                  </label>
                </div>
              </section>

              <!-- 2. 合并后的单一整理与导出模式卡片 -->
              <section class="qb-mode-card" :class="{ enabled: bank.exportDraft.autoOrganize }" aria-live="polite">
                <label class="qb-mode-toggle">
                  <input
                    :checked="bank.exportDraft.autoOrganize"
                    type="checkbox"
                    :disabled="formLocked"
                    @change="bank.setExportAutoOrganize($event.target.checked)"
                  />
                  <span class="qb-mode-copy">
                    <strong>调用模型整理（提取题目与答案生成 Markdown 题库）</strong>
                    <small v-if="bank.exportDraft.autoOrganize">
                      先提取整理并生成建议；最终确认导出不会再次调用模型。
                    </small>
                    <small v-else>
                      仅本地保存原始记录与全部截图，不调用模型。
                    </small>
                  </span>
                  <span v-if="bank.exportDraft.autoOrganize" class="qb-status-badge" :class="statusBadgeClass">
                    <template v-if="bank.status.organizing">整理中 {{ bank.status.progress?.done || 0 }}/{{ bank.status.progress?.total || 0 }}</template>
                    <template v-else-if="organizeOutcome === 'complete'">已就绪 · {{ bank.exportDraft.structuredQuestions }} 题</template>
                    <template v-else-if="organizeOutcome === 'partial'">部分完成</template>
                    <template v-else-if="organizeOutcome === 'all_failed'">全部整理失败</template>
                    <template v-else-if="organizeOutcome === 'no_eligible'">无可整理记录</template>
                    <template v-else>待整理 {{ bank.exportDraft.pendingOrganize }} 条</template>
                  </span>
                </label>

                <div v-if="bank.exportDraft.autoOrganize" class="qb-skill-options">
                  <label class="qb-field qb-field-compact">
                    <span>整理模板（Skill）</span>
                    <select v-model="bank.exportDraft.template" :disabled="formLocked">
                      <option value="auto">自动适配（推荐）</option>
                      <option value="standard">标准逐题解析</option>
                      <option value="compact-review">考前速查（含答案表）</option>
                      <option value="english-speaking">英语口语双语</option>
                    </select>
                  </label>
                  <label class="qb-field qb-field-compact">
                    <span>配图策略</span>
                    <select v-model="bank.exportDraft.imagePolicy" :disabled="formLocked">
                      <option value="visual_only">仅图形题附原图（推荐）</option>
                      <option value="all">全部题目附原图</option>
                      <option value="none">整理稿不附图片</option>
                    </select>
                  </label>
                </div>

                <label v-if="canInputCustomInstruction" class="qb-field qb-field-compact qb-custom-instruction">
                  <span class="qb-field-heading">
                    <span>临时补充整理要求（可选，仅本次调用模型生效）</span>
                    <small class="qb-char-count" :class="{ over: bank.exportCustomInstructionOverLimit }">{{ bank.exportCustomInstructionLength }} / 1000</small>
                  </span>
                  <textarea
                    v-model="bank.exportCustomInstruction"
                    rows="3"
                    :disabled="formLocked"
                    placeholder="例如：编程题在解题要点中补充时空复杂度；英语题保留完整中文翻译；按考点细分题型（留空按默认规则整理）"
                  ></textarea>
                </label>

                <div v-if="bank.exportDraft.autoOrganize && hasOrganizeDetails" class="qb-mode-details">
                  <div v-if="bank.status.organizing && bank.status.operation === 'organizing'" class="qb-export-progress">
                    <div class="qb-export-progress-track"><span :style="{ width: organizeProgressWidth }"></span></div>
                    <button
                      type="button"
                      class="qb-export-cancel-btn"
                      :disabled="bank.working"
                      @click="bank.cancelOrganizing"
                    >取消整理</button>
                  </div>

                  <div v-if="bank.exportDraft.metadataSuggestion" class="qb-suggestion-compact">
                    <strong>模型元数据建议（待核对）</strong>
                    <div class="qb-suggestion-values">
                      <span>单位：{{ bank.exportDraft.metadataSuggestion.company || '未识别' }}</span>
                      <span>出题方：{{ bank.exportDraft.metadataSuggestion.issuer || '未识别' }}</span>
                      <span>题型：{{ bank.exportDraft.metadataSuggestion.type || '未识别' }}</span>
                    </div>
                    <p v-if="bank.exportDraft.metadataSuggestion.reviewNote">{{ bank.exportDraft.metadataSuggestion.reviewNote }}</p>
                  </div>

                  <p v-if="bank.exportDraft.suggestionConflict" class="qb-suggestion-warning">不同提交给出的建议存在冲突，请人工确认上方字段。</p>
                  <p v-if="organizeOutcome === 'partial'" class="qb-suggestion-warning">
                    已整理 {{ bank.exportDraft.organizedRecords }} 条记录，失败 {{ bank.exportDraft.failedOrganize }} 条，共 {{ bank.exportDraft.structuredQuestions }} 道题。可只重试失败记录，或导出已有整理结果。
                  </p>
                  <p v-else-if="organizeOutcome === 'all_failed'" class="qb-suggestion-warning">
                    全部整理失败，当前不能生成整理稿；原稿仍完整保留。
                  </p>
                  <p v-else-if="organizeOutcome === 'no_eligible'" class="qb-suggestion-warning">
                    当前没有可整理的已完成记录，只能导出原稿。
                  </p>

                  <div v-if="!bank.status.organizing && ['partial', 'all_failed', 'no_eligible'].includes(organizeOutcome)" class="qb-recovery-actions">
                    <button
                      v-if="bank.exportDraft.failedOrganize > 0"
                      type="button"
                      :disabled="formLocked"
                      @click="bank.retryFailedExport"
                    >只重试失败记录</button>
                    <button
                      v-if="organizeOutcome === 'partial'"
                      type="button"
                      :disabled="formLocked"
                      @click="bank.exportPartialResults"
                    >导出已有整理结果</button>
                    <button
                      type="button"
                      :disabled="formLocked"
                      @click="bank.useRawOnlyExport"
                    >改为仅原稿</button>
                  </div>
                </div>
              </section>

              <!-- 3. 导出目录与预计输出 -->
              <section class="qb-export-block">
                <div class="qb-field">
                  <span class="qb-field-heading">
                    <strong>导出位置</strong>
                    <small>仅本次生效，不改默认目录</small>
                  </span>
                  <div class="qb-directory-row">
                    <code>{{ bank.exportDraft.directory || '尚未选择' }}</code>
                    <button
                      type="button"
                      :disabled="bank.exportDirectorySelecting || formLocked"
                      @click="bank.selectExportDirectory"
                    >
                      {{ bank.exportDirectorySelecting ? '选择中…' : '修改位置' }}
                    </button>
                  </div>
                </div>

                <div class="qb-output-preview">
                  <span><strong>预计输出：</strong>{{ bank.exportExpectedFile }}</span>
                  <small>自动创建新版本目录不覆盖旧导出；整理稿按每道题紧跟参考答案和解析排版，图形题按配图策略自动附原图。</small>
                </div>
              </section>

              <p v-if="bank.exportError" class="qb-export-error" role="alert">{{ bank.exportError }}</p>
            </div>

            <footer class="qb-export-actions">
              <button
                type="button"
                class="qb-secondary"
                :disabled="bank.exportSubmitting"
                @click="bank.closeExport"
              >取消</button>
              <button
                type="submit"
                class="qb-primary"
                :disabled="submitDisabled"
              >
                <Icon v-if="formLocked" name="loader" :size="14" spinning />
                {{ submitLabel }}
              </button>
            </footer>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import Icon from './Icon.vue'
import { useQuestionBankStore } from '../stores/questionbank'

const bank = useQuestionBankStore()
const dialog = ref(null)
const showMetaFields = ref(false)

const formLocked = computed(() => bank.exportSubmitting || bank.status.organizing)
const organizeProgressWidth = computed(() => {
  const total = Number(bank.status.progress?.total || 0)
  const done = Number(bank.status.progress?.done || 0)
  return total > 0 ? `${Math.min(100, Math.round((done / total) * 100))}%` : '0%'
})
const organizeOutcome = computed(() => {
  const outcome = bank.exportDraft.organizeOutcome || 'pending'
  if (bank.exportDraft.organizeReady && outcome === 'pending' && bank.exportDraft.pendingOrganize === 0) {
    return bank.exportDraft.failedOrganize > 0 ? 'partial' : 'complete'
  }
  return outcome
})
const hasOrganizeDetails = computed(() => Boolean(
  (bank.status.organizing && bank.status.operation === 'organizing') ||
  bank.exportDraft.metadataSuggestion ||
  bank.exportDraft.suggestionConflict ||
  ['partial', 'all_failed', 'no_eligible'].includes(organizeOutcome.value)
))
const canInputCustomInstruction = computed(() => Boolean(
  bank.exportDraft.autoOrganize &&
  (organizeOutcome.value === 'pending' || bank.exportDraft.failedOrganize > 0)
))
const statusBadgeClass = computed(() => {
  if (organizeOutcome.value === 'complete') return 'ready'
  if (['all_failed', 'partial', 'no_eligible'].includes(organizeOutcome.value)) return 'warn'
  return ''
})
const submitDisabled = computed(() => (
  formLocked.value ||
  bank.exportDirectorySelecting ||
  (bank.exportDraft.autoOrganize && ['partial', 'all_failed', 'no_eligible'].includes(organizeOutcome.value))
))
const submitLabel = computed(() => {
  if (bank.status.organizing) return '模型整理中…'
  if (bank.exportSubmitting) return bank.exportDraft.autoOrganize && !bank.exportDraft.organizeReady
    ? '正在启动整理…'
    : '正在提交…'
  if (!bank.exportDraft.autoOrganize) return '仅导出原始记录'
  if (organizeOutcome.value === 'all_failed') return '整理稿不可导出'
  if (organizeOutcome.value === 'partial') return '请选择处理方式'
  if (organizeOutcome.value === 'no_eligible') return '请改为仅原稿'
  return bank.exportDraft.organizeReady ? '确认命名并导出' : '整理并生成建议'
})

function formatTime(value) {
  if (!value) return '开始时间未知'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '开始时间未知' : date.toLocaleString()
}

watch(() => bank.exportVisible, async (visible) => {
  if (!visible) return
  showMetaFields.value = false
  await nextTick()
  dialog.value?.focus()
})
watch(() => bank.exportDraft.suggestionConflict, (conflict) => {
  if (conflict) showMetaFields.value = true
})
</script>

<style scoped>
.qb-export-overlay {
  position: fixed;
  inset: 0;
  z-index: 3200;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: .9rem;
  pointer-events: auto;
  background: var(--surface-overlay, rgba(0, 0, 0, 0.55));
  backdrop-filter: blur(7px);
}

.qb-export-dialog {
  width: min(580px, 100%);
  max-height: 88vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  outline: none;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-xl);
  background: var(--surface-popover);
  color: var(--text-primary);
  box-shadow: var(--shadow-xl);
}

.qb-export-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: .85rem;
  padding: .95rem 1.15rem .8rem;
  border-bottom: 1px solid var(--border-subtle);
  flex-shrink: 0;
}

.qb-export-header-copy { min-width: 0; }
.qb-export-title-row { display: flex; align-items: center; gap: .6rem; flex-wrap: wrap; }
.qb-export-header h2 { margin: 0; font-size: 1.05rem; }
.qb-export-pill {
  padding: .14rem .5rem;
  border-radius: var(--radius-full);
  background: var(--surface-card);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  font-size: .72rem;
}
.qb-export-header p { margin: .25rem 0 0; color: var(--text-secondary); font-size: .76rem; line-height: 1.45; }
.qb-icon-button { display: flex; padding: .3rem; flex-shrink: 0; }

.qb-export-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: .6rem;
  padding: 2.2rem 1.25rem;
  color: var(--text-secondary);
  font-size: .84rem;
}

.qb-export-form {
  display: flex;
  flex-direction: column;
  min-height: 0;
  flex: 1;
}

.qb-export-scroll {
  padding: .9rem 1.15rem;
  overflow-y: auto;
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: .8rem;
}

.qb-export-block {
  display: flex;
  flex-direction: column;
  gap: .55rem;
}

.qb-field {
  display: flex;
  flex-direction: column;
  gap: .32rem;
  font-size: .78rem;
}

.qb-field strong { color: var(--text-primary); font-size: .8rem; }
.qb-field small { color: var(--text-muted); font-size: .72rem; }
.qb-field-heading { display: flex; align-items: center; justify-content: space-between; gap: .5rem; flex-wrap: wrap; }
.qb-heading-links { display: flex; align-items: center; gap: .6rem; }
.qb-link-button {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--accent);
  font-size: .73rem;
}
.qb-link-button:hover:not(:disabled) { background: transparent; text-decoration: underline; }

.qb-field input,
.qb-field select,
.qb-field textarea {
  width: 100%;
  box-sizing: border-box;
  padding: .5rem .68rem;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: .84rem;
}
.qb-field input:focus,
.qb-field select:focus,
.qb-field textarea:focus { outline: 2px solid var(--accent); outline-offset: 1px; }

.qb-custom-instruction {
  padding-top: .2rem;
}
.qb-custom-instruction textarea {
  padding: .45rem .6rem;
  font-size: .78rem;
  line-height: 1.45;
  font-family: inherit;
  resize: vertical;
  min-height: 4.4rem;
  max-height: 11rem;
}
.qb-char-count {
  font-variant-numeric: tabular-nums;
}
.qb-char-count.over {
  color: var(--color-danger, #dc2626);
  font-weight: 600;
}

.qb-skill-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: .55rem;
  padding-top: .45rem;
  border-top: 1px solid var(--border-subtle);
}
.qb-field-compact { gap: .22rem; font-size: .73rem; }
.qb-field-compact span { color: var(--text-secondary); }
.qb-field-compact select { padding: .38rem .55rem; font-size: .78rem; }

.qb-meta-chips {
  display: flex;
  flex-wrap: wrap;
  gap: .35rem;
}
.qb-meta-chips span {
  padding: .16rem .5rem;
  border-radius: var(--radius-full);
  background: var(--surface-card);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
  font-size: .72rem;
}

.qb-field-grid-three {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: .55rem;
}

.qb-mode-card {
  padding: .7rem .8rem;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  display: flex;
  flex-direction: column;
  gap: .55rem;
}
.qb-mode-card.enabled {
  border-color: var(--accent-border);
  background: var(--accent-muted);
}

.qb-mode-toggle {
  display: flex;
  align-items: flex-start;
  gap: .55rem;
  cursor: pointer;
}
.qb-mode-toggle input { margin-top: .18rem; flex-shrink: 0; }
.qb-mode-copy { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: .15rem; }
.qb-mode-copy strong { font-size: .8rem; color: var(--text-primary); }
.qb-mode-copy small { font-size: .72rem; color: var(--text-secondary); line-height: 1.4; }

.qb-status-badge {
  flex-shrink: 0;
  padding: .16rem .48rem;
  border-radius: var(--radius-full);
  background: var(--surface-popover);
  border: 1px solid var(--border-default);
  color: var(--accent);
  font-size: .7rem;
  font-weight: 600;
  white-space: nowrap;
}
.qb-status-badge.ready { color: var(--color-success, #16a34a); border-color: var(--color-success, #16a34a); }
.qb-status-badge.warn { color: var(--color-warning); border-color: var(--warning-border); }

.qb-mode-details {
  padding-top: .5rem;
  border-top: 1px solid var(--border-subtle);
  display: flex;
  flex-direction: column;
  gap: .45rem;
  font-size: .74rem;
}

.qb-suggestion-compact strong { display: block; font-size: .74rem; color: var(--text-primary); }
.qb-suggestion-values { display: flex; flex-wrap: wrap; gap: .25rem .75rem; margin-top: .25rem; color: var(--text-secondary); }
.qb-mode-details p { margin: 0; color: var(--text-secondary); line-height: 1.45; white-space: pre-wrap; overflow-wrap: anywhere; }
.qb-mode-details .qb-suggestion-warning { color: var(--color-warning); font-weight: 600; }

.qb-export-progress { display: flex; align-items: center; gap: .55rem; }
.qb-export-progress-track { flex: 1; height: 6px; overflow: hidden; border-radius: var(--radius-full); background: var(--border-default); }
.qb-export-progress-track span { display: block; height: 100%; border-radius: inherit; background: var(--accent); transition: width .2s ease; }
.qb-export-cancel-btn { padding: .24rem .5rem; font-size: .72rem; background: var(--surface-popover); }

.qb-recovery-actions { display: flex; flex-wrap: wrap; gap: .4rem; }
.qb-recovery-actions button { padding: .35rem .6rem; font-size: .74rem; background: var(--surface-popover); }

.qb-directory-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: .5rem;
  align-items: center;
}
.qb-directory-row code {
  padding: .46rem .65rem;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  color: var(--text-secondary);
  font-size: .75rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.qb-output-preview {
  display: flex;
  flex-direction: column;
  gap: .18rem;
  padding: .55rem .7rem;
  border-left: 3px solid var(--accent);
  border-radius: var(--radius-sm);
  background: var(--surface-card);
  font-size: .75rem;
  color: var(--text-primary);
}
.qb-output-preview small { color: var(--text-muted); font-size: .71rem; }

.qb-export-error {
  padding: .6rem .75rem;
  margin: 0;
  border: 1px solid var(--error-border);
  border-radius: var(--radius-sm);
  background: var(--error-bg);
  color: var(--color-error);
  font-size: .76rem;
  overflow-wrap: anywhere;
}

.qb-export-actions {
  display: flex;
  justify-content: flex-end;
  gap: .55rem;
  padding: .75rem 1.15rem;
  border-top: 1px solid var(--border-subtle);
  background: var(--surface-popover);
  flex-shrink: 0;
}

button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: .35rem;
  padding: .48rem .8rem;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  color: var(--text-primary);
  font-size: .78rem;
  cursor: pointer;
}
button:hover:not(:disabled) { background: var(--surface-card-hover); }
button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
button:disabled { opacity: .5; cursor: not-allowed; }
.qb-primary { min-width: 140px; border-color: var(--accent); background: var(--accent); color: white; font-weight: 500; }
.qb-primary:hover:not(:disabled) { background: var(--accent-hover); }
.qb-secondary { min-width: 68px; }

.qb-export-fade-enter-active { transition: opacity .2s var(--ease-out); }
.qb-export-fade-leave-active { transition: opacity .15s ease-in; }
.qb-export-fade-enter-from, .qb-export-fade-leave-to { opacity: 0; }
.qb-export-fade-enter-from .qb-export-dialog, .qb-export-fade-leave-to .qb-export-dialog { transform: translateY(8px) scale(.98); }
.qb-export-dialog { transition: transform .2s var(--ease-out); }

@media (max-width: 560px) {
  .qb-export-overlay { align-items: flex-start; padding: .6rem; }
  .qb-export-dialog { max-height: calc(100vh - 1.2rem); }
  .qb-field-grid-three, .qb-skill-options, .qb-directory-row { grid-template-columns: 1fr; }
  .qb-export-actions { flex-direction: column-reverse; }
  .qb-export-actions button { width: 100%; }
}
</style>
