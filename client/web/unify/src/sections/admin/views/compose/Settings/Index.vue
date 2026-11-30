<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('compose.settings.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CViewContainer scroll width="sections">
      <CPageHeader
        resource="console:compose"
        :title="$t('compose.settings.editor.title')"
        :description="$t('compose.settings.editor.description')"
        data-test-id="records-files-header"
      />

      <CEditorSections>
        <!-- Governance -->
        <CEditorSection
          id="governance"
          icon="pi pi-shield"
          :title="$t('compose.settings.editor.group.governance')"
          :description="$t('compose.settings.editor.group.governanceDescription')"
          data-test-id="compose-settings-governance"
        >
          <CInputToggleCard
            v-model="settings['compose.namespace.governed-only']"
            :label="$t('compose.settings.editor.governance.governed-only.label')"
            :description="$t('compose.settings.editor.governance.governed-only.description')"
            :hint="$t('compose.settings.editor.governance.governed-only.hint')"
            data-test-id="compose-settings-governed-only"
          />
        </CEditorSection>

        <!-- Basic / Attachments -->
        <CEditorSection
          id="general"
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
              :description="
                $t('compose.settings.editor.basic.attachments.type.namespaceDescription')
              "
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
              <InputNumber
                v-model="settings['compose.record.attachments.max-size']"
                class="w-full"
              />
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

        <!-- User Interface -->
        <CEditorSection
          id="ui"
          icon="pi pi-desktop"
          :title="$t('compose.settings.editor.ui.title')"
          :description="$t('compose.settings.editor.ui.description')"
        >
          <!-- Sidebar -->
          <h5 class="text-sm font-semibold mb-2">
            {{ $t('compose.settings.editor.ui.sidebar.title') }}
          </h5>
          <CFormSection :columns="2" class="mb-4">
            <CInputToggleCard
              v-model="sidebar.hideNamespaceList"
              :label="$t('compose.settings.editor.ui.sidebar.hide-namespace-list')"
            />
            <CInputToggleCard
              v-model="sidebar.hideNamespaceListLink"
              :label="$t('compose.settings.editor.ui.sidebar.hide-namespace-list-link')"
            />
          </CFormSection>

          <Divider />

          <!-- Record Toolbar -->
          <h5 class="text-sm font-semibold mb-2">
            {{ $t('compose.settings.editor.ui.record-toolbar.title') }}
          </h5>
          <CFormSection :columns="2">
            <CInputToggleCard
              v-model="recordToolbar.hideSubmit"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-submit')"
            />
            <CInputToggleCard
              v-model="recordToolbar.hideDelete"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-delete')"
            />
            <CInputToggleCard
              v-model="recordToolbar.hideEdit"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-edit')"
            />
            <CInputToggleCard
              v-model="recordToolbar.hideNew"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-new')"
            />
            <CInputToggleCard
              v-model="recordToolbar.hideClone"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-clone')"
            />
            <CInputToggleCard
              v-model="recordToolbar.hideBack"
              :label="$t('compose.settings.editor.ui.record-toolbar.hide-back')"
            />
          </CFormSection>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEditorSection, CEditorSections, CLoadingState, CPageHeader, CViewContainer } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)
const settings = reactive({})

// UI sub-objects
const sidebar = reactive({
  hideNamespaceList: false,
  hideNamespaceListLink: false,
})

const recordToolbar = reactive({
  hideSubmit: false,
  hideDelete: false,
  hideEdit: false,
  hideNew: false,
  hideClone: false,
  hideBack: false,
})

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
    for (const s of result || []) {
      settings[s.name] = parseValue(s.value)
    }

    // Hydrate UI sub-objects
    const sidebarData = settings['compose.ui.sidebar'] || {}
    Object.assign(sidebar, sidebarData)

    const toolbarData = settings['compose.ui.record-toolbar'] || {}
    Object.assign(recordToolbar, toolbarData)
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

    // Merge UI sub-objects back
    values.push(
      { name: 'compose.ui.sidebar', value: { ...sidebar } },
      { name: 'compose.ui.record-toolbar', value: { ...recordToolbar } },
    )

    await $SystemAPI.settingsUpdate({ values })
    $toast.toastSuccess(t('notification.settings.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
