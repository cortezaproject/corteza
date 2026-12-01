<template>
  <CEditorSection
    id="records"
    icon="pi pi-table"
    :title="$t('ui.settings.editor.records.title')"
    :description="$t('ui.settings.editor.records.description')"
  >
    <CLoadingState v-if="!loaded" />
    <div v-else class="flex flex-col gap-4">
      <CFormSection :title="$t('ui.settings.editor.records.sidebar.title')" :columns="2">
        <CInputToggleCard
          v-model="sidebar.hideNamespaceList"
          :label="$t('ui.settings.editor.records.sidebar.hide-namespace-list')"
          data-test-id="records-hide-namespace-list"
        />
        <CInputToggleCard
          v-model="sidebar.hideNamespaceListLink"
          :label="$t('ui.settings.editor.records.sidebar.hide-namespace-list-link')"
        />
      </CFormSection>

      <CFormSection :title="$t('ui.settings.editor.records.record-toolbar.title')" :columns="2">
        <CInputToggleCard
          v-for="b in TOOLBAR"
          :key="b.key"
          v-model="toolbar[b.key]"
          :label="$t(`ui.settings.editor.records.record-toolbar.${b.label}`)"
          :data-test-id="`records-toolbar-${b.label}`"
        />
      </CFormSection>
    </div>
  </CEditorSection>
</template>

<script setup>
import { inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { useSectionBaseline } from './sectionBaseline'

const { CEditorSection, CLoadingState } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const SIDEBAR = 'compose.ui.sidebar'
const RECORD_TOOLBAR = 'compose.ui.record-toolbar'

// The record toolbar's buttons, by setting field and label key
const TOOLBAR = [
  { key: 'hideSubmit', label: 'hide-submit' },
  { key: 'hideDelete', label: 'hide-delete' },
  { key: 'hideEdit', label: 'hide-edit' },
  { key: 'hideNew', label: 'hide-new' },
  { key: 'hideClone', label: 'hide-clone' },
  { key: 'hideBack', label: 'hide-back' },
]

const loaded = ref(false)

const sidebar = reactive({ hideNamespaceList: false, hideNamespaceListLink: false })
const toolbar = reactive(Object.fromEntries(TOOLBAR.map(b => [b.key, false])))

// The settings this section writes, as the Appearance page saves them.
const values = () => [
  { name: SIDEBAR, value: { ...sidebar } },
  { name: RECORD_TOOLBAR, value: { ...toolbar } },
]

const { dirty, saved, settle } = useSectionBaseline(values)

async function loadSettings() {
  try {
    const result = await $SystemAPI.settingsList({ prefix: 'compose.ui.' })
    for (const s of result || []) {
      if (s.name === SIDEBAR && s.value) Object.assign(sidebar, s.value)
      if (s.name === RECORD_TOOLBAR && s.value) Object.assign(toolbar, s.value)
    }
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.records.fetch.error'))(e)
  } finally {
    settle()
    loaded.value = true
  }
}

onMounted(() => loadSettings())

defineExpose({ values, saved, dirty, loaded })
</script>
