<template>
  <div v-if="loading" class="flex justify-center py-10">
    <ProgressSpinner />
  </div>

  <CEmptyState v-else-if="!app" data-test-id="record-missing">
    {{ $t('project.console.record.notFound') }}
  </CEmptyState>

  <div v-else class="flex flex-col" data-test-id="ca-record">
    <RecordHeader
      :title="app.name || $t(`${BASE}.untitled`)"
      :subtitle="$t(`${BASE}.kind`)"
      :icon="ICON"
      :tint="app.enabled ? 'teal' : 'gray'"
      :back-label="$t(`${BASE}.back`)"
      :delete-label="$t(`${BASE}.delete`)"
      :deletable="canDelete"
      :editable="canSave"
      :status="status"
      :saved-at="savedAt"
      :error="saveError"
      @back="back"
      @retry="save"
      @delete="remove"
    >
      <template #actions>
        <Button
          :label="$t(`${BASE}.save`)"
          icon="pi pi-save"
          size="small"
          :disabled="!dirty"
          :loading="status === 'saving'"
          data-test-id="ca-save"
          @click="save"
        />
      </template>
    </RecordHeader>

    <div class="p-5 flex flex-col gap-5">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <FormField id="ca-name" :label="$t(`${BASE}.name`)">
          <InputText id="ca-name" v-model="name" :disabled="!canUpdate" data-test-id="ca-name" />
        </FormField>
        <CInputToggleCard
          v-model="app.enabled"
          :label="$t(`${BASE}.enabled`)"
          :description="$t(`${BASE}.enabledHint`)"
          :disabled="!canUpdate"
          data-test-id="ca-enabled"
        />
        <FormField id="ca-description" :label="$t(`${BASE}.description`)" class="md:col-span-2">
          <Textarea
            id="ca-description"
            v-model="app.meta.description"
            rows="2"
            auto-resize
            :disabled="!canUpdate"
            data-test-id="ca-description"
          />
        </FormField>
      </div>

      <CustomAppBuilder
        v-model:draft="page.draft.value"
        v-model:declaration="page.declaration.value"
        :application="app"
        :source="page.source.value"
        :problem="page.problem.value"
        :editable="canEditSource"
        :namespace="namespace"
      />
    </div>
  </div>
</template>

<script setup>
import { cloneDeep, isEqual } from 'lodash-es'
import { system } from '@planetcrust/human-js'
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import CustomAppBuilder from '@/sections/app/components/CustomAppBuilder.vue'
import { useCustomAppSource } from '@/sections/app/customAppSource'
import { customAppUpdatePayload } from '../../config/customApps'
import FormField from '../shared/FormField.vue'
import RecordHeader from '../shared/RecordHeader.vue'

// One custom application of the shown version, open in Build › Custom web app:
// its name, description and enabled state, and its page through the shared
// builder, bound to the version's namespace. Save stores the application and
// then the page when it or the declaration changed. Writable while the version
// is a draft and the viewer may change the app.
const props = defineProps({
  project: { type: Object, required: true },
  applicationID: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['close', 'saved', 'deleted'])

const ICON = 'pi pi-window-maximize'
const BASE = 'project.console.customApps.editor'

const { CEmptyState, CInputToggleCard } = components
const { t } = useI18n()
const confirm = useConfirm()
const { confirmDelete } = useConfirmDelete()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)

const app = ref(null)
const loading = ref(true)
const status = ref('idle')
const savedAt = ref(null)
const saveError = ref(null)
const namespace = ref(null)
const baseline = ref(null)

const page = useCustomAppSource({
  application: app,
  $SystemAPI,
  t,
  namespace: () => namespace.value?.slug || '',
})

const canUpdate = computed(() => props.editable && !!app.value?.canUpdateApplication)
const canEditSource = computed(() => props.editable && !!app.value?.canManageSourceOnApplication)
const canSave = computed(() => canUpdate.value || canEditSource.value)
const canDelete = computed(() => props.editable && !!app.value?.canDeleteApplication)

// One name: the launcher's label follows the application's.
const name = computed({
  get: () => app.value?.name || '',
  set: v => {
    app.value.name = v
    app.value.unify.name = v
  },
})

const fields = () => ({
  name: app.value?.name,
  enabled: app.value?.enabled,
  description: app.value?.meta?.description || '',
})

const appChanged = computed(() => !!app.value && !isEqual(fields(), baseline.value))
const dirty = computed(() => appChanged.value || page.changed.value)

const capture = () => (baseline.value = cloneDeep(fields()))

// The version's namespace, which the page reads and nothing else.
const loadNamespace = async () => {
  const namespaceID = String(props.project?.config?.namespaceID || '')
  if (!namespaceID || namespaceID === '0') return (namespace.value = null)
  const ns = await $ComposeAPI.namespaceRead({ namespaceID }).catch(() => null)
  namespace.value = ns ? { namespaceID, slug: ns.slug } : null
}

const loadApp = async () => {
  const raw = await $SystemAPI.applicationRead({ applicationID: props.applicationID })
  const a = new system.Application(raw)
  a.meta = a.meta || {}
  a.unify = a.unify || {}
  app.value = a
}

onMounted(async () => {
  try {
    await Promise.all([loadApp(), loadNamespace()])
    await page.load()
    capture()
  } catch (err) {
    app.value = null
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
})

const save = async () => {
  if (!canSave.value || status.value === 'saving') return
  status.value = 'saving'
  saveError.value = null
  try {
    // The application first: the page is refused until it is a custom app.
    if (canUpdate.value && appChanged.value) {
      await $SystemAPI.applicationUpdate(customAppUpdatePayload(app.value))
    }
    if (canEditSource.value && page.changed.value) {
      await page.save()
    }
    await loadApp()
    await page.load()
    capture()
    status.value = 'saved'
    savedAt.value = new Date()
    emit('saved')
  } catch (err) {
    // What was typed stays in the editor to be fixed and saved again.
    status.value = 'error'
    saveError.value = err
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  }
}

const back = () => {
  if (!dirty.value) return emit('close')
  confirm.require({
    header: t('general.label.unsavedChanges'),
    message: t('general.editor.unsavedChanges'),
    acceptLabel: t(`${BASE}.leave`),
    rejectLabel: t(`${BASE}.stay`),
    accept: () => emit('close'),
  })
}

const remove = () =>
  confirmDelete({
    message: t(`${BASE}.deleteConfirm`, { name: app.value.name || t(`${BASE}.untitled`) }),
    onConfirm: async () => {
      try {
        await $SystemAPI.applicationDelete({ applicationID: props.applicationID })
        emit('deleted')
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })
</script>
