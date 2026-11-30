<template>
  <section class="vendor-picker" aria-label="选择 API 供应商">
    <div class="picker-topbar">
      <button type="button" class="back-btn" @click="emit('back')">‹ 返回</button>
      <div class="picker-title-group">
        <h3>添加供应商</h3>
        <span>点选一个厂商预设或自定义配置，不会自动联网</span>
      </div>
    </div>

    <div class="picker-search-wrap">
      <input
        v-model="query"
        type="text"
        class="picker-search"
        placeholder="搜索名称或网址，例如 deepseek、kimi、openrouter、ccr"
      />
    </div>

    <div class="picker-layout">
      <aside class="picker-categories" role="tablist" aria-label="供应商分类">
        <button
          v-for="cat in categoriesWithCount"
          :key="cat.id"
          type="button"
          role="tab"
          class="cat-item"
          :class="{ active: activeCategory === cat.id }"
          :aria-selected="activeCategory === cat.id"
          @click="activeCategory = cat.id"
        >
          <span>{{ cat.label }}</span>
          <span class="cat-count">{{ cat.count }}</span>
        </button>
      </aside>

      <div class="picker-content">
        <div v-if="customVendors.length > 0" class="vendor-section">
          <div class="vendor-section-title" v-if="activeCategory !== 'custom'">快速自定义</div>
          <div class="vendor-cards">
            <button
              v-for="vendor in customVendors"
              :key="vendor.id"
              type="button"
              class="vendor-card custom-card"
              @click="emit('select', { ...vendor })"
            >
              <span class="vendor-avatar" :style="{ background: vendor.color }">{{ vendor.shortCode }}</span>
              <span class="vendor-info">
                <strong class="vendor-title">{{ vendor.label }}</strong>
                <small class="vendor-domain">{{ vendor.domain }}</small>
              </span>
            </button>
          </div>
        </div>

        <div v-for="section in groupedSections" :key="section.id" class="vendor-section">
          <div class="vendor-section-title">{{ section.label }}</div>
          <div class="vendor-cards">
            <button
              v-for="vendor in section.items"
              :key="vendor.id"
              type="button"
              class="vendor-card"
              @click="emit('select', { ...vendor })"
            >
              <span class="vendor-avatar" :style="{ background: vendor.color }">{{ vendor.shortCode }}</span>
              <span class="vendor-info">
                <span class="vendor-title-row">
                  <strong class="vendor-title">{{ vendor.label }}</strong>
                  <span class="vendor-pill">{{ vendor.badge }}</span>
                </span>
                <small class="vendor-domain">{{ vendor.domain }}</small>
              </span>
            </button>
          </div>
        </div>

        <p v-if="customVendors.length === 0 && groupedSections.length === 0" class="picker-empty">
          未找到匹配的供应商，可清空搜索词或选择「自定义配置」。
        </p>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, ref } from 'vue'
import { API_PROVIDERS, API_PROVIDER_CATEGORIES } from '../utils/api-providers'

const emit = defineEmits(['back', 'select'])

const query = ref('')
const activeCategory = ref('all')

function matchesQuery(vendor, q) {
  if (!q) return true
  const hay = `${vendor.label} ${vendor.domain} ${vendor.id} ${vendor.badge}`.toLowerCase()
  return hay.includes(q)
}

const filteredAll = computed(() => {
  const q = query.value.trim().toLowerCase()
  return API_PROVIDERS.filter(item => matchesQuery(item, q))
})

const categoriesWithCount = computed(() => API_PROVIDER_CATEGORIES.map(cat => ({
  ...cat,
  count: cat.id === 'all'
    ? filteredAll.value.length
    : filteredAll.value.filter(item => item.category === cat.id).length,
})))

const visibleVendors = computed(() => {
  if (activeCategory.value === 'all') return filteredAll.value
  return filteredAll.value.filter(item => item.category === activeCategory.value)
})

const customVendors = computed(() => visibleVendors.value.filter(item => item.category === 'custom'))

const groupedSections = computed(() => {
  const order = [
    { id: 'model', label: '模型厂商' },
    { id: 'aggregator', label: '第三方平台' },
    { id: 'local', label: '本地服务' },
  ]
  return order
    .map(sec => ({ ...sec, items: visibleVendors.value.filter(item => item.category === sec.id) }))
    .filter(sec => sec.items.length > 0)
})
</script>

<style scoped>
.vendor-picker {
  display: grid;
  gap: var(--sp-3);
  min-width: 0;
}

.picker-topbar {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
}

.back-btn {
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

.back-btn:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.picker-title-group {
  display: flex;
  align-items: baseline;
  gap: 8px;
  flex-wrap: wrap;
}

.picker-title-group h3 {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--text-primary);
}

.picker-title-group span {
  font-size: 11px;
  color: var(--text-muted);
}

.picker-search-wrap {
  min-width: 0;
}

.picker-search {
  width: 100%;
  min-height: 36px;
  padding: 6px 12px;
  border: 1px solid var(--border-default);
  border-radius: var(--radius-md);
  background: var(--surface-input);
  color: var(--text-primary);
  font-size: var(--text-sm);
  box-sizing: border-box;
}

.picker-search:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 2px var(--accent-muted);
}

.picker-layout {
  display: grid;
  grid-template-columns: 112px minmax(0, 1fr);
  gap: var(--sp-3);
  align-items: start;
}

@media (max-width: 520px) {
  .picker-layout {
    grid-template-columns: 1fr;
  }
  .picker-categories {
    display: flex;
    flex-wrap: wrap;
  }
}

.picker-categories {
  display: grid;
  gap: 4px;
}

.cat-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 7px 10px;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--text-secondary);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
  text-align: left;
}

.cat-item:hover {
  background: var(--surface-card);
  color: var(--text-primary);
}

.cat-item.active {
  background: var(--accent-muted);
  color: var(--accent);
}

.cat-count {
  font-size: 11px;
  opacity: 0.75;
}

.picker-content {
  display: grid;
  gap: var(--sp-3);
  min-width: 0;
}

.vendor-section {
  display: grid;
  gap: 8px;
}

.vendor-section-title {
  font-size: 11px;
  font-weight: 700;
  color: var(--text-muted);
}

.vendor-cards {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

@media (max-width: 500px) {
  .vendor-cards {
    grid-template-columns: 1fr;
  }
}

.vendor-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-card);
  text-align: left;
  cursor: pointer;
  transition: all var(--duration-fast) ease;
  min-width: 0;
}

.vendor-card:hover {
  border-color: var(--accent);
  background: var(--accent-muted);
  transform: translateY(-1px);
}

.custom-card {
  border-style: dashed;
}

.vendor-avatar {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  color: #fff;
  font-size: 11px;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  letter-spacing: -0.02em;
}

.vendor-info {
  min-width: 0;
  flex: 1;
  display: grid;
  gap: 2px;
}

.vendor-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.vendor-title {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.vendor-pill {
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 600;
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--surface-elevated);
  color: var(--text-muted);
}

.vendor-domain {
  font-size: 11px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-empty {
  margin: 0;
  padding: var(--sp-4);
  text-align: center;
  font-size: var(--text-xs);
  color: var(--text-muted);
}
</style>
