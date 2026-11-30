<template>
  <section class="saved-api-view" aria-label="已保存 API 列表">
    <div class="saved-api-header">
      <div class="saved-api-title">
        <span class="title-text">已保存 API</span>
        <span class="title-count">{{ formalProfileCount }} / 20</span>
      </div>
      <button
        type="button"
        class="btn-add-supplier"
        :disabled="loading || formalProfileCount >= 20"
        @click="emit('new')"
      >+ 添加供应商</button>
    </div>

    <div v-if="profiles.length > 0" class="saved-api-list" role="list">
      <div
        v-for="profile in profiles"
        :key="profile.id"
        role="listitem"
        class="api-row-card"
      >
        <div class="api-row-left">
          <span class="vendor-avatar" :style="{ background: metaOf(profile).color }">{{ metaOf(profile).shortCode }}</span>
          <div class="api-row-info">
            <div class="api-row-top">
              <strong class="api-row-name">{{ profile.name }}</strong>
              <span class="api-provider-tag">{{ metaOf(profile).label }}</span>
              <span v-if="profile.id === primaryId || profile.active" class="role-badge primary">主模型</span>
              <span v-if="profile.id === secondaryId" class="role-badge secondary">辅模型</span>
              <span v-if="profile.id === fallbackId" class="role-badge fallback">备用</span>
            </div>
            <div class="api-row-meta">
              <span class="api-host">{{ profile.addressLabel || '未设地址' }}</span>
              <span class="meta-dot">·</span>
              <span>{{ modelListOf(profile).length }} 个模型</span>
              <span class="meta-dot">·</span>
              <span :class="profile.apiKeySet ? 'key-ok' : 'key-none'">{{ profile.apiKeySet ? 'Key 已填' : '无 Key' }}</span>
            </div>
            <div v-if="modelListOf(profile).length > 0" class="api-model-preview">
              <span v-for="m in modelListOf(profile).slice(0, 3)" :key="m" class="model-mini-chip">{{ m }}</span>
              <span v-if="modelListOf(profile).length > 3" class="model-mini-more">+{{ modelListOf(profile).length - 3 }}</span>
            </div>
          </div>
        </div>

        <div class="api-row-actions">
          <button type="button" class="btn-row" :disabled="loading" @click="emit('edit', profile.id)">编辑</button>
          <button
            v-if="canDelete(profile)"
            type="button"
            class="btn-row danger"
            :disabled="loading"
            @click="emit('request-delete', profile.id)"
          >删除</button>
        </div>
      </div>
    </div>

    <div v-else class="empty-api-card">
      <p>还没有保存任何 API 接口。点击右上角「+ 添加供应商」选择厂商并导入模型。</p>
    </div>

    <p v-if="formalProfileCount >= 20" class="bar-warning" role="status">已达到 20 条 API 接口上限</p>

    <div v-if="pendingDeleteProfile" class="delete-confirmation" role="alert">
      <p>确认删除 API「{{ pendingDeleteProfile.name }}」？此操作不会调用模型接口，若正被辅/备槽位引用将自动清空。</p>
      <div class="delete-confirmation-actions">
        <button type="button" class="btn-danger" @click="emit('confirm-delete')">确认删除</button>
        <button type="button" class="btn-secondary" @click="emit('cancel-delete')">取消</button>
      </div>
    </div>

    <div class="next-step-tip">
      <span>添加好需要的供应商与模型后，前往「模式编排」分配主模型、辅模型和备用兜底。</span>
      <button type="button" class="btn-goto-orchestrate" @click="emit('go-orchestrate')">前往模式编排 →</button>
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { providerMeta } from '../utils/api-providers'

const props = defineProps({
  profiles: { type: Array, default: () => [] },
  selectedId: { type: String, default: '' },
  activeId: { type: String, default: '' },
  primaryId: { type: String, default: '' },
  secondaryId: { type: String, default: '' },
  fallbackId: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  loaded: { type: Boolean, default: false },
  pendingDeleteId: { type: String, default: '' },
})

const emit = defineEmits([
  'edit', 'new', 'request-delete', 'cancel-delete', 'confirm-delete', 'go-orchestrate',
])

const formalProfileCount = computed(() => props.profiles.filter(profile => profile.id !== 'legacy-current').length)
const pendingDeleteProfile = computed(() => props.profiles.find(item => item.id === props.pendingDeleteId) || null)

function metaOf(profile) {
  return providerMeta(profile)
}

function modelListOf(profile) {
  if (Array.isArray(profile.models) && profile.models.length > 0) return profile.models
  return profile.model ? [profile.model] : []
}

function canDelete(profile) {
  if (props.loading || !props.loaded) return false
  if (profile.id === 'legacy-current') return false
  if (profile.id === props.activeId || profile.active) return false
  return true
}
</script>

<style scoped>
.saved-api-view {
  display: grid;
  gap: var(--sp-3);
}

.saved-api-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  flex-wrap: wrap;
}

.saved-api-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.title-text {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.title-count {
  font-size: 11px;
  font-weight: 600;
  padding: 1px 7px;
  border-radius: var(--radius-full);
  background: var(--surface-card);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
}

.btn-add-supplier {
  min-height: 34px;
  padding: 0 14px;
  border: none;
  border-radius: var(--radius-md);
  background: var(--accent);
  color: var(--text-inverse);
  font-size: var(--text-xs);
  font-weight: 700;
  cursor: pointer;
  transition: all var(--duration-fast) ease;
}

.btn-add-supplier:hover:not(:disabled) {
  background: var(--accent-hover);
  transform: translateY(-1px);
}

.btn-add-supplier:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.saved-api-list {
  display: grid;
  gap: 10px;
}

.api-row-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  padding: 12px 14px;
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-subtle);
  background: var(--surface-card);
  min-width: 0;
}

.api-row-left {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  flex: 1;
}

.vendor-avatar {
  flex-shrink: 0;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  margin-top: 1px;
}

.api-row-info {
  min-width: 0;
  flex: 1;
  display: grid;
  gap: 4px;
}

.api-row-top {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.api-row-name {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.api-provider-tag {
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: var(--radius-full);
  background: var(--surface-elevated);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
}

.role-badge {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 4px;
}

.role-badge.primary { background: var(--accent); color: var(--text-inverse); }
.role-badge.secondary { background: rgba(14, 165, 233, 0.16); color: #0284c7; }
.role-badge.fallback { background: var(--warning-bg); color: var(--color-warning); }

.api-row-meta {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  color: var(--text-muted);
  flex-wrap: wrap;
}

.meta-dot { opacity: 0.6; }
.key-ok { color: var(--color-success); }
.key-none { color: var(--text-muted); }

.api-model-preview {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  margin-top: 2px;
}

.model-mini-chip {
  font-family: var(--font-mono);
  font-size: 10px;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--surface-elevated);
  border: 1px solid var(--border-subtle);
  color: var(--text-secondary);
}

.model-mini-more {
  font-size: 10px;
  color: var(--text-muted);
}

.api-row-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.btn-row {
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-elevated);
  color: var(--text-primary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.btn-row:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-row.danger:hover:not(:disabled) {
  border-color: var(--error-border);
  background: var(--error-bg);
  color: var(--color-error);
}

.empty-api-card {
  padding: var(--sp-5);
  border-radius: var(--radius-lg);
  border: 1px dashed var(--border-default);
  text-align: center;
  font-size: var(--text-xs);
  color: var(--text-muted);
}

.bar-warning {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-warning);
}

.delete-confirmation {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  flex-wrap: wrap;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  border: 1px solid var(--error-border);
  background: var(--error-bg);
}

.delete-confirmation p {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-error);
}

.delete-confirmation-actions {
  display: flex;
  gap: var(--sp-2);
}

.btn-danger {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--error-border);
  border-radius: var(--radius-sm);
  background: var(--color-error);
  color: #fff;
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.btn-secondary {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-elevated);
  color: var(--text-primary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.next-step-tip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  flex-wrap: wrap;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
  border: 1px solid var(--border-subtle);
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.btn-goto-orchestrate {
  flex-shrink: 0;
  border: 1px solid var(--accent);
  border-radius: var(--radius-sm);
  background: var(--accent-muted);
  color: var(--accent);
  font-size: var(--text-xs);
  font-weight: 700;
  padding: 5px 10px;
  cursor: pointer;
}

.btn-goto-orchestrate:hover {
  background: var(--accent);
  color: var(--text-inverse);
}
</style>
