#!/usr/bin/env node
/**
 * exam-bank-exporter Skill 离线校验与确定性渲染脚本
 *
 * 用法：
 *   node validate_export.mjs <input.json> [--template auto|standard|compact-review|english-speaking] [--image-policy visual_only|all|none] [--out output.md]
 *
 * 支持两种输入结构：
 *   1. 单条记录整理 JSON：{ sourceRecordId, metadataSuggestion?, questions: [...] }
 *   2. 整套导出 JSON：{ name?, company?, issuer?, type?, records: [{ id?, images?: [...], questions: [...] }] }
 */
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const ALLOWED_KINDS = new Set(['choice', 'visual', 'coding', 'english_speaking', 'fill_blank', 'essay'])
const KIND_LABELS = {
  choice: '选择题',
  visual: '图形题',
  coding: '编程题',
  english_speaking: '英语口语',
  fill_blank: '填空题',
  essay: '简答论述',
}
const TEMPLATE_LABELS = {
  standard: '标准逐题解析',
  'compact-review': '考前速查（含答案表）',
  'english-speaking': '英语口语双语',
}
const IMAGE_POLICY_LABELS = {
  visual_only: '仅图形题附原图',
  all: '全部题目附原图',
  none: '整理稿不附图片',
}

function modelMarkdown(value, insideFence = false) {
  return String(value ?? '')
    .replace(/\x00/g, '')
    .replace(insideFence ? /<(?=[a-z/!])/gi : /[<>]/g, ch => ch === '<' ? '&lt;' : '&gt;')
    .replace(/\]\(/g, ']\\(')
    .replace(/\b(?:(?:https?|ftp):\/\/|www\.)/gi, (match) => {
      const idx = match.indexOf(':')
      if (idx >= 0) return `${match.slice(0, idx)}：${match.slice(idx + 1)}`
      return match.replace('.', '．')
    })
}

function heading(value) {
  return modelMarkdown(value).replace(/[\r\n]+/g, ' ').replace(/#/g, '').trim()
}

function tableCell(value, maxLen = 60) {
  const clean = heading(value).replace(/\|/g, '\\|').replace(/\s+/g, ' ').trim()
  if (!clean) return '待核对'
  const chars = Array.from(clean)
  return chars.length > maxLen ? `${chars.slice(0, maxLen).join('')}…` : clean
}

function closeUnbalancedFences(value) {
  let openChar = ''
  let openLen = 0
  for (const line of String(value).replace(/\r\n/g, '\n').split('\n')) {
    const match = line.match(/^ {0,3}(`{3,}|~{3,})(.*)$/)
    if (!match) continue
    const marker = match[1]
    const rest = match[2].trim()
    if (!openChar) {
      if (marker[0] === '`' && rest.includes('`')) continue
      openChar = marker[0]
      openLen = marker.length
    } else if (marker[0] === openChar && marker.length >= openLen && rest === '') {
      openChar = ''
      openLen = 0
    }
  }
  return openChar ? `${value}\n${openChar.repeat(openLen)}` : value
}

function adaptiveFence(body, lang = '') {
  const matches = String(body).match(/`+/g) || []
  const maxRun = matches.reduce((m, s) => Math.max(m, s.length), 0)
  const fence = '`'.repeat(Math.max(3, maxRun + 1))
  return `${fence}${lang}\n${body}\n${fence}`
}

function inferKind(q) {
  const raw = String(q.kind || '').trim().toLowerCase()
  if (ALLOWED_KINDS.has(raw)) return raw
  const hint = `${q.category || ''} ${q.type || ''} ${q.title || ''}`.toLowerCase()
  if (/图形|折纸|三视图|截面|看图|图表|电路|几何|拓扑|流程图|visual/.test(hint)) return 'visual'
  if (/口语|朗读|复述|speaking|英语问答/.test(hint)) return 'english_speaking'
  if (/编程|算法|代码|sql|coding/.test(hint)) return 'coding'
  if (/填空|计算/.test(hint)) return 'fill_blank'
  if (Array.isArray(q.options) && q.options.length > 0 || /单选|多选|选择|判断/.test(hint)) return 'choice'
  return 'essay'
}

function questionNeedsImage(q, kind) {
  if (q.needsImage === true || kind === 'visual') return true
  const hint = `${q.type || ''} ${q.title || ''} ${q.stem || ''}`
  return /如图所示|见下图|见上图|下图|上图|图形推理|折纸|三视图|立体展开|统计图|柱状图|折线图|饼图/.test(hint)
}

export function validateOrganizedPayload(payload) {
  const errors = []
  if (!payload || typeof payload !== 'object') {
    return ['输入必须是 JSON 对象']
  }
  const records = Array.isArray(payload.records)
    ? payload.records
    : [{ id: payload.sourceRecordId || 'record-1', images: payload.images || [], questions: payload.questions || [] }]

  if (!records.length) errors.push('缺少 records 或 questions')
  records.forEach((rec, rIdx) => {
    const qs = Array.isArray(rec.questions) ? rec.questions : []
    qs.forEach((q, qIdx) => {
      const prefix = `records[${rIdx}].questions[${qIdx}]`
      if (!String(q.title || '').trim()) errors.push(`${prefix}.title 不能为空`)
      if (!String(q.stem || '').trim()) errors.push(`${prefix}.stem 不能为空`)
      if (!String(q.category || '').trim()) errors.push(`${prefix}.category 不能为空`)
      if (!String(q.type || '').trim()) errors.push(`${prefix}.type 不能为空`)
      if (q.kind && !ALLOWED_KINDS.has(String(q.kind).trim().toLowerCase())) {
        errors.push(`${prefix}.kind 非法：${q.kind}`)
      }
      if (!Array.isArray(q.imageIndexes) || q.imageIndexes.length === 0) {
        errors.push(`${prefix}.imageIndexes 不能为空`)
      }
    })
  })
  return errors
}

export function renderOrganizedMarkdown(payload, { template = 'auto', imagePolicy = 'visual_only' } = {}) {
  const policy = IMAGE_POLICY_LABELS[imagePolicy] ? imagePolicy : 'visual_only'
  const records = Array.isArray(payload.records)
    ? payload.records
    : [{ id: payload.sourceRecordId || 'record-1', images: payload.images || [], questions: payload.questions || [] }]

  const flat = []
  const categories = []
  const catMap = new Map()
  const unorganized = []
  let num = 0

  records.forEach((rec, rIdx) => {
    const qs = Array.isArray(rec.questions) ? rec.questions : []
    if (!qs.length) {
      unorganized.push(rIdx + 1)
      return
    }
    const assets = Array.isArray(rec.images) ? rec.images.map(p => path.basename(String(p))) : []
    qs.forEach((q) => {
      num += 1
      const kind = inferKind(q)
      const needsImg = questionNeedsImage(q, kind)
      const shouldAttach = policy === 'all' || (policy === 'visual_only' && needsImg)
      const attached = []
      if (shouldAttach && Array.isArray(q.imageIndexes)) {
        const seen = new Set()
        for (const idx of q.imageIndexes) {
          if (idx >= 1 && idx <= assets.length && !seen.has(idx)) {
            seen.add(idx)
            attached.push({ questionNumber: num, index: attached.length + 1, file: assets[idx - 1] })
          }
        }
      }
      const item = {
        number: num,
        recordIndex: rIdx + 1,
        title: heading(q.title),
        tableTitle: tableCell(q.title, 36),
        stem: modelMarkdown(String(q.stem || '').trim()),
        category: heading(q.category || '未分类'),
        type: heading(q.type || '未分类题型'),
        kind,
        kindLabel: KIND_LABELS[kind] || '综合题',
        options: (Array.isArray(q.options) ? q.options : []).map(v => modelMarkdown(String(v).trim())).filter(Boolean),
        referenceAnswer: String(q.referenceAnswer || '').trim() || '待核对',
        translation: String(q.translation || '').trim() ? modelMarkdown(String(q.translation).trim()) : '',
        codeLanguage: String(q.codeLanguage || '').trim().replace(/[^a-zA-Z0-9_+#.-]/g, ''),
        answerDiagram: String(q.answerDiagram || '').trim(),
        knowledgePoints: (Array.isArray(q.knowledgePoints) ? q.knowledgePoints : []).map(v => modelMarkdown(String(v).trim())).filter(Boolean),
        keyPoints: (Array.isArray(q.keyPoints) ? q.keyPoints : []).map(v => modelMarkdown(String(v).trim())).filter(Boolean),
        reviewNote: modelMarkdown(String(q.reviewNote || '').trim() || '待核对'),
        images: attached,
      }
      if (!item.knowledgePoints.length) item.knowledgePoints = ['待核对']
      if (!item.keyPoints.length) item.keyPoints = ['待核对']
      flat.push(item)

      if (!catMap.has(item.category)) {
        const entry = { name: item.category, types: [], typeMap: new Map() }
        catMap.set(item.category, entry)
        categories.push(entry)
      }
      const cat = catMap.get(item.category)
      if (!cat.typeMap.has(item.type)) {
        const tEntry = { name: item.type, questions: [] }
        cat.typeMap.set(item.type, tEntry)
        cat.types.push(tEntry)
      }
      cat.typeMap.get(item.type).questions.push(item)
    })
  })

  let resolvedTemplate = template
  if (!TEMPLATE_LABELS[resolvedTemplate]) {
    const speakingCount = flat.filter(q => q.kind === 'english_speaking').length
    resolvedTemplate = flat.length > 0 && speakingCount * 2 >= flat.length ? 'english-speaking' : 'standard'
  }

  const lines = []
  const name = heading(payload.name || '笔试题库')
  const issuer = heading(payload.issuer || '未指定')
  const company = heading(payload.company || '未指定')
  const examType = heading(payload.type || '综合笔试')
  lines.push(`# ${name}\n`)
  lines.push(`- 出题方：${issuer}`)
  lines.push(`- 单位：${company}`)
  lines.push(`- 题型：${examType}`)
  lines.push(`- 题目数量：${flat.length}`)
  lines.push(`- 整理模板：${TEMPLATE_LABELS[resolvedTemplate]}`)
  lines.push(`- 配图策略：${IMAGE_POLICY_LABELS[policy]}`)
  lines.push(`- 整理时间：${new Date().toISOString().slice(0, 19).replace('T', ' ')}\n`)
  const speaking = resolvedTemplate === 'english-speaking'
  const compact = resolvedTemplate === 'compact-review'
  const answerDescription = speaking ? '参考回答与中文对照' : '参考答案与解析'
  lines.push(`> 题干、分类、${answerDescription}由模型辅助提炼，均需人工核对。完整截图和未经改写的原答案见 [原始记录](原始记录.md)。\n`)

  if (compact && flat.length > 0) {
    lines.push('## 答案速查表\n')
    lines.push(`<details>\n<summary>展开答案速查表（共 ${flat.length} 题）</summary>\n`)
    lines.push('| 题号 | 题型 | 标题 | 参考答案 | 配图 | 来源 |')
    lines.push('| --- | --- | --- | --- | --- | --- |')
    for (const q of flat) {
      const imgCell = q.images.length ? `${q.images.length} 张` : '—'
      lines.push(`| 第 ${q.number} 题 | ${q.kindLabel} | ${q.tableTitle} | ${tableCell(q.referenceAnswer, 40)} | ${imgCell} | [提交 ${q.recordIndex}](原始记录.md#record-${q.recordIndex}) |`)
    }
    lines.push('\n</details>\n')
  }

  if (!categories.length) {
    lines.push('## 试题与解析\n')
    lines.push(unorganized.length ? '暂无结构化整理结果。\n' : '暂无结构化整理结果。')
  }
  for (const cat of categories) {
    lines.push(`## ${cat.name}\n`)
    for (const t of cat.types) {
      lines.push(`### ${t.name}\n`)
      for (const q of t.questions) {
        lines.push(`#### 第 ${q.number} 题：${q.title}\n`)
        if (speaking) lines.push('**Prompt / 题干：**\n')
        lines.push(`${q.stem}\n`)
        for (const img of q.images) {
          lines.push(`![第 ${img.questionNumber} 题配图 ${img.index}](assets/${img.file})\n`)
        }
        if (q.options.length) {
          for (const opt of q.options) lines.push(`- ${opt}`)
          lines.push('')
        }
        lines.push('<details>\n<summary>参考答案与解析</summary>\n')
        const ansLabel = speaking ? '参考回答（EN）' : '参考答案'
        if (q.kind === 'coding' && q.referenceAnswer !== '待核对' && (q.referenceAnswer.includes('\n') || q.codeLanguage)) {
          lines.push(`**${ansLabel}：**\n`)
          lines.push(`${adaptiveFence(modelMarkdown(q.referenceAnswer, true), q.codeLanguage)}\n`)
        } else if (q.referenceAnswer !== '待核对' && (q.referenceAnswer.includes('\n') || /^(?:`{3,}|~{3,}|[-*+]\s|\d+[.)]\s)/.test(q.referenceAnswer.trim()))) {
          lines.push(`**${ansLabel}：**\n`)
          lines.push(`${closeUnbalancedFences(modelMarkdown(q.referenceAnswer))}\n`)
        } else {
          lines.push(`**${ansLabel}：** ${modelMarkdown(q.referenceAnswer)}\n`)
        }
        if (q.translation) {
          const translationLabel = (speaking || compact) ? '中文对照' : '中文对照 / 译文'
          lines.push(`**${translationLabel}：**\n\n${q.translation}\n`)
        }
        if (q.answerDiagram) {
          const isMermaid = /^(graph|flowchart|sequenceDiagram|stateDiagram|classDiagram|erDiagram)\b/i.test(q.answerDiagram)
          const diagramLabel = speaking ? '结构示意' : '图解 / 示意图'
          lines.push(`**${diagramLabel}：**\n\n${adaptiveFence(modelMarkdown(q.answerDiagram, true), isMermaid ? 'mermaid' : '')}\n`)
        }
        lines.push(speaking ? '**高频表达 / 知识点：**\n' : '**知识点：**\n')
        for (const kp of q.knowledgePoints) lines.push(`- ${kp}`)
        lines.push('')
        lines.push(speaking ? '**答题思路 / 解析要点：**\n' : '**解析要点：**\n')
        for (const kp of q.keyPoints) lines.push(`- ${kp}`)
        lines.push('')
        lines.push(`**来源：** [原始提交 ${q.recordIndex}](原始记录.md#record-${q.recordIndex})\n`)
        lines.push(`**核对说明：** ${q.reviewNote}\n`)
        lines.push('</details>\n', '---\n')
      }
    }
  }
  if (unorganized.length) {
    lines.push('## 尚未结构化的提交\n')
    for (const idx of unorganized) {
      lines.push(`- [提交 ${idx}：截图与原答案](原始记录.md#record-${idx})`)
    }
    lines.push('')
  }
  return lines.join('\n')
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)
if (isMain) {
  const args = process.argv.slice(2)
  if (!args.length || args.includes('--help') || args.includes('-h')) {
    console.log('用法: node validate_export.mjs <input.json> [--template auto|standard|compact-review|english-speaking] [--image-policy visual_only|all|none] [--out output.md]')
    process.exit(0)
  }
  const inputPath = args[0]
  const readFlag = (flag, fallback) => {
    const i = args.indexOf(flag)
    return i >= 0 && args[i + 1] ? args[i + 1] : fallback
  }
  const template = readFlag('--template', 'auto')
  const imagePolicy = readFlag('--image-policy', 'visual_only')
  const outPath = readFlag('--out', '')

  const payload = JSON.parse(fs.readFileSync(inputPath, 'utf8'))
  const errors = validateOrganizedPayload(payload)
  if (errors.length) {
    console.error('校验失败：\n- ' + errors.join('\n- '))
    process.exit(1)
  }
  const markdown = renderOrganizedMarkdown(payload, { template, imagePolicy })
  if (outPath) {
    fs.writeFileSync(outPath, markdown, 'utf8')
    console.log(`校验通过并已输出：${outPath}`)
  } else {
    process.stdout.write(markdown)
  }
}
