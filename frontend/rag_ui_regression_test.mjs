import assert from 'node:assert/strict'
import fs from 'node:fs'
import vm from 'node:vm'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { reactive, ref, computed } = require('vue')
const { defineStore, createPinia, setActivePinia } = require('pinia')

const storeSource = fs.readFileSync(new URL('./src/stores/rag.js', import.meta.url), 'utf8')
  .replace(/^import .*$/gm, '')
  .replace(/export function /g, 'function ')
  .replace('export const useRAGStore', 'const useRAGStore')

function setup() {
  setActivePinia(createPinia())
  const toasts = []
  const calls = []
  const ui = reactive({
    showToast(text, type) {
      toasts.push({ text, type })
    },
  })

  let currentStatus = {
    config: {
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
    },
    revision: 1,
    indexing: false,
    jobId: '',
    generation: 1,
    docCount: 0,
    indexedDocCount: 0,
    chunkCount: 0,
    vectorCount: 0,
    vectorModel: '',
    ocrAvailable: true,
    ocrStatus: 'ready',
    documents: [],
    lastError: '',
    updatedAt: '',
  }

  const api = {
    getRAGStatus: async () => structuredClone(currentStatus),
    setRAGEnabled: async (enabled) => {
      calls.push(['setRAGEnabled', enabled])
      currentStatus.config.enabled = Boolean(enabled)
      return structuredClone(currentStatus)
    },
    selectRAGFiles: async () => ['D:/notes/algo.md', 'D:/notes/os.docx'],
    selectRAGDirectory: async () => 'D:/exam-bank',
    addRAGPaths: async (paths) => {
      calls.push(['addRAGPaths', paths])
      currentStatus.config.sources = Array.from(new Set([...currentStatus.config.sources, ...paths]))
      currentStatus.docCount = currentStatus.config.sources.length
      currentStatus.indexedDocCount = currentStatus.config.sources.length
      currentStatus.chunkCount = currentStatus.config.sources.length * 12
      currentStatus.generation += 1
      currentStatus.revision += 1
      return structuredClone(currentStatus)
    },
    removeRAGPath: async (p) => {
      calls.push(['removeRAGPath', p])
      currentStatus.config.sources = currentStatus.config.sources.filter(item => item !== p)
      currentStatus.docCount = currentStatus.config.sources.length
      currentStatus.indexedDocCount = currentStatus.config.sources.length
      currentStatus.chunkCount = currentStatus.config.sources.length * 12
      currentStatus.revision += 1
      return structuredClone(currentStatus)
    },
    clearRAGSources: async () => {
      calls.push(['clearRAGSources'])
      currentStatus.config.sources = []
      currentStatus.indexing = false
      currentStatus.docCount = 0
      currentStatus.indexedDocCount = 0
      currentStatus.chunkCount = 0
      currentStatus.revision += 1
      return structuredClone(currentStatus)
    },
    rebuildRAGIndex: async () => {
      calls.push(['rebuildRAGIndex'])
      currentStatus.generation += 1
      return structuredClone(currentStatus)
    },
    parseRAGPDFWithModel: async (p) => {
      calls.push(['parseRAGPDFWithModel', p])
      currentStatus.chunkCount += 5
      return structuredClone(currentStatus)
    },
    saveRAGConfig: async (cfg) => {
      calls.push(['saveRAGConfig', structuredClone(cfg)])
      currentStatus.config = structuredClone(cfg)
      return structuredClone(currentStatus)
    },
    searchRAGPreview: async (q) => {
      calls.push(['searchRAGPreview', q])
      return [
        {
          chunk: { id: 'c1', sourceTitle: 'algo.md', section: '动态规划', text: '背包问题状态转移方程' },
          score: 0.91,
          bm25Score: 4.2,
          vectorScore: 0,
          snippet: '背包问题状态转移方程',
        },
      ]
    },
  }

  const context = vm.createContext({
    defineStore,
    reactive,
    ref,
    computed,
    api,
    useUIStore: () => ui,
  })
  vm.runInContext(`${storeSource}\nthis.__useRAGStore = useRAGStore;`, context)
  return { rag: context.__useRAGStore(), api, calls, toasts }
}

async function runTests() {
  const { rag, calls } = setup()

  // 1. Initial empty state
  await rag.initialize()
  assert.equal(rag.hasSources, false)
  assert.equal(rag.enabled, false)
  assert.equal(rag.pillLabel, '知识库 · 未导入')

  // 2. Import files auto-enables RAG
  const imported = await rag.importFiles({ autoEnable: true })
  assert.equal(imported, true)
  assert.equal(rag.hasSources, true)
  assert.equal(rag.enabled, true)
  assert.equal(rag.chunkCount, 24)
  assert.equal(rag.pillLabel, '知识库 · 24段')

  // 3. Toggle off & on
  await rag.toggleEnabled()
  assert.equal(rag.enabled, false)
  assert.equal(rag.pillLabel, '知识库 · 关')
  await rag.toggleEnabled()
  assert.equal(rag.enabled, true)

  // 4. Draft config dirty tracking and save
  rag.draftConfig.topK = 6
  rag.draftConfig.retrievalMode = 'hybrid'
  rag.draftConfig.embeddingModel = 'text-embedding-3-small'
  assert.equal(rag.configDirty, true)
  const saved = await rag.saveConfig()
  assert.equal(saved, true)
  assert.equal(rag.configDirty, false)
  assert.equal(rag.status.config.topK, 6)

  // 5. Search preview
  const hits = await rag.searchPreview('背包问题')
  assert.equal(hits.length, 1)
  assert.equal(hits[0].chunk.sourceTitle, 'algo.md')

  // 6. Stale revision/jobId progress filtering + non-blocking repeated add/remove/clear while indexing
  const revBase = rag.status.revision
  rag.applyProgress({ revision: revBase + 1, jobId: 'job-2', stage: 'parsing', current: 2, total: 5, message: 'parsing new' })
  assert.equal(rag.progress.jobId, 'job-2')
  assert.equal(rag.indexing, true)
  // Stale lower revision & revision-0 progress events are ignored
  rag.applyProgress({ revision: revBase, jobId: 'job-1', stage: 'parsing', current: 1, total: 5, message: 'stale old' })
  rag.applyProgress({ revision: 0, jobId: 'job-0', stage: 'done', current: 0, total: 0, message: 'stale zero' })
  assert.equal(rag.indexing, true)
  assert.equal(rag.progress.jobId, 'job-2')
  assert.equal(rag.progress.message, 'parsing new')
  // Repeated add files during active indexing is allowed (not blocked by indexing!)
  assert.equal(await rag.addPaths(['D:/notes/net.md']), true)
  assert.ok(rag.sources.includes('D:/notes/net.md'))
  // Removing a path during active indexing is allowed
  assert.equal(await rag.removeSource('D:/notes/net.md'), true)
  assert.equal(rag.sources.includes('D:/notes/net.md'), false)
  // Clearing temporary KB during active indexing is allowed and preserves retrieval settings
  rag.applyProgress({ revision: rag.status.revision, jobId: 'job-3', stage: 'parsing', current: 1, total: 3, message: 'still indexing' })
  assert.equal(rag.indexing, true)
  assert.equal(await rag.clearSources(), true)
  assert.equal(rag.hasSources, false)
  assert.equal(rag.indexing, false)
  assert.equal(rag.progress.stage, '')
  assert.equal(rag.status.config.topK, 6, 'clearing temporary KB must preserve retrieval preferences')
  // Re-import for remaining tests
  assert.equal(await rag.addPaths(['D:/notes/algo.md'], { autoEnable: true }), true)

  // 6b. Stale revision-0 status rejected after revision > 0, and removeSource always clears & invalidates in-flight preview
  const beforeStaleRev = rag.status.revision
  assert.ok(beforeStaleRev > 0)
  rag.applyStatus({ ...rag.status, revision: 0, config: { ...rag.status.config, sources: [] }, chunkCount: 0 })
  assert.equal(rag.status.revision, beforeStaleRev, 'revision-0 status must not overwrite higher revision')
  assert.equal(rag.hasSources, true)

  await rag.addPaths(['D:/notes/os.docx'])
  assert.equal(rag.sources.length, 2)
  await rag.searchPreview('背包问题')
  assert.equal(rag.previewResults.length, 1)
  await rag.removeSource('D:/notes/os.docx')
  assert.equal(rag.sources.length, 1)
  assert.equal(rag.previewResults.length, 0, 'removing one of multiple sources must still clear preview results')
  assert.equal(rag.previewSearched, false)

  // Deferred async searchPreview resolving after removeSource must be dropped
  let resolveSlowSearch
  const slowPreview = setup()
  await slowPreview.rag.initialize()
  await slowPreview.rag.addPaths(['D:/notes/a.md', 'D:/notes/b.md'])
  const origSearch = slowPreview.api.searchRAGPreview
  slowPreview.api.searchRAGPreview = () => new Promise(resolve => { resolveSlowSearch = resolve })
  const pendingSearch = slowPreview.rag.searchPreview('test')
  await slowPreview.rag.removeSource('D:/notes/a.md')
  resolveSlowSearch([{ chunk: { id: 'stale', sourceTitle: 'a.md', text: 'removed' }, score: 0.9 }])
  await pendingSearch
  assert.equal(slowPreview.rag.previewResults.length, 0, 'late preview response from before removeSource must be dropped')
  slowPreview.api.searchRAGPreview = origSearch

  // 7. Retrieval event epoch & session/record binding
  rag.applyRetrievalEvent({
    epoch: 2,
    sessionId: 'sess-2',
    recordId: 'rec-1',
    enabled: true,
    used: true,
    degraded: false,
    extractionMethod: 'local_ocr',
    elapsedMs: 120,
    hitCount: 2,
    hits: [{ chunkId: 'c1', sourceTitle: 'algo.md', section: 'DP', score: 0.88, snippet: 'dp snippet' }],
  })
  rag.applyRetrievalEvent({
    epoch: 1,
    sessionId: 'sess-1',
    recordId: 'rec-old',
    enabled: true,
    used: true,
    hitCount: 1,
  })
  assert.equal(rag.getRoundHit({ recordId: 'rec-old' }, 'sess-1'), null)
  const matched = rag.getRoundHit({ recordId: 'rec-1' }, 'sess-2')
  assert.equal(matched?.hitCount, 2)
  assert.equal(matched?.extractionMethod, 'local_ocr')

  // 7b. Clearing hit on retry after disabling RAG
  rag.applyRetrievalEvent({
    epoch: 2,
    sessionId: 'sess-2',
    recordId: 'rec-1',
    enabled: false,
    used: false,
    degraded: false,
    hitCount: 0,
    hits: [],
  })
  assert.equal(rag.getRoundHit({ recordId: 'rec-1' }, 'sess-2'), null)

  // 8. Clear sources
  await rag.clearSources()
  assert.equal(rag.hasSources, false)
  assert.equal(rag.chunkCount, 0)
  assert.ok(calls.some(c => c[0] === 'clearRAGSources'))

  // 9. Static wiring checks across frontend entry points
  const apiSource = fs.readFileSync(new URL('./src/services/api.js', import.meta.url), 'utf8')
  for (const fn of [
    'getRAGStatus', 'getRAGConfig', 'saveRAGConfig', 'setRAGEnabled',
    'selectRAGFiles', 'selectRAGDirectory', 'addRAGPaths', 'removeRAGPath',
    'clearRAGSources', 'rebuildRAGIndex', 'parseRAGPDFWithModel', 'searchRAGPreview',
  ]) {
    assert.ok(apiSource.includes(fn), `api.js missing ${fn}`)
  }

  const settingsModal = fs.readFileSync(new URL('./src/components/SettingsModal.vue', import.meta.url), 'utf8')
  assert.ok(settingsModal.includes("ui.activeTab === 'rag'"), 'SettingsModal missing rag tab')
  assert.ok(settingsModal.includes('<RagSettingsPanel'), 'SettingsModal missing RagSettingsPanel')
  assert.ok(settingsModal.includes('rag?.configDirty') || settingsModal.includes('rag.configDirty'), 'SettingsModal missing rag dirty save')

  const nextExam = fs.readFileSync(new URL('./src/components/NextExamConfirm.vue', import.meta.url), 'utf8')
  assert.ok(nextExam.includes('本场启用临时知识库'), 'NextExamConfirm missing RAG section')
  assert.ok(nextExam.includes('clearPreviousRag'), 'NextExamConfirm must offer clearing previous temporary KB')
  assert.ok(nextExam.includes('removePendingPath'), 'NextExamConfirm must allow removing individual staged paths')
  assert.ok(nextExam.includes('localRagEnabled'), 'NextExamConfirm must use local draft toggle')
  assert.ok(nextExam.includes('pendingImportPaths'), 'NextExamConfirm must stage import paths until confirm')
  assert.ok(nextExam.includes('if (questionBank.nextExamSubmitting) return'), 'NextExamConfirm must ignore cancel during submit')
  assert.equal(nextExam.includes('@change="rag.setEnabled'), false, 'NextExamConfirm must not mutate global enabled on checkbox change')
  assert.ok(nextExam.includes('api.selectRAGFiles'), 'NextExamConfirm missing staged file picker')
  assert.ok(nextExam.includes('api.selectRAGDirectory'), 'NextExamConfirm missing staged directory picker')

  const ragPanel = fs.readFileSync(new URL('./src/components/RagSettingsPanel.vue', import.meta.url), 'utf8')
  assert.ok(ragPanel.includes('清空临时知识库'), 'RagSettingsPanel missing explicit clear temporary KB button')
  assert.ok(ragPanel.includes('!rag.canEditSources'), 'RagSettingsPanel pickers must stay enabled during background indexing')
  assert.equal(ragPanel.includes('`.md`'), false, 'RagSettingsPanel must not render literal markdown backticks')

  const topBar = fs.readFileSync(new URL('./src/components/TopBar.vue', import.meta.url), 'utf8')
  assert.ok(topBar.includes('rag-mode-pill'), 'TopBar missing RAG pill')
  assert.ok(topBar.includes('rag.pillLabel'), 'TopBar missing rag.pillLabel')
  assert.ok(topBar.includes('sp-rag-clear'), 'TopBar status panel missing quick clear button')

  const solveView = fs.readFileSync(new URL('./src/components/SolveView.vue', import.meta.url), 'utf8')
  assert.ok(solveView.includes('roundRagHit(round)'), 'SolveView missing round RAG hit badge')

  const appVue = fs.readFileSync(new URL('./src/App.vue', import.meta.url), 'utf8')
  assert.ok(appVue.includes("on('rag-status-updated'"), 'App.vue missing rag-status-updated')
  assert.ok(appVue.includes("on('rag-index-progress'"), 'App.vue missing rag-index-progress')
  assert.ok(appVue.includes("on('rag-retrieval-result'"), 'App.vue missing rag-retrieval-result')
  assert.ok(appVue.includes("off('rag-retrieval-result')"), 'App.vue missing unmount cleanup')

  console.log('RAG UI regression tests passed!')
}

runTests().catch(err => {
  console.error(err)
  process.exit(1)
})
