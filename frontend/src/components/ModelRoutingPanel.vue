<template>
  <section class="routing-panel" aria-label="模型模式编排">
    <div v-if="profiles.length === 0" class="routing-guide-banner">
      <div class="routing-guide-copy">
        <strong>尚未创建任何 API 接口</strong>
        <p>请先前往「创建 API」添加至少 1 个厂商接口并导入模型，再回来编排主/辅/备模型。</p>
      </div>
      <button type="button" class="btn-secondary routing-guide-btn" @click="emit('create-new-api')">
        前往创建 API
      </button>
    </div>

    <section class="routing-card">
      <div class="routing-card-header">
        <div>
          <h3>两路模型（主路 + 辅路）+ 备用兜底</h3>
          <p>每个槽位按「API 接口 → 具体模型」两级选择；同一个多模型接口（如 OpenRouter / CCR）可直接为不同通道分配不同模型。</p>
        </div>
        <button type="button" class="btn-link" @click="emit('create-new-api')">+ 新增 API</button>
      </div>

      <div class="lane-grid">
        <!-- 主模型 -->
        <div class="lane-item lane-primary">
          <div class="lane-label">
            <span>主模型</span>
            <span class="lane-tag primary">主路 · Lane 1</span>
          </div>
          <div class="lane-pair">
            <select
              id="routing-primary-profile"
              class="routing-select"
              aria-label="主模型 API 接口"
              :value="primaryId"
              :disabled="loading || !profiles.length"
              @change="emit('select-primary-profile', $event.target.value)"
            >
              <option v-for="profile in profiles" :key="profile.id" :value="profile.id">
                {{ formatApiOption(profile) }}
              </option>
            </select>
            <div class="model-combo">
              <select
                v-if="primaryModelList.length > 0"
                id="routing-primary-model"
                class="routing-select"
                aria-label="主模型名称"
                :value="primaryModelInList ? primaryModel : '__custom__'"
                @change="onModelSelectChange($event.target.value, 'primary')"
              >
                <option v-for="m in primaryModelList" :key="m" :value="m">{{ m }}</option>
                <option value="__custom__">手动输入模型…</option>
              </select>
              <input
                v-if="primaryModelList.length === 0 || !primaryModelInList"
                class="routing-input mono"
                type="text"
                :value="primaryModel"
                placeholder="输入主模型 ID"
                @input="emit('update:primaryModel', $event.target.value)"
              />
            </div>
          </div>
          <p class="lane-meta">{{ laneMetaText(primaryProfile, primaryModel, '未选择主模型') }}</p>
        </div>

        <!-- 辅模型 -->
        <div class="lane-item lane-secondary">
          <div class="lane-label">
            <span>辅模型</span>
            <span class="lane-tag secondary">辅路 · Lane 2</span>
          </div>
          <div class="lane-pair">
            <select
              id="routing-secondary-profile"
              class="routing-select"
              aria-label="辅模型 API 接口"
              :value="secondaryId"
              :disabled="loading"
              @change="emit('select-secondary-profile', $event.target.value)"
            >
              <option value="">不启用辅模型</option>
              <option v-for="profile in formalProfiles" :key="profile.id" :value="profile.id">
                {{ formatApiOption(profile) }}
              </option>
            </select>
            <div v-if="secondaryId" class="model-combo">
              <select
                v-if="secondaryModelList.length > 0"
                id="routing-secondary-model"
                class="routing-select"
                aria-label="辅模型名称"
                :value="secondaryModelInList ? secondaryModel : '__custom__'"
                @change="onModelSelectChange($event.target.value, 'secondary')"
              >
                <option v-for="m in secondaryModelList" :key="m" :value="m">{{ m }}</option>
                <option value="__custom__">手动输入模型…</option>
              </select>
              <input
                v-if="secondaryModelList.length === 0 || !secondaryModelInList"
                class="routing-input mono"
                type="text"
                :value="secondaryModel"
                placeholder="输入辅模型 ID"
                @input="emit('update:secondaryModel', $event.target.value)"
              />
            </div>
          </div>
          <p class="lane-meta" :class="{ warn: secondaryDuplicatesPrimary, ok: secondarySameApiDifferentModel }">
            <template v-if="secondaryDuplicatesPrimary">与主模型（同一接口+同一模型）重复，运行时会自动去重</template>
            <template v-else-if="secondarySameApiDifferentModel">同接口多模型并行：使用 {{ secondaryModel }} 与主模型独立竞速/对冲</template>
            <template v-else>{{ laneMetaText(secondaryProfile, secondaryModel, '用于双路竞速、智能对冲及一级回退') }}</template>
          </p>
        </div>

        <!-- 备用模型 -->
        <div class="lane-item lane-fallback">
          <div class="lane-label">
            <span>备用模型</span>
            <span class="lane-tag fallback">兜底 · Fallback</span>
          </div>
          <div class="lane-pair">
            <select
              id="routing-fallback-profile"
              class="routing-select"
              aria-label="备用模型 API 接口"
              :value="fallbackId"
              :disabled="loading"
              @change="emit('select-fallback-profile', $event.target.value)"
            >
              <option value="">不启用备用模型</option>
              <option v-for="profile in formalProfiles" :key="profile.id" :value="profile.id">
                {{ formatApiOption(profile) }}
              </option>
            </select>
            <div v-if="fallbackId" class="model-combo">
              <select
                v-if="fallbackModelList.length > 0"
                id="routing-fallback-model"
                class="routing-select"
                aria-label="备用模型名称"
                :value="fallbackModelInList ? fallbackModel : '__custom__'"
                @change="onModelSelectChange($event.target.value, 'fallback')"
              >
                <option v-for="m in fallbackModelList" :key="m" :value="m">{{ m }}</option>
                <option value="__custom__">手动输入模型…</option>
              </select>
              <input
                v-if="fallbackModelList.length === 0 || !fallbackModelInList"
                class="routing-input mono"
                type="text"
                :value="fallbackModel"
                placeholder="输入备用模型 ID"
                @input="emit('update:fallbackModel', $event.target.value)"
              />
            </div>
          </div>
          <p class="lane-meta" :class="{ warn: fallbackDuplicatesEarlier }">
            {{ fallbackDuplicatesEarlier ? '与主/辅模型（同一接口+同一模型）重复，运行时会自动去重' : laneMetaText(fallbackProfile, fallbackModel, '遇到 429 / 401 / 403 / 5xx / 超时 / 空响应时自动接管') }}
          </p>
        </div>
      </div>

      <div class="pipeline-preview" aria-label="生效链路预览">
        <span class="pipeline-label">生效链路</span>
        <span class="pipeline-flow">{{ pipelineSummary }}</span>
      </div>
    </section>

    <section class="routing-card">
      <div class="routing-card-header">
        <div>
          <h3>四种模式控制</h3>
          <p>按快捷键可在四种模式间随时轮换并立即生效；下方也可直接点选后保存。</p>
        </div>
      </div>

      <div class="mode-grid" role="radiogroup" aria-label="模型编排模式">
        <button
          v-for="mode in modeOptions"
          :key="mode.id"
          type="button"
          role="radio"
          class="mode-card"
          :class="{ active: strategy === mode.id }"
          :aria-checked="strategy === mode.id"
          @click="emit('update:strategy', mode.id)"
        >
          <div class="mode-card-top">
            <span class="mode-name">{{ mode.label }}</span>
            <span class="mode-badge">{{ mode.badge }}</span>
          </div>
          <p class="mode-desc">{{ mode.description }}</p>
        </button>
      </div>

      <div v-if="strategy !== 'single'" class="timing-row">
        <div v-if="strategy === 'hedged'" class="timing-field">
          <label for="routing-hedge-delay">对冲触发延迟（秒）</label>
          <input
            id="routing-hedge-delay"
            type="number"
            min="0.5"
            max="30"
            step="0.5"
            :value="hedgeDelaySec"
            @input="onHedgeDelayInput($event.target.value)"
          />
          <span class="timing-hint">主路超过该时间未吐正文时并行拉起辅路（0.5~30s）</span>
        </div>

        <div class="timing-field">
          <label for="routing-first-token-timeout">首字超时切换（秒）</label>
          <input
            id="routing-first-token-timeout"
            type="number"
            min="3"
            max="120"
            step="1"
            :value="firstTokenTimeoutSec"
            @input="onFirstTokenTimeoutInput($event.target.value)"
          />
          <span class="timing-hint">存在兜底通道时，超时未出正文自动切换下一路（3~120s）</span>
        </div>
      </div>
    </section>

    <section class="routing-card shortcut-card">
      <div class="shortcut-row">
        <div class="shortcut-copy">
          <strong>快捷键轮换四种模式</strong>
          <p>
            当前快捷键：<kbd>{{ cycleShortcut }}</kbd>
            · 仅主模型 → 主备回退 → 智能对冲 → 双路竞速
          </p>
        </div>
        <div class="shortcut-actions">
          <button type="button" class="btn-secondary" @click="emit('cycle-mode')">立即轮换</button>
          <button type="button" class="btn-secondary" @click="emit('open-shortcuts')">修改快捷键</button>
          <button
            type="button"
            class="btn-primary-inline"
            :disabled="saving || loading"
            @click="emit('save-orchestration')"
          >{{ saving ? '保存中…' : '保存模式编排' }}</button>
        </div>
      </div>
    </section>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { providerBadgeLabel } from '../utils/api-providers'

const props = defineProps({
  profiles: { type: Array, default: () => [] },
  primaryId: { type: String, default: '' },
  primaryModel: { type: String, default: '' },
  secondaryId: { type: String, default: '' },
  secondaryModel: { type: String, default: '' },
  fallbackId: { type: String, default: '' },
  fallbackModel: { type: String, default: '' },
  strategy: { type: String, default: 'single' },
  hedgeDelayMs: { type: Number, default: 3000 },
  firstTokenTimeoutMs: { type: Number, default: 15000 },
  modeOptions: { type: Array, default: () => [] },
  cycleShortcut: { type: String, default: 'Ctrl+Shift+M' },
  loading: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
})

const emit = defineEmits([
  'select-primary-profile',
  'select-secondary-profile',
  'select-fallback-profile',
  'update:primaryModel',
  'update:secondaryModel',
  'update:fallbackModel',
  'update:strategy',
  'update:hedgeDelayMs',
  'update:firstTokenTimeoutMs',
  'create-new-api',
  'cycle-mode',
  'open-shortcuts',
  'save-orchestration',
])

const formalProfiles = computed(() => props.profiles.filter(item => item.id !== 'legacy-current'))
const primaryProfile = computed(() => props.profiles.find(item => item.id === props.primaryId) || null)
const secondaryProfile = computed(() => formalProfiles.value.find(item => item.id === props.secondaryId) || null)
const fallbackProfile = computed(() => formalProfiles.value.find(item => item.id === props.fallbackId) || null)

function modelsOf(profile) {
  if (!profile) return []
  const list = Array.isArray(profile.models) ? [...profile.models] : []
  if (profile.model && !list.includes(profile.model)) list.unshift(profile.model)
  return list
}

const primaryModelList = computed(() => modelsOf(primaryProfile.value))
const secondaryModelList = computed(() => modelsOf(secondaryProfile.value))
const fallbackModelList = computed(() => modelsOf(fallbackProfile.value))

const primaryModelInList = computed(() => !props.primaryModel || primaryModelList.value.includes(props.primaryModel))
const secondaryModelInList = computed(() => !props.secondaryModel || secondaryModelList.value.includes(props.secondaryModel))
const fallbackModelInList = computed(() => !props.fallbackModel || fallbackModelList.value.includes(props.fallbackModel))

function normKey(id, model) {
  return `${String(id || '').trim()}::${String(model || '').trim().toLowerCase()}`
}

const effectivePrimaryModel = computed(() => props.primaryModel || primaryModelList.value[0] || '')
const effectiveSecondaryModel = computed(() => props.secondaryModel || secondaryModelList.value[0] || '')
const effectiveFallbackModel = computed(() => props.fallbackModel || fallbackModelList.value[0] || '')

const secondaryDuplicatesPrimary = computed(() => Boolean(
  props.secondaryId &&
  normKey(props.secondaryId, effectiveSecondaryModel.value) === normKey(props.primaryId, effectivePrimaryModel.value)
))

const secondarySameApiDifferentModel = computed(() => Boolean(
  props.secondaryId &&
  props.secondaryId === props.primaryId &&
  !secondaryDuplicatesPrimary.value &&
  effectiveSecondaryModel.value
))

const fallbackDuplicatesEarlier = computed(() => {
  if (!props.fallbackId) return false
  const fbKey = normKey(props.fallbackId, effectiveFallbackModel.value)
  if (fbKey === normKey(props.primaryId, effectivePrimaryModel.value)) return true
  if (props.secondaryId && fbKey === normKey(props.secondaryId, effectiveSecondaryModel.value)) return true
  return false
})

const hedgeDelaySec = computed(() => Number(((props.hedgeDelayMs || 3000) / 1000).toFixed(1)))
const firstTokenTimeoutSec = computed(() => Math.round((props.firstTokenTimeoutMs || 15000) / 1000))

function formatApiOption(profile) {
  const vendor = providerBadgeLabel(profile)
  const count = modelsOf(profile).length
  return `${profile.name}（${vendor} · ${count} 模型）`
}

function laneMetaText(profile, model, emptyText) {
  if (!profile) return emptyText
  const vendor = providerBadgeLabel(profile)
  const chosen = model || profile.model || '未指定模型'
  return `${vendor} · ${profile.addressLabel || '未设地址'} · 当前模型：${chosen}`
}

function shortLaneName(profile, model, emptyLabel) {
  if (!profile) return emptyLabel
  const m = model || profile.model
  return m ? `${profile.name} / ${m}` : profile.name
}

const pipelineSummary = computed(() => {
  const p = shortLaneName(primaryProfile.value, effectivePrimaryModel.value, '当前主模型')
  const s = !secondaryDuplicatesPrimary.value && secondaryProfile.value ? shortLaneName(secondaryProfile.value, effectiveSecondaryModel.value, '') : ''
  const f = !fallbackDuplicatesEarlier.value && fallbackProfile.value ? shortLaneName(fallbackProfile.value, effectiveFallbackModel.value, '') : ''

  if (props.strategy === 'single') return `${p}（单路直出）`
  if (props.strategy === 'fallback') return [p, s, f].filter(Boolean).join(' → 回退 ') || p
  if (props.strategy === 'hedged') {
    const head = s ? `${p} ⏱(${hedgeDelaySec.value}s对冲) ${s}` : p
    return f ? `${head} → 兜底 ${f}` : head
  }
  const head = s ? `${p} ⚡(双路竞速) ${s}` : p
  return f ? `${head} → 兜底 ${f}` : head
})

function onModelSelectChange(val, lane) {
  const next = val === '__custom__' ? '' : val
  if (lane === 'primary') emit('update:primaryModel', next)
  else if (lane === 'secondary') emit('update:secondaryModel', next)
  else emit('update:fallbackModel', next)
}

function onHedgeDelayInput(raw) {
  const sec = Number(raw)
  if (!Number.isFinite(sec)) return
  emit('update:hedgeDelayMs', Math.min(30000, Math.max(500, Math.round(sec * 1000))))
}

function onFirstTokenTimeoutInput(raw) {
  const sec = Number(raw)
  if (!Number.isFinite(sec)) return
  emit('update:firstTokenTimeoutMs', Math.min(120000, Math.max(3000, Math.round(sec * 1000))))
}
</script>

<style scoped>
.routing-panel {
  display: grid;
  gap: var(--sp-4);
}

.routing-guide-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  padding: var(--sp-3) var(--sp-4);
  border: 1px solid var(--warning-border);
  border-radius: var(--radius-lg);
  background: var(--warning-bg);
}

.routing-guide-copy strong {
  display: block;
  font-size: var(--text-sm);
  color: var(--text-primary);
}

.routing-guide-copy p {
  margin: 4px 0 0;
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.routing-card {
  display: grid;
  gap: var(--sp-3);
  padding: var(--sp-4);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-lg);
  background: var(--surface-card);
}

.routing-card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--sp-3);
}

.routing-card-header h3 {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.routing-card-header p {
  margin: 4px 0 0;
  font-size: var(--text-xs);
  color: var(--text-muted);
  line-height: 1.5;
}

.btn-link {
  flex-shrink: 0;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-elevated);
  color: var(--accent);
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 5px 10px;
  cursor: pointer;
}

.btn-link:hover { background: var(--accent-muted); }

.lane-grid {
  display: grid;
  gap: var(--sp-3);
}

.lane-item {
  display: grid;
  gap: 8px;
  padding: var(--sp-3);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
}

.lane-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.lane-tag {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
}

.lane-tag.primary { background: var(--accent-muted); color: var(--accent); }
.lane-tag.secondary { background: rgba(14, 165, 233, 0.14); color: #0284c7; }
.lane-tag.fallback { background: var(--warning-bg); color: var(--color-warning); }

.lane-pair {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
  gap: 8px;
}

@media (max-width: 520px) {
  .lane-pair { grid-template-columns: 1fr; }
}

.model-combo {
  display: grid;
  gap: 6px;
  min-width: 0;
}

.routing-select,
.routing-input {
  width: 100%;
  min-height: 36px;
  padding: 6px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-xs);
  box-sizing: border-box;
}

.routing-input.mono {
  font-family: var(--font-mono);
}

.lane-meta {
  margin: 0;
  font-size: 11px;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}

.lane-meta.warn { color: var(--color-warning); }
.lane-meta.ok { color: var(--color-success); }

.pipeline-preview {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  flex-wrap: wrap;
  padding: 8px 12px;
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  border: 1px dashed var(--border-default);
  font-size: var(--text-xs);
}

.pipeline-label {
  font-weight: 700;
  color: var(--accent);
  flex-shrink: 0;
}

.pipeline-flow {
  color: var(--text-secondary);
  overflow-wrap: anywhere;
}

.mode-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--sp-2);
}

@media (max-width: 520px) {
  .mode-grid { grid-template-columns: 1fr; }
}

.mode-card {
  text-align: left;
  padding: var(--sp-3);
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-elevated);
  cursor: pointer;
  display: grid;
  gap: 6px;
  transition: all var(--duration-fast) ease;
}

.mode-card:hover { border-color: var(--accent); }

.mode-card.active {
  border-color: var(--accent);
  background: var(--accent-muted);
  box-shadow: 0 0 0 1px var(--accent);
}

.mode-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-2);
}

.mode-name {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.mode-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 7px;
  border-radius: var(--radius-full);
  background: var(--surface-card);
  color: var(--text-secondary);
}

.mode-card.active .mode-badge {
  background: var(--accent);
  color: var(--text-inverse);
}

.mode-desc {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--text-secondary);
  line-height: 1.5;
}

.timing-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: var(--sp-3);
  padding-top: var(--sp-2);
  border-top: 1px solid var(--border-subtle);
}

.timing-field {
  display: grid;
  gap: 4px;
}

.timing-field label {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--text-primary);
}

.timing-field input {
  min-height: 34px;
  padding: 4px 10px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-sm);
}

.timing-hint {
  font-size: 11px;
  color: var(--text-muted);
}

.shortcut-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
  flex-wrap: wrap;
}

.shortcut-copy strong {
  display: block;
  font-size: var(--text-sm);
  color: var(--text-primary);
}

.shortcut-copy p {
  margin: 4px 0 0;
  font-size: var(--text-xs);
  color: var(--text-secondary);
}

.shortcut-copy kbd {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 4px;
  border: 1px solid var(--border-default);
  background: var(--surface-elevated);
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--accent);
}

.shortcut-actions {
  display: flex;
  gap: var(--sp-2);
  flex-wrap: wrap;
}

.btn-secondary {
  min-height: 32px;
  padding: 0 12px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-elevated);
  color: var(--text-primary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.btn-secondary:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-primary-inline {
  min-height: 32px;
  padding: 0 14px;
  border: none;
  border-radius: var(--radius-sm);
  background: var(--accent);
  color: var(--text-inverse);
  font-size: var(--text-xs);
  font-weight: 700;
  cursor: pointer;
}

.btn-primary-inline:hover:not(:disabled) {
  background: var(--accent-hover);
}

.btn-primary-inline:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
