<template>
  <PageBlock :block="block" :record="record" @refreshBlock="resolveAttachments(rawAttachments)">
    <CLoadingState v-if="loading" size="sm" fill />

    <!-- As messaging shows files, spread over the block's width: a list's
         rows span it, a gallery's squares share each row; a picture or PDF
         opens in the viewer -->
    <div v-else-if="resolvedAttachments.length" class="p-2">
      <CAttachments
        :attachments="resolvedAttachments"
        :rows="viewMode === 'list'"
        :isPicture="isImage"
        :pictureURL="signed.pictureURL"
        :fileURL="signed.fileURL"
        :openable="att => clickToView && !!att.originalUrl && (isImage(att) || isPDFFile(att))"
        :download="enableDownload ? signed.download : undefined"
        :downloadable="att => !!att.downloadUrl"
        :locale="locale"
        size="fill"
      />
    </div>
    <CEmptyState v-else bare class="h-full justify-center">
      {{ $t('block.file.label') }}
    </CEmptyState>
  </PageBlock>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, isPDFFile, useSignedFiles } from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'

const { CAttachments, CEmptyState, CLoadingState } = components

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $ComposeAPI = inject('$ComposeAPI')

const { locale } = useI18n()
const signed = useSignedFiles()

const viewMode = computed(() => props.block.options?.mode || 'list')
const enableDownload = computed(() => props.block.options?.enableDownload !== false)
const clickToView = computed(() => props.block.options?.clickToView !== false)

const loading = ref(false)
const resolvedAttachments = ref([])

const rawAttachments = computed(() => props.block.options?.attachments || [])

// Resolve attachment IDs into full attachment objects
async function resolveAttachments(ids) {
  if (!ids.length || !$ComposeAPI || !props.namespace?.namespaceID) {
    resolvedAttachments.value = []
    return
  }

  loading.value = true
  const results = []
  const baseURL = $ComposeAPI.baseURL || ''

  for (const entry of ids) {
    // Already a full object
    if (typeof entry === 'object' && entry.attachmentID) {
      results.push(entry)
      continue
    }

    // It's an ID string — resolve it
    const attachmentID = typeof entry === 'string' ? entry : String(entry)
    try {
      const att = await $ComposeAPI.attachmentRead({
        kind: 'page',
        namespaceID: props.namespace.namespaceID,
        attachmentID,
      })

      const url = att.url ? baseURL + att.url : ''

      results.push({
        attachmentID: att.attachmentID,
        name: att.name,
        size: att.meta?.original?.size || 0,
        mimetype: att.meta?.original?.mimetype || '',
        width: att.meta?.original?.image?.width || 0,
        height: att.meta?.original?.image?.height || 0,
        originalUrl: url,
        previewUrl: att.previewUrl ? baseURL + att.previewUrl : url,
        downloadUrl: url ? url + '&download=1' : '',
      })
    } catch {
      // Skip unresolvable attachments
    }
  }

  resolvedAttachments.value = results
  loading.value = false
}

watch(rawAttachments, ids => resolveAttachments(ids), { immediate: true, deep: true })

function isImage(att) {
  return String(att.mimetype || '').startsWith('image/')
}
</script>
