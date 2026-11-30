<template>
  <div v-if="round.images?.length" class="round-screenshots">
    <figure v-for="image in round.images" :key="image.index" class="round-shot">
      <button
        type="button"
        class="round-shot-toggle"
        :aria-expanded="isExpanded(image)"
        @click="toggleImage(image)"
      >
        {{ isExpanded(image) ? `隐藏截图（${image.index + 1}）` : `显示截图（${image.index + 1}）` }}
      </button>

      <div v-if="isExpanded(image)" class="round-shot-content">
        <div v-if="image.loading" class="round-shot-status" role="status">
          正在读取截图…
        </div>
        <button
          v-else-if="image.data"
          type="button"
          class="round-shot-image"
          :aria-label="`放大查看题目截图 ${image.index + 1}`"
          title="点击放大查看原图"
          @click="openPreview(image)"
        >
          <img
            :src="image.data"
            :alt="`题目截图 ${image.index + 1}`"
          />
        </button>
        <div v-else class="round-shot-status">准备读取截图…</div>
        <figcaption v-if="image.error">{{ image.error }}</figcaption>
      </div>
    </figure>
  </div>

  <Teleport to="body">
    <div
      v-if="previewImage"
      class="shot-lightbox"
      role="dialog"
      aria-modal="true"
      aria-label="截图放大预览"
      tabindex="-1"
      @click.self="closePreview"
      @keydown.esc.stop.prevent="closePreview"
      @keydown.left.stop.prevent="stepPreview(-1)"
      @keydown.right.stop.prevent="stepPreview(1)"
    >
      <div class="shot-lightbox-bar">
        <span class="shot-lightbox-title">
          截图 {{ previewPosition + 1 }} / {{ round.images.length }} · {{ Math.round(previewScale * 100) }}%
        </span>
        <div class="shot-lightbox-controls">
          <button v-if="round.images.length > 1" type="button" @click="stepPreview(-1)">上一张</button>
          <button v-if="round.images.length > 1" type="button" @click="stepPreview(1)">下一张</button>
          <button type="button" :disabled="previewScale <= 0.5" @click="adjustScale(-0.25)">缩小</button>
          <button type="button" @click="resetScale">100%</button>
          <button type="button" :disabled="previewScale >= 3" @click="adjustScale(0.25)">放大</button>
          <button type="button" class="shot-lightbox-close" aria-label="关闭大图预览" @click="closePreview">关闭</button>
        </div>
      </div>

      <div class="shot-lightbox-stage" @click.self="closePreview" @wheel.prevent="onWheelZoom">
        <div v-if="previewImage.loading" class="shot-lightbox-status" role="status">正在读取原图…</div>
        <div v-else-if="previewImage.error" class="shot-lightbox-status shot-lightbox-error">{{ previewImage.error }}</div>
        <img
          v-else-if="previewImage.data"
          :src="previewImage.data"
          :alt="`题目截图 ${previewImage.index + 1}`"
          class="shot-lightbox-img"
          :style="{ transform: `scale(${previewScale})` }"
        />
        <div v-else class="shot-lightbox-status">准备读取原图…</div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, watch } from 'vue'
import { computed, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  round: { type: Object, required: true },
  scopeKey: { type: String, required: true },
})
const emit = defineEmits(['load'])

const expandedImages = ref(new Set())
const previewIndex = ref(null)
const previewScale = ref(1)

const previewPosition = computed(() => {
  if (previewIndex.value === null) return -1
  return (props.round?.images || []).findIndex(img => img.index === previewIndex.value)
})

const previewImage = computed(() => {
  const pos = previewPosition.value
  return pos >= 0 ? props.round.images[pos] : null
})

watch(() => props.scopeKey, () => {
  expandedImages.value = new Set()
  closePreview()
})

function isExpanded(image) {
  return expandedImages.value.has(image.index)
}

function toggleImage(image) {
  if (isExpanded(image)) {
    collapseImage(image)
    return
  }

  const next = new Set(expandedImages.value)
  next.add(image.index)
  expandedImages.value = next

  if (!image.data && !image.loading) {
    emit('load', props.round, image)
  }
}

function collapseImage(image) {
  if (!isExpanded(image)) return
  const next = new Set(expandedImages.value)
  next.delete(image.index)
  expandedImages.value = next
}

function openPreview(image) {
  if (!image) return
  previewIndex.value = image.index
  previewScale.value = 1
  if (!image.data && !image.loading) {
    emit('load', props.round, image)
  }
}

function closePreview() {
  previewIndex.value = null
  previewScale.value = 1
}

function adjustScale(delta) {
  previewScale.value = Math.min(3, Math.max(0.5, Number((previewScale.value + delta).toFixed(2))))
}

function resetScale() {
  previewScale.value = 1
}

function onWheelZoom(event) {
  adjustScale(event.deltaY < 0 ? 0.2 : -0.2)
}

function stepPreview(delta) {
  const images = props.round?.images || []
  if (images.length <= 1 || previewPosition.value < 0) return
  const nextPos = (previewPosition.value + delta + images.length) % images.length
  openPreview(images[nextPos])
}

function handleGlobalKeydown(event) {
  if (previewIndex.value === null) return
  if (event.key === 'Escape') {
    event.preventDefault()
    closePreview()
  } else if (event.key === 'ArrowLeft') {
    event.preventDefault()
    stepPreview(-1)
  } else if (event.key === 'ArrowRight') {
    event.preventDefault()
    stepPreview(1)
  }
}

onMounted(() => { window.addEventListener('keydown', handleGlobalKeydown) })
onUnmounted(() => { window.removeEventListener('keydown', handleGlobalKeydown) })
</script>

<style scoped>
.round-screenshots {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  align-items: start;
  gap: var(--sp-3);
  margin-bottom: var(--sp-4);
}
.round-shot {
  min-width: 0;
  margin: 0;
  padding: var(--sp-2);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-md);
  background: var(--surface-card);
}
.round-shot-toggle {
  width: 100%;
  min-height: 2.35rem;
  padding: var(--sp-2) var(--sp-3);
  border: 1px dashed var(--border-default);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-secondary);
  font-size: var(--text-xs);
  cursor: pointer;
}
.round-shot-content {
  margin-top: var(--sp-2);
}
.round-shot-image {
  display: block;
  width: 100%;
  padding: 0;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  cursor: zoom-in;
  transition: border-color var(--duration-fast) ease, box-shadow var(--duration-fast) ease;
}
.round-shot-image:hover {
  border-color: var(--accent-border);
  box-shadow: 0 0 0 2px var(--accent-muted);
}
.round-shot-image img {
  display: block;
  width: 100%;
  max-height: 280px;
  object-fit: contain;
  border-radius: var(--radius-sm);
}
.round-shot-status {
  min-height: 5rem;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--sp-3);
  border-radius: var(--radius-sm);
  background: var(--surface-input);
  color: var(--text-muted);
  font-size: var(--text-sm);
}
.round-shot-toggle:focus-visible,
.round-shot-image:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.round-shot figcaption {
  margin-top: var(--sp-2);
  color: var(--color-error);
  font-size: var(--text-xs);
  overflow-wrap: anywhere;
}

.shot-lightbox {
  position: fixed;
  inset: 0;
  z-index: 3300;
  background: rgba(10, 12, 18, 0.86);
  backdrop-filter: blur(8px);
  display: flex;
  flex-direction: column;
  pointer-events: auto;
  outline: none;
}
.shot-lightbox-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 10px 16px;
  background: rgba(18, 20, 28, 0.92);
  border-bottom: 1px solid rgba(255, 255, 255, 0.12);
  color: #f8fafc;
  font-size: 13px;
}
.shot-lightbox-title {
  font-weight: 600;
}
.shot-lightbox-controls {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.shot-lightbox-controls button {
  padding: 5px 10px;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.08);
  color: #f8fafc;
  font-size: 12px;
  cursor: pointer;
}
.shot-lightbox-controls button:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.18);
}
.shot-lightbox-controls button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.shot-lightbox-close {
  border-color: rgba(248, 113, 113, 0.45) !important;
  background: rgba(239, 68, 68, 0.22) !important;
}
.shot-lightbox-stage {
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}
.shot-lightbox-img {
  max-width: 92vw;
  max-height: 82vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.45);
  transition: transform 0.12s ease;
  transform-origin: center center;
}
.shot-lightbox-status {
  padding: 16px 24px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.1);
  color: #e2e8f0;
  font-size: 14px;
}
.shot-lightbox-error {
  color: #fca5a5;
}
</style>
