<template>
  <div
    v-if="pictures.length || others.length"
    class="mt-1 flex flex-col gap-1.5"
    data-testid="messaging-attachments"
  >
    <!-- Pictures in their own shape: one up to 320 × 240, more in a grid -->
    <div
      v-if="pictures.length"
      :class="pictures.length > 1 ? 'grid w-fit grid-cols-2 gap-1.5' : 'flex'"
    >
      <button
        v-for="p in pictures"
        :key="p.attachmentID"
        type="button"
        class="attachment-picture overflow-hidden rounded-border border border-surface bg-emphasis"
        :class="pictures.length > 1 ? 'h-32 w-32' : ''"
        :style="pictures.length > 1 ? undefined : boxOf(p)"
        :aria-label="t('messaging.files.open', { name: p.name })"
        data-testid="messaging-attachment-picture"
        :data-name="p.name"
        @click="open(p)"
      >
        <img
          v-if="urls[p.attachmentID]"
          :src="urls[p.attachmentID]"
          :alt="p.name"
          class="block h-full w-full"
          :class="pictures.length > 1 ? 'object-cover' : 'object-contain'"
        />
        <span
          v-else-if="failed[p.attachmentID]"
          class="flex h-full w-full items-center justify-center p-2 text-caption"
        >
          {{ t('messaging.files.unavailable') }}
        </span>
      </button>
    </div>

    <!-- Every other file: its type, its name in full, its size, and a download -->
    <div
      v-for="f in others"
      :key="f.attachmentID"
      class="flex max-w-xs items-center gap-2 rounded-border border border-surface bg-surface py-1.5 ps-1.5 pe-1"
      data-testid="messaging-attachment-file"
      :data-name="f.name"
    >
      <CTypeChip :icon="fileKind.icon" :label="typeOf(f)" />
      <!-- A file an administrator deleted keeps its name and nothing else -->
      <span
        v-if="f.removed"
        class="flex min-w-0 flex-1 flex-col"
        data-testid="messaging-attachment-removed"
      >
        <span class="text-description whitespace-normal break-words">
          {{ f.name }}
        </span>
        <span class="text-caption inline-flex items-center gap-1">
          <i class="pi pi-trash text-xs" aria-hidden="true" />
          {{ t('messaging.files.removed') }}
        </span>
      </span>
      <!-- A PDF opens in a preview; any other file is only named -->
      <button
        v-else-if="isPDF(f) && !pending"
        type="button"
        class="file-open flex min-w-0 flex-1 flex-col text-start"
        :aria-label="t('messaging.files.preview', { name: f.name })"
        v-tooltip.top="{ value: t('messaging.files.preview', { name: f.name }), showDelay: 500 }"
        data-testid="messaging-attachment-open"
        @click="open(f)"
      >
        <span class="text-sm font-medium whitespace-normal break-words">
          {{ f.name }}
        </span>
        <span class="text-caption">{{ sizeOf(f.size) }}</span>
      </button>
      <span v-else class="flex min-w-0 flex-1 flex-col">
        <span class="text-sm font-medium whitespace-normal break-words">
          {{ f.name }}
        </span>
        <span class="text-caption">{{ sizeOf(f.size) }}</span>
      </span>
      <Button
        v-if="!pending && !f.removed"
        icon="pi pi-download"
        severity="secondary"
        variant="text"
        rounded
        size="small"
        class="!h-8 !w-8 shrink-0"
        :aria-label="t('messaging.files.download', { name: f.name })"
        v-tooltip.top="{ value: t('messaging.files.download', { name: f.name }), showDelay: 500 }"
        data-testid="messaging-attachment-download"
        @click="download(f)"
      />
    </div>
    <span v-if="downloadFailed" class="text-xs text-red-600" role="alert">
      {{ t('messaging.files.downloadFailed') }}
    </span>

    <!-- A picture at full size, or a PDF in the browser's own viewer -->
    <CDialog
      :visible="!!shown"
      :title="shown?.name"
      :size="shown && isPDF(shown) ? 'xl' : 'lg'"
      @update:visible="(v: boolean) => (v ? null : (shown = null))"
    >
      <div class="flex justify-center" data-testid="messaging-attachment-full">
        <iframe
          v-if="fullURL && shown && isPDF(shown)"
          :src="fullURL"
          :title="shown.name"
          class="w-full rounded-border border border-surface"
          style="height: 75vh"
          data-testid="messaging-attachment-pdf"
        />
        <img
          v-else-if="fullURL"
          :src="fullURL"
          :alt="shown?.name"
          class="max-w-full object-contain"
          style="max-height: 70vh"
        />
        <CLoadingState v-else-if="!fullFailed" size="sm" />
        <span v-else class="text-caption">{{ t('messaging.files.unavailable') }}</span>
      </div>
      <template #footer>
        <Button
          :label="t('messaging.files.save')"
          icon="pi pi-download"
          severity="secondary"
          size="small"
          @click="shown && download(shown)"
        />
      </template>
    </CDialog>
  </div>
</template>

<script setup lang="ts">
import { RESOURCE_KINDS } from '../../utils/resourceKinds'
import { computed, reactive, ref, watch, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import { isPDF, useChatStore } from '../../stores/useChatStore'
import CTypeChip from '../chip/CTypeChip.vue'
import CLoadingState from '../CLoadingState.vue'
import { fileSize, fileType } from './rooms'

// The files sent with one message: pictures shown, a PDF opened in a
// preview, every file offered as a download. Each is fetched with the person's sign-in.
// A file an administrator deleted is named, said to be removed, and offered
// to nobody.
defineOptions({ name: 'CMessagingAttachments' })

// A file's chip wears the attachment kind's glyph.
const fileKind = RESOURCE_KINDS['system:attachment']

const props = defineProps({
  roomID: {
    type: String,
    required: true,
  },
  attachments: {
    type: Array as PropType<any[]>,
    default: () => [],
  },
  // Still being sent: pictures show from the device, nothing is fetched.
  pending: {
    type: Boolean,
    default: false,
  },
})

const { t, locale } = useI18n()
const chat = useChatStore()

const pictures = computed(() => props.attachments.filter(a => a?.preview))
const others = computed(() => props.attachments.filter(a => a && !a.preview))

const urls = reactive<Record<string, string>>({})
const failed = reactive<Record<string, boolean>>({})

watch(
  () => [props.roomID, props.pending, pictures.value.map(p => p.attachmentID).join()],
  () => {
    for (const p of pictures.value) {
      const id = String(p.attachmentID)
      if (p.localURL) {
        urls[id] = p.localURL
        continue
      }
      if (props.pending || urls[id]) continue
      chat
        .fileURL(props.roomID, p, true)
        .then(u => (urls[id] = u))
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

const typeOf = (f: any) => fileType(f.name, f.mimetype, t('messaging.files.file'))
const sizeOf = (bytes: number) => fileSize(bytes, locale.value)

const shown = ref<any>(null)
const fullURL = ref('')
const fullFailed = ref(false)

function open(p: any) {
  if (props.pending) return
  shown.value = p
  fullURL.value = ''
  fullFailed.value = false
  chat
    .fileURL(props.roomID, p, false)
    .then(u => {
      if (shown.value === p) fullURL.value = u
    })
    .catch(() => (fullFailed.value = true))
}

const downloadFailed = ref(false)

function download(f: any) {
  downloadFailed.value = false
  chat.downloadFile(props.roomID, f).catch(() => (downloadFailed.value = true))
}
</script>

<style scoped>
.attachment-picture {
  cursor: zoom-in;
}
.attachment-picture:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 1px;
}
</style>
