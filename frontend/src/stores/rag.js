import { defineStore } from 'pinia'
import { computed, reactive, ref } from 'vue'
import { api } from '../services/api'
import { useUIStore } from './ui'

export function defaultRAGConfig() {
  return {
    version: 1,
    enabled: false,
    sources: [],
    queryMode: 'auto',
    retrievalMode: 'bm25',
    topK: 4,
    maxContextChars: 3000,
    minScore: 0.15,
    embeddingProfileId: '',
    embeddingModel: '',
    embeddingEndpointPath: '/embeddings',
    ocrLanguage: 'auto',
  }
}

export function normalizeRAGConfig(raw) {
  const base = defaultRAGConfig()
  const src = raw && typeof raw === 'object' ? raw : {}
  const topK = Number(src.topK)
  const maxChars = Number(src.maxContextChars)
  const minScore = Number(src.minScore)
  return {
    version: Number(src.version) || 1,
    enabled: src.enabled === true,
    sources: Array.isArray(src.sources) ? src.sources.map(s => String(s || '').trim()).filter(Boolean) : [],
    queryMode: ['auto', 'local_ocr', 'vlm'].includes(src.queryMode) ? src.queryMode : base.queryMode,
    retrievalMode: ['bm25', 'hybrid'].includes(src.retrievalMode) ? src.retrievalMode : base.retrievalMode,
    topK: Number.isFinite(topK) ? Math.min(10, Math.max(1, Math.round(topK))) : base.topK,
    maxContextChars: Number.isFinite(maxChars) ? Math.min(12000, Math.max(500, Math.round(maxChars))) : base.maxContextChars,
    minScore: Number.isFinite(minScore) && minScore >= 0 ? minScore : base.minScore,
    embeddingProfileId: String(src.embeddingProfileId || '').trim(),
    embeddingModel: String(src.embeddingModel || '').trim(),
    embeddingEndpointPath: String(src.embeddingEndpointPath || '').trim() || '/embeddings',
    ocrLanguage: String(src.ocrLanguage || '').trim() || 'auto',
  }
}

export function normalizeRAGStatus(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  return {
    config: normalizeRAGConfig(src.config),
    revision: Number(src.revision || 0),
    indexing: src.indexing === true,
    jobId: String(src.jobId || ''),
    generation: Number(src.generation || 0),
    docCount: Number(src.docCount || 0),
    indexedDocCount: Number(src.indexedDocCount || 0),
    chunkCount: Number(src.chunkCount || 0),
    vectorCount: Number(src.vectorCount || 0),
    vectorModel: String(src.vectorModel || ''),
    ocrAvailable: src.ocrAvailable === true,
    ocrStatus: String(src.ocrStatus || ''),
    documents: Array.isArray(src.documents) ? src.documents : [],
    lastError: String(src.lastError || ''),
    updatedAt: String(src.updatedAt || ''),
  }
}

function errMsg(error) {
  return error?.message || String(error || '未知错误')
}

export const useRAGStore = defineStore('rag', () => {
  const ui = useUIStore()

  const status = ref(normalizeRAGStatus(null))
  const draftConfig = reactive(defaultRAGConfig())
  const loading = ref(false)
  const working = ref(false)
  const picking = ref(false)
  const parsingPdfPath = ref('')
  const error = ref('')

  const progress = reactive({
    revision: 0,
    jobId: '',
    stage: '',
    current: 0,
    total: 0,
    currentFile: '',
    message: '',
  })

  const previewQuery = ref('')
  const previewResults = ref([])
  const previewLoading = ref(false)
  const previewSearched = ref(false)
  let previewSeq = 0

  // Keyed by `${sessionId}::${recordId}` and also `${recordId}` fallback; guarded by epoch
  const roundHits = reactive({})
  const latestEpoch = ref(0)
  const expandedHitKeys = reactive({})

  const enabled = computed(() => status.value.config.enabled === true)
  const sources = computed(() => status.value.config.sources || [])
  const hasSources = computed(() => sources.value.length > 0)
  const docCount = computed(() => status.value.docCount || 0)
  const indexedDocCount = computed(() => status.value.indexedDocCount || 0)
  const chunkCount = computed(() => status.value.chunkCount || 0)
  const indexing = computed(() => status.value.indexing === true)
  const busy = computed(() => working.value || indexing.value || Boolean(parsingPdfPath.value))
  const mutating = computed(() => working.value || Boolean(parsingPdfPath.value))
  const canEditSources = computed(() => !picking.value && !mutating.value)

  const configDirty = computed(() => {
    const saved = status.value.config
    return (
      draftConfig.enabled !== saved.enabled ||
      draftConfig.queryMode !== saved.queryMode ||
      draftConfig.retrievalMode !== saved.retrievalMode ||
      Number(draftConfig.topK) !== Number(saved.topK) ||
      Number(draftConfig.maxContextChars) !== Number(saved.maxContextChars) ||
      draftConfig.embeddingProfileId !== saved.embeddingProfileId ||
      draftConfig.embeddingModel !== saved.embeddingModel ||
      draftConfig.embeddingEndpointPath !== saved.embeddingEndpointPath ||
      draftConfig.ocrLanguage !== saved.ocrLanguage
    )
  })

  const pillLabel = computed(() => {
    if (indexing.value) return '知识库 · 索引中'
    if (!hasSources.value) return '知识库 · 未导入'
    if (!enabled.value) return '知识库 · 关'
    return `知识库 · ${chunkCount.value}段`
  })

  const pillStateClass = computed(() => {
    if (indexing.value) return 'rag-indexing'
    if (!hasSources.value) return 'rag-empty'
    return enabled.value ? 'rag-on' : 'rag-off'
  })

  const summaryText = computed(() => {
    if (indexing.value) return progress.message || '正在构建知识库索引…'
    if (!hasSources.value) return '暂未导入知识库'
    const base = `已导入 ${sources.value.length} 个路径 · ${indexedDocCount.value}/${docCount.value} 份文档 · ${chunkCount.value} 个片段`
    return enabled.value ? base : `${base}（当前关闭）`
  })

  function syncDraftFromStatus(nextStatus) {
    Object.assign(draftConfig, normalizeRAGConfig(nextStatus.config))
  }

  function resetProgress() {
    progress.revision = 0
    progress.jobId = ''
    progress.stage = ''
    progress.current = 0
    progress.total = 0
    progress.currentFile = ''
    progress.message = ''
  }

  function applyStatus(rawStatus, { syncDraft = true } = {}) {
    const normalized = normalizeRAGStatus(rawStatus)
    if (status.value.revision > 0 && normalized.revision < status.value.revision) {
      return status.value
    }
    status.value = normalized
    if (syncDraft) {
      syncDraftFromStatus(normalized)
    } else {
      // Always mirror authoritative source list & enabled toggle from backend
      draftConfig.sources = [...normalized.config.sources]
      draftConfig.enabled = normalized.config.enabled
    }
    if (!normalized.indexing) {
      resetProgress()
    }
    return normalized
  }

  function applyProgress(raw) {
    if (!raw || typeof raw !== 'object') return
    const incomingRev = Number(raw.revision || 0)
    if (status.value.revision > 0 && incomingRev < status.value.revision) {
      return
    }
    const incomingJobId = String(raw.jobId || '')
    const activeJobId = status.value.jobId || progress.jobId
    // Drop stale events from an older job if we already know a newer jobId
    if (incomingRev === 0 && activeJobId && incomingJobId && activeJobId !== incomingJobId && status.value.indexing && status.value.jobId === activeJobId) {
      return
    }
    if (incomingRev > status.value.revision) {
      status.value = { ...status.value, revision: incomingRev }
    }
    progress.revision = incomingRev || progress.revision
    progress.jobId = incomingJobId
    progress.stage = String(raw.stage || '')
    progress.current = Number(raw.current || 0)
    progress.total = Number(raw.total || 0)
    progress.currentFile = String(raw.currentFile || '')
    progress.message = String(raw.message || '')
    if (raw.stage === 'scanning' || raw.stage === 'parsing' || raw.stage === 'embedding' || raw.stage === 'saving') {
      status.value = { ...status.value, indexing: true, jobId: incomingJobId || status.value.jobId }
    } else if (raw.stage === 'done' || raw.stage === 'error') {
      status.value = { ...status.value, indexing: false }
      resetProgress()
    }
  }

  function hitKeyFor(sessionId, recordId) {
    const sid = String(sessionId || '').trim()
    const rid = String(recordId || '').trim()
    if (!rid) return ''
    return sid ? `${sid}::${rid}` : rid
  }

  function applyRetrievalEvent(raw) {
    if (!raw || typeof raw !== 'object') return
    const epoch = Number(raw.epoch || 0)
    if (epoch > 0 && latestEpoch.value > 0 && epoch < latestEpoch.value) {
      // Stale event from a previous exam / conversation epoch
      return
    }
    if (epoch > latestEpoch.value) {
      latestEpoch.value = epoch
    }
    const recordId = String(raw.recordId || '').trim()
    if (!recordId) return
    const sessionId = String(raw.sessionId || '').trim()
    const used = raw.used === true
    const degraded = raw.degraded === true
    const hitCount = Number(raw.hitCount || 0)
    if (!used && !degraded && hitCount === 0) {
      clearRoundHit(sessionId, recordId)
      return
    }
    const payload = {
      epoch,
      sessionId,
      recordId,
      enabled: raw.enabled === true,
      used,
      degraded,
      degradeReason: String(raw.degradeReason || ''),
      extractionMethod: String(raw.extractionMethod || ''),
      retrievalMode: String(raw.retrievalMode || ''),
      elapsedMs: Number(raw.elapsedMs || 0),
      hitCount,
      hits: Array.isArray(raw.hits) ? raw.hits : [],
    }
    const fullKey = hitKeyFor(sessionId, recordId)
    if (fullKey) roundHits[fullKey] = payload
    roundHits[recordId] = payload
  }

  function clearRoundHit(sessionId, recordId) {
    const rid = String(recordId || '').trim()
    if (!rid) return
    const fullKey = hitKeyFor(sessionId, rid)
    if (fullKey) {
      delete roundHits[fullKey]
      delete expandedHitKeys[fullKey]
    }
    delete roundHits[rid]
    delete expandedHitKeys[rid]
  }

  function getRoundHit(round, sessionId = '') {
    if (!round || !round.recordId) return null
    const fullKey = hitKeyFor(sessionId || round.sessionId, round.recordId)
    if (fullKey && roundHits[fullKey]) return roundHits[fullKey]
    return roundHits[round.recordId] || null
  }

  function toggleRoundHitExpand(key) {
    if (!key) return
    expandedHitKeys[key] = !expandedHitKeys[key]
  }

  function clearRoundHits() {
    for (const k of Object.keys(roundHits)) delete roundHits[k]
    for (const k of Object.keys(expandedHitKeys)) delete expandedHitKeys[k]
  }

  async function refresh() {
    loading.value = true
    error.value = ''
    try {
      const next = await api.getRAGStatus()
      return applyStatus(next, { syncDraft: !configDirty.value })
    } catch (e) {
      error.value = errMsg(e)
      return null
    } finally {
      loading.value = false
    }
  }

  async function initialize() {
    return refresh()
  }

  function beginEdit() {
    syncDraftFromStatus(status.value)
    error.value = ''
  }

  async function setEnabled(nextEnabled) {
    if (working.value) return false
    working.value = true
    error.value = ''
    try {
      const next = await api.setRAGEnabled(Boolean(nextEnabled))
      applyStatus(next, { syncDraft: !configDirty.value })
      ui.showToast(nextEnabled ? '已启用 RAG 知识库' : '已关闭 RAG 知识库', 'info', 1800)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`切换知识库状态失败：${error.value}`, 'error', 2800)
      return false
    } finally {
      working.value = false
    }
  }

  async function toggleEnabled() {
    return setEnabled(!enabled.value)
  }

  async function addPaths(paths, { autoEnable = false } = {}) {
    const cleaned = Array.isArray(paths) ? paths.map(p => String(p || '').trim()).filter(Boolean) : []
    if (mutating.value || cleaned.length === 0) return false
    working.value = true
    error.value = ''
    try {
      const next = await api.addRAGPaths(cleaned)
      applyStatus(next, { syncDraft: !configDirty.value })
      if (autoEnable && !status.value.config.enabled && status.value.config.sources.length > 0) {
        const enabledStatus = await api.setRAGEnabled(true)
        applyStatus(enabledStatus, { syncDraft: !configDirty.value })
      }
      const msg = status.value.indexing
        ? `已追加 ${cleaned.length} 个路径，后台合并索引中（可继续添加）…`
        : `已导入 ${cleaned.length} 个路径，当前共 ${status.value.chunkCount} 个片段`
      ui.showToast(msg, 'success', 2400)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`导入知识库路径失败：${error.value}`, 'error', 3200)
      return false
    } finally {
      working.value = false
    }
  }

  async function importFiles({ autoEnable = true } = {}) {
    if (picking.value || mutating.value) return false
    picking.value = true
    error.value = ''
    try {
      const paths = await api.selectRAGFiles()
      if (!Array.isArray(paths) || paths.length === 0) return false
      return await addPaths(paths, { autoEnable })
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`导入知识库文件失败：${error.value}`, 'error', 3200)
      return false
    } finally {
      picking.value = false
    }
  }

  async function importDirectory({ autoEnable = true } = {}) {
    if (picking.value || mutating.value) return false
    picking.value = true
    error.value = ''
    try {
      const dir = await api.selectRAGDirectory()
      if (!dir) return false
      return await addPaths([dir], { autoEnable })
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`导入知识库文件夹失败：${error.value}`, 'error', 3200)
      return false
    } finally {
      picking.value = false
    }
  }

  function invalidatePreview() {
    previewSeq += 1
    previewResults.value = []
    previewSearched.value = false
    previewLoading.value = false
  }

  async function removeSource(path) {
    if (mutating.value || !path) return false
    working.value = true
    error.value = ''
    try {
      const next = await api.removeRAGPath(path)
      applyStatus(next, { syncDraft: !configDirty.value })
      invalidatePreview()
      ui.showToast('已移除该路径，不再参与检索', 'info', 2000)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`移除路径失败：${error.value}`, 'error', 2800)
      return false
    } finally {
      working.value = false
    }
  }

  async function clearSources({ silentSuccess = false } = {}) {
    if (mutating.value) return false
    working.value = true
    error.value = ''
    resetProgress()
    invalidatePreview()
    clearRoundHits()
    try {
      const next = await api.clearRAGSources()
      applyStatus(next, { syncDraft: !configDirty.value })
      if (!silentSuccess) ui.showToast('已彻底清空临时知识库与索引缓存（检索参数已保留）', 'info', 2400)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`清空知识库失败：${error.value}`, 'error', 2800)
      return false
    } finally {
      working.value = false
    }
  }

  async function rebuildIndex() {
    if (mutating.value) return false
    working.value = true
    error.value = ''
    try {
      const next = await api.rebuildRAGIndex()
      applyStatus(next, { syncDraft: !configDirty.value })
      const msg = status.value.indexing
        ? '已启动知识库索引重建，请稍候…'
        : `索引重建完成：${status.value.indexedDocCount} 份文档 · ${status.value.chunkCount} 个片段`
      ui.showToast(msg, 'success', 2600)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`重建索引失败：${error.value}`, 'error', 3200)
      return false
    } finally {
      working.value = false
    }
  }

  async function parsePDFWithModel(path) {
    if (busy.value || !path) return false
    parsingPdfPath.value = path
    error.value = ''
    try {
      const next = await api.parseRAGPDFWithModel(path)
      applyStatus(next, { syncDraft: !configDirty.value })
      ui.showToast('PDF 模型解析并入库完成', 'success', 2500)
      return true
    } catch (e) {
      error.value = errMsg(e)
      ui.showToast(`模型解析 PDF 失败：${error.value}`, 'error', 3400)
      return false
    } finally {
      parsingPdfPath.value = ''
    }
  }

  async function saveConfig({ silent = false } = {}) {
    if (working.value) return false
    working.value = true
    error.value = ''
    try {
      const payload = normalizeRAGConfig({
        ...draftConfig,
        sources: status.value.config.sources,
      })
      const next = await api.saveRAGConfig(payload)
      applyStatus(next, { syncDraft: true })
      if (!silent) ui.showToast('知识库配置已保存', 'success', 2000)
      return true
    } catch (e) {
      error.value = errMsg(e)
      if (!silent) ui.showToast(`保存知识库配置失败：${error.value}`, 'error', 3000)
      return false
    } finally {
      working.value = false
    }
  }

  async function searchPreview(rawQuery) {
    const q = String(rawQuery !== undefined ? rawQuery : previewQuery.value).trim()
    previewQuery.value = q
    if (!q) {
      invalidatePreview()
      return []
    }
    const seq = ++previewSeq
    const startRev = status.value.revision
    previewLoading.value = true
    error.value = ''
    try {
      const hits = await api.searchRAGPreview(q)
      if (seq !== previewSeq || status.value.revision !== startRev) {
        return []
      }
      previewResults.value = Array.isArray(hits) ? hits : []
      previewSearched.value = true
      return previewResults.value
    } catch (e) {
      if (seq !== previewSeq || status.value.revision !== startRev) {
        return []
      }
      error.value = errMsg(e)
      previewResults.value = []
      previewSearched.value = true
      return []
    } finally {
      if (seq === previewSeq) {
        previewLoading.value = false
      }
    }
  }

  return {
    status,
    draftConfig,
    loading,
    working,
    picking,
    mutating,
    canEditSources,
    parsingPdfPath,
    error,
    progress,
    previewQuery,
    previewResults,
    previewLoading,
    previewSearched,
    roundHits,
    expandedHitKeys,
    enabled,
    sources,
    hasSources,
    docCount,
    indexedDocCount,
    chunkCount,
    indexing,
    busy,
    configDirty,
    pillLabel,
    pillStateClass,
    summaryText,
    initialize,
    refresh,
    beginEdit,
    applyStatus,
    applyProgress,
    applyRetrievalEvent,
    getRoundHit,
    clearRoundHit,
    toggleRoundHitExpand,
    clearRoundHits,
    setEnabled,
    toggleEnabled,
    addPaths,
    importFiles,
    importDirectory,
    removeSource,
    clearSources,
    rebuildIndex,
    parsePDFWithModel,
    saveConfig,
    searchPreview,
  }
})
