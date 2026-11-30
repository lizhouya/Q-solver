import assert from 'node:assert/strict'
import fs from 'node:fs'
import {
  enhanceBilingualLayout,
  extractActiveQuestionType,
  extractQuestionTypeFromMarkdown,
} from './src/utils/bilingual-markdown.js'
import { renderMarkdownWithLatex, clearRenderCache } from './src/utils/markdown-latex.js'

clearRenderCache()

// 1. 紧凑换行（无空行）成对双语渲染
const compactSpeakingMd = [
  '### 参考回答（中英双语）',
  '',
  '**EN:** Personally, I prefer focusing without music when I study, because a quiet environment helps me think clearly.',
  '**ZH:** 就我个人而言，学习时我更喜欢不听音乐、保持专注，因为安静的环境能帮我更清晰地思考。',
  '',
  '**EN:** However, when I organize notes, soft music can help me stay relaxed.',
  '**ZH:** 不过，在我整理笔记时，轻柔的音乐能帮我保持放松。',
].join('\n')

const compactHtml = renderMarkdownWithLatex(compactSpeakingMd)
assert.equal((compactHtml.match(/data-bilingual="pair"/g) || []).length, 2, '紧凑换行的两组双语段落应渲染为 2 个 bilingual-pair')
assert.match(compactHtml, /<div class="bilingual-col bilingual-en" lang="en">/, '应包含英文主读区与 lang="en"')
assert.match(compactHtml, /<div class="bilingual-col bilingual-zh" lang="zh-CN">/, '应包含中文对照区与 lang="zh-CN"')
assert.match(compactHtml, /Personally, I prefer focusing without music/, '英文内容应完整保留')
assert.match(compactHtml, /就我个人而言，学习时我更喜欢不听音乐/, '中文内容应完整保留')

// 2. 空行分隔的相邻双语段落 + 变体标签（全角冒号、English / 中文翻译）
const spacedMd = [
  '**English：** Listening to soft music keeps me calm.',
  '',
  '**中文翻译：** 听轻音乐能让我保持平静。',
].join('\n')

const spacedHtml = renderMarkdownWithLatex(spacedMd)
assert.equal((spacedHtml.match(/data-bilingual="pair"/g) || []).length, 1, '空行分隔的变体标签应合并为一个 bilingual-pair')
assert.match(spacedHtml, /Listening to soft music keeps me calm\./)
assert.match(spacedHtml, /听轻音乐能让我保持平静。/)

// 3. 流式输出：仅到达 EN、尚未生成 ZH 时保持单边卡片，不报错不丢文本
const streamingSingleHtml = renderMarkdownWithLatex('**EN:** Usually I study in a quiet room.')
assert.equal((streamingSingleHtml.match(/data-bilingual="single"/g) || []).length, 1, '流式单边 EN 应渲染为 bilingual-single')
assert.match(streamingSingleHtml, /bilingual-single/, '单边卡片应带有 bilingual-single 类名')
assert.match(streamingSingleHtml, /Usually I study in a quiet room\./)

// 4. 代码块保护：代码块内的 EN/ZH 文本与表格不被改写
const codeFenceMd = [
  '```markdown',
  '**EN:** code sample should stay raw',
  '**ZH:** 代码块内不应转换成双语卡片',
  '```',
].join('\n')

const codeFenceHtml = renderMarkdownWithLatex(codeFenceMd)
assert.doesNotMatch(codeFenceHtml, /data-bilingual=/, '代码块内的双语标签不得被改写为双语卡片')
assert.match(codeFenceHtml, /code sample should stay raw/)

// 5. 普通中文题目与未带冒号的英文加粗词不被误触发，且答案汇总表格被包裹为可横向滚动
const chineseExamMd = [
  '**English** is a language.',
  '',
  '正确答案：B（元空间）。',
  '',
  '## 最终答案汇总',
  '| 题号 | 题型 | 可填写答案 |',
  '|---|---|---|',
  '| 1 | 单选 | B |',
].join('\n')

const chineseExamHtml = renderMarkdownWithLatex(chineseExamMd)
assert.doesNotMatch(chineseExamHtml, /data-bilingual=/, '普通中文题与无冒号加粗词不得误触发双语卡片')
assert.equal((chineseExamHtml.match(/<div class="md-table-wrap">/g) || []).length, 1, 'Markdown 表格应包裹在 .md-table-wrap 容器中')
assert.equal(
  (enhanceBilingualLayout('<div class="md-table-wrap"><table><tr><td>A</td></tr></table></div>').match(/md-table-wrap/g) || []).length,
  1,
  '已包裹的表格不得重复套壳',
)

// 6. 静态样式契约检查：桌面端容器查询与窄窗自适应存在
const globalCss = fs.readFileSync(new URL('./src/styles/global.css', import.meta.url), 'utf8')
const solveView = fs.readFileSync(new URL('./src/components/SolveView.vue', import.meta.url), 'utf8')
assert.match(solveView, /container-type:\s*inline-size/, 'SolveView 答案容器必须启用 container-type: inline-size')
assert.match(solveView, /container-name:\s*answer-pane/, 'SolveView 答案容器必须声明 container-name: answer-pane')
assert.match(solveView, /@media\s*\(max-width:\s*720px\)/, 'SolveView 必须包含窄窗口断点适配')
assert.match(globalCss, /@container\s+answer-pane\s*\(min-width:\s*620px\)/, 'global.css 必须提供宽容器左右双语对照规则')
assert.match(globalCss, /\.md-body\s+\.bilingual-pair/, 'global.css 必须定义 .bilingual-pair 样式')
assert.match(globalCss, /\.md-body\s+\.md-table-wrap/, 'global.css 必须定义 .md-table-wrap 横向滚动样式')

// 7. 分段题型记忆提取与覆盖（Change 045）
const parsedType = extractQuestionTypeFromMarkdown([
  '> **当前分段题型**：英语口语问答',
  '> **作答要求**：四六级左右自然口语，中英双语分段。',
  '',
  '已记住本分段题型。',
].join('\n'))
assert.deepEqual(parsedType, {
  typeName: '英语口语问答',
  guidance: '四六级左右自然口语，中英双语分段。',
})
assert.equal(extractQuestionTypeFromMarkdown('```\n> **当前分段题型**：代码块假题型\n```'), null)

const activeType = extractActiveQuestionType([
  { status: 'completed', aiResponse: '> **当前分段题型**：英语口语问答\n> **作答要求**：双语回答' },
  { status: 'completed', aiResponse: '**EN:** I prefer silence.\n**ZH:** 我喜欢安静。' },
  { status: 'failed', aiResponse: '> **当前分段题型**：失败轮不应生效' },
])
assert.equal(activeType?.typeName, '英语口语问答', '已完成轮应继承最早题型且忽略失败轮')

const supersededType = extractActiveQuestionType([
  { status: 'completed', aiResponse: '> **当前分段题型**：英语口语问答\n> **作答要求**：双语回答' },
  { status: 'completed', aiResponse: '> **当前分段题型**：不定项选择题\n> **作答要求**：逐项排除' },
  { status: 'completed', aiResponse: '选项 AC' },
])
assert.equal(supersededType?.typeName, '不定项选择题', '同一分段出现新题型后应自动覆盖为最新题型')
assert.match(solveView, /segment-type-badge/, 'SolveView 必须渲染分段题型记忆徽章')

console.log('Desktop bilingual adaptive layout regression tests passed')
