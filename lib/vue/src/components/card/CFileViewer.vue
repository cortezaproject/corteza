<template>
  <!-- A picture as large as the screen allows, or a PDF in the browser's own viewer -->
  <CDialog
    :visible="!!file"
    :title="file?.name"
    :size="file && pdf ? 'xl' : 'fit'"
    @update:visible="(v: boolean) => (v ? null : emit('close'))"
  >
    <div ref="frame" class="flex justify-center" :data-testid="`${testid}-full`">
      <iframe
        v-if="fullURL && file && pdf"
        :src="fullURL"
        :title="file.name"
        class="w-full rounded-border border border-surface"
        style="height: 75vh"
        :data-testid="`${testid}-pdf`"
      />
      <div
        v-else-if="fullURL"
        ref="viewport"
        class="picture-view"
        :class="{ 'is-larger': larger && !actual, 'is-actual': actual, 'is-dragging': dragging }"
        :style="viewStyle"
        :data-testid="`${testid}-view`"
        :data-actual="actual"
        @pointerdown="dragStart"
        @pointermove="dragMove"
        @pointerup="dragEnd"
        @pointercancel="dragEnd"
        @click="onPictureClick"
      >
        <img
          :src="fullURL"
          :alt="file?.name"
          class="block max-w-none"
          :style="pictureStyle"
          draggable="false"
          @load="onPictureLoad"
        />
      </div>
      <CLoadingState v-else-if="!failed" size="sm" />
      <span v-else class="text-caption">{{ t('general.files.unavailable') }}</span>
    </div>
    <template #footer>
      <!-- A picture or PDF in a browser tab of its own -->
      <Button
        v-if="fullURL"
        as="a"
        :href="fullURL"
        target="_blank"
        rel="noopener"
        :label="t('general.files.openInNewTab')"
        icon="pi pi-external-link"
        severity="secondary"
        size="small"
        :data-testid="`${testid}-new-tab`"
      />
      <Button
        v-if="downloadable"
        :label="t('general.files.save')"
        icon="pi pi-download"
        severity="secondary"
        size="small"
        :data-testid="`${testid}-save`"
        @click="file && emit('download', file)"
      />
    </template>
  </CDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import CDialog from '../dialog/CDialog.vue'
import CLoadingState from '../CLoadingState.vue'
import { isPDFFile } from '../../utils/files'

// One file opened in place: a picture fitted to the screen (a click shows it
// at 100%, a drag looks around), a PDF in the browser's own viewer; a tab of
// its own and a download at the foot. `url` gives the address it is shown
// from; `file` set opens it, cleared closes it.
defineOptions({ name: 'CFileViewer' })

const props = defineProps({
  file: {
    type: Object as PropType<any>,
    default: null,
  },
  url: {
    type: Function as PropType<(_file: any) => Promise<string> | string>,
    required: true,
  },
  downloadable: {
    type: Boolean,
    default: true,
  },
  testid: {
    type: String,
    default: 'file-viewer',
  },
})

const emit = defineEmits<{ close: []; download: [file: any] }>()

const { t } = useI18n()

const pdf = computed(() => isPDFFile(props.file))
const fullURL = ref('')
const failed = ref(false)

// The opened picture's own size, from the file or, failing that, the loaded
// image.
const natural = ref({ w: 0, h: 0 })
// The room the dialog leaves for a picture: 95% of the screen less its
// header, footer and padding.
const room = ref({ w: 0, h: 0 })
// Shown at 100% rather than fitted.
const actual = ref(false)
const frame = ref<HTMLElement | null>(null)
const viewport = ref<HTMLElement | null>(null)

watch(
  () => props.file,
  f => {
    fullURL.value = ''
    failed.value = false
    actual.value = false
    natural.value = { w: Number(f?.width) || 0, h: Number(f?.height) || 0 }
    if (!f) return
    Promise.resolve()
      .then(() => props.url(f))
      .then(u => {
        if (props.file !== f) return
        if (u) fullURL.value = u
        else failed.value = true
      })
      .catch(() => {
        if (props.file === f) failed.value = true
      })
  },
  { immediate: true },
)

const px = (v: string | null | undefined) => parseFloat(v || '') || 0

function measure() {
  const content = frame.value?.parentElement
  const dialog = frame.value?.closest('[role="dialog"]')
  if (!content || !dialog) return
  const pad = getComputedStyle(content)
  const part = (name: string) =>
    (dialog.querySelector(`[data-pc-section="${name}"]`) as HTMLElement | null)?.offsetHeight
  const header = part('header')
  const footer = part('footer')
  const border = 2
  room.value = {
    w: Math.floor(window.innerWidth * 0.95 - px(pad.paddingLeft) - px(pad.paddingRight) - border),
    h: Math.floor(
      window.innerHeight * 0.95 -
        (header || 0) -
        (footer || 0) -
        px(pad.paddingTop) -
        px(pad.paddingBottom) -
        border,
    ),
  }
}

watch(frame, el => el && nextTick(measure))
onMounted(() => window.addEventListener('resize', measure))
onBeforeUnmount(() => window.removeEventListener('resize', measure))

// Scaled down to the room it has, never up.
const scale = computed(() => {
  const { w, h } = natural.value
  if (!w || !h || room.value.w <= 0 || room.value.h <= 0) return 1
  return Math.min(1, room.value.w / w, room.value.h / h)
})
const larger = computed(() => scale.value < 1)

// The picture's box keeps its fitted size at 100%, and scrolls.
const viewStyle = computed(() => {
  const { w, h } = natural.value
  if (!w || !h) return { maxWidth: '100%' }
  return {
    width: `${Math.round(w * scale.value)}px`,
    height: `${Math.round(h * scale.value)}px`,
  }
})
const pictureStyle = computed(() => {
  const { w, h } = natural.value
  if (!w || !h) return { maxWidth: '100%', maxHeight: '70vh' }
  return actual.value ? { width: `${w}px`, height: `${h}px` } : { width: '100%', height: '100%' }
})

function onPictureLoad(e: Event) {
  if (natural.value.w && natural.value.h) return
  const img = e.target as HTMLImageElement
  natural.value = { w: img.naturalWidth, h: img.naturalHeight }
}

// At 100% the picture is dragged to look around; a click without a drag
// switches between fitted and 100%.
const dragging = ref(false)
let drag: { x: number; y: number; left: number; top: number; moved: boolean } | null = null
let dragged = false

function dragStart(e: PointerEvent) {
  dragged = false
  if (!actual.value || !viewport.value || e.button !== 0) return
  drag = {
    x: e.clientX,
    y: e.clientY,
    left: viewport.value.scrollLeft,
    top: viewport.value.scrollTop,
    moved: false,
  }
}

function dragMove(e: PointerEvent) {
  if (!drag || !viewport.value) return
  const dx = e.clientX - drag.x
  const dy = e.clientY - drag.y
  if (!drag.moved && Math.abs(dx) + Math.abs(dy) < 4) return
  if (!drag.moved) {
    drag.moved = true
    dragging.value = true
    viewport.value.setPointerCapture?.(e.pointerId)
  }
  viewport.value.scrollLeft = drag.left - dx
  viewport.value.scrollTop = drag.top - dy
}

function dragEnd() {
  dragged = !!drag?.moved
  drag = null
  dragging.value = false
}

// Switching to 100% keeps the clicked point under the pointer.
function toggleActual(at: { x: number; y: number }) {
  const el = viewport.value
  if (actual.value || !el) {
    actual.value = false
    return
  }
  const box = el.getBoundingClientRect()
  const x = at.x - box.left
  const y = at.y - box.top
  actual.value = true
  nextTick(() => {
    el.scrollLeft = x / scale.value - x
    el.scrollTop = y / scale.value - y
  })
}

function onPictureClick(e: MouseEvent) {
  if (dragged) {
    dragged = false
    return
  }
  if (larger.value) toggleActual({ x: e.clientX, y: e.clientY })
}
</script>

<style scoped>
.picture-view.is-larger {
  cursor: zoom-in;
}
.picture-view.is-actual {
  overflow: auto;
  cursor: zoom-out;
  touch-action: pan-x pan-y;
}
.picture-view.is-dragging {
  cursor: grabbing;
  user-select: none;
}
</style>
