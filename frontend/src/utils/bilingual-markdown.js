/**
 * 双语段落结构化与表格响应式容器增强工具
 * - 将成对的 EN / ZH Markdown 渲染段落转换为语义 .bilingual-pair 容器
 * - 兼容单 <p> 内紧邻换行、空行分隔的两个相邻 <p>、以及流式未配对单边段落
 * - 跳过 <pre> 代码块，不破坏代码、LaTeX 与既有中文排版
 * - 为 <table> 包裹 .md-table-wrap 防止窄屏/手机横向溢出
 */

const EN_PREFIX_RE = /^(?:<strong>\s*(?:EN|English|英文(?:回答|参考)?)\s*[:：]\s*<\/strong>|<strong>\s*(?:EN|English|英文(?:回答|参考)?)\s*<\/strong>\s*[:：]|(?:EN|English|英文(?:回答|参考)?)\s*[:：])\s*([\s\S]*)$/i
const ZH_PREFIX_RE = /^(?:<strong>\s*(?:ZH|CN|Chinese|中文(?:翻译|参考|解析)?|译文)\s*[:：]\s*<\/strong>|<strong>\s*(?:ZH|CN|Chinese|中文(?:翻译|参考|解析)?|译文)\s*<\/strong>\s*[:：]|(?:ZH|CN|Chinese|中文(?:翻译|参考|解析)?|译文)\s*[:：])\s*([\s\S]*)$/i

function parseBilingualLineHtml(segmentHtml) {
    const trimmed = String(segmentHtml || '').trim()
    if (!trimmed) return null

    let match = trimmed.match(EN_PREFIX_RE)
    if (match && match[1].trim()) {
        return { lang: 'en', content: match[1].trim() }
    }

    match = trimmed.match(ZH_PREFIX_RE)
    if (match && match[1].trim()) {
        return { lang: 'zh', content: match[1].trim() }
    }

    return null
}

function renderBilingualColumn(lang, contentHtml) {
    const isEn = lang === 'en'
    const colClass = isEn ? 'bilingual-en' : 'bilingual-zh'
    const langAttr = isEn ? 'en' : 'zh-CN'
    const badgeClass = isEn ? 'bilingual-badge-en' : 'bilingual-badge-zh'
    const badgeText = isEn ? 'EN' : '中文'
    return `<div class="bilingual-col ${colClass}" lang="${langAttr}"><span class="bilingual-badge ${badgeClass}">${badgeText}</span><div class="bilingual-text">${contentHtml}</div></div>`
}

function renderBilingualPair(enHtml, zhHtml) {
    if (enHtml && zhHtml) {
        return `<div class="bilingual-pair" data-bilingual="pair">${renderBilingualColumn('en', enHtml)}${renderBilingualColumn('zh', zhHtml)}</div>`
    }
    if (enHtml) {
        return `<div class="bilingual-pair bilingual-single" data-bilingual="single" data-lang="en">${renderBilingualColumn('en', enHtml)}</div>`
    }
    if (zhHtml) {
        return `<div class="bilingual-pair bilingual-single" data-bilingual="single" data-lang="zh">${renderBilingualColumn('zh', zhHtml)}</div>`
    }
    return ''
}

function renderBilingualItems(items) {
    const htmlParts = []
    for (let i = 0; i < items.length; i++) {
        const current = items[i]
        const next = items[i + 1]
        if (next && current.lang !== next.lang) {
            const enHtml = current.lang === 'en' ? current.content : next.content
            const zhHtml = current.lang === 'zh' ? current.content : next.content
            htmlParts.push(renderBilingualPair(enHtml, zhHtml))
            i++
            continue
        }
        htmlParts.push(
            current.lang === 'en'
                ? renderBilingualPair(current.content, '')
                : renderBilingualPair('', current.content)
        )
    }
    return htmlParts.join('\n')
}

function transformParagraphs(html) {
    return html.replace(/<p>([\s\S]*?)<\/p>/g, (fullMatch, inner) => {
        const lines = inner
            .split(/(?:<br\s*\/?>\s*|\r?\n)+/)
            .map(part => part.trim())
            .filter(Boolean)

        if (lines.length === 0) return fullMatch

        const parsed = lines.map(parseBilingualLineHtml)
        if (parsed.some(item => item === null)) {
            return fullMatch
        }

        return renderBilingualItems(parsed)
    })
}

function mergeAdjacentSingles(html) {
    const singlePattern = /<div class="bilingual-pair bilingual-single" data-bilingual="single" data-lang="(en|zh)">(<div class="bilingual-col[\s\S]*?<\/div>)<\/div>\s*<div class="bilingual-pair bilingual-single" data-bilingual="single" data-lang="(en|zh)">(<div class="bilingual-col[\s\S]*?<\/div>)<\/div>/g

    let previous
    let result = html
    do {
        previous = result
        result = result.replace(singlePattern, (match, lang1, col1, lang2, col2) => {
            if (lang1 === lang2) return match
            const enCol = lang1 === 'en' ? col1 : col2
            const zhCol = lang1 === 'zh' ? col1 : col2
            return `<div class="bilingual-pair" data-bilingual="pair">${enCol}${zhCol}</div>`
        })
    } while (result !== previous)

    return result
}

function wrapTables(html) {
    return html.replace(/(<div class="md-table-wrap">)?<table\b[\s\S]*?<\/table>(<\/div>)?/g, (match, openWrap, closeWrap) => {
        if (openWrap && closeWrap) return match
        return `<div class="md-table-wrap">${match}</div>`
    })
}

/**
 * 增强已渲染的 Markdown HTML：结构化双语对照块 + 表格横向滚动容器
 * @param {string} html
 * @returns {string}
 */
export function enhanceBilingualLayout(html) {
    if (!html || typeof html !== 'string') return ''

    const protectedBlocks = []
    let safeHtml = html.replace(/<div class="code-block-container">[\s\S]*?<\/pre><\/div><\/div>|<pre\b[\s\S]*?<\/pre>/g, (block) => {
        const token = `%%BILINGUAL_CODE_BLOCK_${protectedBlocks.length}%%`
        protectedBlocks.push({ token, block })
        return token
    })

    safeHtml = transformParagraphs(safeHtml)
    safeHtml = mergeAdjacentSingles(safeHtml)
    safeHtml = wrapTables(safeHtml)

    for (const { token, block } of protectedBlocks) {
        safeHtml = safeHtml.replace(token, () => block)
    }

    return safeHtml
}

const QUESTION_TYPE_LINE_RE = /^(?:\*\*|__)?(?:当前分段题型|分段题型|当前题型)(?:\*\*|__)?\s*[:：]\s*(?:\*\*|__)?(.+)$/
const QUESTION_GUIDANCE_LINE_RE = /^(?:\*\*|__)?(?:作答要求|答题要求|答题方向|作答方向)(?:\*\*|__)?\s*[:：]\s*(?:\*\*|__)?(.+)$/
const INVALID_TYPE_VALUES = new Set(['无', '暂无', '未知', '待核对', '无题型', 'n/a', 'none', 'unknown', '-'])

function cleanQuestionTypeText(value, maxLen) {
    const collapsed = String(value || '')
        .replace(/[\x00-\x1f\x7f]+/g, ' ')
        .replace(/\s+/g, ' ')
        .trim()
        .replace(/^[`*]+|[`*]+$/g, '')
        .trim()
    if (!collapsed) return ''
    return collapsed.length > maxLen ? collapsed.slice(0, maxLen).trim() : collapsed
}

function stripQuoteAndListPrefix(line) {
    let cleaned = String(line || '').trim()
    while (cleaned.startsWith('>')) {
        cleaned = cleaned.slice(1).trim()
    }
    return cleaned.replace(/^[-*+•]+\s*/, '').trim()
}

/**
 * 从单轮 Markdown 回答中提取“当前分段题型”与“作答要求”（跳过代码块与最终答案汇总后内容）
 * @param {string} markdown
 * @returns {{ typeName: string, guidance: string } | null}
 */
export function extractQuestionTypeFromMarkdown(markdown) {
    if (!markdown || typeof markdown !== 'string') return null
    const lines = markdown.replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n')
    let fence = ''
    let result = null

    for (let i = 0; i < lines.length; i++) {
        const trimmed = lines[i].trim()
        if (fence) {
            if (trimmed.startsWith(fence)) fence = ''
            continue
        }
        if (trimmed.startsWith('```')) {
            fence = '```'
            continue
        }
        if (trimmed.startsWith('~~~')) {
            fence = '~~~'
            continue
        }
        if (lines[i] === '## 最终答案汇总') break

        const candidate = stripQuoteAndListPrefix(lines[i])
        const typeMatch = candidate.match(QUESTION_TYPE_LINE_RE)
        if (!typeMatch) continue

        const typeName = cleanQuestionTypeText(typeMatch[1], 80)
        if (!typeName || INVALID_TYPE_VALUES.has(typeName.toLowerCase()) || typeName.includes('待核对')) {
            continue
        }

        let guidance = ''
        for (let j = i + 1; j < lines.length && j <= i + 4; j++) {
            const nextTrimmed = lines[j].trim()
            if (!nextTrimmed || nextTrimmed === '>') continue
            if (lines[j] === '## 最终答案汇总' || nextTrimmed.startsWith('#') || nextTrimmed.startsWith('```') || nextTrimmed.startsWith('~~~')) {
                break
            }
            const nextCandidate = stripQuoteAndListPrefix(lines[j])
            if (QUESTION_TYPE_LINE_RE.test(nextCandidate)) break
            const guidanceMatch = nextCandidate.match(QUESTION_GUIDANCE_LINE_RE)
            if (guidanceMatch) {
                guidance = cleanQuestionTypeText(guidanceMatch[1], 400)
                i = j
            }
            break
        }

        result = { typeName, guidance }
    }

    return result
}

/**
 * 从当前分段的轮次列表中提取最近生效的题型记忆（仅消费已完成轮次）
 * @param {Array<{ status?: string, aiResponse?: string }>} rounds
 * @returns {{ typeName: string, guidance: string } | null}
 */
export function extractActiveQuestionType(rounds) {
    if (!Array.isArray(rounds) || rounds.length === 0) return null
    let active = null
    for (const round of rounds) {
        if (!round || round.status !== 'completed' || !round.aiResponse) continue
        const parsed = extractQuestionTypeFromMarkdown(round.aiResponse)
        if (parsed) active = parsed
    }
    return active
}

export default {
    enhanceBilingualLayout,
    extractQuestionTypeFromMarkdown,
    extractActiveQuestionType,
}
