<template>
  <CEditorSection
    id="sign-in"
    icon="pi pi-image"
    :title="$t('ui.settings.editor.signIn.title')"
    :description="$t('ui.settings.editor.signIn.description')"
  >
    <CLoadingState v-if="!loaded" />
    <div v-else class="flex flex-col gap-6">
      <CFormGroup :label="$t('ui.settings.editor.signIn.image.label')">
        <CFileDropZone
          accept="image/*"
          :uploading="uploading"
          :error="uploadError"
          :preview-url="imageUrl"
          :clearable="!!imageUrl"
          compact
          preview-max-width="100%"
          preview-max-height="200px"
          data-test-id="sign-in-image"
          @select="onImageSelect"
          @clear="onImageClear"
        />
      </CFormGroup>

      <CFormGroup :label="$t('ui.settings.editor.signIn.styles.label')">
        <Textarea
          v-model="styles"
          rows="16"
          class="w-full font-mono text-sm"
          data-test-id="sign-in-styles"
        />
      </CFormGroup>
    </div>
  </CEditorSection>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useFileUpload } from '@planetcrust/human-vue'
import { useSectionBaseline } from './sectionBaseline'

const { CEditorSection, CFileDropZone, CLoadingState } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings', null)

const IMAGE = 'auth.ui.background-image-src'
const STYLES = 'auth.ui.styles'

const loaded = ref(false)
const styles = ref('')
const image = ref('')

const { uploading, uploadError, uploadFileRaw } = useFileUpload()

// An uploaded image is stored as attachment:<id>; anything else has no preview.
const imageUrl = computed(() => {
  const m = /^attachment:(\d+)/.exec(image.value || '')
  if (!m) return ''
  return (
    $SystemAPI.baseURL +
    $SystemAPI.attachmentOriginalEndpoint({ attachmentID: m[1], kind: 'settings', name: IMAGE })
  )
})

// The settings this section writes, as the Appearance page saves them. The
// image is not among them: it is written the moment it is uploaded or cleared.
const values = () => [{ name: STYLES, value: styles.value }]

const { dirty, saved, settle } = useSectionBaseline(values)

async function fetchSettings() {
  const result = await $SystemAPI.settingsList({ prefix: 'auth.ui.' })
  return Object.fromEntries((result || []).map(s => [s.name, s.value]))
}

async function refreshImage() {
  if ($Settings?.fetch) await $Settings.fetch()
  image.value = (await fetchSettings())[IMAGE] || ''
}

async function onImageSelect(files) {
  const file = files[0]
  if (!file) return
  try {
    const url = $SystemAPI.baseURL + $SystemAPI.settingsSetEndpoint({ key: IMAGE })
    const token = $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : ''
    await uploadFileRaw(file, { url, token })
    await refreshImage()
    $toast.toastSuccess(t('notification.settings.signIn.image.success'))
  } catch {
    // useFileUpload shows the upload error in the drop zone
  }
}

async function onImageClear() {
  try {
    await $SystemAPI.settingsUpdate({ values: [{ name: IMAGE, value: null }] })
    await refreshImage()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.signIn.image.error'))(e)
  }
}

async function loadSettings() {
  try {
    const s = await fetchSettings()
    styles.value = s[STYLES] || ''
    image.value = s[IMAGE] || ''
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.signIn.fetch.error'))(e)
  } finally {
    settle()
    loaded.value = true
  }
}

onMounted(() => loadSettings())

defineExpose({ values, saved, dirty, loaded })
</script>
