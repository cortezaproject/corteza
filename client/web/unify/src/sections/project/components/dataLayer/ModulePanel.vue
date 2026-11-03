<template>
  <div class="flex flex-col" data-test-id="dl-panel">
    <PanelHeader
      :title="draft.module.name || $t('project.console.dataLayer.untitledModule')"
      :subtitle="subtitle"
      :icon="identity.icon"
      :tint="identity.hue"
      :back-label="$t('project.console.dataLayer.back')"
      back-test-id="dl-back"
      :editable="canEdit"
      savable
      :can-save="!!draft.module.name.trim()"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="$emit('back')"
      @save="save"
    >
      <template #tags>
        <StatusPill data-test-id="dl-panel-count">
          {{ $t('project.console.dataLayer.fieldCount', { count: fields.length }, fields.length) }}
        </StatusPill>
        <CPill
          variant="outline"
          :tone="relations ? 'blue' : 'plain'"
          data-test-id="dl-panel-relations"
        >
          {{ $t('project.console.dataLayer.relations', { count: relations }, relations) }}
        </CPill>
        <StatusPill
          :tone="VERSION_TONE[version.state]"
          :icon="VERSION_ICON[version.state]"
          data-test-id="dl-panel-version"
        >
          {{ version.label }} · {{ versionState }}
        </StatusPill>
      </template>
      <template #tabs>
        <PanelTabs v-model="tab" :tabs="tabs" test-id="dl" />
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <CompanionBanner flow="3.1" :project="project" />
      <CPanel v-if="tab === 'details'" role="tabpanel" data-test-id="dl-details">
        <div class="grid gap-4 md:grid-cols-2">
          <CFormGroup input-id="dl-module-name" :label="$t('project.console.dataLayer.moduleName')">
            <InputText
              id="dl-module-name"
              v-model="draft.module.name"
              :disabled="!canEdit"
              :invalid="!draft.module.name.trim()"
              data-test-id="dl-module-name"
            />
          </CFormGroup>
          <CFormGroup
            input-id="dl-module-description"
            :label="$t('project.console.dataLayer.moduleDescription')"
            class="md:col-span-2"
          >
            <MarkdownTextarea
              id="dl-module-description"
              :html="false"
              v-model="description"
              :rows="2"
              :disabled="!canEdit"
              :placeholder="$t('project.console.dataLayer.moduleDescriptionPlaceholder')"
              data-test-id="dl-module-description"
            />
          </CFormGroup>
          <CFormGroup
            :label="$t('general.resourceLabels.field.label')"
            :description="$t('general.resourceLabels.field.help')"
            class="md:col-span-2"
            data-test-id="dl-module-labels"
          >
            <CInputLabel
              v-model="draft.module.labels"
              :projectID="project.projectID"
              :disabled="!canEdit"
            />
          </CFormGroup>
          <div class="md:col-span-2 grid gap-4 md:grid-cols-2" data-test-id="dl-module-identity">
            <CInputIconColor
              :icon="identity.icon"
              :color="identity.hue"
              :icons="MODULE_ICONS"
              :icon-label="$t('project.console.dataLayer.moduleIcon')"
              :color-label="$t('project.console.dataLayer.moduleColor')"
              :allow-none-color="false"
              :disabled="!canEdit"
              icon-test-id="dl-module-icon"
              color-test-id="dl-module-hue"
              @update:icon="setUi({ icon: $event })"
              @update:color="setUi({ hue: $event })"
            />
            <div v-if="canEdit && hasStoredUi" class="md:col-span-2">
              <Button
                v-if="canEdit && hasStoredUi"
                :label="$t('project.console.dataLayer.identityReset')"
                size="small"
                variant="text"
                data-test-id="dl-module-identity-reset"
                @click="setUi({ icon: '', hue: '' })"
              />
            </div>
          </div>
        </div>
      </CPanel>
      <CPanel flush v-else class="min-h-[28rem]">
        <div v-if="tab === 'fields'" role="tabpanel" data-test-id="dl-fields">
          <p v-if="!fields.length" class="px-4 py-3 text-sm text-muted-color">
            {{ $t('project.console.dataLayer.noFields') }}
          </p>
          <div v-if="canEdit" class="flex items-center px-4 py-3">
            <Button
              :label="$t('project.console.dataLayer.addField')"
              icon="pi pi-plus"
              size="small"
              data-test-id="dl-add-field"
              @click="addField"
            />
          </div>
          <div
            v-if="fields.length"
            :class="{ 'border-t': canEdit }"
            class="hidden md:grid gap-x-4 px-4 py-3 border-b border-surface bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.9fr)_minmax(10rem,1.6fr)_minmax(7rem,0.9fr)_minmax(10rem,1.4fr)_minmax(7rem,auto)_minmax(8rem,auto)]"
            data-test-id="dl-fields-header"
          >
            <span>{{ $t('project.console.dataLayer.field.columns.field') }}</span>
            <span>{{ $t('project.console.dataLayer.field.columns.kind') }}</span>
            <span>{{ $t('project.console.dataLayer.field.columns.values') }}</span>
            <span>{{ $t('project.console.dataLayer.field.columns.default') }}</span>
            <span>{{ $t('project.console.dataLayer.field.columns.calculated') }}</span>
            <span class="text-right">
              {{ $t('project.console.dataLayer.field.columns.unique') }}
            </span>
            <span class="text-right">
              {{ $t('project.console.dataLayer.field.columns.sensitivity') }}
            </span>
          </div>
          <FieldRow
            v-for="f in fields"
            :key="keyOf(f)"
            :field="f"
            :modules="modules"
            :editable="canEdit"
            :unique-mode="uniqueMode(draft.module, f)"
            :sensitivity="fieldSensitivity(sensitiveData, draft.module, f)"
            :sensitivity-hidden="!readsData"
            @open="openField(f)"
            @sensitivity="sensitivityField = f"
          />
        </div>
        <RuleTab
          v-else
          role="tabpanel"
          :module="draft.module"
          :tab="tab"
          :editable="canEdit"
          @open="openField"
          @add-rule="(f, start) => (ruleDialog = { field: f, ...start })"
        />
      </CPanel>
      <RuleDialog
        :field="ruleDialog?.field || null"
        :module="draft.module"
        :tab="ruleDialog?.tab || ''"
        :preset="ruleDialog?.preset || ''"
        @add="addFromRow"
        @close="ruleDialog = null"
      />
      <FieldDialog
        :field="editingField"
        :modules="modules"
        :module="draft.module"
        :unique-mode="editingField ? uniqueMode(draft.module, editingField) : ''"
        @apply="applyField(editingField, $event)"
        :is-new="!!editingField && fresh === editing"
        :kind-locked="hasRecords && isSaved(editingField)"
        @delete="removeField(editingField)"
        @close="closeField"
      />
      <FieldSensitivityDialog
        :field="sensitivityField"
        :module="draft.module"
        :entry="
          sensitivityField ? fieldSensitivity(sensitiveData, draft.module, sensitivityField) : null
        "
        :members="members"
        @close="sensitivityField = null"
      />
      <CConsequencesDialog
        v-bind="consequences.dialog"
        :link-of="useLink"
        @confirm="consequences.onConfirm"
        @discard="consequences.onDiscard"
      />
    </PanelBody>
  </div>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { compose, NoID } from '@planetcrust/human-js'
import { components, isHue, useConfirmDelete, useModuleConsequences } from '@planetcrust/human-vue'
import { computed, inject, ref, toRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { usePanelSave } from '../../composables/usePanelSave'
import { useSectionRead } from '../../composables/useAreaCapability'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import {
  addRule,
  RULE_TABS,
  renameInRules,
  ruleCount,
  setUniqueMode,
  uniqueMode,
} from '../../config/dataLayerRules'
import {
  MODULE_ICONS,
  moduleIdentity,
  moduleSnapshot,
  newField,
  relabelledFieldName,
  relationCount,
  userFields,
  withKind,
  allowsMulti,
  DEFAULT_KINDS,
  defaultValueFor,
  withModuleUi,
  withSelectOptions,
} from '../../config/dataLayer'
import { consequenceUseLink } from '../../config/consequenceLinks'
import { fieldSensitivity } from '../../config/sensitiveData'
import { toVersion, VERSION_ICON, VERSION_TONE } from '../../stores/console'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import StatusPill from '../StatusPill.vue'
import FieldDialog from './FieldDialog.vue'
import FieldRow from './FieldRow.vue'
import FieldSensitivityDialog from './FieldSensitivityDialog.vue'
import RuleDialog from './RuleDialog.vue'
import RuleTab from './RuleTab.vue'

// One module of the Data Layer: its name, colour, description, labels and
// icon, field count, relations and the version it belongs to, then its fields
// and their sanitization, validation and formatting rules, a tab each. On an
// editable version all of it edits in place and Save writes the whole module.
const props = defineProps({
  module: { type: compose.Module, required: true },
  modules: { type: Array, default: () => [] },
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  // The project's Sensitive Data Registry entries, which classify its fields.
  sensitiveData: { type: Array, default: () => [] },
})

const { CConsequencesDialog, CInputIconColor, CInputLabel, CPanel, CPill } = components

// Whether the viewer's project roles read the Sensitive Data Registry; a
// field's level shows as restricted when they do not.
const readsData = useSectionRead(() => props.project, REGISTER_SECTIONS.sensitiveData)

// The field whose register summary is open.
const sensitivityField = ref(null)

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

// The edited copy of the module, keyed by its ID.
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
  { key: 'details', label: t('project.console.dataLayer.tabs.details') },
])

// Saves the module, then gives fields that were new the IDs the server
// assigned, so the next save updates them rather than adding them again.
const write = async ({ module: m }) => {
  const saved = new compose.Module(
    await $ComposeAPI.moduleUpdate(
      Object.assign(m.clone(), { confirmConsequences: confirmed, fixUses: !!fixUses }),
    ),
  )
  removed.clear()
  confirmed = false
  fixUses = null
  for (const f of m.fields) {
    if (f.fieldID && f.fieldID !== NoID) continue
    f.fieldID = saved.fields.find(s => s.name === f.name)?.fieldID || f.fieldID
  }
  m.updatedAt = saved.updatedAt
  emit('saved', saved)
  return { id: saved.moduleID }
}

const saving = usePanelSave({
  draft,
  editable: canEdit,
  snapshot: d => moduleSnapshot(d.module),
  write,
  onError: err => $toast?.toastErrorHandler(t('project.console.dataLayer.saveFailed'))(err),
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving
const save = () => saving.save()

// The module as opened counts as saved.
saving.reset()

// Stored in the module's meta, beside what Compose keeps there.
const description = computed({
  get: () => draft.value.module.meta?.description || '',
  set: v => (draft.value.module.meta = { ...draft.value.module.meta, description: v }),
})

// Its icon and hue as the cards show them: the stored ones, or the guessed
// ones until a person picks.
const identity = computed(() => moduleIdentity(draft.value.module, isHue))
const hasStoredUi = computed(() => {
  const ui = draft.value.module.meta?.ui || {}
  return !!(ui.icon || ui.hue)
})

const setUi = ui => {
  draft.value.module.meta = withModuleUi(draft.value.module.meta, ui)
}

// Its description, or its handle without one; the counts are the header's
// tags already.
const subtitle = computed(
  () =>
    description.value.trim() ||
    t('project.console.dataLayer.handle', { handle: draft.value.module.handle }),
)

// Whether the module holds records, or on a draft its live version does, as
// the server reports it; taken to until it is read.
const hasRecords = ref(true)

const readHasRecords = async () => {
  hasRecords.value = true
  const { namespaceID, moduleID } = props.module
  try {
    const read = (await $ComposeAPI.moduleRead({ namespaceID, moduleID })) || {}
    if (props.module.moduleID === moduleID) hasRecords.value = !!read.hasRecords
  } catch {
    hasRecords.value = true
  }
}

readHasRecords()

watch(
  () => props.module.moduleID,
  () => {
    draft.value = wrap(props.module)
    removed.clear()
    confirmed = false
    fixUses = null
    editing.value = ''
    tab.value = 'fields'
    saving.reset()
    readHasRecords()
  },
)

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
}

const setKind = (f, kind) => {
  const next = withKind(f, kind)
  keys.set(toRaw(next), keyOf(f))
  draft.value.module.fields.splice(indexOf(f), 1, next)
}

const setMulti = (f, multi) => {
  f.isMulti = multi
}

const setTarget = (f, moduleID) => {
  f.options.moduleID = moduleID || NoID
}

const setUnique = (f, mode) => {
  setUniqueMode(draft.value.module, f, mode)
}

// The field open in its dialog, by row key.
const editingField = computed(
  () => (editing.value && fields.value.find(f => keyOf(f) === editing.value)) || null,
)

// Whether a field has been written to the server.
const isSaved = f => !!f?.fieldID && f.fieldID !== NoID

// Writes what the dialog applied onto the field; a new kind remakes the field
// first, so everything after lands on the remade one. A saved Select field
// losing options asks what happens to their records first.
const applyField = async (field, d) => {
  let f = field
  if (!f) return
  const moves = await movesOfRemovedOptions(f, d)
  if (!moves) return
  if (d.kind !== f.kind) {
    const at = indexOf(f)
    setKind(f, d.kind)
    f = draft.value.module.fields[at]
  }
  const { value, ...expressions } = f.expressions || {}
  const calculated = d.calculated.trim()
  f.expressions = { ...expressions, ...d.rules, ...(calculated ? { value: calculated } : {}) }
  if (d.label !== f.label) setLabel(f, d.label)
  if (f.kind === 'Record') setTarget(f, d.moduleID)
  if (allowsMulti(f.kind)) setMulti(f, d.isMulti)
  f.isRequired = d.isRequired
  if (d.unique !== uniqueMode(draft.value.module, f)) setUnique(f, d.unique)
  if (f.kind === 'Select') {
    f.options.options = withSelectOptions(f, d.options)
    if (Object.keys(moves).length) {
      f.options.optionMoves = { ...(f.options.optionMoves || {}), ...moves }
    }
  }
  if (DEFAULT_KINDS.includes(f.kind)) f.defaultValue = defaultValueFor(d.default)
  fresh.value = ''
  editing.value = ''
}

// Saved fields removed from the draft, by ID; the next save drops them.
const removed = new Map()

// Whether the draft holds a change whose cost was confirmed, which the next
// save carries.
let confirmed = false

// Whether the next save takes its dropped fields out of the lists naming them:
// only when every field removal that offered it asked for it, null before any
// offered it.
let fixUses = null

// Where the values of the options an Apply removes from saved Select field f
// go, by option, once the person said; {} when none is removed or nothing
// holds them, null when they discarded.
const movesOfRemovedOptions = async (f, d) => {
  if (!isSaved(f) || f.kind !== 'Select' || d.kind !== 'Select') return {}
  const next = withSelectOptions(f, d.options)
  const keeps = new Set(next.map(o => o.value))
  const gone = (f.options.options || []).filter(o => !keeps.has(o.value)).length
  if (!gone) return {}

  const { namespaceID, moduleID } = draft.value.module
  const candidate = { ...toRaw(f), options: { ...f.options, options: next } }
  const fields = [
    ...draft.value.module.fields.map(o => (o === f ? candidate : o)),
    ...removed.values(),
  ]
  let decision
  try {
    decision = await consequences.ask({
      namespaceID,
      moduleID,
      fields,
      title: t(
        'general.editor.consequences.title.options',
        { label: f.label || f.name, count: gone },
        gone,
      ),
      action: 'apply',
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('general.editor.consequences.failed'))(err)
    return null
  }
  if (!decision.go) return null
  if (decision.confirmed) confirmed = true
  return decision.moves[f.fieldID] || {}
}

// What removing a field costs, asked before it goes.
const consequences = useModuleConsequences()

// Where each configuration the dialog names is edited: in this project's
// console, or in the editors a project opens too.
const router = useRouter()
const useLink = use =>
  consequenceUseLink(router, {
    projectID: props.project.projectID,
    namespace: props.module.namespaceID,
  })(use)

const dropField = f => {
  const at = indexOf(f)
  if (at < 0) return
  if (isSaved(f)) removed.set(f.fieldID, f)
  setUniqueMode(draft.value.module, f, '')
  draft.value.module.fields.splice(at, 1)
  editing.value = ''
}

// A saved field whose removal loses values or breaks what uses it opens the
// consequences dialog; any other takes the plain confirm.
const removeField = async f => {
  if (isSaved(f)) {
    const { namespaceID, moduleID } = draft.value.module
    const others = [...draft.value.module.fields, ...removed.values()].filter(o => o !== f)
    let decision
    try {
      decision = await consequences.ask({
        namespaceID,
        moduleID,
        fields: others,
        title: t('general.editor.consequences.title.field', { label: f.label || f.name }),
      })
    } catch (err) {
      $toast?.toastErrorHandler(t('general.editor.consequences.failed'))(err)
      return
    }
    if (decision.confirmed) {
      confirmed = true
      if (decision.fix !== undefined) fixUses = (fixUses ?? true) && decision.fix
      return dropField(f)
    }
    if (!decision.go) return
  }

  confirmDelete({
    message: t('project.console.dataLayer.deleteFieldConfirm', { label: f.label || f.name }),
    acceptProps: { 'data-test-id': 'dl-field-delete-confirm' },
    onConfirm: () => dropField(f),
  })
}

// The row key of a field just added and not applied yet; closing its dialog
// without Apply drops it.
const fresh = ref('')

// The single rule a rule tab's Add menu is asking values for, if any.
const ruleDialog = ref(null)

const addFromRow = rule => {
  const { field, tab } = ruleDialog.value
  addRule(field, tab, rule)
  ruleDialog.value = null
}

const openField = f => {
  editing.value = keyOf(f)
}

const closeField = () => {
  if (fresh.value && fresh.value === editing.value) {
    const at = indexOf(editingField.value)
    if (at >= 0) draft.value.module.fields.splice(at, 1)
  }
  fresh.value = ''
  editing.value = ''
}

const addField = () => {
  const f = newField(t('project.console.dataLayer.newField'), draft.value.module)
  draft.value.module.fields.push(f)
  editing.value = keyOf(f)
  fresh.value = editing.value
}
</script>
