<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('compose.settings.projects.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CEditorSections class="flex-1 min-h-0 w-full p-4 md:p-6">
      <template #toolbar>
        <CPageHeader
          resource="console:projects"
          :title="$t('compose.settings.projects.title')"
          :description="$t('compose.settings.projects.description')"
          data-test-id="projects-header"
        />
      </template>

      <CEditorSection
        id="governance"
        icon="pi pi-shield"
        :title="$t('compose.settings.editor.group.governance')"
        :description="$t('compose.settings.editor.group.governanceDescription')"
        data-test-id="compose-settings-governance"
      >
        <CInputToggleCard
          v-model="governedOnly"
          :label="$t('compose.settings.editor.governance.governed-only.label')"
          :description="$t('compose.settings.editor.governance.governed-only.description')"
          :hint="$t('compose.settings.editor.governance.governed-only.hint')"
          data-test-id="compose-settings-governed-only"
        />
      </CEditorSection>
    </CEditorSections>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        data-test-id="projects-save"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEditorSection, CEditorSections, CLoadingState, CPageHeader } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const KEY = 'compose.namespace.governed-only'

const loading = ref(false)
const saving = ref(false)
const governedOnly = ref(false)

async function loadSettings() {
  loading.value = true
  try {
    const result = await $SystemAPI.settingsList({ prefix: KEY })
    const raw = (result || []).find(s => s.name === KEY)?.value
    governedOnly.value = !!(raw && typeof raw === 'object' && '@value' in raw ? raw['@value'] : raw)
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({ values: [{ name: KEY, value: governedOnly.value }] })
    $toast.toastSuccess(t('notification.settings.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
