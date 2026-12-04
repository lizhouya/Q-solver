<template>
  <div
    class="history-item"
    :class="{ active: isActive }"
    @click="$emit('select')"
    @contextmenu.prevent.stop="requestDeleteRound"
  >
    <div class="history-header">
      <div class="history-labels">
        <span class="history-tag">{{ isWritable ? '后台当前' : '只读查看' }}</span>
        <span class="round-label">{{ roundLabel }}</span>
      </div>
      <div class="history-card-actions" @click.stop>
        <button
          v-if="deletable"
          v-show="roundDeletable"
          type="button"
          class="card-action-btn card-delete-btn"
          :aria-label="`删除 ${roundLabel} 记录`"
          title="删除此轮记录"
          @click="requestDeleteRound"
        >
          <Icon name="trash" :size="13" />
        </button>
      </div>
    </div>
    <div class="history-preview" :title="previewText">{{ previewText }}</div>
    <div v-if="confirmDeleteRound" class="history-confirm" @click.stop>
      <span>删除{{ roundLabel }}？</span>
      <div class="history-confirm-actions">
        <button type="button" class="confirm-danger" @click="confirmRemoveRound">删除</button>
        <button type="button" class="confirm-cancel" @click="confirmDeleteRound = false">取消</button>
      </div>
    </div>
    <div v-else class="history-time">{{ time }}</div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  summary: { type: String, default: '' },
  time: { type: String, default: '' },
  isActive: { type: Boolean, default: false },
  isFirst: { type: Boolean, default: false },
  isWritable: { type: Boolean, default: false },
  deletable: { type: Boolean, default: true },
  roundDeletable: { type: Boolean, default: true },
  roundLabel: { type: String, default: '第 1 轮' }
})

const previewText = computed(() => String(props.summary || '').trim() || '暂无内容')

const emit = defineEmits(['select', 'delete-round'])

const confirmDeleteRound = ref(false)

function requestDeleteRound() {
  if (!props.deletable || !props.roundDeletable) return
  confirmDeleteRound.value = true
}

function confirmRemoveRound() {
  confirmDeleteRound.value = false
  emit('delete-round')
}
</script>

<style scoped>
.history-item {
  background: transparent;
  border-radius: var(--radius-md);
  padding: var(--sp-3);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
  border: 1px solid var(--border-subtle);
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  flex-shrink: 0;
  overflow: hidden;
}
.history-item::before {
  content: '';
  position: absolute;
  left: 0; top: 50%;
  transform: translateY(-50%);
  width: 3px; height: 0;
  background: var(--accent);
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
  transition: height var(--duration-fast) ease;
}
.history-item:hover {
  background: var(--surface-card);
  border-color: var(--border-default);
  transform: translateX(2px);
}
.history-item:hover::before { height: 40%; }
.history-item.active {
  background: var(--accent-muted);
  border-color: var(--accent-border);
}
.history-item.active::before { height: 60%; }

.history-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 4px;
}
.history-tag {
  font-size: var(--text-xs);
  padding: 2px var(--sp-2);
  border-radius: var(--radius-sm);
  background: var(--surface-card-hover);
  color: var(--text-muted);
  font-weight: var(--weight-semibold);
  letter-spacing: 0.3px;
  white-space: nowrap;
}
.history-item.active .history-tag {
  background: var(--accent-muted);
  color: var(--accent);
}
.history-labels {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: var(--sp-1);
}
.round-label {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: var(--radius-sm);
  background: var(--accent-muted);
  color: var(--accent);
  font-weight: var(--weight-semibold);
  white-space: nowrap;
}
.history-card-actions {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}
.card-action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-card);
  color: var(--text-muted);
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}
.card-delete-btn:hover {
  background: var(--error-bg);
  border-color: var(--error-border);
  color: var(--color-error);
}
.card-action-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
.history-preview {
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--text-primary);
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
  overflow-wrap: anywhere;
}
.history-time {
  font-size: var(--text-xs);
  color: var(--text-muted);
  text-align: right;
  font-family: var(--font-mono);
  flex-shrink: 0;
}
.history-confirm {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 4px 6px;
  border-radius: var(--radius-sm);
  background: var(--error-bg);
  border: 1px solid var(--error-border);
  font-size: 11px;
  color: var(--color-error);
}
.history-confirm-actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}
.history-confirm button {
  padding: 2px 7px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border-default);
  background: var(--surface-popover);
  color: var(--text-primary);
  font-size: 11px;
  cursor: pointer;
}
.history-confirm button.confirm-danger {
  border-color: var(--color-error);
  background: var(--color-error);
  color: #fff;
}
</style>
