<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('compose.settings.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CEditorSections class="flex-1 min-h-0 w-full p-4 md:p-6">
      <template #toolbar>
        <CPageHeader
          resource="console:files"
          :title="$t('compose.settings.editor.title')"
          :description="$t('compose.settings.editor.description')"
          data-test-id="files-header"
        >
          <template #actions>
            <CSavedAt :at="savedAt" :dirty="isDirty()" />
            <Button
              size="small"
              :label="$t('general.label.save')"
              icon="pi pi-check"
              :loading="saving"
              @click="handleSave"
              :disabled="!isDirty()"
              data-test-id="editor-save"
            />
          </template>
        </CPageHeader>
      </template>

      <CEditorSection
        id="limits"
        icon="pi pi-paperclip"
        :title="$t('compose.settings.editor.group.general')"
        :description="$t('compose.settings.editor.group.generalDescription')"
      >
        <!-- Namespace logos -->
        <h5 class="text-sm font-semibold mb-2">
          {{ $t('compose.settings.editor.basic.attachments.namespace') }}
        </h5>
        <CFormSection :columns="2" class="mb-4">
          <CFormGroup :label="$t('compose.settings.editor.basic.attachments.max-size')">
            <InputNumber
              v-model="settings['compose.namespace.attachments.max-size']"
              class="w-full"
              data-test-id="compose-settings-namespace-max-size"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('compose.settings.editor.basic.attachments.type.whitelist')"
            :description="$t('compose.settings.editor.basic.attachments.type.namespaceDescription')"
          >
            <InputText
              v-model="namespaceAttachmentWhitelist"
              class="w-full"
              data-test-id="compose-settings-namespace-mimetypes"
            />
          </CFormGroup>
        </CFormSection>

        <Divider />

        <!-- Page attachments -->
        <h5 class="text-sm font-semibold mb-2">
          {{ $t('compose.settings.editor.basic.attachments.page') }}
        </h5>
        <CFormSection :columns="2" class="mb-4">
          <CFormGroup :label="$t('compose.settings.editor.basic.attachments.max-size')">
            <InputNumber v-model="settings['compose.page.attachments.max-size']" class="w-full" />
          </CFormGroup>
          <CFormGroup
            :label="$t('compose.settings.editor.basic.attachments.type.whitelist')"
            :description="$t('compose.settings.editor.basic.attachments.type.description')"
          >
            <InputText v-model="pageAttachmentWhitelist" class="w-full" />
          </CFormGroup>
        </CFormSection>

        <Divider />

        <!-- Record attachments -->
        <h5 class="text-sm font-semibold mb-2">
          {{ $t('compose.settings.editor.basic.attachments.record') }}
        </h5>
        <CFormSection :columns="2" class="mb-4">
          <CFormGroup :label="$t('compose.settings.editor.basic.attachments.max-size')">
            <InputNumber v-model="settings['compose.record.attachments.max-size']" class="w-full" />
          </CFormGroup>
          <CFormGroup
            :label="$t('compose.settings.editor.basic.attachments.type.whitelist')"
            :description="$t('compose.settings.editor.basic.attachments.type.description')"
          >
            <InputText v-model="recordAttachmentWhitelist" class="w-full" />
          </CFormGroup>
        </CFormSection>

        <Divider />

        <!-- Icon attachments -->
        <h5 class="text-sm font-semibold mb-2">
          {{ $t('compose.settings.editor.basic.attachments.icon') }}
        </h5>
        <CFormSection :columns="2">
          <CFormGroup :label="$t('compose.settings.editor.basic.attachments.max-size')">
            <InputNumber v-model="settings['compose.icon.attachments.max-size']" class="w-full" />
          </CFormGroup>
          <CFormGroup
            :label="$t('compose.settings.editor.basic.attachments.type.whitelist')"
            :description="$t('compose.settings.editor.basic.attachments.type.description')"
          >
            <InputText v-model="iconAttachmentWhitelist" class="w-full" />
          </CFormGroup>
        </CFormSection>
      </CEditorSection>
    </CEditorSections>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useDraftGuard } from '@planetcrust/human-vue'

const { CEditorSection, CEditorSections, CLoadingState, CPageHeader, CSavedAt } = components

// When this page last saved, for its header.
const savedAt = ref(null)
// Whether the page holds a change Save has not stored yet.
const { capture, isDirty } = useDraftGuard({
  draft: () => settings,
  busy: () => saving.value,
})
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const settings = reactive({})

// The settings this page edits: each attachment kind's size and file types
const LIMIT = /^compose\.(namespace|page|record|icon)\.attachments\./

// Computed whitelist getters/setters (comma-separated string ↔ array)
const namespaceAttachmentWhitelist = computed({
  get: () => (settings['compose.namespace.attachments.mimetypes'] || []).join(','),
  set: val => {
    settings['compose.namespace.attachments.mimetypes'] = parseMimeTypes(val)
  },
})

const pageAttachmentWhitelist = computed({
  get: () => (settings['compose.page.attachments.mimetypes'] || []).join(','),
  set: val => {
    settings['compose.page.attachments.mimetypes'] = parseMimeTypes(val)
  },
})

const recordAttachmentWhitelist = computed({
  get: () => (settings['compose.record.attachments.mimetypes'] || []).join(','),
  set: val => {
    settings['compose.record.attachments.mimetypes'] = parseMimeTypes(val)
  },
})

const iconAttachmentWhitelist = computed({
  get: () => (settings['compose.icon.attachments.mimetypes'] || []).join(','),
  set: val => {
    settings['compose.icon.attachments.mimetypes'] = parseMimeTypes(val)
  },
})

function parseMimeTypes(value) {
  return (value || '')
    .split(',')
    .map(v => v.replace(/ /g, ''))
    .filter(v => v.match(/^[-\w.]+\/[-\w/+.]+$/g) !== null)
}

function parseValue(raw) {
  if (raw === null || raw === undefined) return ''
  if (typeof raw === 'boolean') return raw
  if (typeof raw === 'number') return raw
  if (typeof raw === 'object') {
    if ('@value' in raw) return raw['@value']
    return raw
  }
  return raw
}

async function loadSettings() {
  loading.value = true
  try {
    const result = await $SystemAPI.settingsList({ prefix: 'compose.' })
    // Only the upload limits are this page's; Save writes back what it loaded.
    for (const s of (result || []).filter(s => LIMIT.test(s.name))) {
      settings[s.name] = parseValue(s.value)
    }
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const values = Object.entries(settings).map(([name, value]) => ({
      name,
      value,
    }))

    await $SystemAPI.settingsUpdate({ values })
    $toast.toastSuccess(t('notification.settings.update.success'))
    capture()
    savedAt.value = new Date()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
