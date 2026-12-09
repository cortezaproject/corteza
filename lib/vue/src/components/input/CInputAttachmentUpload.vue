<template>
  <div class="flex flex-1 flex-col gap-2">
    <div
      class="flex flex-col items-center justify-center gap-2 p-4 border-2 border-dashed rounded-border transition-colors"
      :class="
        disabled
          ? 'opacity-50 cursor-not-allowed border-surface-300'
          : 'cursor-pointer border-surface-300 hover:border-primary'
      "
      @click="!disabled && !uploading && $refs.fileInput.click()"
      @dragover.prevent
      @drop.prevent="onDrop"
    >
      <i class="pi pi-cloud-upload text-2xl text-muted-color" />
      <span class="text-muted-color text-sm text-center">
        {{
          uploading ? t('builder.attachmentUpload.uploading') : t('builder.attachmentUpload.browse')
        }}
      </span>
    </div>

    <CFileList :files="rows" :nameAttrs="() => ({ 'data-testid': 'attachment-upload-name' })">
      <template #actions="{ file }">
        <Button
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          size="small"
          class="!h-8 !w-8"
          :disabled="disabled"
          @click="removeItem(file.index)"
        />
      </template>
    </CFileList>

    <p v-if="error" class="text-xs text-red-500 m-0">{{ error }}</p>

    <input ref="fileInput" type="file" :multiple="multiple" class="hidden" @change="onPick" />
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CFileList from '../card/CFileList.vue'

defineOptions({ inheritAttrs: false })

const props = defineProps({
  // A comma-separated list of attachment IDs.
  modelValue: {
    type: [String, Number],
    default: null,
  },
  // Allow more than one file; a single-file field keeps only the last upload.
  multiple: {
    type: Boolean,
    default: true,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const fileInput = ref(null)
const uploading = ref(false)
const error = ref('')
const items = ref([])
const rows = computed(() =>
  items.value.map((i, index) => ({ key: i.id, index, name: i.name || i.id })),
)

let lastEmitted = null

function syncFromModel() {
  const ids = String(props.modelValue || '')
    .split(',')
    .map(s => s.trim())
    .filter(Boolean)
  // Keep any names we already know; the rest are read from the server.
  const known = Object.fromEntries(items.value.map(i => [i.id, i.name]))
  items.value = ids.map(id => ({ id, name: known[id] || '' }))
  resolveNames()
}

// Ids whose name is being read right now.
const reading = new Set()

// Reads, all at once, the file name of every listed attachment that has none
// yet and is not already being read. One that cannot be read (deleted, not
// visible) keeps showing its id.
async function resolveNames() {
  if (!$SystemAPI) return

  const ids = items.value.filter(i => !i.name && !reading.has(i.id)).map(i => i.id)

  await Promise.all(
    ids.map(async id => {
      reading.add(id)
      try {
        const att = await $SystemAPI.attachmentRead({ kind: 'automation', attachmentID: id })
        const item = items.value.find(i => i.id === id)
        if (item && att?.name) item.name = att.name
      } catch {
        // Unreadable: the id stays as the label.
      } finally {
        reading.delete(id)
      }
    }),
  )
}

watch(
  () => props.modelValue,
  m => {
    if (String(m || '') === lastEmitted) return
    syncFromModel()
  },
)

onMounted(syncFromModel)

async function uploadOne(file) {
  const fd = new FormData()
  fd.append('upload', file)
  // The generated upload method sends JSON; a real file needs multipart, so
  // post the FormData to the typed endpoint and clear the client's default
  // application/json so axios sets the multipart boundary.
  const { data } = await $SystemAPI
    .api()
    .post($SystemAPI.automationAttachmentUploadEndpoint(), fd, {
      headers: { 'Content-Type': undefined },
    })
  const att = data?.response || data
  if (att && att.attachmentID) {
    items.value.push({ id: String(att.attachmentID), name: att.name || file.name })
  } else {
    throw new Error('no attachment id')
  }
}

async function upload(files) {
  if (!files.length || !$SystemAPI) return
  // A single-file field replaces whatever was there with the new upload.
  const list = props.multiple ? files : files.slice(0, 1)
  if (!props.multiple) items.value = []
  uploading.value = true
  error.value = ''
  try {
    for (const f of list) {
      await uploadOne(f)
    }
    emitValue()
  } catch {
    error.value = t('builder.attachmentUpload.failed')
  } finally {
    uploading.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

function onPick(event) {
  const files = Array.from(event.target?.files || [])
  if (files.length) upload(files)
}

function onDrop(event) {
  if (props.disabled || uploading.value) return
  const files = Array.from(event.dataTransfer?.files || [])
  if (files.length) upload(files)
}

function removeItem(index) {
  items.value.splice(index, 1)
  emitValue()
}

function emitValue() {
  const joined = items.value.map(i => i.id).join(',')
  lastEmitted = joined
  emit('update:modelValue', joined || null)
}
</script>
