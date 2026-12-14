<template>
  <div class="flex flex-col gap-3">
    <CFormSection>
      <CFileDropZone
        accept="*"
        :multiple="true"
        :uploading="uploading"
        :disabled="!canUpload"
        :error="uploadError"
        @select="onFilesSelected"
      />
      <small v-if="!canUpload" class="text-muted-color" data-test-id="file-upload-unsaved">
        {{ $t('block.file.uploadUnsavedPage') }}
      </small>

      <CFileList :files="fileRows" :locale="locale" data-test-id="file-block-files">
        <template #actions="{ file }">
          <Button
            icon="pi pi-times"
            severity="secondary"
            variant="text"
            size="small"
            class="!h-8 !w-8 shrink-0"
            :aria-label="$t('block.file.remove', { name: file.name })"
            v-tooltip.top="{ value: $t('block.file.remove', { name: file.name }), showDelay: 500 }"
            @click="removeAttachment(file.key)"
          />
        </template>
      </CFileList>
    </CFormSection>

    <CFormSection :title="$t('block.file.view.modeLabel')">
      <div class="flex flex-col gap-3">
        <CFormGroup
          :label="$t('block.file.view.modeLabel')"
          :description="$t('block.file.view.modeFootnote')"
        >
          <CSegmented
            v-model="mode"
            :options="modes"
            option-label="text"
            test-id="file-block-mode"
          />
        </CFormGroup>

        <CFormGroup :label="$t('block.file.view.optionsLabel')">
          <div class="flex flex-col gap-2">
            <CCheckbox
              v-model="clickToView"
              input-id="clickToView"
              :label="$t('block.file.view.clickToView')"
            />
            <CCheckbox
              v-model="enableDownload"
              input-id="enableDownload"
              :label="$t('block.file.view.enableDownload')"
            />
          </div>
        </CFormGroup>
      </div>
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useFileUpload } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'

const { CFileDropZone, CFileList, CSegmented } = components

const { t, locale } = useI18n()
const $ComposeAPI = inject('$ComposeAPI')

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const block = inject('blockDraft')

// Upload state (from composable)
const { uploading, uploadError, uploadFileRaw } = useFileUpload()
const attachmentMeta = reactive({})

const modes = [
  { value: 'list', text: t('block.file.view.list') },
  { value: 'gallery', text: t('block.file.view.gallery') },
]

function updateOptions(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

// Attachment IDs
const attachmentIDs = computed(() => block.value.options?.attachments || [])

// The block's files as the file list draws them, by name once it is known.
const fileRows = computed(() =>
  attachmentIDs.value.map(id => ({
    key: id,
    name: attachmentMeta[id]?.name || String(id),
    mimetype: attachmentMeta[id]?.mimetype,
    size: attachmentMeta[id]?.size,
  })),
)

// Resolve attachment details for display
async function resolveAttachments(ids) {
  const namespaceID = props.namespace?.namespaceID
  if (!namespaceID) return

  for (const id of ids) {
    if (attachmentMeta[id]) continue
    try {
      const att = await $ComposeAPI.attachmentRead({ kind: 'page', namespaceID, attachmentID: id })
      attachmentMeta[id] = {
        name: att.name,
        mimetype: att.meta?.original?.mimetype,
        size: att.meta?.original?.size || 0,
      }
    } catch {
      // If we can't resolve, just leave it
    }
  }
}

watch(attachmentIDs, ids => resolveAttachments(ids), { immediate: true })

function removeAttachment(id) {
  updateOptions(
    'attachments',
    attachmentIDs.value.filter(a => a !== id),
  )
}

// Files are stored against the page, so a page not yet saved has nowhere to
// put them.
const canUpload = computed(() => isSaved(props.page?.pageID) && !!props.namespace?.namespaceID)

function isSaved(id) {
  return !!id && id !== NoID
}

// Upload handler using composable
async function onFilesSelected(files) {
  const pageID = props.page?.pageID
  const namespaceID = props.namespace?.namespaceID

  if (!canUpload.value) {
    uploadError.value = t('block.file.uploadUnsavedPage')
    return
  }

  const endpoint = $ComposeAPI.baseURL + $ComposeAPI.pageUploadEndpoint({ namespaceID, pageID })
  const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''

  try {
    for (const file of files) {
      const att = await uploadFileRaw(file, { url: endpoint, token })
      if (att.attachmentID) {
        attachmentMeta[att.attachmentID] = {
          name: att.name || file.name,
          mimetype: att.meta?.original?.mimetype || file.type,
          size: att.meta?.original?.size || file.size,
        }
        const updated = [...attachmentIDs.value, att.attachmentID]
        updateOptions('attachments', updated)
      }
    }
  } catch {
    // uploadError is already set by the composable
  }
}

const mode = computed({
  get: () => block.value.options?.mode || 'list',
  set: v => updateOptions('mode', v),
})

const clickToView = computed({
  get: () => !!block.value.options?.clickToView,
  set: v => updateOptions('clickToView', v),
})

const enableDownload = computed({
  get: () => block.value.options?.enableDownload !== false,
  set: v => updateOptions('enableDownload', v),
})
</script>
