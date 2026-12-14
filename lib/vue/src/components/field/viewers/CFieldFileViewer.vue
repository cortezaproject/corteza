<template>
  <!-- As messaging shows files: a gallery draws pictures in their own shape,
       a list makes every file a row; a picture or PDF opens in the viewer
       unless the place asks its values not to react to clicks;
       `extraOptions.fileSize` fits them to their place (CAttachments `size`) -->
  <CAttachments
    :attachments="resolvedAttachments"
    :rows="!isGallery"
    :pictureURL="signed.pictureURL"
    :fileURL="signed.fileURL"
    :openable="
      a => !disableClick && isClickToView && !!a.originalUrl && (a.isImage || isPDFFile(a))
    "
    :size="extraOptions?.fileSize || 'messaging'"
    :isPicture="a => a.isImage"
    :download="isDownloadEnabled ? signed.download : undefined"
    :downloadable="a => !!a.downloadUrl"
    :locale="locale"
  />
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CAttachments from '../../card/CAttachments.vue'
import { useSignedFiles } from '../../../composables/useSignedFiles'
import { isPDFFile } from '../../../utils/files'

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  record: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  valueOnly: {
    type: Boolean,
    default: false,
  },
  extraOptions: {
    type: Object,
    default: () => ({}),
  },
  disableClick: {
    type: Boolean,
    default: false,
  },
})

const $ComposeAPI = inject('$ComposeAPI', null)
const { locale } = useI18n()
const signed = useSignedFiles()

const opts = computed(() => props.field.options || {})
const isGallery = computed(() => opts.value.mode === 'gallery')
const namespaceID = computed(() => props.namespace?.namespaceID || '')
const isDownloadEnabled = computed(() => opts.value.enableDownload !== false)
const isClickToView = computed(() => opts.value.clickToView !== false)

const attachmentIDs = computed(() => {
  const v = props.record?.values?.[props.field.name]
  if (!v) return []
  if (Array.isArray(v)) return v.filter(Boolean)
  return [v].filter(Boolean)
})

const resolvedAttachments = ref([])

let resolveSeq = 0

async function resolveAttachments(ids) {
  const seq = ++resolveSeq

  if (!ids.length || !$ComposeAPI || !namespaceID.value) {
    resolvedAttachments.value = []
    return
  }

  const baseURL = $ComposeAPI.baseURL || ''

  const results = await Promise.all(
    ids.map(async attachmentID => {
      try {
        const att = await $ComposeAPI.attachmentRead({
          kind: 'record',
          namespaceID: namespaceID.value,
          attachmentID,
        })

        const mime = att.meta?.original?.mimetype || ''
        const url = att.url ? baseURL + att.url : ''

        return {
          attachmentID: att.attachmentID,
          name: att.name || attachmentID,
          size: att.meta?.original?.size || 0,
          mimetype: mime,
          width: att.meta?.original?.image?.width || 0,
          height: att.meta?.original?.image?.height || 0,
          isImage: mime.startsWith('image/'),
          previewUrl: att.previewUrl ? baseURL + att.previewUrl : url,
          originalUrl: url,
          downloadUrl: url ? url + '&download=1' : '',
        }
      } catch {
        return {
          attachmentID,
          name: attachmentID,
          size: 0,
          isImage: false,
          previewUrl: '',
          originalUrl: '',
          downloadUrl: '',
        }
      }
    }),
  )

  // a newer set of IDs may have been asked for while these were loading
  if (seq === resolveSeq) resolvedAttachments.value = results
}

watch(attachmentIDs, ids => resolveAttachments(ids), { immediate: true })
</script>
