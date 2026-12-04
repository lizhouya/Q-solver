<template>
  <div class="rag-panel">
    <!-- Overview & Toggle -->
    <div class="rag-card rag-header-card">
      <div class="rag-header-top">
        <label class="rag-switch-row">
          <input
            v-model="rag.draftConfig.enabled"
            type="checkbox"
            :disabled="rag.mutating"
            @change="handleQuickToggle"
          />
          <span>
            <strong>启用 RAG 临时知识库</strong>
            <small>本次笔试临时生效，不持久化旧来源；用完可随时一键清理，退出软件自动清空索引缓存。</small>
          </span>
        </label>
        <div class="rag-header-actions">
          <button
            type="button"
            class="btn-rag-secondary"
            :disabled="rag.mutating || !rag.hasSources"
            @click="rag.rebuildIndex"
          >
            <Icon name="refresh" :size="13" :spinning="rag.indexing" />
            <span>{{ rag.indexing ? '索引中…' : '重建索引' }}</span>
          </button>
        </div>
      </div>

      <div class="rag-metrics-row">
        <span class="rag-metric-chip">文档：<b>{{ rag.indexedDocCount }}/{{ rag.docCount }}</b></span>
        <span class="rag-metric-chip">分块：<b>{{ rag.chunkCount }}</b></span>
        <span class="rag-metric-chip" :class="rag.status.ocrAvailable ? 'ok' : 'warn'">
          本地 OCR：<b>{{ rag.status.ocrAvailable ? '可用' : '不可用' }}</b>
        </span>
        <span v-if="rag.status.vectorCount > 0" class="rag-metric-chip ok">
          向量：<b>{{ rag.status.vectorCount }}</b>
        </span>
      </div>

      <div v-if="rag.indexing" class="rag-progress-box" role="status">
        <div class="rag-progress-head">
          <span>{{ rag.progress.message || '正在处理知识库…' }}</span>
          <span v-if="rag.progress.total > 0">{{ rag.progress.current }}/{{ rag.progress.total }}</span>
        </div>
        <div class="rag-progress-track">
          <div class="rag-progress-bar" :style="{ width: progressPercent + '%' }"></div>
        </div>
      </div>

      <p v-if="rag.error || rag.status.lastError" class="rag-error-text" role="alert">
        {{ rag.error || rag.status.lastError }}
      </p>
    </div>

    <!-- Sources Import -->
    <div class="rag-card">
      <div class="rag-section-head">
        <div>
          <h4>临时知识库文件 / 目录</h4>
          <p class="rag-hint">支持 MD / TXT / JSON / CSV / DOCX / PDF（单文件上限 64 MiB；可跨目录多次添加，索引期间也可继续追加或清理）。</p>
        </div>
        <div class="rag-btn-group">
          <button type="button" class="btn-rag-primary" :disabled="!rag.canEditSources" @click="rag.importFiles()">
            <Icon name="file" :size="13" />
            <span>{{ rag.picking ? '选择中…' : '添加文件' }}</span>
          </button>
          <button type="button" class="btn-rag-secondary" :disabled="!rag.canEditSources" @click="rag.importDirectory()">
            <span>添加文件夹</span>
          </button>
          <button
            v-if="rag.hasSources"
            type="button"
            class="btn-rag-danger"
            :disabled="rag.mutating"
            @click="rag.clearSources()"
          >
            <span>清空临时知识库</span>
          </button>
        </div>
      </div>

      <div v-if="!rag.hasSources" class="rag-empty-sources">
        尚未导入任何临时知识库路径。点击上方「添加文件」或「添加文件夹」即可多次选取不同目录资料，笔试结束后一键清空。
      </div>

      <ul v-else class="rag-source-list">
        <li v-for="src in rag.sources" :key="src" class="rag-source-item">
          <code class="rag-source-path" :title="src">{{ src }}</code>
          <button
            type="button"
            class="rag-icon-btn danger"
            :disabled="rag.mutating"
            title="立即移除此路径"
            @click="rag.removeSource(src)"
          >
            <Icon name="trash" :size="13" />
          </button>
        </li>
      </ul>

      <div v-if="rag.status.documents.length > 0" class="rag-doc-list-wrap">
        <div class="rag-doc-list-title">已扫描文档明细（{{ rag.status.documents.length }}）</div>
        <div class="rag-doc-list">
          <div v-for="doc in rag.status.documents" :key="doc.id || doc.path" class="rag-doc-row">
            <div class="rag-doc-main">
              <span class="rag-doc-title" :title="doc.path">{{ doc.title || doc.path }}</span>
              <span class="rag-doc-badge" :class="`status-${doc.status}`">{{ docStatusLabel(doc) }}</span>
            </div>
            <div class="rag-doc-actions">
              <span v-if="doc.errorMsg" class="rag-doc-err" :title="doc.errorMsg">{{ doc.errorMsg }}</span>
              <button
                v-if="doc.status === 'needs_model_parse'"
                type="button"
                class="btn-rag-mini"
                :disabled="rag.busy"
                @click="rag.parsePDFWithModel(doc.path)"
              >
                {{ rag.parsingPdfPath === doc.path ? '解析中…' : '用当前模型解析' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Retrieval & Query Extraction Strategy -->
    <div class="rag-card">
      <div class="rag-section-head">
        <div>
          <h4>检索与提词参数</h4>
          <p class="rag-hint">默认全本地零费用；快速解题（Fast 模式）仅使用热 OCR 与本地 BM25 以保证速度。</p>
        </div>
        <button
          type="button"
          class="btn-rag-secondary"
          :disabled="rag.busy || !rag.configDirty"
          @click="rag.saveConfig()"
        >
          {{ rag.configDirty ? '保存参数' : '已同步' }}
        </button>
      </div>

      <div class="rag-form-grid">
        <label class="rag-field">
          <span>截图提词方式</span>
          <select v-model="rag.draftConfig.queryMode" :disabled="rag.busy">
            <option value="auto">本地 OCR 优先 + VLM 回退（推荐）</option>
            <option value="local_ocr">仅本地离线 OCR（零费用）</option>
            <option value="vlm">仅 VLM 模型提词（公式/代码更准）</option>
          </select>
        </label>

        <label class="rag-field">
          <span>检索引擎</span>
          <select v-model="rag.draftConfig.retrievalMode" :disabled="rag.busy">
            <option value="bm25">纯本地 BM25（零额外费用）</option>
            <option value="hybrid">BM25 + Embedding 向量混合（RRF）</option>
          </select>
        </label>

        <label class="rag-field">
          <span>召回片段数 Top-K（{{ rag.draftConfig.topK }}）</span>
          <input v-model.number="rag.draftConfig.topK" type="range" min="1" max="10" step="1" :disabled="rag.busy" />
        </label>

        <label class="rag-field">
          <span>最大注入字符（{{ rag.draftConfig.maxContextChars }}）</span>
          <input v-model.number="rag.draftConfig.maxContextChars" type="range" min="500" max="12000" step="500" :disabled="rag.busy" />
        </label>
      </div>

      <div v-if="rag.draftConfig.retrievalMode === 'hybrid'" class="rag-embedding-box">
        <div class="rag-embedding-title">Embedding 向量连接配置（密钥仅在后端加密读取）</div>
        <div class="rag-form-grid">
          <label class="rag-field">
            <span>复用已保存的 API 连接</span>
            <select v-model="rag.draftConfig.embeddingProfileId" :disabled="rag.busy">
              <option value="">使用当前主连接</option>
              <option v-for="p in profiles" :key="p.id" :value="p.id">
                {{ p.name }} ({{ p.addressLabel || p.apiProtocol }})
              </option>
            </select>
          </label>
          <label class="rag-field">
            <span>Embedding 模型名</span>
            <input
              v-model="rag.draftConfig.embeddingModel"
              type="text"
              placeholder="例如：text-embedding-3-small / bge-m3"
              :disabled="rag.busy"
            />
          </label>
          <label class="rag-field rag-field-wide">
            <span>Embedding 路径（默认 /embeddings）</span>
            <input
              v-model="rag.draftConfig.embeddingEndpointPath"
              type="text"
              placeholder="/embeddings"
              :disabled="rag.busy"
            />
          </label>
        </div>
        <p class="rag-hint">若 Embedding 接口不可用或维度变化，解题时会自动无感降级为本地 BM25。</p>
      </div>
    </div>

    <!-- Pre-Exam Test Retrieval -->
    <div class="rag-card">
      <div class="rag-section-head">
        <div>
          <h4>考前试检索</h4>
          <p class="rag-hint">输入知识点或题目关键词，验证知识库能否准确命中。</p>
        </div>
      </div>

      <div class="rag-search-row">
        <input
          v-model="rag.previewQuery"
          type="text"
          placeholder="输入测试问题或关键词，例如：B+树 索引 / 红黑树 / 事务隔离级别"
          :disabled="rag.previewLoading || rag.chunkCount === 0"
          @keydown.enter.prevent="rag.searchPreview()"
        />
        <button
          type="button"
          class="btn-rag-primary"
          :disabled="rag.previewLoading || rag.chunkCount === 0 || !rag.previewQuery.trim()"
          @click="rag.searchPreview()"
        >
          <Icon name="search" :size="13" />
          <span>{{ rag.previewLoading ? '检索中…' : '试检索' }}</span>
        </button>
      </div>

      <div v-if="rag.previewSearched && rag.previewResults.length === 0" class="rag-empty-sources">
        未命中相关片段，请尝试更换关键词或检查文档是否已索引。
      </div>

      <div v-else-if="rag.previewResults.length > 0" class="rag-hit-list">
        <div v-for="(hit, idx) in rag.previewResults" :key="hit.chunk?.id || idx" class="rag-hit-item">
          <div class="rag-hit-head">
            <strong>#{{ idx + 1 }} {{ hit.chunk?.sourceTitle || '知识片段' }}</strong>
            <span v-if="hit.chunk?.section" class="rag-hit-section">{{ hit.chunk.section }}</span>
            <span class="rag-hit-score">score {{ Number(hit.score || 0).toFixed(3) }}</span>
          </div>
          <p class="rag-hit-snippet">{{ hit.snippet || hit.chunk?.text }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRAGStore } from '../stores/rag'
import { useSettingsStore } from '../stores/settings'
import Icon from './Icon.vue'

const rag = useRAGStore()
const settingsStore = useSettingsStore()

const profiles = computed(() => Array.isArray(settingsStore.connectionProfiles) ? settingsStore.connectionProfiles : [])

const progressPercent = computed(() => {
  if (!rag.progress.total || rag.progress.total <= 0) return rag.indexing ? 35 : 0
  return Math.min(100, Math.max(5, Math.round((rag.progress.current / rag.progress.total) * 100)))
})

function docStatusLabel(doc) {
  if (!doc) return ''
  switch (doc.status) {
    case 'indexed':
      return `已索引 · ${doc.chunkCount || 0} 段 (${doc.parserUsed || 'text'})`
    case 'needs_model_parse':
      return '扫描 PDF · 需模型解析'
    case 'skipped':
      return '已跳过'
    case 'error':
      return '解析失败'
    default:
      return doc.status || '未知'
  }
}

async function handleQuickToggle() {
  await rag.setEnabled(rag.draftConfig.enabled)
}
</script>

<style scoped>
.rag-panel {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
  padding-bottom: var(--sp-2);
}

.rag-card {
  padding: var(--sp-3-5, 14px);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2-5, 10px);
}

.rag-header-top,
.rag-section-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--sp-3);
}

.rag-section-head h4 {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: var(--weight-semibold);
  color: var(--text-primary);
}

.rag-hint {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--text-muted);
  line-height: 1.5;
}

.rag-switch-row {
  display: flex;
  align-items: flex-start;
  gap: var(--sp-2);
  cursor: pointer;
}

.rag-switch-row input[type='checkbox'] {
  margin-top: 3px;
  accent-color: var(--accent);
}

.rag-switch-row strong {
  display: block;
  font-size: var(--text-sm);
  color: var(--text-primary);
}

.rag-switch-row small {
  display: block;
  font-size: var(--text-xs);
  color: var(--text-muted);
  line-height: 1.45;
}

.rag-metrics-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
}

.rag-metric-chip {
  padding: 2px 8px;
  border-radius: var(--radius-full);
  border: 1px solid var(--border-subtle);
  background: var(--surface-input);
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.rag-metric-chip.ok {
  border-color: var(--success-border);
  background: var(--success-bg);
  color: var(--color-success);
}

.rag-metric-chip.warn {
  border-color: var(--warning-border);
  background: var(--warning-bg);
  color: var(--color-warning);
}

.rag-progress-box {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.rag-progress-head {
  display: flex;
  justify-content: space-between;
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.rag-progress-track {
  height: 5px;
  border-radius: var(--radius-full);
  background: var(--surface-input);
  overflow: hidden;
}

.rag-progress-bar {
  height: 100%;
  background: var(--accent);
  transition: width 0.2s ease;
}

.rag-error-text {
  margin: 0;
  padding: var(--sp-2);
  border-radius: var(--radius-sm);
  border: 1px solid var(--error-border);
  background: var(--error-bg);
  color: var(--color-error);
  font-size: var(--text-xs);
}

.rag-btn-group,
.rag-header-actions {
  display: flex;
  align-items: center;
  gap: var(--sp-1-5, 6px);
  flex-shrink: 0;
}

.btn-rag-primary,
.btn-rag-secondary,
.btn-rag-danger,
.btn-rag-mini {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
  font-weight: var(--weight-medium);
  cursor: pointer;
  white-space: nowrap;
}

.btn-rag-primary {
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #fff;
}

.btn-rag-secondary {
  border: 1px solid var(--border-default);
  background: var(--surface-input);
  color: var(--text-primary);
}

.btn-rag-danger {
  border: 1px solid var(--error-border);
  background: var(--error-bg);
  color: var(--color-error);
}

.btn-rag-mini {
  padding: 3px 8px;
  border: 1px solid var(--accent-border);
  background: var(--accent-muted);
  color: var(--accent);
}

.btn-rag-primary:disabled,
.btn-rag-secondary:disabled,
.btn-rag-danger:disabled,
.btn-rag-mini:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.rag-empty-sources {
  padding: var(--sp-3);
  border: 1px dashed var(--border-default);
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
  color: var(--text-muted);
  text-align: center;
}

.rag-source-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.rag-source-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: 6px 8px;
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  border: 1px solid var(--border-subtle);
}

.rag-source-path {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rag-icon-btn {
  width: 24px;
  height: 24px;
  border: none;
  background: transparent;
  border-radius: var(--radius-xs);
  color: var(--text-muted);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.rag-icon-btn.danger:hover:not(:disabled) {
  background: var(--error-bg);
  color: var(--color-error);
}

.rag-doc-list-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.rag-doc-list-title {
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--text-secondary);
}

.rag-doc-list {
  max-height: 150px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.rag-doc-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  padding: 5px 8px;
  border-radius: var(--radius-xs);
  background: var(--surface-input);
  font-size: 11px;
}

.rag-doc-main {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.rag-doc-title {
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rag-doc-badge {
  padding: 1px 6px;
  border-radius: var(--radius-full);
  font-size: 10px;
  white-space: nowrap;
}

.rag-doc-badge.status-indexed {
  background: var(--success-bg);
  color: var(--color-success);
}

.rag-doc-badge.status-needs_model_parse,
.rag-doc-badge.status-skipped {
  background: var(--warning-bg);
  color: var(--color-warning);
}

.rag-doc-badge.status-error {
  background: var(--error-bg);
  color: var(--color-error);
}

.rag-doc-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.rag-doc-err {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-error);
}

.rag-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--sp-2-5, 10px);
}

.rag-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.rag-field-wide {
  grid-column: 1 / -1;
}

.rag-field select,
.rag-field input[type='text'] {
  width: 100%;
  box-sizing: border-box;
  padding: 6px 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-xs);
}

.rag-embedding-box {
  padding: var(--sp-2-5, 10px);
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-elevated);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}

.rag-embedding-title {
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--text-primary);
}

.rag-search-row {
  display: flex;
  gap: var(--sp-2);
}

.rag-search-row input {
  flex: 1;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-xs);
}

.rag-hit-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 200px;
  overflow-y: auto;
}

.rag-hit-item {
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-subtle);
  background: var(--surface-input);
}

.rag-hit-head {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--text-xs);
  color: var(--text-primary);
  margin-bottom: 4px;
}

.rag-hit-section {
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rag-hit-score {
  margin-left: auto;
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--accent);
  white-space: nowrap;
}

.rag-hit-snippet {
  margin: 0;
  font-size: 11px;
  color: var(--text-secondary);
  line-height: 1.5;
  white-space: pre-wrap;
}
</style>
