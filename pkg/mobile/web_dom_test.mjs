import assert from 'node:assert/strict'
import fs from 'node:fs'
import vm from 'node:vm'

const html = fs.readFileSync(new URL('./web/index.html', import.meta.url), 'utf8')
const match = html.match(/<script>([\s\S]*?)<\/script>/)
assert.ok(match, '未找到手机页内联脚本')
assert.doesNotMatch(match[1], /\b(?:localStorage|sessionStorage)\b|console\./, '手机页不得写浏览器存储或 console')
assert.match(html, /<details\s+id="shortcut-details"/, '快捷键区域必须使用可折叠 details')
assert.doesNotMatch(html, /<details\s+id="shortcut-details"[^>]*\sopen(?:\s|>|=)/, '快捷键区域必须默认折叠')
assert.match(html, /id="shortcut-count"/, '快捷键折叠摘要必须显示数量')
assert.match(html, /id="capture-status-card"[^>]*\shidden(?:\s|>)/, '截图 Dock 必须默认隐藏')
assert.match(html, /#capture-status-card\s*\{[^}]*position:\s*fixed[^}]*bottom:/s, '截图 Dock 必须固定在页面底部')
assert.match(html, /id="screenshot-count"/, '截图状态卡必须显示待发送数量')
assert.match(html, /id="capture-hints"/, '截图状态卡必须显示截图工作流快捷键')
assert.match(html, /id="interruption-note"/, '中断状态必须提供独立的不完整内容提示')
assert.doesNotMatch(html, /RetrySolve|CancelSolve|retryToken|recordId|\/retry\b/, 'Mobile 页面必须保持只读，不得包含解题控制端点')

class StubElement {
  constructor(id = '') {
    this.id = id
    this.children = []
    this.listeners = new Map()
    this.style = {}
    this.hidden = false
    this.open = false
    this.className = ''
    this.attributes = new Map()
    this.innerHTMLWrites = 0
    this.textClears = 0
    this._textContent = ''
    this._innerHTML = ''
    this.layoutHeight = 0
  }

  set textContent(value) {
    this._textContent = String(value)
    if (value === '') {
      this.children = []
      this.textClears++
    }
  }

  get textContent() { return this._textContent }

  set innerHTML(value) {
    this._innerHTML = String(value)
    this.innerHTMLWrites++
  }

  get innerHTML() { return this._innerHTML }

  get childElementCount() {
    return this.children.filter((child) => child instanceof StubElement).length
  }

  appendChild(child) {
    this.children.push(child)
    return child
  }

  setAttribute(name, value) { this.attributes.set(name, String(value)) }
  addEventListener(type, listener) { this.listeners.set(type, listener) }
  getBoundingClientRect() { return { height: this.layoutHeight } }
  click() { this.listeners.get('click')?.() }
  select() {}
}

const elements = new Map()
const documentRoot = { clientHeight: 700, scrollHeight: 2400 }
const documentBody = { scrollHeight: 2300, style: {}, appendChild() {} }
const document = {
  documentElement: documentRoot,
  scrollingElement: documentRoot,
  body: documentBody,
  visibilityState: 'visible',
  getElementById(id) {
    if (!elements.has(id)) elements.set(id, new StubElement(id))
    return elements.get(id)
  },
  createElement() { return new StubElement() },
  createTextNode(text) { return { nodeType: 3, textContent: String(text) } },
  addEventListener() {},
}

class StubEventSource {
  static CLOSED = 2
  static instances = []

  constructor(url) {
    this.url = url
    this.readyState = 1
    this.listeners = new Map()
    StubEventSource.instances.push(this)
  }

  addEventListener(type, listener) { this.listeners.set(type, listener) }
  emit(type, payload) {
    this.listeners.get(type)?.({ data: JSON.stringify(payload) })
  }
  emitRaw(type, data) {
    this.listeners.get(type)?.({ data })
  }
}

const scrollCalls = []
const answerScrollCalls = []
const rafCallbacks = []
const windowListeners = new Map()
const window = {
  innerHeight: 800,
  scrollBy(options) { scrollCalls.push(options) },
  scrollTo(options) { answerScrollCalls.push(options) },
  addEventListener(type, listener) { windowListeners.set(type, listener) },
}

const context = {
  Date,
  JSON,
  Math,
  Number,
  String,
  Array,
  URLSearchParams,
  document,
  location: { search: '?token=TEST' },
  EventSource: StubEventSource,
  requestAnimationFrame(callback) { rafCallbacks.push(callback) },
  window,
}
window.window = window
window.document = document
vm.createContext(context)
vm.runInContext(match[1], context, { filename: 'pkg/mobile/web/index.html' })

function flushAnimationFrames() {
  while (rafCallbacks.length > 0) rafCallbacks.shift()()
}

assert.equal(StubEventSource.instances.length, 1, '应建立一个 SSE 连接')
const source = StubEventSource.instances[0]
const hints = [{ label: '向上滚动', keyName: 'Alt+PgUp' }]
const snapshot = (sessionId, clearSeq, seq, answer, controlSeq = 0, control = '', overrides = {}) => ({
  sessionId,
  clearSeq,
  seq,
  ts: 1_700_000_000_000 + seq,
  status: 'done',
  stage: 'content',
  payload: { answer, model: 'test-model' },
  hints,
  screenshotCount: 0,
  screenshotLimit: 3,
  controlSeq,
  control,
  ...overrides,
})

source.emit('snapshot', snapshot('session-a', 2, 10, '答案一', 5, 'down'))
assert.equal(elements.get('capture-status-card').hidden, true, '没有待发送截图时底部 Dock 必须隐藏')
assert.equal(documentBody.style.paddingBottom || '', '', 'Dock 隐藏时不得占用答案底部空间')
assert.equal(scrollCalls.length, 0, '首帧不得重放旧控制')
assert.equal(rafCallbacks.length, 1, '首帧答案应排队一次自动滚底，不得重放旧控制')
assert.equal(elements.get('shortcut-details').open, false, '快捷键必须默认折叠')
assert.equal(elements.get('shortcut-count').textContent, '1', '快捷键摘要应显示有效提示数量')
elements.get('shortcut-details').open = true
context.renderHints([
  { label: '向上滚动', keyName: 'Alt+PgUp' },
  { label: '向下滚动', keyName: 'Alt+PgDn' },
])
assert.equal(elements.get('shortcut-details').open, true, '快捷键数据更新不得强制收起用户已展开区域')
assert.equal(elements.get('shortcut-count').textContent, '2', '快捷键摘要数量应随有效提示更新')
context.renderHints(hints)
elements.get('shortcut-details').open = false
assert.match(elements.get('answer-text').innerHTML, /答案一/, '首帧应渲染业务答案')
assert.equal(elements.get('history-list-side').children.length, 1, '首帧应写入宽屏历史')
assert.equal(elements.get('history-list-strip').children.length, 1, '首帧应写入窄屏历史')
flushAnimationFrames()
assert.equal(answerScrollCalls.length, 1, '最新答案渲染后应执行一次自动滚底')
assert.equal(answerScrollCalls[0].top, 2400, '最新答案应滚动到文档底部')
assert.equal(answerScrollCalls[0].behavior, 'smooth', '答案自动滚动应保持平滑')
assert.equal(scrollCalls.length, 0, '答案自动跟随不得冒充远程键盘控制')

const answerAfterFirstFrame = elements.get('answer-text').innerHTML
const historyAfterFirstFrame = elements.get('history-list-side').textClears
const hintsAfterFirstFrame = elements.get('shortcut-hints').textClears
for (const invalid of [
  snapshot('', 2, 11, '空 session'),
  snapshot('   ', 2, 11, '空白 session'),
  snapshot('session-a', -1, 11, '负 clear'),
  snapshot('session-a', 2.5, 11, '小数 clear'),
  snapshot('session-a', '2', 11, '字符串 clear'),
  { ...snapshot('session-a', 2, 11, '缺 clear'), clearSeq: undefined },
]) {
  source.emit('message', invalid)
}
source.emitRaw('message', '{invalid json')
assert.equal(elements.get('answer-text').innerHTML, answerAfterFirstFrame, '非法协议帧必须整帧拒绝')
assert.equal(elements.get('history-list-side').textClears, historyAfterFirstFrame, '非法协议帧不得重建历史')
assert.equal(elements.get('shortcut-hints').textClears, hintsAfterFirstFrame, '非法协议帧不得更新快捷键')

source.emit('message', snapshot('session-a', 2, 11, '答案二', 6, 'down'))
const historySide = elements.get('history-list-side')
assert.equal(historySide.children.length, 2, '同一清屏代次的新业务快照应增加历史答案')
historySide.children[0].click()
assert.match(elements.get('answer-text').innerHTML, /答案一/, '测试前提：已选择历史答案')
assert.equal(rafCallbacks.length, 2, '新答案与新 controlSeq 应分别排队滚底和控制滚动')

const answerWritesBeforeDuplicate = elements.get('answer-text').innerHTMLWrites
const historyRendersBeforeDuplicate = historySide.textClears
const hintsRendersBeforeDuplicate = elements.get('shortcut-hints').textClears
source.emit('message', snapshot('session-a', 2, 11, '答案二', 6, 'down'))
assert.equal(rafCallbacks.length, 2, '相同 clear 下重复 controlSeq 不得重复排队')
assert.equal(elements.get('answer-text').innerHTMLWrites, answerWritesBeforeDuplicate, '相同 clear 下重复业务帧不得重建答案 DOM')
assert.equal(historySide.textClears, historyRendersBeforeDuplicate, '相同 clear 下重复业务帧不得重建历史 DOM')
assert.equal(elements.get('shortcut-hints').textClears, hintsRendersBeforeDuplicate, '相同 clear 下重复帧不得重建快捷键 DOM')
assert.match(elements.get('answer-text').innerHTML, /答案一/, '重复帧不得改变历史选择')

source.emit('message', snapshot('session-a', 3, 12, '', 0, '', {
  status: 'idle',
  stage: '',
  payload: {},
  hints: [],
}))
assert.equal(elements.get('answer-text').innerHTML, '', '更高 clearSeq 应擦除答案 DOM')
assert.equal(elements.get('error-text').innerHTML, '', '更高 clearSeq 应擦除错误 DOM')
assert.equal(elements.get('answer-card').style.display, 'none', '更高 clearSeq 应清除答案视觉状态')
assert.equal(elements.get('waiting-card').style.display, 'none', '更高 clearSeq 应清除等待视觉状态')
assert.equal(elements.get('error-card').style.display, 'none', '更高 clearSeq 应清除错误视觉状态')
assert.equal(elements.get('history-list-side').children.length, 0, '更高 clearSeq 应清空宽屏历史')
assert.equal(elements.get('history-list-strip').children.length, 0, '更高 clearSeq 应清空窄屏历史')
assert.equal(elements.get('shortcut-card').hidden, true, '更高 clearSeq 应清除快捷键视觉状态')
assert.equal(elements.get('model-label').textContent, '等待桌面连接…', '更高 clearSeq 应重置模型视觉状态')
flushAnimationFrames()
assert.equal(scrollCalls.length, 0, '清屏前已排队的控制 rAF 必须因 epoch 变化失效')
assert.equal(answerScrollCalls.length, 1, '清屏前已排队的答案滚底必须因 epoch 变化失效')

const writesAfterClear = elements.get('answer-text').innerHTMLWrites
const sideRendersAfterClear = historySide.textClears
source.emit('message', snapshot('session-a', 3, 12, '', 0, '', {
  status: 'idle',
  stage: '',
  payload: {},
  hints: [],
}))
assert.equal(elements.get('answer-text').innerHTMLWrites, writesAfterClear, '同 clear 重复帧必须幂等')
assert.equal(historySide.textClears, sideRendersAfterClear, '同 clear 重复帧不得再次清历史')

source.emit('message', snapshot('session-a', 2, 99, '旧 clear 污染', 99, 'down', {
  hints: [{ label: '旧提示', keyName: 'Old' }],
}))
assert.equal(elements.get('answer-text').innerHTML, '', '旧 clearSeq 必须整帧拒绝业务内容')
assert.equal(elements.get('history-list-side').children.length, 0, '旧 clearSeq 不得恢复历史')
assert.equal(rafCallbacks.length, 0, '旧 clearSeq 不得执行控制')

source.emit('message', snapshot('session-a', 3, 1, '清后新题', 1))
assert.match(elements.get('answer-text').innerHTML, /清后新题/, '清屏后低业务序号的新题应正常渲染')
assert.equal(elements.get('history-list-side').children.length, 1, '清屏后新题应建立新历史')
flushAnimationFrames()
assert.equal(answerScrollCalls.length, 2, '清屏后的新题仍应自动滚底')

source.emit('message', snapshot('session-a', 3, 2, '', 2, '', {
  status: 'error',
  payload: {},
  error: '旧错误',
}))
assert.match(elements.get('error-text').innerHTML, /旧错误/, '测试前提：错误 DOM 已显示')
source.emit('snapshot', snapshot('session-a', 4, 3, '', 20, 'down', {
  status: 'idle',
  stage: '',
  payload: {},
  hints: [],
}))
assert.equal(elements.get('error-text').innerHTML, '', 'snapshot 的更高 clearSeq 应擦除错误 DOM')
assert.equal(rafCallbacks.length, 0, 'snapshot 首帧只同步 control 基线，不得滚动')

source.emit('message', snapshot('session-a', 4, 1, '再次清后新题', 21))
assert.match(elements.get('answer-text').innerHTML, /再次清后新题/, '更高 clear 后应重置业务去重命名空间')
flushAnimationFrames()
source.emit('snapshot', snapshot('session-b', 0, 1, '新进程答案', 50, 'down'))
assert.match(elements.get('answer-text').innerHTML, /新进程答案/, '新 session 的低序号业务应被接受')
assert.equal(elements.get('history-list-side').children.length, 1, '新 session 应先清除旧会话历史')
assert.equal(rafCallbacks.length, 1, '新 session 的 snapshot 应只排队答案滚底，不得重放控制')
flushAnimationFrames()

source.emit('message', snapshot('session-b', 0, 1, '新进程答案', 51, 'up'))
assert.equal(rafCallbacks.length, 1, '新 session 的后续实时控制应使用新去重命名空间')

source.emit('message', snapshot('session-a', 99, 999, '已淘汰会话污染', 999, 'down'))
assert.match(elements.get('answer-text').innerHTML, /新进程答案/, '切到新 session 后不得被已淘汰会话切回')
assert.equal(rafCallbacks.length, 1, '已淘汰会话不得排入滚动控制')
flushAnimationFrames()
assert.equal(scrollCalls.length, 1, '有效实时控制应执行一次')
assert.equal(scrollCalls[0].top, -320)
assert.equal(scrollCalls[0].behavior, 'smooth')

const streamingScrollsBefore = answerScrollCalls.length
source.emit('message', snapshot('session-b', 0, 2, '流式最新答案', 51, '', { status: 'streaming' }))
assert.equal(rafCallbacks.length, 1, '流式答案更新应排队自动滚底')
flushAnimationFrames()
assert.equal(answerScrollCalls.length, streamingScrollsBefore + 1, '流式答案更新后应滚动到底部')

source.emit('message', snapshot('session-b', 0, 3, '最终最新答案', 51))
flushAnimationFrames()
context.selectHistory(1)
const historyScrollsBefore = answerScrollCalls.length
source.emit('message', snapshot('session-b', 0, 4, '后台新答案', 51))
assert.equal(rafCallbacks.length, 0, '查看历史时后台新答案不得排队自动滚动')
assert.equal(answerScrollCalls.length, historyScrollsBefore, '查看历史时不得被拉回最新答案底部')

const safeMarkdown = context.renderMarkdown('[安全](https://example.com?a=1&b=2) [邮件](mailto:test@example.com)')
assert.match(safeMarkdown, /rel="noopener noreferrer"/, '安全外链必须同时声明 noopener 与 noreferrer')
assert.match(safeMarkdown, /href="https:\/\/example\.com/, 'HTTPS 外链应保留')
assert.match(safeMarkdown, /href="mailto:test@example\.com"/, 'mailto 外链应保留')
const unsafeMarkdown = context.renderMarkdown('[脚本](javascript:alert(1)) [文件](file:///tmp/a)')
assert.doesNotMatch(unsafeMarkdown, /href=/, '不安全 scheme 不得生成链接')
assert.doesNotMatch(unsafeMarkdown, /javascript:/i, '不安全 URL 不得进入渲染结果')

// 截图状态卡使用服务端绝对数量和五项实际快捷键；同 clearSeq 的新 idle 清业务历史但保留元数据。
const captureHints = [
  { label: '截图', keyName: 'Shift+F8' },
  { label: '发送解题', keyName: 'Ctrl+Enter' },
  { label: '快速解题', keyName: 'Alt+Q' },
  { label: '中断解题', keyName: 'Esc' },
  { label: '删除截图', keyName: 'Backspace' },
  { label: '向下滚动', keyName: 'Alt+PgDn' },
]
elements.get('capture-status-card').layoutHeight = 146
source.emit('snapshot', snapshot('capture-session', 0, 1, '待清答案', 0, '', {
  hints: captureHints,
  screenshotCount: 2,
  screenshotLimit: 3,
}))
assert.equal(elements.get('screenshot-count').textContent, '2', '截图 Dock 应显示服务端数量')
assert.equal(elements.get('screenshot-limit').textContent, '3', '截图 Dock 应显示服务端上限')
assert.equal(elements.get('capture-status-card').hidden, false, '存在待发送截图时底部 Dock 必须显示')
assert.equal(documentBody.style.paddingBottom, '178px', 'Dock 应按实际高度加 32px 安全间距为答案末尾留白')
assert.equal(typeof windowListeners.get('resize'), 'function', '窗口尺寸变化必须重新计算 Dock 底部空间')
elements.get('capture-status-card').layoutHeight = 164
windowListeners.get('resize')()
assert.equal(documentBody.style.paddingBottom, '196px', 'Dock 换行增高后必须同步扩大底部空间')
elements.get('capture-status-card').layoutHeight = 146
windowListeners.get('resize')()
const workflowHints = elements.get('capture-hints').children
assert.equal(workflowHints.length, 5, '截图 Dock 必须展示截图/发送/快速解题/中断/删除五项提示')
assert.deepEqual(
  workflowHints.map(item => [item.children[0].textContent, item.children[1].textContent]),
  [
    ['Shift+F8', '继续截图'],
    ['Ctrl+Enter', '发送'],
    ['Alt+Q', '快速解题'],
    ['Esc', '中断'],
    ['Backspace', '删除'],
  ],
  '截图 Dock 必须使用服务端实际绑定并保持桌面解题顺序',
)
context.renderCaptureStatus({ hints: captureHints, screenshotCount: 3, screenshotLimit: 3 })
assert.equal(elements.get('capture-hints').children.length, 5, '三张截图时五项快捷键提示必须保留')
assert.equal(elements.get('capture-hints').children[0].children[0].textContent, 'Shift+F8', '三张截图时必须保留截图键帽')
assert.equal(elements.get('capture-hints').children[0].children[1].textContent, '已满 3 张', '三张截图时只切换截图文案')
context.renderCaptureStatus({ hints: captureHints, screenshotCount: 2, screenshotLimit: 3 })
assert.equal(elements.get('history-list-side').children.length, 1, '测试前提：清理前存在同步端历史')
source.emit('message', snapshot('capture-session', 0, 2, '', 0, '', {
  status: 'idle',
  payload: { model: 'test-model' },
  hints: captureHints,
  screenshotCount: 2,
  screenshotLimit: 3,
}))
assert.equal(elements.get('answer-card').style.display, 'none', '新 idle 应隐藏旧答案')
assert.equal(elements.get('history-list-side').children.length, 0, '新 idle 应清空宽屏历史')
assert.equal(elements.get('history-list-strip').children.length, 0, '新 idle 应清空窄屏历史')
assert.equal(elements.get('screenshot-count').textContent, '2', '业务重置应保留截图数量')
assert.equal(elements.get('capture-hints').children.length, 5, '业务重置应保留五项截图快捷键提示')
assert.equal(elements.get('shortcut-card').hidden, false, '业务重置应保留完整快捷键提示')
source.emit('message', snapshot('capture-session', 0, 3, '', 0, '', {
  status: 'idle',
  payload: { model: 'test-model' },
  hints: captureHints,
  screenshotCount: 0,
  screenshotLimit: 3,
}))
assert.equal(elements.get('capture-status-card').hidden, true, '发送或清空截图归零后 Dock 必须消失')
assert.equal(documentBody.style.paddingBottom, '', 'Dock 消失后必须撤销答案底部安全空间')

// 纯答案复制、历史目标保持及错误反馈。
assert.match(html, /答题端快捷键/)
const copiedAnswers = []
context.navigator = { clipboard: { writeText: async text => { copiedAnswers.push(text) } } }
const answerPayload = (value) => ({ answer: `全文 ${value}`, answerItems: [{label:'1',value,status:'ready'}], answerCopyText:value })
source.emit('snapshot', snapshot('copy-session', 0, 1, '', 0, '', { payload: answerPayload('B') }))
assert.equal(elements.get('copy-answers').disabled, false)
await context.copyDisplayedAnswers()
assert.deepEqual(copiedAnswers, ['B'])
source.emit('message', snapshot('copy-session', 0, 2, '', 0, '', { payload: answerPayload('AC') }))
context.selectHistory(1)
source.emit('message', snapshot('copy-session', 0, 3, '', 0, '', { payload: answerPayload('D') }))
await context.copyDisplayedAnswers()
assert.deepEqual(copiedAnswers, ['B', 'B'])
assert.match(elements.get('answer-text').innerHTML, /全文 B/)
context.selectHistory(3)
await context.copyDisplayedAnswers()
assert.equal(copiedAnswers.at(-1), 'D')
source.emit('message', snapshot('copy-session', 0, 4, '', 0, '', {payload:{answer:'待核对',answerItems:[{status:'review'}]}}))
assert.equal(elements.get('copy-answers').disabled, true)
const count = copiedAnswers.length
await context.copyDisplayedAnswers()
assert.equal(copiedAnswers.length, count)
source.emit('message', snapshot('copy-session', 0, 5, '', 0, '', {payload:answerPayload('E')}))
context.navigator.clipboard.writeText = async () => { throw Error('permission denied') }
document.body = { style: {}, appendChild() {} }
document.execCommand = () => false
StubElement.prototype.remove = function () {}
assert.equal(await context.copyDisplayedAnswers(), false)
assert.match(elements.get('copy-feedback').textContent, /失败/)
document.execCommand = () => true
assert.equal(await context.copyDisplayedAnswers(), true)
assert.match(elements.get('copy-feedback').textContent, /已复制/)
source.emit('snapshot', snapshot('copy-session', 1, 6, '', 0, '', {status:'idle',payload:{}}))
assert.equal(elements.get('copy-answers').hidden, true)
console.log('Mobile answer copy regression tests passed')

// 带题号复制保留真实编号；后台新轮不替换所选旧轮。
assert.ok(html.includes('复制题号＋答案'), 'missing numbered-copy button')
context.navigator.clipboard.writeText = async text => { copiedAnswers.push(text) }
const numberedPayload = {
  answer:'完整回答',
  answerItems:[{label:'16',value:'C',status:'ready'},{label:'20',value:'AB',status:'ready'},{label:'第二部分-3',value:'42',status:'ready'}],
  answerCopyText:`C
AB
42`,
}
source.emit('snapshot', snapshot('numbered-session', 0, 1, '', 0, '', {payload:numberedPayload}))
assert.equal(elements.get('copy-numbered-answers').disabled, false)
await context.copyDisplayedAnswers(true)
assert.equal(copiedAnswers.at(-1), `16. C
20. AB
第二部分-3. 42`)
await context.copyDisplayedAnswers()
assert.equal(copiedAnswers.at(-1), `C
AB
42`)
source.emit('message', snapshot('numbered-session', 0, 2, '', 0, '', {payload:answerPayload('B')}))
context.selectHistory(1)
source.emit('message', snapshot('numbered-session', 0, 3, '', 0, '', {payload:answerPayload('D')}))
await context.copyDisplayedAnswers(true)
assert.equal(copiedAnswers.at(-1), `16. C
20. AB
第二部分-3. 42`)
context.selectHistory(3)
source.emit('message', snapshot('numbered-session', 0, 4, '', 0, '', {payload:{...numberedPayload,answerCopyText:''}}))
assert.equal(elements.get('copy-numbered-answers').disabled, true)
source.emit('snapshot', snapshot('numbered-session', 1, 5, '', 0, '', {status:'idle',payload:{}}))
assert.equal(elements.get('copy-numbered-answers').hidden, true)

// 可选输入来自 Go 测试的真实 SSE 输出，而非手造的业务序号。
let activePageContext = context
if (process.argv[2]) {
  elements.clear()
  rafCallbacks.length = 0
  scrollCalls.length = 0
  const freshContext = vm.createContext({ ...context })
  activePageContext = freshContext
  vm.runInContext(match[1], freshContext, { filename: 'pkg/mobile/web/index.html' })
  const realtimeSource = StubEventSource.instances.at(-1)
  let completed = 0
  for (const frame of JSON.parse(fs.readFileSync(process.argv[2], 'utf8'))) {
    realtimeSource.emit(frame.event, frame.snapshot)
    const snap = frame.snapshot
    if (snap.status === 'done' || (snap.status === 'streaming' && snap.stage === 'content')) {
      assert.ok(elements.get('answer-text').innerHTML.includes(snap.payload.answer),
        `真实 SSE ${snap.status} 帧 seq=${snap.seq} 未渲染，不能依赖刷新`)
    }
    if (snap.status === 'done') completed++
  }
  assert.equal(completed, 2, '同一连接应完成两题')
  assert.equal(elements.get('history-list-side').children.length, 2, '两题均应实时进入历史')
}

// Change 028：错误与诊断同帧到达，旧快照可用；新题、清屏及迟到帧不残留详情。
const diagnosticSource = StubEventSource.instances.at(-1)
const diagnostic = { code: 'rate_limited', stage: 'stream_response', protocol: 'openai_chat', httpStatus: 429, retryable: true }
diagnosticSource.emit('snapshot', snapshot('diagnostic-session', 1, 1, '', 0, '', { status: 'error', error: '请求过于频繁', errorDetail: diagnostic }))
assert.match(elements.get('error-diagnostics-text').textContent, /429/)
assert.match(elements.get('error-diagnostics-text').textContent, /rate_limited/)
assert.match(elements.get('error-diagnostics-text').textContent, /openai_chat/)
assert.equal(elements.get('error-diagnostics-text').innerHTMLWrites, 0, '诊断必须使用 textContent')
diagnosticSource.emit('message', snapshot('diagnostic-session', 1, 2, '', 0, '', { status: 'waiting' }))
assert.equal(elements.get('error-diagnostics-text').textContent, '')
diagnosticSource.emit('message', snapshot('diagnostic-session', 1, 1, '', 0, '', { status: 'error', errorDetail: diagnostic }))
assert.equal(elements.get('error-diagnostics-text').textContent, '', '迟到错误不能覆盖新题')
diagnosticSource.emit('message', snapshot('diagnostic-session', 1, 3, '', 0, '', { status: 'error', error: '旧字符串错误' }))
assert.match(elements.get('error-diagnostics-text').textContent, /暂无信息/)
diagnosticSource.emit('message', snapshot('diagnostic-session', 1, 4, '', 0, '', { status: 'error', error: '安全文案', errorDetail: {
  code: 'TEST_ONLY_PRIVATE_KEY', stage: 'TEST_ONLY_PRIVATE_TOKEN', protocol: 'TEST_ONLY_PRIVATE_URL',
  httpStatus: 999, retryable: 'TEST_ONLY_PRIVATE_PROMPT', message: 'TEST_ONLY_PRIVATE_RESPONSE',
} }))
assert.doesNotMatch(elements.get('error-diagnostics-text').textContent, /TEST_ONLY_PRIVATE/)
assert.match(elements.get('error-diagnostics-text').textContent, /未知/)
diagnosticSource.emit('snapshot', snapshot('diagnostic-session', 2, 5, '', 0, '', { status: 'idle' }))
assert.equal(elements.get('error-diagnostics-text').textContent, '')
diagnosticSource.emit('message', snapshot('diagnostic-session', 1, 6, '', 0, '', { status: 'error', errorDetail: diagnostic }))
assert.equal(elements.get('error-diagnostics-text').textContent, '', '旧 clearSeq 错误不得穿透清屏')

// Change 038：中断保留部分答案并标记不完整；错误只提示回桌面重试，不提供远程控制。
diagnosticSource.emit('snapshot', snapshot('cancel-session', 1, 10, 'partial', 0, '', {
  status: 'cancelled',
  payload: { answer: 'partial', solveMode: 'fast' },
}))
assert.match(elements.get('status-badge').children.at(-1).textContent, /已中断/)
assert.match(elements.get('answer-text').innerHTML, /partial/)
assert.equal(elements.get('answer-card').style.display, 'block')
assert.equal(elements.get('error-card').style.display, 'none')
assert.match(elements.get('interruption-note').textContent, /内容可能不完整/)
assert.match(elements.get('model-label').textContent, /快速解题/)

diagnosticSource.emit('message', snapshot('cancel-session', 1, 11, '完整新答案'))
activePageContext.selectHistory(10)
assert.match(elements.get('status-badge').children.at(-1).textContent, /已中断/, '历史中的中断轮不得显示为已完成')
assert.match(elements.get('interruption-note').textContent, /内容可能不完整/, '历史中的中断轮必须保留不完整提示')
assert.match(elements.get('model-label').textContent, /快速解题/, '历史中的中断轮必须保留 fast 模式')
activePageContext.selectHistory(11)

diagnosticSource.emit('message', snapshot('cancel-session', 1, 12, '', 0, '', {
  status: 'error', payload: {}, error: '网络请求失败',
}))
assert.match(elements.get('error-text').innerHTML, /桌面端重试本题/)
assert.equal(elements.get('error-text').innerHTML.includes('<button'), false)
console.log('Mobile error diagnostics DOM regression tests passed')

// Change 044：同步端双语对照卡片、流式单边、XSS 转义、表格滚动容器与多设备响应式样式。
assert.match(html, /container-type:\s*inline-size/, '同步端答案区必须启用容器查询')
assert.match(html, /@container\s+mobile-answer\s*\(min-width:\s*540px\)/, '同步端宽显示区必须支持左右双语并排卡片')
assert.match(html, /@media\s*\(min-width:\s*680px\)/, '同步端必须提供不依赖容器查询的宽屏左右双栏回退')
assert.match(html, /@media\s*\(max-width:\s*599px\)/, '同步端必须包含手机竖屏紧凑排版断点')
assert.match(html, /id="theme-toggle"/, '同步端必须支持浅色/深色主题切换以对齐本地卡片观感')

const mobileBilingualCompact = context.renderMarkdown([
  '**EN:** Personally, I prefer focusing without music when I study.',
  '**ZH:** 就我个人而言，学习时我更喜欢不听音乐。',
].join('\r\n'))
assert.equal((mobileBilingualCompact.match(/data-bilingual="pair"/g) || []).length, 1, '同步端应将 CRLF 紧邻 EN/ZH 行组合为双语卡片')
assert.match(mobileBilingualCompact, /class="bilingual-col bilingual-en" lang="en"/)
assert.match(mobileBilingualCompact, /class="bilingual-col bilingual-zh" lang="zh-CN"/)

const mobileBilingualSpaced = context.renderMarkdown([
  '- **English：** Soft music helps me relax.',
  '',
  '',
  '- **中文：** 轻音乐能帮我放松。',
].join('\n'))
assert.equal((mobileBilingualSpaced.match(/data-bilingual="pair"/g) || []).length, 1, '同步端应支持列表前缀与多空行分隔的变体标签双语卡片')

const mobileQuoteCard = context.renderMarkdown([
  '> **当前分段题型**：英语口语问答',
  '> **作答要求**：四六级自然双语分段。',
].join('\n'))
assert.equal((mobileQuoteCard.match(/<blockquote>/g) || []).length, 1, '连续两行题型引用应合并为一个整体提示卡片')

const mobileBilingualSingle = context.renderMarkdown('**EN:** Studying in silence helps me concentrate.')
assert.equal((mobileBilingualSingle.match(/data-bilingual="single"/g) || []).length, 1, '同步端流式单边 EN 应渲染为单边双语卡片')

const mobileBilingualXss = context.renderMarkdown('**EN:** <img src=x onerror=alert(1)>\n**ZH:** <script>alert(2)</script>')
assert.doesNotMatch(mobileBilingualXss, /<img|<script/i, '同步端双语卡片必须转义 HTML，防止 XSS')

const mobileTableHtml = context.renderMarkdown([
  '## 最终答案汇总',
  '| 题号 | 题型 | 可填写答案 |',
  '|---|---|---|',
  '| 1 | 简答 | Personally, I prefer studying without music. |',
].join('\n'))
assert.equal((mobileTableHtml.match(/<div class="md-table-wrap"><table>/g) || []).length, 1, '同步端表格应包裹横向滚动容器')
console.log('Mobile bilingual adaptive layout regression tests passed')

// Change 063：固定顶栏（含主题切换/连接状态/核心快捷键）+ 默认折叠态常驻解题核心快捷键，展开显示全部；基于 id/primary 语义驱动并向后兼容。
assert.match(html, /\.top-dock\s*\{[^}]*position:\s*sticky[^}]*top:\s*0/s, '同步端顶部控制区必须固定在视口顶部')
assert.match(html, /id="top-dock"[\s\S]*id="theme-toggle"[\s\S]*id="shortcut-card"/, '主题按钮与快捷键栏必须位于固定顶栏容器内')
assert.match(html, /id="shortcut-primary-hints"/, '默认折叠摘要必须包含核心解题快捷键常驻区')

const semanticHints = [
  { id: 'screenshot', label: '截图', keyName: 'F8', primary: true },
  { id: 'send', label: '发送解题', keyName: 'F9', primary: true },
  { id: 'send_fast', label: '快速解题', keyName: 'F10', primary: true },
  { id: 'cancel_solve', label: '中断解题', keyName: 'F11', primary: true },
  { id: 'delete', label: '删除截图', keyName: 'Delete', primary: true },
  { id: 'toggle', label: '隐身模式', keyName: 'Ctrl+H', primary: false },
  { id: 'scroll_up', label: '向上滚动', keyName: 'Alt+PgUp', primary: false },
]
diagnosticSource.emit('snapshot', snapshot('sticky-session', 1, 1, 'ok', 0, '', {
  hints: semanticHints,
  screenshotCount: 1,
  screenshotLimit: 3,
}))
assert.equal(elements.get('shortcut-details').open, false, '快捷键面板默认保持折叠')
assert.equal(elements.get('shortcut-primary-hints').childElementCount, 5, '默认折叠态应常驻显示 5 个核心解题快捷键')
assert.equal(elements.get('shortcut-hints').childElementCount, 7, '展开区域应包含全部 7 个快捷键')
assert.equal(elements.get('shortcut-count').textContent, '7')
assert.equal(elements.get('capture-hints').childElementCount, 5, '底部截图 Dock 应通过 id 匹配 5 个解题工作流快捷键')

// 兼容旧快照（无 id/primary 字段）：仍回退识别核心解题快捷键
diagnosticSource.emit('snapshot', snapshot('sticky-session', 1, 2, 'ok', 0, '', {
  hints: [
    { label: '截图', keyName: 'F8' },
    { label: '发送解题', keyName: 'F9' },
    { label: '隐身模式', keyName: 'Ctrl+H' },
  ],
}))
assert.equal(elements.get('shortcut-primary-hints').childElementCount, 2, '旧快照无 primary 字段时仍应回退显示核心解题快捷键')
assert.equal(elements.get('shortcut-hints').childElementCount, 3)

// id 优先匹配验证（即使显示文案变化，按 id 仍可命中）
diagnosticSource.emit('snapshot', snapshot('sticky-session', 1, 3, 'ok', 0, '', {
  hints: [
    { id: 'screenshot', label: '抓屏', keyName: 'F8', primary: true },
    { id: 'send', label: '提交', keyName: 'F9', primary: true },
  ],
  screenshotCount: 1,
  screenshotLimit: 3,
}))
assert.equal(elements.get('capture-hints').childElementCount, 2, '底部截图 Dock 应优先按语义 id 匹配')
console.log('Mobile sticky top dock and primary shortcuts regression tests passed')
