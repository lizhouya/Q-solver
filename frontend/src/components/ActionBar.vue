<template>
  <div class="action-bar">
    <div class="action-left">
      <button
        type="button"
        class="action-btn"
        :disabled="!numberedCopyText || copying"
        @click="handleCopyNumberedAnswers"
        :title="numberedCopyText ? '复制本轮实际题号与答案，每题一行，不重新编号' : (answerItems.length ? '含待核对项，暂不可复制题号与答案' : '本轮未生成可复制的题号答案汇总')"
      >
        <Icon :name="numberedAnswersCopied ? 'check' : 'copy'" :size="14" />
        <span>{{ numberedAnswersCopied ? '已复制题号＋答案' : '复制题号＋答案' }}</span>
      </button>
      <button
        type="button"
        class="action-btn"
        :disabled="!answerCopyText || copying"
        @click="handleCopyAnswers"
        :title="answerCopyText ? '仅复制本轮可填写答案，每题一行，不含题号与解析' : (answerItems.length ? '含待核对项，暂不可复制答案' : '本轮未生成可复制的答案汇总')"
      >
        <Icon :name="answersCopied ? 'check' : 'copy'" :size="14" />
        <span>{{ answersCopied ? '已复制答案' : '复制答案' }}</span>
      </button>
      <button
        type="button"
        class="action-btn"
        :disabled="!content || copying"
        @click="handleCopy"
        :title="copied ? '已复制全文' : '复制本轮完整回答全文'"
      >
        <Icon :name="copied ? 'check' : 'copy'" :size="14" />
        <span>{{ copied ? '已复制全文' : '复制全文' }}</span>
      </button>
      <span v-if="copyError" class="copy-error" role="status">{{ copyError }}</span>
    </div>
    <div class="action-right">
      <span class="meta-text" v-if="model">{{ model }}</span>
      <span class="meta-dot" v-if="model && duration">·</span>
      <span class="meta-text" v-if="duration">{{ duration }}</span>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { copyText, formatNumberedAnswers } from '../utils/clipboard'
import Icon from './Icon.vue'

const props = defineProps({
  content: { type: String, default: '' },
  answerItems: { type: Array, default: () => [] },
  answerCopyText: { type: String, default: '' },
  model: { type: String, default: '' },
  duration: { type: String, default: '' },
})

const numberedCopyText = computed(() => formatNumberedAnswers(props.answerItems, props.answerCopyText))
const numberedAnswersCopied = ref(false)
const copied = ref(false)
const answersCopied = ref(false)
const copying = ref(false)
const copyError = ref('')
let feedbackTimer
let copyVersion = 0

function resetCopyFeedback() {
  copyVersion++
  clearTimeout(feedbackTimer)
  numberedAnswersCopied.value = false
  copied.value = false
  answersCopied.value = false
  copying.value = false
  copyError.value = ''
}
watch(() => [props.content, props.answerCopyText, numberedCopyText.value], resetCopyFeedback)
onBeforeUnmount(resetCopyFeedback)

async function performCopy(text, mode) {
  if (!text || copying.value) return
  const version = ++copyVersion
  copying.value = true
  copyError.value = ''
  const success = await copyText(text)
  if (version !== copyVersion) return
  copying.value = false
  copied.value = success && mode === 'full'
  answersCopied.value = success && mode === 'answers'
  numberedAnswersCopied.value = success && mode === 'numbered'
  if (!success) copyError.value = '复制失败，请手动选择文本复制'
  clearTimeout(feedbackTimer)
  feedbackTimer = setTimeout(resetCopyFeedback, 2500)
}
function handleCopy() { return performCopy(props.content, 'full') }
function handleCopyAnswers() { return performCopy(props.answerCopyText, 'answers') }
function handleCopyNumberedAnswers() { return performCopy(numberedCopyText.value, 'numbered') }
</script>

<style scoped>
.copy-error { color: var(--color-error); font-size: var(--text-xs); }
.action-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  flex-wrap: wrap;
  padding: var(--sp-2) 0;
  margin-top: var(--sp-3);
  border-top: 1px solid var(--border-subtle);
}
.action-left {
  display: flex;
  align-items: center;
  gap: var(--sp-1);
  flex-wrap: wrap;
}
.action-btn {
  display: flex;
  align-items: center;
  gap: var(--sp-1);
  padding: var(--sp-1) var(--sp-2);
  border: none;
  background: transparent;
  border-radius: var(--radius-sm);
  color: var(--text-muted);
  font-size: var(--text-xs);
  font-weight: var(--weight-medium);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}
.action-btn:hover:not(:disabled) {
  background: var(--surface-card);
  color: var(--text-secondary);
}
.action-btn:disabled {
  color: var(--text-muted);
  cursor: not-allowed;
  opacity: 0.5;
}
.action-right {
  display: flex;
  align-items: center;
  gap: var(--sp-1-5);
}
.meta-text {
  font-size: var(--text-xs);
  color: var(--text-muted);
  font-family: var(--font-mono);
  font-weight: var(--weight-medium);
}
.meta-dot {
  color: var(--text-muted);
  opacity: 0.4;
  font-size: 10px;
}
</style>
