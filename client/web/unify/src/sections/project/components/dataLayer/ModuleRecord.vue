<template>
  <div class="flex flex-col" data-test-id="dl-record">
    <RecordHeader
      :title="draft.module.name"
      :subtitle="$t('project.console.dataLayer.subtitle', { count: fields.length }, fields.length)"
      icon="pi pi-database"
      tint="indigo"
      :back-label="$t('project.console.dataLayer.back')"
      back-test-id="dl-back"
      :editable="canEdit"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="$emit('back')"
      @retry="autosave.retry"
    >
      <template #title>
        <InputText
          v-if="renaming"
          ref="nameInput"
          v-model="nameEntry"
          size="small"
          class="w-full max-w-md"
          :aria-label="$t('project.console.dataLayer.moduleName')"
          data-test-id="dl-module-name-input"
          @keydown.enter.prevent="commitName"
          @keydown.esc.prevent="renaming = false"
          @blur="commitName"
        />
        <button
          v-else-if="canEdit"
          v-tooltip.bottom="$t('project.console.dataLayer.rename')"
          type="button"
          class="max-w-full whitespace-normal break-words text-left hover:underline"
          data-test-id="dl-module-name"
          @click="startRename"
        >
          {{ draft.module.name }}
        </button>
        <span v-else data-test-id="dl-module-name">{{ draft.module.name }}</span>
      </template>
      <template #tags>
        <StatusPill data-test-id="dl-record-count">
          {{ $t('project.console.dataLayer.fieldCount', { count: fields.length }, fields.length) }}
        </StatusPill>
        <CPill
          variant="outline"
          :tone="relations ? 'blue' : 'plain'"
          data-test-id="dl-record-relations"
        >
          {{ $t('project.console.dataLayer.relations', { count: relations }, relations) }}
        </CPill>
        <StatusPill
          :tone="VERSION_TONE[version.state]"
          :icon="VERSION_ICON[version.state]"
          data-test-id="dl-record-version"
        >
          {{ version.label }} · {{ versionState }}
        </StatusPill>
      </template>
    </RecordHeader>

    <div class="p-5 flex flex-col gap-4 max-w-6xl">
      <CompanionBanner flow="3.1" :project="project" />
      <section class="bg-surface border border-surface rounded-xl overflow-hidden">
        <RecordTabs v-model="tab" :tabs="tabs" test-id="dl" />
        <div v-if="tab === 'fields'" role="tabpanel" data-test-id="dl-fields">
          <p v-if="!fields.length" class="px-4 py-3 text-sm text-muted-color">
            {{ $t('project.console.dataLayer.noFields') }}
          </p>
          <FieldRow
            v-for="f in fields"
            :key="keyOf(f)"
            class="first:border-t-0"
            :field="f"
            :modules="modules"
            :editable="canEdit"
            :open="canEdit && editing === keyOf(f)"
            :unique-mode="uniqueMode(draft.module, f)"
            @open="editing = keyOf(f)"
            @close="editing = ''"
            @label="setLabel(f, $event)"
            @kind="setKind(f, $event)"
            @multi="setMulti(f, $event)"
            @target="setTarget(f, $event)"
            @options="setOptions(f, $event)"
            @unique="setUnique(f, $event)"
            @delete="removeField(f)"
          />
          <div v-if="canEdit" class="px-4 py-3 border-t border-surface">
            <Button
              :label="$t('project.console.dataLayer.addField')"
              icon="pi pi-plus"
              size="small"
              severity="secondary"
              data-test-id="dl-add-field"
              @click="addField"
            />
          </div>
        </div>
        <RuleTab
          v-else
          role="tabpanel"
          :module="draft.module"
          :tab="tab"
          :editable="canEdit"
          @change="save"
        />
      </section>
    </div>
  </div>
</template>

<script setup>
import { compose, NoID } from '@planetcrust/human-js'
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, nextTick, ref, toRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRecordAutosave } from '../../composables/useRecordAutosave'
import {
  RULE_TABS,
  renameInRules,
  ruleCount,
  setUniqueMode,
  uniqueMode,
} from '../../config/dataLayerRules'
import {
  moduleSnapshot,
  newField,
  relabelledFieldName,
  relationCount,
  userFields,
  withKind,
  withSelectValues,
} from '../../config/dataLayer'
import { toVersion, VERSION_ICON, VERSION_TONE } from '../../stores/console'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import RecordTabs from '../shared/RecordTabs.vue'
import StatusPill from '../StatusPill.vue'
import FieldRow from './FieldRow.vue'
import RuleTab from './RuleTab.vue'

// One module of the Data Layer: its name, field count, relations and the
// version it belongs to, then its fields and their sanitization, validation
// and formatting rules, a tab each. On an editable version the name, every
// field and every rule edit in place and each change saves the whole module;
// a refused save puts the module back as it was last saved.
const props = defineProps({
  module: { type: compose.Module, required: true },
  modules: { type: Array, default: () => [] },
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

const { CPill } = components

const emit = defineEmits(['saved', 'back'])

const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()

const canEdit = computed(() => props.editable && !!props.module.canUpdateModule)

const version = computed(() => toVersion(props.project))
const versionState = computed(() =>
  version.value.state === 'active'
    ? t('project.console.version.current')
    : t(`project.console.version.${version.value.state}`),
)

// The edited copy of the module, keyed by its ID for the autosave.
const wrap = m => ({ id: m.moduleID, module: m.clone() })
const draft = ref(wrap(props.module))

const fields = computed(() => userFields(draft.value.module))
const relations = computed(() => relationCount(draft.value.module))

const tab = ref('fields')

const tabs = computed(() => [
  { key: 'fields', label: t('project.console.dataLayer.tabs.fields'), count: fields.value.length },
  ...RULE_TABS.map(key => ({
    key,
    label: t(`project.console.dataLayer.tabs.${key}`),
    count: ruleCount(draft.value.module, key),
  })),
])

// Saves the module, then gives fields that were new the IDs the server
// assigned, so the next save updates them rather than adding them again.
const write = async ({ module: m }) => {
  const saved = new compose.Module(await $ComposeAPI.moduleUpdate(m.clone()))
  for (const f of m.fields) {
    if (f.fieldID && f.fieldID !== NoID) continue
    f.fieldID = saved.fields.find(s => s.name === f.name)?.fieldID || f.fieldID
  }
  m.updatedAt = saved.updatedAt
  emit('saved', saved)
  return { id: saved.moduleID }
}

// Puts the module back as last saved; each field keeps its row, so an open
// row stays open.
const revert = () => {
  const was = draft.value.module.fields
  draft.value = wrap(props.module)
  const same = (a, b) =>
    a.fieldID && a.fieldID !== NoID ? a.fieldID === b.fieldID : a.name === b.name
  for (const f of draft.value.module.fields) {
    const old = was.find(o => same(o, f))
    if (old) keys.set(toRaw(f), keyOf(old))
  }
  autosave.reset()
}

const autosave = useRecordAutosave({
  draft,
  editable: canEdit,
  snapshot: d => moduleSnapshot(d.module),
  write,
  meta: [],
  onError: err => {
    $toast?.toastErrorHandler(t('project.console.dataLayer.saveFailed'))(err)
    revert()
  },
})
const { status: saveStatus, savedAt, error: saveError } = autosave
const save = () => autosave.commit()

// The module as opened counts as saved, so leaving it untouched writes nothing.
autosave.reset()

// Whether the module holds records; taken to until the count is read.
const hasRecords = ref(true)

const readHasRecords = async () => {
  hasRecords.value = true
  const { namespaceID, moduleID } = props.module
  try {
    const { set = [] } =
      (await $ComposeAPI.recordList({ namespaceID, moduleID, limit: 1, deleted: 1 })) || {}
    if (props.module.moduleID === moduleID) hasRecords.value = !!(set || []).length
  } catch {
    hasRecords.value = true
  }
}

readHasRecords()

watch(
  () => props.module.moduleID,
  () => {
    draft.value = wrap(props.module)
    editing.value = ''
    tab.value = 'fields'
    autosave.reset()
    readHasRecords()
  },
)

// --- module name -------------------------------------------------------------

const renaming = ref(false)
const nameEntry = ref('')
const nameInput = ref(null)

const startRename = async () => {
  nameEntry.value = draft.value.module.name
  renaming.value = true
  await nextTick()
  nameInput.value?.$el?.focus()
  nameInput.value?.$el?.select()
}

// An empty name is refused: the last one stays.
const commitName = () => {
  if (!renaming.value) return
  renaming.value = false
  const name = nameEntry.value.trim()
  if (!name || name === draft.value.module.name) return
  draft.value.module.name = name
  save()
}

// --- fields -------------------------------------------------------------------

// The field row open for editing, by row key.
const editing = ref('')

// Row keys that stay with a field while its name and kind change.
const keys = new WeakMap()
let lastKey = 0
const keyOf = field => {
  const f = toRaw(field)
  if (!keys.has(f)) keys.set(f, `field-${++lastKey}`)
  return keys.get(f)
}

const indexOf = f => draft.value.module.fields.indexOf(f)

// A new field takes its key from its first label while the module holds no
// records.
const setLabel = (f, label) => {
  const was = f.name
  f.name = relabelledFieldName(f, label, draft.value.module, {
    hasRecords: hasRecords.value,
    defaultLabel: t('project.console.dataLayer.newField'),
  })
  renameInRules(draft.value.module, was, f.name)
  f.label = label
  save()
}

const setKind = (f, kind) => {
  const next = withKind(f, kind)
  keys.set(toRaw(next), keyOf(f))
  draft.value.module.fields.splice(indexOf(f), 1, next)
  save()
}

const setMulti = (f, multi) => {
  f.isMulti = multi
  save()
}

const setTarget = (f, moduleID) => {
  f.options.moduleID = moduleID || NoID
  save()
}

const setUnique = (f, mode) => {
  setUniqueMode(draft.value.module, f, mode)
  save()
}

const setOptions = (f, values) => {
  f.options.options = withSelectValues(f, values)
  save()
}

const removeField = f =>
  confirmDelete({
    message: t('project.console.dataLayer.deleteFieldConfirm', { label: f.label || f.name }),
    acceptProps: { 'data-test-id': 'dl-field-delete-confirm' },
    onConfirm: () => {
      const at = indexOf(f)
      if (at < 0) return
      setUniqueMode(draft.value.module, f, '')
      draft.value.module.fields.splice(at, 1)
      editing.value = ''
      save()
    },
  })

const addField = () => {
  const f = newField(t('project.console.dataLayer.newField'), draft.value.module)
  draft.value.module.fields.push(f)
  editing.value = keyOf(f)
  save()
}
</script>
