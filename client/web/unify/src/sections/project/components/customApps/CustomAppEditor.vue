<template>
  <CLoadingState v-if="loading" />

  <PanelMissing v-else-if="!app" :back-label="$t(`${BASE}.back`)" @back="$emit('close')" />

  <div v-else class="flex flex-col" data-test-id="ca-panel">
    <PanelHeader
      :title="app.name || $t(`${BASE}.untitled`)"
      :subtitle="markdownLine(app.meta.description) || $t(`${BASE}.kind`)"
      :icon="tile.icon"
      :tint="tile.hue"
      :back-label="$t(`${BASE}.back`)"
      :delete-label="$t(`${BASE}.delete`)"
      :deletable="canDelete"
      :editable="canSave"
      savable
      :save-label="$t(`${BASE}.save`)"
      save-test-id="ca-save"
      :dirty="dirty"
      :status="status"
      :saved-at="savedAt"
      :error="saveError"
      @back="$emit('close')"
      @save="save"
      @delete="remove"
    />

    <PanelBody class="flex flex-col gap-5" data-test-id="ca-body">
      <CPanel>
        <CFormSection :columns="2">
          <CFormGroup input-id="ca-name" :label="$t(`${BASE}.name`)">
            <InputText id="ca-name" v-model="name" :disabled="!canUpdate" data-test-id="ca-name" />
          </CFormGroup>
          <CInputToggleCard
            v-model="app.enabled"
            :label="$t(`${BASE}.enabled`)"
            :description="$t(`${BASE}.enabledHint`)"
            :disabled="!canUpdate"
            data-test-id="ca-enabled"
          />
          <CFormGroup
            input-id="ca-description"
            :label="$t(`${BASE}.description`)"
            class="md:col-span-2"
          >
            <MarkdownTextarea
              id="ca-description"
              :html="false"
              v-model="app.meta.description"
              :rows="2"
              :disabled="!canUpdate"
              data-test-id="ca-description"
            />
          </CFormGroup>
          <ItemTileInput
            :icon="app.meta.icon"
            :color="app.meta.color"
            :disabled="!canUpdate"
            test-id="ca"
            class="md:col-span-2"
            @update:icon="app.meta.icon = $event || undefined"
            @update:color="app.meta.color = $event || undefined"
          />
          <CFormGroup
            :label="$t('general.resourceLabels.field.label')"
            :description="$t('general.resourceLabels.field.help')"
            class="md:col-span-2"
          >
            <CInputLabel
              v-model="app.labels"
              :projectID="project.projectID"
              :disabled="!canUpdate"
              data-test-id="ca-labels"
            />
          </CFormGroup>
        </CFormSection>
      </CPanel>

      <CPanel>
        <CustomAppBuilder
          v-model:draft="page.draft.value"
          v-model:declaration="page.declaration.value"
          :application="app"
          :source="page.source.value"
          :problem="page.problem.value"
          :editable="canEditSource"
          :namespace="namespace"
        />
      </CPanel>
    </PanelBody>
  </div>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { cloneDeep, isEqual } from 'lodash-es'
import { markdownLine, system } from '@planetcrust/human-js'
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import { cardTile } from '@/utils/itemNav'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CustomAppBuilder from '@/sections/app/components/CustomAppBuilder.vue'
import { useCustomAppSource } from '@/sections/app/customAppSource'
import { customAppUpdatePayload } from '../../config/customApps'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'

// One custom application of the shown version, open in Build › Custom apps:
// its name, description and enabled state, and its page through the shared
// builder, bound to the version's namespace. Save stores the application and
// then the page when it or the declaration changed; leaving with unsaved
// changes asks first. Writable while the version
// is a draft and the viewer may change the app.
const props = defineProps({
  project: { type: Object, required: true },
  applicationID: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['close', 'saved', 'deleted'])

// The app's tile: its own icon and colour, else the application kind's; gray
// while it is disabled.
const tile = computed(() =>
  cardTile({
    icon: app.value?.meta?.icon,
    color: app.value?.meta?.color,
    kind: 'system:application',
    active: !!app.value?.enabled,
  }),
)
const BASE = 'project.console.customApps.editor'

const { CInputLabel, CInputToggleCard, CLoadingState, CPanel } = components
const { t } = useI18n()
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
  icon: app.value?.meta?.icon || '',
  color: app.value?.meta?.color || '',
  labels: { ...(app.value?.labels || {}) },
})

const appChanged = computed(() => !!app.value && !isEqual(fields(), baseline.value))
const dirty = computed(() => appChanged.value || page.changed.value)

const capture = () => (baseline.value = cloneDeep(fields()))

useUnsavedGuard(dirty)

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
