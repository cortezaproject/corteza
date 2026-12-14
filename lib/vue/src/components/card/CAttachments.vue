<template>
  <div
    v-if="pictures.length || others.length"
    class="flex flex-col gap-1.5"
    :data-testid="`${testid}s`"
  >
    <!-- Pictures: one in its own shape up to 320 × 240, more as squares -->
    <div v-if="pictures.length" :class="look.grid">
      <button
        v-for="p in pictures"
        :key="p.attachmentID"
        type="button"
        class="attachment-picture overflow-hidden rounded-border border border-surface bg-emphasis"
        :class="[look.tile, { 'can-open': opens(p) }]"
        :style="look.lone ? boxOf(p) : undefined"
        :aria-label="t('general.files.open', { name: p.name })"
        :data-testid="`${testid}-picture`"
        :data-name="p.name"
        @click="open(p)"
      >
        <img
          v-if="urls[p.attachmentID]"
          :src="urls[p.attachmentID]"
          :alt="p.name"
          class="block h-full w-full"
          :class="look.lone ? 'object-contain' : 'object-cover'"
        />
        <span
          v-else-if="failed[p.attachmentID]"
          class="flex h-full w-full items-center justify-center p-2 text-caption"
        >
          {{ t('general.files.unavailable') }}
        </span>
      </button>
    </div>

    <!-- Every other file in one list: its family, its name in full, its type
         and size, and a download; a PDF's name opens it in the viewer -->
    <CFileList
      :files="fileRows"
      :openable="opens"
      :openLabel="(f: any) => t('general.files.preview', { name: f.name })"
      :rowAttrs="(f: any) => ({ 'data-testid': `${testid}-file`, 'data-name': f.name })"
      :labelAttrs="labelAttrs"
      :nameAttrs="(f: any) => (opens(f) ? { 'data-testid': `${testid}-open` } : {})"
      :locale="locale"
      :unknownType="unknownType || t('general.files.file')"
      :fill="size === 'fill'"
      :compact="size === 'compact'"
      @open="(f: any) => open(others.find(o => o.attachmentID === f.attachmentID))"
    >
      <template v-if="$slots.caption" #caption="{ file, text }">
        <slot name="caption" :file="file" :text="text" />
      </template>
      <template #actions="{ file }">
        <Button
          v-if="saves(file)"
          icon="pi pi-download"
          severity="secondary"
          variant="text"
          size="small"
          class="!h-8 !w-8 shrink-0"
          :aria-label="t('general.files.download', { name: file.name })"
          v-tooltip.top="{
            value: t('general.files.download', { name: file.name }),
            showDelay: 500,
          }"
          :data-testid="`${testid}-download`"
          @click="save(file)"
        />
      </template>
    </CFileList>
    <span v-if="downloadFailed" class="text-xs text-red-600" role="alert">
      {{ t('general.files.downloadFailed') }}
    </span>

    <CFileViewer
      :file="shown"
      :url="fileURL"
      :downloadable="!!shown && saves(shown)"
      :testid="testid"
      @close="shown = null"
      @download="save"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import Button from 'primevue/button'
import CFileList from './CFileList.vue'
import CFileViewer from './CFileViewer.vue'
import { isPDFFile, isPictureFile } from '../../utils/files'

// Files attached to something, as messaging shows them: pictures drawn in
// their own shape (one up to 320 × 240, several as squares two to a row),
// every other file as one list, and a picture or PDF opened in the viewer;
// `rows` puts the pictures in the list too, each with its small copy.
// `size` fits them to their place: `fill` spans the column (the list its
// whole width, squares of 8 rem or more sharing each row), `compact` suits a
// table cell (64 px squares, a list never under 16 rem).
// Where the files come from is the caller's: `pictureURL` gives a picture's
// small copy, `fileURL` the whole file, `download` saves it.
defineOptions({ name: 'CAttachments' })

const props = defineProps({
  attachments: {
    type: Array as PropType<any[]>,
    default: () => [],
  },
  // Drawn as a picture rather than a row.
  isPicture: {
    type: Function as PropType<(_a: any) => boolean>,
    default: (a: any) => isPictureFile(a),
  },
  pictureURL: {
    type: Function as PropType<(_a: any) => Promise<string> | string>,
    required: true,
  },
  fileURL: {
    type: Function as PropType<(_a: any) => Promise<string> | string>,
    required: true,
  },
  // Opens in the viewer: a picture or a PDF unless told otherwise.
  openable: {
    type: Function as PropType<(_a: any) => boolean>,
    default: undefined,
  },
  download: {
    type: Function as PropType<(_a: any) => Promise<unknown> | unknown>,
    default: undefined,
  },
  downloadable: {
    type: Function as PropType<(_a: any) => boolean>,
    default: () => true,
  },
  labelAttrs: {
    type: Function as PropType<(_a: any) => Record<string, unknown>>,
    default: undefined,
  },
  locale: {
    type: String,
    default: undefined,
  },
  unknownType: {
    type: String,
    default: '',
  },
  // Every file a row of the list, pictures included.
  rows: {
    type: Boolean,
    default: false,
  },
  size: {
    type: String as PropType<'messaging' | 'fill' | 'compact'>,
    default: 'messaging',
  },
  testid: {
    type: String,
    default: 'attachment',
  },
})

defineSlots<{
  caption?: (_props: { file: any; text: string }) => any
}>()

const { t } = useI18n()

const pictured = computed(() => props.attachments.filter(a => a && props.isPicture(a)))
const pictures = computed(() => (props.rows ? [] : pictured.value))
const others = computed(() =>
  props.attachments.filter(a => a && (props.rows || !props.isPicture(a))),
)
// In rows, a picture is a row with its small copy in place of the tile.
const fileRows = computed(() =>
  others.value.map(a => ({
    ...a,
    key: a.attachmentID,
    thumbnail: props.isPicture(a) ? urls[a.attachmentID] || undefined : undefined,
  })),
)

const look = computed(() => {
  const many = pictures.value.length > 1
  if (props.size === 'compact')
    return { grid: 'flex flex-wrap gap-1', tile: 'h-16 w-16', lone: false }
  if (props.size === 'fill' && many)
    return { grid: 'attachment-fill grid gap-1.5', tile: 'aspect-square w-full', lone: false }
  if (many) return { grid: 'grid w-fit grid-cols-2 gap-1.5', tile: 'h-32 w-32', lone: false }
  return { grid: 'flex', tile: '', lone: true }
})

const opens = (a: any) => (props.openable ? props.openable(a) : props.isPicture(a) || isPDFFile(a))
const saves = (a: any) => !!props.download && props.downloadable(a)

const urls = reactive<Record<string, string>>({})
const failed = reactive<Record<string, boolean>>({})

watch(
  () => [pictured.value.map(p => p.attachmentID).join(), props.pictureURL],
  () => {
    for (const p of pictured.value) {
      const id = String(p.attachmentID)
      if (urls[id] || failed[id]) continue
      Promise.resolve()
        .then(() => props.pictureURL(p))
        .then(u => {
          if (u) urls[id] = u
        })
        .catch(() => (failed[id] = true))
    }
  },
  { immediate: true },
)

// A lone picture keeps its shape inside 320 × 240, and a tiny one still
// gets a box to click.
function boxOf(p: any) {
  const w = Number(p.width) || 320
  const h = Number(p.height) || 240
  const scale = Math.min(1, 320 / w, 240 / h)
  const side = (n: number) => `${Math.max(48, Math.round(n * scale))}px`
  return { width: side(w), height: side(h) }
}

const shown = ref<any>(null)

function open(a: any) {
  if (!a || !opens(a)) return
  shown.value = a
}

const downloadFailed = ref(false)

function save(a: any) {
  downloadFailed.value = false
  Promise.resolve()
    .then(() => props.download?.(a))
    .catch(() => (downloadFailed.value = true))
}
</script>

<style scoped>
.attachment-fill {
  grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr));
}
.attachment-picture {
  cursor: default;
}
.attachment-picture.can-open {
  cursor: zoom-in;
}
.attachment-picture:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 1px;
}
</style>
