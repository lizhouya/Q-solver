import assert from 'node:assert/strict'
import fs from 'node:fs'
import vm from 'node:vm'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { reactive, ref, computed } = require('vue')
const { defineStore, createPinia, setActivePinia } = require('pinia')
const source = fs.readFileSync(new URL('./src/stores/questionbank.js', import.meta.url), 'utf8')
  .replace(/^import .*$/gm, '')
  .replace('export const useQuestionBankStore', 'const useQuestionBankStore')
const panelSource = fs.readFileSync(new URL('./src/components/QuestionBankPanel.vue', import.meta.url), 'utf8')
assert.match(panelSource, /永久删除当前分段的题库记录、答案和截图文件/)
assert.match(panelSource, />永久删除<\/button>/)
assert.doesNotMatch(panelSource, /原始文件不会物理删除/)

function deferred() {
  let resolve
  let reject
  const promise = new Promise((resolvePromise, rejectPromise) => {
    resolve = resolvePromise
    reject = rejectPromise
  })
  return { promise, resolve, reject }
}

const baseStatus = (overrides = {}) => ({
  archiveDir: 'C:/bank',
  root: 'C:/bank',
  session: { id: 'current', state: 'ended', count: 1 },
  unsaved: false,
  busy: false,
  organizing: false,
  operation: '',
  progress: {},
  ...overrides,
})

const baseDraft = (overrides = {}) => ({
  sessionId: 'session-a',
  company: '',
  issuer: '',
  type: '综合笔试',
  name: '笔试_20261023_01_综合笔试',
  nameCustomized: false,
  directory: 'C:/bank',
  autoOrganize: false,
  numberedPrefix: '笔试_20261023_01',
  count: 2,
  startedAt: '2026-10-23T08:00:00Z',
  metadataSuggestion: null,
  suggestionConflict: false,
  organizeOutcome: 'pending',
  eligibleOrganize: 2,
  organizedRecords: 0,
  structuredQuestions: 0,
  organizeReady: false,
  pendingOrganize: 2,
  failedOrganize: 0,
  ...overrides,
})

function setup(overrides = {}) {
  setActivePinia(createPinia())
  const calls = []
  const toasts = []
  const resets = []
  let status = baseStatus()
  let statusReads = 0
  let recent = { sessions: [], total: 0, hidden: 0, limit: 20 }
  let draft = baseDraft()
  const api = {
    getQuestionBankStatus: async () => {
      statusReads += 1
      return status
    },
    listRecentQuestionBankSessions: async () => recent,
    getQuestionBankPreferences: async () => ({ version: 2, archiveDir: 'C:/bank', autoOrganize: false }),
    getQuestionBankSessionDetail: async id => ({ id, records: [] }),
    getQuestionBankRecordImage: async () => 'data:image/png;base64,fixture',
    getQuestionBankExportDraft: async () => draft,
    prepareQuestionBankSegment: async id => {
      calls.push(['prepare', id])
      status = baseStatus({ organizing: true, operation: 'organizing' })
    },
    retryFailedQuestionBankRecords: async id => {
      calls.push(['retry-failed', id])
      status = baseStatus({ organizing: true, operation: 'organizing' })
    },
    runQuestionBankOrganize: async request => {
      calls.push(['run-organize', { ...request }])
      status = baseStatus({ organizing: true, operation: 'organizing' })
    },
    exportQuestionBankSegment: async request => { calls.push(['export', { ...request }]) },
    splitQuestionBankSegment: async () => { calls.push(['split']) },
    discardQuestionBankSegment: async confirmed => { calls.push(['discard', confirmed]) },
    renameQuestionBankSession: async (id, name) => { calls.push(['rename', id, name]); return { id, name } },
    deleteQuestionBankSession: async (id, confirmed) => { calls.push(['delete-session', id, confirmed]) },
    openQuestionBankExportDirectory: async dir => { calls.push(['open-export-dir', dir]) },
    startNextExam: async confirmed => { calls.push(['start-next-exam', confirmed]) },
    restoreFocus: async () => {},
    removeFocus: async () => {},
    ...overrides,
  }
  const ui = reactive({
    hasStarted: true,
    showSettings: false,
    showToast: (...args) => toasts.push(args),
  })
  const solution = { resetLiveHistory: () => resets.push('reset') }
  const context = vm.createContext({
    defineStore,
    reactive,
    ref,
    computed,
    api,
    useUIStore: () => ui,
    useSolutionStore: () => solution,
  })
  vm.runInContext(source + '\nglobalThis.useQuestionBankStore = useQuestionBankStore', context)
  return {
    store: context.useQuestionBankStore(), api, calls, toasts, resets, ui,
    setStatus: value => { status = value },
    getStatusReads: () => statusReads,
    setRecent: value => { recent = value },
    setDraft: value => { draft = value },
  }
}

// 永久清空只有在后端成功后才清桌面实时历史，且不调用其他清理接口。
let h = setup()
assert.equal(await h.store.discardCurrent(false), false)
assert.equal(h.resets.length, 0)
assert.equal(await h.store.discardCurrent(true), true)
assert.deepEqual(h.calls, [['discard', true]])
assert.equal(h.resets.length, 1)
assert.equal(h.ui.hasStarted, false)
assert.match(h.toasts.at(-1)[0], /本地永久删除/)
for (const forbidden of ['cancelTask', 'clearScreenshots', 'clearMobileDisplay', 'clearHistory']) {
  assert.equal(h.calls.some(call => call[0] === forbidden), false)
}

h = setup({ discardQuestionBankSegment: async () => { throw Error('synthetic discard failure') } })
assert.equal(await h.store.discardCurrent(true), false)
assert.equal(h.resets.length, 0)
assert.equal(h.ui.hasStarted, true)

// 结束本段保留后端分段，但成功后清理解题界面；失败时不清理。
h = setup()
assert.equal(await h.store.splitCurrent(), true)
assert.deepEqual(h.calls, [['split']])
assert.equal(h.resets.length, 1)
assert.equal(h.ui.hasStarted, false)
assert.match(h.toasts.at(-1)[0], /本地记录仍保留/)

h = setup({ splitQuestionBankSegment: async () => { throw Error('synthetic split failure') } })
assert.equal(await h.store.splitCurrent(), false)
assert.equal(h.resets.length, 0)
assert.equal(h.ui.hasStarted, true)

// “开始下一套”请求是单例确认层；重复请求不创建第二份状态，取消没有任何后端或清理副作用。
h = setup()
assert.equal(h.store.nextExamPending, false)
assert.equal(h.store.requestStartNextExam(), true)
assert.equal(h.store.nextExamPending, true)
assert.equal(h.store.requestStartNextExam(), false)
assert.equal(h.store.cancelStartNextExam(), true)
assert.equal(h.store.nextExamPending, false)
assert.deepEqual(h.calls, [])
assert.equal(h.resets.length, 0)
assert.equal(h.ui.hasStarted, true)

// 确认提交必须防重；提交期间不能取消，也不能由重复请求再打开确认层。
const nextExamRequest = deferred()
let nextExamCalls = 0
h = setup({
  startNextExam: confirmed => {
    nextExamCalls += 1
    assert.equal(confirmed, true)
    return nextExamRequest.promise
  },
})
assert.equal(h.store.requestStartNextExam(), true)
const confirmingNextExam = h.store.confirmStartNextExam()
assert.equal(h.store.nextExamSubmitting, true)
assert.equal(await h.store.confirmStartNextExam(), false)
assert.equal(h.store.cancelStartNextExam(), false)
assert.equal(h.store.requestStartNextExam(), false)
assert.equal(nextExamCalls, 1)
assert.equal(h.resets.length, 0)
nextExamRequest.resolve()
assert.equal(await confirmingNextExam, true)
assert.equal(h.store.nextExamSubmitting, false)
assert.equal(h.store.nextExamPending, false)
assert.equal(h.store.nextExamError, '')
assert.equal(h.resets.length, 1)
assert.equal(h.ui.hasStarted, false)
assert.equal(h.getStatusReads(), 1)

// 后端失败保留确认层和错误，可直接重试；失败前后都不能清桌面历史。
let shouldFailNextExam = true
nextExamCalls = 0
h = setup({
  startNextExam: async confirmed => {
    nextExamCalls += 1
    assert.equal(confirmed, true)
    if (shouldFailNextExam) throw Error('synthetic next exam failure')
  },
})
assert.equal(h.store.requestStartNextExam(), true)
assert.equal(await h.store.confirmStartNextExam(), false)
assert.equal(h.store.nextExamPending, true)
assert.equal(h.store.nextExamSubmitting, false)
assert.match(h.store.nextExamError, /synthetic next exam failure/)
assert.equal(h.resets.length, 0)
assert.equal(h.ui.hasStarted, true)
assert.equal(h.getStatusReads(), 0)
shouldFailNextExam = false
assert.equal(await h.store.confirmStartNextExam(), true)
assert.equal(nextExamCalls, 2)
assert.equal(h.store.nextExamPending, false)
assert.equal(h.resets.length, 1)
assert.equal(h.ui.hasStarted, false)
assert.equal(h.getStatusReads(), 1)
for (const forbidden of ['clearMobileDisplay', 'clearScreenshots', 'cancelTask']) {
  assert.equal(h.calls.some(call => call[0] === forbidden), false)
}

// 最近列表仅接受后端给出的 20 条边界和隐藏计数。
h = setup()
h.setRecent({ sessions: [{ id: 'a' }, { id: 'b' }], total: 21, hidden: 1, limit: 20 })
assert.equal(await h.store.loadSessions(), true)
assert.equal(h.store.sessions.length, 2)
assert.equal(h.store.sessionTotal, 21)
assert.equal(h.store.sessionHidden, 1)
assert.equal(h.store.sessionLimit, 20)

// A→B 快速选择必须 latest-wins，A 的迟到详情不能覆盖 B。
const detailA = deferred()
const detailB = deferred()
h = setup({
  getQuestionBankSessionDetail: id => id === 'a' ? detailA.promise : detailB.promise,
})
h.setRecent({ sessions: [{ id: 'a' }, { id: 'b' }], total: 2, hidden: 0, limit: 20 })
h.store.visible = true
await h.store.loadSessions()
const selectingA = h.store.selectSession('a')
const selectingB = h.store.selectSession('b')
detailB.resolve({ id: 'b', records: [] })
assert.equal(await selectingB, true)
detailA.resolve({ id: 'a', records: [] })
assert.equal(await selectingA, false)
assert.equal(h.store.sessionDetail.id, 'b')

// 切换分段会释放图片缓存，旧分段迟到图片不能回写；同段不同图片互不取消。
const imageA = deferred()
h.api.getQuestionBankRecordImage = () => imageA.promise
const loadingImageA = h.store.loadRecordImage('record-a', 0)
h.api.getQuestionBankSessionDetail = async id => ({ id, records: [] })
await h.store.selectSession('a')
imageA.resolve('data:image/png;base64,late')
assert.equal(await loadingImageA, false)
assert.equal(h.store.imageCache['record-a:0'], undefined)

const image0 = deferred()
const image1 = deferred()
h.api.getQuestionBankRecordImage = (_session, _record, index) => index === 0 ? image0.promise : image1.promise
const loading0 = h.store.loadRecordImage('record-a', 0)
const loading1 = h.store.loadRecordImage('record-a', 1)
image1.resolve('data:image/png;base64,one')
image0.resolve('data:image/png;base64,zero')
assert.equal(await loading0, true)
assert.equal(await loading1, true)
assert.ok(h.store.imageCache['record-a:0'].data.endsWith('zero'))
assert.ok(h.store.imageCache['record-a:1'].data.endsWith('one'))

// 关闭面板后，迟到详情不能重新显示。
const lateDetail = deferred()
h.api.getQuestionBankSessionDetail = () => lateDetail.promise
const lateSelection = h.store.selectSession('b')
h.store.close()
lateDetail.resolve({ id: 'b', records: [{ answer: 'late' }] })
assert.equal(await lateSelection, false)
assert.equal(h.store.sessionDetail, null)
assert.equal(h.store.selectedSessionId, '')

// 自动命名包含单位、出题方、题型；手工名称受保护，显式恢复后才重新联动。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ company: '单位A', issuer: '机构B', type: '行测', name: '单位A_机构B_行测' }))
await h.store.openExport()
h.store.setExportIssuer('机构C')
assert.equal(h.store.exportDraft.name, '单位A_机构C_行测')
h.store.setExportName('手工名称')
h.store.setExportCompany('单位D')
assert.equal(h.store.exportDraft.name, '手工名称')
h.store.restoreAutomaticExportName()
assert.equal(h.store.exportDraft.name, '单位D_机构C_行测')

// 启用整理时第一次提交仅启动准备阶段，不创建导出；准备完成后最终提交携带核对字段且不再准备。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, name: '', directory: '', organizeReady: false }))
await h.store.openExport()
assert.equal(await h.store.submitExport(), true)
assert.deepEqual(h.calls, [['prepare', 'session-a']])

h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeReady: true,
  pendingOrganize: 0,
  company: '单位A',
  issuer: '机构B',
  type: '行测',
  name: '单位A_机构B_行测',
}))
await h.store.openExport()
h.store.setExportName('人工核对名称')
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls.length, 1)
assert.equal(h.calls[0][0], 'export')
assert.equal(h.calls[0][1].issuer, '机构B')
assert.equal(h.calls[0][1].nameCustomized, true)
assert.equal(h.calls.some(call => call[0] === 'prepare'), false)

// 准备阶段完成后的草稿刷新保留用户已编辑字段，同时接收新的整理状态与建议。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, organizeReady: false }))
await h.store.openExport()
h.store.setExportCompany('人工单位')
h.store.setExportIssuer('人工出题方')
h.store.setExportType('人工题型')
h.store.setExportName('人工名称')
assert.equal(await h.store.submitExport(), true)
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeReady: true,
  pendingOrganize: 0,
  company: '模型单位',
  issuer: '模型出题方',
  type: '模型题型',
  name: '模型单位_模型出题方_模型题型',
  metadataSuggestion: { company: '模型单位', issuer: '模型出题方', type: '模型题型' },
}))
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(h.store.exportDraft.organizeReady, true)
assert.equal(h.store.exportDraft.company, '人工单位')
assert.equal(h.store.exportDraft.issuer, '人工出题方')
assert.equal(h.store.exportDraft.type, '人工题型')
assert.equal(h.store.exportDraft.name, '人工名称')
assert.equal(h.store.exportDraft.nameCustomized, true)
assert.equal(h.store.exportDraft.metadataSuggestion.company, '模型单位')

// 未编辑字段采用模型准备结果，自动名称按刷新后的候选重新生成。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, organizeReady: false }))
await h.store.openExport()
assert.equal(await h.store.submitExport(), true)
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeReady: true,
  pendingOrganize: 0,
  company: '模型单位',
  issuer: '模型出题方',
  type: '模型题型',
  name: '服务端旧名称',
}))
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(h.store.exportDraft.company, '模型单位')
assert.equal(h.store.exportDraft.name, '模型单位_模型出题方_模型题型')
assert.equal(h.store.exportDraft.nameCustomized, false)

// Change 024：全失败不能冒充准备完成，只能显式重试失败项或切换为仅原稿。
const retryFailed = deferred()
let retryFailedCalls = 0
h = setup({
  retryFailedQuestionBankRecords: id => {
    retryFailedCalls += 1
    h.calls.push(['retry-failed', id])
    return retryFailed.promise
  },
})
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'all_failed',
  eligibleOrganize: 2,
  organizedRecords: 0,
  structuredQuestions: 0,
  organizeReady: false,
  pendingOrganize: 0,
  failedOrganize: 2,
}))
await h.store.openExport()
assert.equal(await h.store.submitExport(), false)
assert.deepEqual(h.calls, [])
const retryingFailed = h.store.retryFailedExport()
assert.equal(await h.store.retryFailedExport(), false)
assert.equal(retryFailedCalls, 1)
retryFailed.resolve()
assert.equal(await retryingFailed, true)
assert.deepEqual(h.calls, [['retry-failed', 'session-a']])

// “改为仅原稿”只改本弹窗草稿，不调用偏好 API，随后按 RawOnly 导出。
const preferenceBeforeRawOnly = { ...h.store.preferences }
assert.equal(h.store.useRawOnlyExport(), true)
assert.equal(h.store.exportDraft.autoOrganize, false)
assert.deepEqual({ ...h.store.preferences }, preferenceBeforeRawOnly)
assert.equal(h.calls.length, 1)
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls[1][0], 'export')
assert.equal(h.calls[1][1].autoOrganize, false)
assert.equal(h.calls[1][1].allowPartial, false)

// partial 必须通过明确动作导出已有结果，并携带 allowPartial=true；普通提交拒绝。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'partial',
  eligibleOrganize: 5,
  organizedRecords: 3,
  structuredQuestions: 8,
  organizeReady: true,
  pendingOrganize: 0,
  failedOrganize: 2,
}))
await h.store.openExport()
assert.equal(h.store.exportDraft.organizedRecords, 3)
assert.equal(h.store.exportDraft.failedOrganize, 2)
assert.equal(h.store.exportDraft.structuredQuestions, 8)
assert.equal(await h.store.submitExport(), false)
assert.deepEqual(h.calls, [])
assert.equal(await h.store.exportPartialResults(), true)
assert.equal(h.calls.length, 1)
assert.equal(h.calls[0][0], 'export')
assert.equal(h.calls[0][1].allowPartial, true)
assert.equal(h.calls[0][1].autoOrganize, true)

// complete 正常导出且不声明部分导出；no_eligible 不启动整理，只能切换仅原稿。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'complete',
  eligibleOrganize: 2,
  organizedRecords: 2,
  structuredQuestions: 6,
  organizeReady: true,
  pendingOrganize: 0,
}))
await h.store.openExport()
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls[0][1].allowPartial, false)

h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'no_eligible',
  eligibleOrganize: 0,
  organizeReady: false,
  pendingOrganize: 0,
}))
await h.store.openExport()
assert.equal(await h.store.submitExport(), false)
assert.deepEqual(h.calls, [])
assert.equal(h.store.useRawOnlyExport(), true)
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls[0][1].autoOrganize, false)

// 草稿刷新保留本次 autoOrganize 选择和目录，不被后端长期偏好值覆盖。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, directory: 'C:/initial', organizeReady: false }))
await h.store.openExport()
h.store.exportDraft.directory = 'D:/one-off'
assert.equal(await h.store.submitExport(), true)
h.setDraft(baseDraft({
  autoOrganize: false,
  directory: 'C:/preference',
  organizeOutcome: 'complete',
  eligibleOrganize: 2,
  organizedRecords: 2,
  structuredQuestions: 4,
  organizeReady: true,
  pendingOrganize: 0,
}))
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(h.store.exportDraft.autoOrganize, true)
assert.equal(h.store.exportDraft.directory, 'D:/one-off')

// RawOnly 仍是单阶段、零模型准备。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: false, organizeReady: false }))
await h.store.openExport()
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls[0][0], 'export')
assert.equal(h.calls[0][1].autoOrganize, false)
assert.equal(h.calls.some(call => call[0] === 'prepare'), false)

// 静态模板约束：只读文本不使用 v-html，重新导出阻止冒泡，两阶段文案完整。
const panel = fs.readFileSync(new URL('./src/components/QuestionBankPanel.vue', import.meta.url), 'utf8')
assert.equal(panel.includes('v-html'), false)
assert.ok(panel.includes('@click.stop="bank.exportSession(session.id)"'))
assert.ok(panel.includes('@click="browseSession(session.id)"'))
assert.ok(panel.includes('class="qb-detail-overlay"'))
assert.ok(panel.includes('class="qb-detail-dialog"'))
assert.ok(panel.includes('detailPanel.value?.focus'))
assert.ok(panel.includes('closeDetailModal'))
assert.ok(panel.includes('detailLightboxSrc'))
assert.ok(panel.includes('session.id === bank.selectedSessionId && bank.detailLoading">正在读取'))
assert.ok(panel.includes('session.id === bank.sessionDetail?.id">正在浏览'))
assert.ok(panel.includes('session.id === bank.selectedSessionId && bank.detailError">读取失败'))
assert.ok(panel.includes('该分段没有提交记录，因此没有可显示的题目或答案'))
assert.ok(panel.includes("session?.id && Number(session.count || 0) > 0 && ['ended', 'exported', 'paused', 'active'].includes(session.state)"))
assert.ok(panel.includes('导出本段…'))
assert.ok(panel.includes('打开文件夹'))
assert.ok(panel.includes('复制路径'))
assert.ok(panel.includes('编辑信息'))
assert.ok(panel.includes('招聘单位'))
assert.ok(panel.includes('题目类型'))
assert.ok(panel.includes('确认删除'))
assert.ok(panel.includes('background: var(--surface-popover);'))
assert.equal(panel.includes('window.confirm('), false)
assert.equal(/\bconfirm\s*\(/.test(panel), false)
assert.ok(panel.includes('另有 {{ bank.sessionHidden }} 个更早分段仅保留在题库文件夹中'))
assert.ok(panel.includes('已清空，仅保留本地历史；不可恢复、整理或导出'))
assert.ok(panel.includes('正在整理并生成建议'))
assert.equal(panel.includes('正在整理并导出'), false)

// 分段操作区使用稳定的桌面操作列，并在窄屏切换为全宽单列，避免按钮数量挤压卡片。
assert.match(panel, /\.qb-session-row\s*\{[^}]*grid-template-columns:\s*minmax\(0,\s*1fr\)\s+7\.5rem;/)
assert.match(panel, /\.qb-session-actions\s*\{[^}]*flex-direction:\s*column;[^}]*align-items:\s*stretch;/)
assert.match(panel, /\.qb-session-actions\s+button\s*\{[^}]*width:\s*100%;/)
assert.match(panel, /\.qb-session\s*\{[^}]*flex-direction:\s*column;/)
assert.doesNotMatch(panel, /\.qb-session-meta\s*\{[^}]*flex-shrink:\s*0;/)
assert.match(panel, /@media\s*\(max-width:\s*560px\)[\s\S]*?\.qb-session-row\s*\{[^}]*grid-template-columns:\s*1fr;/)
assert.match(panel, /@media\s*\(max-width:\s*560px\)[\s\S]*?\.qb-session-actions\s*\{[^}]*width:\s*100%;/)

const apiSource = fs.readFileSync(new URL('./src/services/api.js', import.meta.url), 'utf8')
const questionBankStore = fs.readFileSync(new URL('./src/stores/questionbank.js', import.meta.url), 'utf8')
const modal = fs.readFileSync(new URL('./src/components/QuestionBankExportModal.vue', import.meta.url), 'utf8')
assert.ok(modal.includes('模型元数据建议（待核对）'))
assert.ok(modal.includes("return bank.exportDraft.organizeReady ? '确认命名并导出' : '整理并生成建议'"))
assert.ok(modal.includes('@input="bank.setExportIssuer($event.target.value)"'))
assert.ok(modal.includes('@click="bank.restoreAutomaticExportName"'))
assert.ok(modal.includes('最终确认导出不会再次调用模型'))
assert.ok(modal.includes('每道题紧跟参考答案和解析'))
assert.ok(questionBankStore.includes('生成逐题解析整理稿 ${name}.md、原始记录.md 与 assets/'))
assert.equal(modal.includes('v-html'), false)
assert.ok(modal.includes('全部整理失败'))
assert.ok(modal.includes('只重试失败记录'))
assert.ok(modal.includes('导出已有整理结果'))
assert.ok(modal.includes('改为仅原稿'))
assert.ok(modal.includes('已整理 {{ bank.exportDraft.organizedRecords }} 条记录'))
assert.ok(modal.includes('共 {{ bank.exportDraft.structuredQuestions }} 道题'))
assert.ok(apiSource.includes("retryFailedQuestionBankRecords: (sessionID) => callApp('RetryFailedQuestionBankRecords', sessionID)"))

// Change 021 & 054 静态接线契约：分段级操作（导出题库/结束本段/开始下一套）统一位于 SolveView 当前分段栏，ActionBar 仅保留轮次复制操作；App 只挂一个独立确认层。
const actionBar = fs.readFileSync(new URL('./src/components/ActionBar.vue', import.meta.url), 'utf8')
const solveView = fs.readFileSync(new URL('./src/components/SolveView.vue', import.meta.url), 'utf8')
const app = fs.readFileSync(new URL('./src/App.vue', import.meta.url), 'utf8')
const nextExamConfirm = fs.readFileSync(new URL('./src/components/NextExamConfirm.vue', import.meta.url), 'utf8')
assert.equal(actionBar.includes('开始下一套'), false)
assert.equal(actionBar.includes('导出题库'), false)
assert.equal(actionBar.includes('结束本段'), false)
assert.ok(actionBar.includes(':disabled="!content || copying"'))
assert.ok(solveView.includes('开始下一套'))
assert.ok(solveView.includes('@click="questionBank.requestStartNextExam"'))
assert.ok(solveView.includes('@click="questionBank.exportCurrent"'))
assert.ok(solveView.includes('@click="questionBank.splitCurrent"'))
assert.ok(solveView.includes(':model="round.model || settingsStore.settings.model"'))
assert.ok(solveView.includes('导出此分段'))
assert.ok(app.includes("on('request-start-next-exam', questionBank.requestStartNextExam)"))
assert.equal((app.match(/<NextExamConfirm\s*\/>/g) || []).length, 1)
assert.equal((app.match(/import NextExamConfirm from '\.\/components\/NextExamConfirm\.vue'/g) || []).length, 1)
assert.equal((nextExamConfirm.match(/<Teleport to="body">/g) || []).length, 1)
assert.ok(nextExamConfirm.includes('@click="questionBank.confirmStartNextExam"'))
assert.ok(nextExamConfirm.includes(':disabled="questionBank.nextExamSubmitting"'))
assert.ok(nextExamConfirm.includes('封存当前段'))
assert.ok(nextExamConfirm.includes('桌面历史'))
assert.ok(nextExamConfirm.includes('未发送截图'))
assert.ok(nextExamConfirm.includes('模型上下文'))
assert.ok(nextExamConfirm.includes('题库原始记录'))
assert.ok(nextExamConfirm.includes('归档截图'))
assert.ok(nextExamConfirm.includes('旧导出'))
assert.ok(nextExamConfirm.includes('同步端当前显示'))
assert.equal(nextExamConfirm.includes('useMobileStore'), false)
assert.equal(nextExamConfirm.includes('clearMobileDisplay'), false)
assert.ok(apiSource.includes("startNextExam: (confirmed) => callApp('StartNextExam', confirmed)"))
assert.ok(apiSource.includes("renameQuestionBankSession: (id, name) => callApp('RenameQuestionBankSession', id, name)"))
assert.ok(apiSource.includes("deleteQuestionBankSession: (id, confirmed) => callApp('DeleteQuestionBankSession', id, confirmed)"))
assert.ok(apiSource.includes("openQuestionBankExportDirectory: (dir) => callApp('OpenQuestionBankExportDirectory', dir)"))

// Change 050 & 051：行内重命名联动实时会话名、归档删除、打开目录及面板内切换下一套。
const updatedNames = []
h = setup()
h.store.visible = true
let recentLoads = 0
h.api.listRecentQuestionBankSessions = async () => {
  recentLoads += 1
  return { sessions: [], total: 0, hidden: 0, limit: 20 }
}
assert.equal(await h.store.renameSession('session-a', '  '), false)
assert.equal(await h.store.renameSession('session-a', '美团_一面笔试'), true)
assert.deepEqual(h.calls.at(-1), ['rename', 'session-a', '美团_一面笔试'])
assert.equal(await h.store.deleteArchivedSession('session-a', false), false)
h.store.selectedSessionId = 'session-a'
h.store.sessionDetail = { id: 'session-a', records: [] }
assert.equal(await h.store.deleteArchivedSession('session-a', true), true)
assert.deepEqual(h.calls.at(-1), ['delete-session', 'session-a', true])
assert.equal(h.store.selectedSessionId, '')
assert.equal(h.store.sessionDetail, null)
assert.equal(await h.store.openExportDirectory('D:/exports/session-a'), true)
assert.deepEqual(h.calls.at(-1), ['open-export-dir', 'D:/exports/session-a'])

const loadsBeforeNextExam = recentLoads
assert.equal(h.store.requestStartNextExam(), true)
assert.equal(await h.store.confirmStartNextExam(), true)
assert.equal(recentLoads, loadsBeforeNextExam + 1)

// Change 052：开始下一套支持携带命名元数据并在导出时复用。
h = setup({
  startNextExamWithMeta: async (confirmed, meta) => { h.calls.push(['start-next-exam-meta', confirmed, { ...meta }]) },
})
assert.equal(h.store.requestStartNextExam(), true)
h.store.nextExamMeta.name = '华为销服英语'
h.store.nextExamMeta.company = '华为'
h.store.nextExamMeta.type = '英语'
assert.equal(await h.store.confirmStartNextExam(), true)
assert.deepEqual(h.calls.at(-1), ['start-next-exam-meta', true, { name: '华为销服英语', company: '华为', issuer: '', type: '英语' }])
assert.equal(h.store.nextExamMeta.name, '')

assert.ok(panel.includes('开始下一套'))
assert.ok(panel.includes('@click="bank.requestStartNextExam"'))
assert.ok(panel.includes('sessionTitle(bank.status.session)'))
assert.ok(panel.includes('nextSegmentLabel'))
assert.ok(nextExamConfirm.includes('background: var(--surface-popover);'))
assert.ok(nextExamConfirm.includes('questionBank.nextExamMeta.name'))
assert.ok(modal.includes('qb-export-progress'))
assert.ok(modal.includes('取消整理'))
assert.ok(modal.includes('qb-mode-card'))
assert.ok(modal.includes('showMetaFields'))
assert.ok(apiSource.includes("startNextExamWithMeta: (confirmed, meta) => callApp('StartNextExamWithMeta', confirmed, meta)"))
assert.ok(apiSource.includes("deleteQuestionBankRecord: (sessionId, recordId, confirmed) => callApp('DeleteQuestionBankRecord', sessionId, recordId, confirmed)"))
assert.ok(panel.includes('删除此提交'))

// Change 053：题库 store 单轮删除调用后端接口并联动移除实时轮次。
const removedRounds = []
h = setup({
  deleteQuestionBankRecord: async (sessionId, recordId, confirmed) => {
    h.calls.push(['delete-record', sessionId, recordId, confirmed])
    return { id: sessionId, count: 2 }
  },
})
assert.equal(await h.store.deleteRecord('session-a', 'rec-1', false), false)
assert.equal(await h.store.deleteRecord('session-a', 'rec-1', true), true)
assert.deepEqual(h.calls.at(-1), ['delete-record', 'session-a', 'rec-1', true])
void removedRounds
void updatedNames

// Change 055：导出弹窗支持 Skill 模板与配图策略选择，整理刷新不覆盖用户选择并随导出请求透传。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, organizeReady: false }))
await h.store.openExport()
assert.equal(h.store.exportDraft.template, 'auto')
assert.equal(h.store.exportDraft.imagePolicy, 'visual_only')
h.store.exportDraft.template = 'compact-review'
h.store.exportDraft.imagePolicy = 'all'
assert.equal(await h.store.submitExport(), true)
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'complete',
  eligibleOrganize: 2,
  organizedRecords: 2,
  structuredQuestions: 4,
  organizeReady: true,
  pendingOrganize: 0,
  template: 'auto',
  imagePolicy: 'visual_only',
}))
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(h.store.exportDraft.template, 'compact-review')
assert.equal(h.store.exportDraft.imagePolicy, 'all')
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls.at(-1)[0], 'export')
assert.equal(h.calls.at(-1)[1].template, 'compact-review')
assert.equal(h.calls.at(-1)[1].imagePolicy, 'all')

assert.ok(modal.includes('qb-skill-options'))
assert.ok(modal.includes('整理模板（Skill）'))
assert.ok(modal.includes('配图策略'))
assert.ok(modal.includes('visual_only'))
assert.ok(modal.includes('compact-review'))
assert.ok(modal.includes('english-speaking'))
assert.ok(panel.includes('registeredEmptySessionHint'))
assert.ok(panel.includes('已登记空分段：'))
assert.ok(nextExamConfirm.includes('立即生成已登记空分段，重启不丢失'))

// Change 058：支持编辑分段名称/单位/出题方/题型；主界面分段头栏始终可见（含空分段）；支持继续残留 active 分段。
const updatedMetas = []
h = setup({
  updateQuestionBankSessionInfo: async (id, meta) => {
    h.calls.push(['update-info', id, { ...meta }])
    return { id, ...meta }
  },
})
h.store.visible = true
assert.equal(await h.store.updateSessionInfo('session-a', { name: '  ', company: '华为' }), false)
assert.equal(await h.store.updateSessionInfo('session-a', { name: '华为销服_综合', company: '华为', issuer: '北森', type: '综合测评' }), true)
assert.deepEqual(h.calls.at(-1), ['update-info', 'session-a', { name: '华为销服_综合', company: '华为', issuer: '北森', type: '综合测评' }])
assert.ok(apiSource.includes("updateQuestionBankSessionInfo: (id, meta) => callApp('UpdateQuestionBankSessionInfo', id, meta)"))
assert.ok(solveView.includes('activeSessionHeader'))
assert.ok(solveView.includes('activeSessionMetaChips'))
assert.ok(solveView.includes('session-edit-bar'))
assert.ok(solveView.includes(':segmentName="activeSessionHeader?.name || \'\'"'))
const emptyState = fs.readFileSync(new URL('./src/components/EmptyState.vue', import.meta.url), 'utf8')
assert.ok(emptyState.includes('empty-segment-note'))
assert.ok(emptyState.includes('下一次截图解题将直接写入本分段'))
void updatedMetas

// Change 062：调用模型整理支持临时单次补充要求（不持久化、受理后清空、失败保留、超长拦截、不进入导出 payload）。
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'pending',
  organizeReady: false,
  pendingOrganize: 2,
  failedOrganize: 0,
}))
await h.store.openExport()
assert.equal(h.store.exportCustomInstruction, '')

// 超长输入（>1000 Unicode 码点，含非 BMP 字符）被本地拦截且保留原输入；恰好 1000 个非 BMP 字符允许提交
h.store.exportCustomInstruction = '  ' + '🚀'.repeat(1000) + '  '
assert.equal(h.store.exportCustomInstructionLength, 1000)
assert.equal(h.store.exportCustomInstructionOverLimit, false)
h.store.exportCustomInstruction = '🚀'.repeat(1001)
assert.equal(h.store.exportCustomInstructionLength, 1001)
assert.equal(h.store.exportCustomInstructionOverLimit, true)
assert.equal(await h.store.submitExport(), false)
assert.ok(h.store.exportError.includes('1000'))
assert.equal(Array.from(h.store.exportCustomInstruction).length, 1001)
assert.deepEqual(h.calls, [])

// 同一分段刷新导出草稿时保留尚未提交的临时整理要求
h.store.exportCustomInstruction = '尚未提交的草稿要求'
h.setStatus(baseStatus({ organizing: true, operation: 'organizing' }))
await h.store.refresh()
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(h.store.exportCustomInstruction, '尚未提交的草稿要求')

// 恰好 1000 个非 BMP 字符正常提交，不受 UTF-16 码元截断
h.store.exportCustomInstruction = '🚀'.repeat(1000)
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls.length, 1)
assert.equal(h.calls[0][0], 'run-organize')
assert.equal(Array.from(h.calls[0][1].customInstruction).length, 1000)
assert.equal(h.store.exportCustomInstruction, '')

// 后端启动失败时保留输入内容
h = setup({
  runQuestionBankOrganize: async () => {
    throw new Error('模型未就绪')
  },
})
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, organizeOutcome: 'pending', organizeReady: false, pendingOrganize: 2 }))
await h.store.openExport()
h.store.exportCustomInstruction = '编程题补充时空复杂度'
assert.equal(await h.store.submitExport(), false)
assert.ok(h.store.exportError.includes('模型未就绪'))
assert.equal(h.store.exportCustomInstruction, '编程题补充时空复杂度')

// 正常带临时要求触发首次整理：走 runQuestionBankOrganize，受理后清空
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({ autoOrganize: true, organizeOutcome: 'pending', organizeReady: false, pendingOrganize: 2 }))
await h.store.openExport()
h.store.exportCustomInstruction = '  英语题保留完整中文翻译  '
assert.equal(await h.store.submitExport(), true)
assert.deepEqual(h.calls, [['run-organize', {
  sessionId: 'session-a',
  customInstruction: '英语题保留完整中文翻译',
  retryFailedOnly: false,
}]])
assert.equal(h.store.exportCustomInstruction, '')

// 整理完成后本地导出不包含 customInstruction 字段
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'complete',
  organizeReady: true,
  pendingOrganize: 0,
  failedOrganize: 0,
  structuredQuestions: 2,
}))
h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
assert.equal(await h.store.submitExport(), true)
assert.equal(h.calls.at(-1)[0], 'export')
assert.equal('customInstruction' in h.calls.at(-1)[1], false)

// 失败重试携带临时要求：retryFailedOnly=true，受理后清空；切换仅原稿和关闭弹窗均清空
h = setup()
await h.store.refresh()
h.setDraft(baseDraft({
  autoOrganize: true,
  organizeOutcome: 'partial',
  organizeReady: false,
  pendingOrganize: 0,
  failedOrganize: 1,
  organizedRecords: 1,
  structuredQuestions: 1,
}))
await h.store.openExport()
h.store.exportCustomInstruction = '仅提炼核心考点'
assert.equal(await h.store.retryFailedExport(), true)
assert.deepEqual(h.calls, [['run-organize', {
  sessionId: 'session-a',
  customInstruction: '仅提炼核心考点',
  retryFailedOnly: true,
}]])
assert.equal(h.store.exportCustomInstruction, '')

h.setStatus(baseStatus({ organizing: false }))
await h.store.refresh()
h.store.exportCustomInstruction = '临时草稿'
assert.equal(h.store.setExportAutoOrganize(false), true)
assert.equal(h.store.exportDraft.autoOrganize, false)
assert.equal(h.store.exportCustomInstruction, '')
assert.equal(h.store.setExportAutoOrganize(true), true)
assert.equal(h.store.exportCustomInstruction, '')
h.store.exportCustomInstruction = '再次临时草稿'
assert.equal(h.store.useRawOnlyExport(), true)
assert.equal(h.store.exportCustomInstruction, '')
h.store.exportCustomInstruction = '关闭前草稿'
assert.equal(h.store.closeExport(), true)
assert.equal(h.store.exportCustomInstruction, '')

assert.ok(apiSource.includes("runQuestionBankOrganize: (request) => callApp('RunQuestionBankOrganize', request)"))
assert.ok(modal.includes('canInputCustomInstruction'))
assert.ok(modal.includes('bank.exportCustomInstruction'))
assert.ok(modal.includes('bank.setExportAutoOrganize($event.target.checked)'))
assert.ok(modal.includes('临时补充整理要求（可选，仅本次调用模型生效）'))
assert.ok(modal.includes('bank.exportCustomInstructionOverLimit'))
assert.ok(modal.includes('bank.exportCustomInstructionLength'))
assert.equal(modal.includes('maxlength="1000"'), false)

console.log('Question bank history regression tests passed')
