<template>
  <div v-if="!openId" class="flex flex-col gap-4" data-test-id="pd-register">
    <section
      class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
      data-test-id="pd-gate"
    >
      <div class="flex items-center gap-2.5">
        <span
          class="w-7 h-7 shrink-0 grid place-items-center rounded-md ring-1"
          :class="[tile.bg, tile.text, tile.ring]"
        >
          <i class="pi pi-shield text-sm" />
        </span>
        <div class="flex-1 min-w-0">
          <div class="text-base font-semibold text-color">{{ $t(`${G}.title`) }}</div>
          <p class="text-sm text-muted-color">{{ $t(`${G}.text`) }}</p>
        </div>
        <StatusPill
          v-if="!editable"
          :tone="answers.personalData ? 'live' : 'draft'"
          data-test-id="pd-answer"
        >
          {{ $t(`${G}.answers.${answers.personalData || 'unanswered'}`) }}
        </StatusPill>
      </div>

      <CFormGroup :label="$t(`${G}.question`)">
        <YesNo
          :value="answers.personalData"
          :disabled="!editable || answering"
          test-id="pd-answer"
          @pick="$emit('answer', { personalData: $event })"
        />
      </CFormGroup>

      <template v-if="answers.personalData === 'yes'">
        <div class="grid gap-4 md:grid-cols-2">
          <CFormGroup input-id="pd-controller" :label="$t(`${G}.controller`)">
            <InputText
              id="pd-controller"
              v-model="text.controller"
              :placeholder="$t(`${G}.controllerPlaceholder`)"
              :disabled="!editable"
              data-test-id="pd-controller"
              @blur="commitText('controller')"
              @keyup.enter="commitText('controller')"
            />
          </CFormGroup>
          <CFormGroup input-id="pd-processor" :label="$t(`${G}.processor`)">
            <InputText
              id="pd-processor"
              v-model="text.processor"
              :placeholder="$t(`${G}.processorPlaceholder`)"
              :disabled="!editable"
              data-test-id="pd-processor"
              @blur="commitText('processor')"
              @keyup.enter="commitText('processor')"
            />
          </CFormGroup>
        </div>

        <div class="border-t border-surface pt-4">
          <CFormGroup :label="$t(`${T}.fieldsTitle`)" :description="$t(`${T}.fieldsHint`)">
            <template #actions>
              <Button
                v-if="editable"
                :label="$t(`${T}.new`)"
                icon="pi pi-plus"
                size="small"
                class="ml-auto"
                data-test-id="pd-new"
                @click="open('new')"
              />
            </template>
            <CCardGrid
              :min-width="CARD_MIN_WIDTH"
              :max-columns="CARD_COLUMNS"
              v-if="loading"
              loading
            />
            <p v-else-if="!shown.length" class="text-sm text-muted-color" data-test-id="pd-empty">
              {{ $t(`${T}.empty`) }}
            </p>
            <div
              v-else-if="view === 'list'"
              class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
            >
              <DataTable
                :pt="LIST_PT"
                :value="shown"
                data-key="id"
                row-hover
                :row-class="() => 'cursor-pointer'"
                data-test-id="pd-table"
                @row-click="open($event.data.id)"
              >
                <Column :header="$t(`${T}.columns.group`)">
                  <template #body="{ data: g }">
                    <div class="flex items-center gap-3 min-w-0" :data-test-id="`pd-row-${g.id}`">
                      <span
                        class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                        :class="rowTile"
                      >
                        <i class="pi pi-database" />
                      </span>
                      <div class="text-sm font-semibold text-color whitespace-normal break-words">
                        {{ groupTitle(g) }}
                      </div>
                    </div>
                  </template>
                </Column>
                <Column :header="$t(`${T}.columns.fields`)">
                  <template #body="{ data: g }">
                    <div class="flex flex-col gap-2">
                      <ModuleFields
                        framed
                        v-for="p in pickedByModule(g)"
                        :key="p.moduleID"
                        :module="moduleOf(p.moduleID)"
                        :fields="namedFields(moduleOf(p.moduleID), p.fields)"
                        :max="CARD_FIELDS"
                        :test-id="`pd-fields-row-${g.id}-${p.moduleID}`"
                      />
                      <span v-if="!pickedByModule(g).length" class="text-sm text-muted-color">
                        {{ $t(`${T}.noFieldsPicked`) }}
                      </span>
                    </div>
                  </template>
                </Column>
                <Column :header="$t(`${T}.columns.purposes`)">
                  <template #body="{ data: g }">
                    <span class="text-sm text-color whitespace-nowrap">{{ purposeCount(g) }}</span>
                  </template>
                </Column>
              </DataTable>
            </div>
            <CCardGrid
              :min-width="CARD_MIN_WIDTH"
              :max-columns="CARD_COLUMNS"
              v-else
              data-test-id="pd-grid"
            >
              <CCard
                v-for="g in shown"
                :key="g.id"
                :title="groupTitle(g)"
                :subtitle="fieldSummary(g)"
                icon="pi pi-database"
                hue="teal"
                :meta="purposeCount(g)"
                clickable
                :data-test-id="`pd-card-${g.id}`"
                @click="open(g.id)"
              >
                <div class="flex flex-col gap-2.5">
                  <ModuleFields
                    framed
                    v-for="p in pickedByModule(g)"
                    :key="p.moduleID"
                    :module="moduleOf(p.moduleID)"
                    :fields="namedFields(moduleOf(p.moduleID), p.fields)"
                    :max="CARD_FIELDS"
                    :test-id="`pd-fields-card-${g.id}-${p.moduleID}`"
                  />
                  <span v-if="!pickedByModule(g).length">{{ $t(`${T}.noFieldsPicked`) }}</span>
                </div>
              </CCard>
            </CCardGrid>
          </CFormGroup>
        </div>

        <div v-if="items.length" class="border-t border-surface pt-4" data-test-id="pd-selected">
          <CFormGroup :label="$t(`${T}.selectedTitle`)">
            <template #actions>
              <CPill variant="outline" tone="teal" class="ml-auto" data-test-id="pd-selected-count">
                {{ $t(`${T}.selectedCount`, selectedCounts) }}
              </CPill>
            </template>
            <div class="flex flex-col gap-2">
              <ModuleFields
                v-for="m in pickedFields(items)"
                :key="m.moduleID"
                framed
                :module="moduleOf(m.moduleID)"
                :fields="namedFields(moduleOf(m.moduleID), m.fields)"
                :test-id="`pd-selected-${m.moduleID}`"
              />
            </div>
          </CFormGroup>
        </div>
      </template>
    </section>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="pd-panel">
    <PanelHeader
      :title="groupTitle(draft)"
      :subtitle="fieldSummary(draft)"
      icon="pi pi-database"
      tint="teal"
      :back-label="$t(`${T}.back`)"
      :delete-label="$t(`${T}.delete`)"
      :editable="editable"
      :deletable="!!draft.id"
      savable
      :save-label="draft.id ? '' : $t('project.console.panel.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    />

    <PanelBody class="flex flex-col gap-4">
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="pd-fields"
      >
        <PartHeading :title="$t(`${T}.cards.fields.title`)" :text="$t(`${T}.cards.fields.text`)" />
        <CFormGroup input-id="pd-name" :label="$t(`${T}.fields.name`)" class="max-w-md">
          <InputText
            id="pd-name"
            v-model="draft.name"
            :placeholder="groupTitle(draft)"
            :disabled="!editable"
            data-test-id="pd-name"
          />
        </CFormGroup>
        <div class="grid gap-3 md:grid-cols-[minmax(12rem,1fr)_minmax(0,2fr)]">
          <ul class="flex flex-col gap-1 rounded-lg border border-surface p-2" role="listbox">
            <li v-for="m in modules" :key="m.id">
              <button
                type="button"
                class="w-full flex items-center gap-2 rounded-md px-2.5 py-2 text-left text-sm transition-colors"
                :class="
                  activeModule === m.id
                    ? 'bg-surface-900 text-surface-0 dark:bg-surface-0 dark:text-surface-900'
                    : 'text-color hover:bg-emphasis'
                "
                :aria-selected="activeModule === m.id"
                :data-test-id="`pd-module-${m.id}`"
                @click="activeModule = m.id"
              >
                <span class="flex-1 min-w-0 whitespace-normal break-words">{{ m.name }}</span>
                <span
                  class="shrink-0 rounded-full px-1.5 py-0.5 text-[0.65rem] font-bold"
                  :class="
                    activeModule === m.id
                      ? 'bg-surface-0/20 dark:bg-surface-900/20'
                      : 'bg-emphasis text-muted-color'
                  "
                >
                  {{ pickedCount(draft, m.id) }}
                </span>
              </button>
            </li>
            <li v-if="!modules.length" class="px-2.5 py-2 text-sm text-muted-color">
              {{ $t(`${T}.noModules`) }}
            </li>
          </ul>
          <div class="flex flex-col gap-2 rounded-lg border border-surface p-2">
            <div class="flex items-center gap-2">
              <InputText
                v-model="fieldQuery"
                size="small"
                class="flex-1"
                :placeholder="$t(`${T}.filterFields`)"
                data-test-id="pd-field-filter"
              />
              <Button
                v-if="editable && activeFields.length"
                :label="$t(`${T}.${allPicked ? 'clearAll' : 'selectAll'}`)"
                size="small"
                severity="secondary"
                variant="text"
                data-test-id="pd-select-all"
                @click="toggleAll(!allPicked)"
              />
            </div>
            <ul class="flex flex-col">
              <li
                v-for="f in activeFields"
                :key="f.name"
                class="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-emphasis"
              >
                <Checkbox
                  :model-value="isPicked(activeModule, f.name)"
                  binary
                  :input-id="`pd-field-${activeModule}-${f.name}`"
                  :disabled="!editable"
                  :data-test-id="`pd-field-${activeModule}-${f.name}`"
                  @update:model-value="pick(activeModule, f.name, $event)"
                />
                <label
                  :for="`pd-field-${activeModule}-${f.name}`"
                  class="flex-1 min-w-0 whitespace-normal break-words cursor-pointer"
                >
                  {{ f.label || f.name }}
                  <span v-if="f.label && f.label !== f.name" class="text-xs text-muted-color">
                    · {{ f.name }}
                  </span>
                </label>
              </li>
              <li v-if="!activeFields.length" class="px-2 py-1.5 text-sm text-muted-color">
                {{ $t(`${T}.noFieldsMatch`) }}
              </li>
            </ul>
          </div>
        </div>
        <div
          v-if="pickedByModule(draft).length"
          class="flex flex-col gap-3"
          data-test-id="pd-tokens"
        >
          <ModuleFields
            framed
            v-for="p in pickedByModule(draft)"
            :key="p.moduleID"
            :module="moduleOf(p.moduleID)"
            :fields="namedFields(moduleOf(p.moduleID), p.fields)"
            :removable="editable"
            :test-id="`pd-picked-${p.moduleID}`"
            @remove="pick(p.moduleID, $event, false)"
          />
        </div>
        <p v-else class="text-sm text-muted-color">{{ $t(`${T}.noFieldsPicked`) }}</p>
      </section>

      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
        data-test-id="pd-purposes"
      >
        <div class="flex items-start gap-3">
          <PartHeading
            class="flex-1"
            :title="$t(`${T}.cards.purposes.title`)"
            :text="$t(`${T}.cards.purposes.text`)"
          />
          <Button
            v-if="editable"
            :label="$t(`${T}.addPurpose`)"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="pd-add-purpose"
            @click="addPurpose"
          />
        </div>
        <p v-if="!draft.purposes.length" class="text-sm text-muted-color">
          {{ $t(`${T}.noPurposes`) }}
        </p>
        <div
          v-for="(p, i) in draft.purposes"
          :key="p.id"
          class="rounded-lg border border-surface"
          :data-test-id="`pd-purpose-${i}`"
        >
          <button
            type="button"
            class="w-full flex items-center gap-3 px-3 py-2.5 text-left transition-colors hover:bg-emphasis rounded-lg"
            :aria-expanded="openPurpose === p.id"
            :data-test-id="`pd-purpose-${i}-toggle`"
            @click="openPurpose = openPurpose === p.id ? null : p.id"
          >
            <i
              class="pi text-xs text-muted-color"
              :class="openPurpose === p.id ? 'pi-chevron-down' : 'pi-chevron-right'"
            />
            <span
              class="flex-1 min-w-0 text-sm font-semibold text-color whitespace-normal break-words"
            >
              {{ p.purpose.trim() || $t(`${T}.untitledPurpose`) }}
            </span>
            <CPill variant="outline" tone="plain">
              {{ p.basis ? basisLabel(p.basis) : $t(`${T}.noBasis`) }}
            </CPill>
            <StatusPill
              :tone="purposeMissing(p) ? 'high' : 'live'"
              :data-test-id="`pd-purpose-${i}-status`"
            >
              {{
                purposeMissing(p)
                  ? $t(`${T}.toComplete`, { count: purposeMissing(p) })
                  : $t(`${T}.complete`)
              }}
            </StatusPill>
          </button>
          <div
            v-if="openPurpose === p.id"
            class="grid gap-4 border-t border-surface p-3 md:grid-cols-2"
          >
            <CFormGroup
              :input-id="`pd-purpose-${i}-text`"
              :label="$t(`${T}.purpose.purpose`)"
              class="md:col-span-2"
            >
              <InputText
                :id="`pd-purpose-${i}-text`"
                v-model="p.purpose"
                :placeholder="$t(`${T}.purpose.purposePlaceholder`)"
                :disabled="!editable"
                :data-test-id="`pd-purpose-${i}-text`"
              />
            </CFormGroup>
            <CFormGroup
              :input-id="`pd-purpose-${i}-basis`"
              :label="$t(`${T}.purpose.basis`)"
              :description="$t(`${T}.purpose.basisHint`)"
            >
              <Select
                v-model="p.basis"
                :input-id="`pd-purpose-${i}-basis`"
                :options="basisOptions(p.basis)"
                option-label="label"
                option-value="value"
                :placeholder="$t(`${T}.purpose.basisPlaceholder`)"
                :disabled="!editable"
                :data-test-id="`pd-purpose-${i}-basis`"
              />
            </CFormGroup>
            <CFormGroup
              :input-id="`pd-purpose-${i}-retention`"
              :label="$t(`${T}.purpose.retention`)"
            >
              <InputText
                :id="`pd-purpose-${i}-retention`"
                v-model="p.retention"
                :placeholder="$t(`${T}.purpose.retentionPlaceholder`)"
                :disabled="!editable"
                :data-test-id="`pd-purpose-${i}-retention`"
              />
            </CFormGroup>
            <CFormGroup
              :input-id="`pd-purpose-${i}-necessity`"
              :label="$t(`${T}.purpose.necessity`)"
            >
              <Textarea
                :id="`pd-purpose-${i}-necessity`"
                v-model="p.necessity"
                rows="2"
                auto-resize
                :placeholder="$t(`${T}.purpose.necessityPlaceholder`)"
                :disabled="!editable"
                :data-test-id="`pd-purpose-${i}-necessity`"
              />
            </CFormGroup>
            <CFormGroup
              :input-id="`pd-purpose-${i}-transparency`"
              :label="$t(`${T}.purpose.transparency`)"
            >
              <Textarea
                :id="`pd-purpose-${i}-transparency`"
                v-model="p.transparency"
                rows="2"
                auto-resize
                :placeholder="$t(`${T}.purpose.transparencyPlaceholder`)"
                :disabled="!editable"
                :data-test-id="`pd-purpose-${i}-transparency`"
              />
            </CFormGroup>
            <div v-if="editable" class="md:col-span-2">
              <Button
                :label="$t(`${T}.removePurpose`)"
                icon="pi pi-trash"
                size="small"
                severity="danger"
                variant="text"
                :data-test-id="`pd-purpose-${i}-remove`"
                @click="draft.purposes.splice(i, 1)"
              />
            </div>
          </div>
        </div>
      </section>
    </PanelBody>
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t(`${T}.back`)" @back="close" />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, hue, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenSubPanel } from '../../composables/useOpenSubPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import {
  blankGroup,
  blankPurpose,
  fieldCount,
  PD_BASES,
  personalDataGroupFromApi,
  personalDataGroupPayload,
  personalDataGroupMatches,
  pickedFields,
  pickKeys,
  purposeMissing,
  togglePick,
} from '../../config/personalData'
import { withValue } from '../../config/knowledgeRegister'
import { namedFields, userFields } from '../../config/dataLayer'
import ModuleFields from '../shared/ModuleFields.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PartHeading from '../shared/PartHeading.vue'
import StatusPill from '../StatusPill.vue'
import YesNo from './YesNo.vue'

// Govern › Data Governance › Personal data: whether the version collects
// personal data, under whose responsibility, and the field groups that say
// which data and for which purposes; a group opens as a panel with the
// field picker and its purposes. The answers are the section's to save; the
// groups are this register's.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  view: { type: String, default: 'cards' },
  answers: { type: Object, required: true },
  answering: { type: Boolean, default: false },
})

const emit = defineEmits(['answer'])

const mayEdit = useAreaCapability(() => props.project, 'govern.dataGovernance', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const { CCard, CCardGrid, CPill } = components
const { t, te } = useI18n()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI')
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenSubPanel('pd-')

const G = 'project.console.dataGovernance.personalData'
const T = 'project.console.personalData'

const tile = hue('teal')
const rowTile = tile.solid

const records = useRecords(toRef(props, 'project'), {
  list: 'projectPersonalDataGroupList',
  create: 'projectPersonalDataGroupCreate',
  update: 'projectPersonalDataGroupUpdate',
  remove: 'projectPersonalDataGroupDelete',
  idKey: 'projectPersonalDataGroupID',
  fromApi: personalDataGroupFromApi,
  toPayload: personalDataGroupPayload,
})
const { items, loading } = records

// The project's modules with their fields, for the picker and the names the
// lists show.
const modules = ref([])

const loadModules = async () => {
  const namespaceID = props.project?.config?.namespaceID
  if (!namespaceID) return
  const { set = [] } = await $ComposeAPI.moduleList({ namespaceID, limit: 1000 })
  modules.value = (set || [])
    .map(m => ({
      id: String(m.moduleID),
      name: m.name || m.handle,
      handle: m.handle,
      meta: m.meta,
      fields: userFields(m).map(f => ({
        name: f.name,
        label: f.label || '',
        kind: f.kind,
        isRequired: !!f.isRequired,
      })),
    }))
    .sort((a, b) => a.name.localeCompare(b.name))
}

onMounted(() =>
  Promise.all([records.load(), loadModules()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const moduleOf = id => modules.value.find(m => m.id === id) || { id, name: id, fields: [] }

// How many fields a card or a row shows before "+N more".
const CARD_FIELDS = 6

const groupTitle = g => g.name.trim() || t(`${T}.untitled`, { n: groupNumber(g) })
const groupNumber = g => {
  const i = items.value.findIndex(x => x.id === g.id)
  return i < 0 ? items.value.length + 1 : i + 1
}

const pickedByModule = g => g.picks.filter(p => p.fields.length)
const fieldSummary = g =>
  fieldCount([g])
    ? t(`${T}.fieldCount`, { count: fieldCount([g]) }, fieldCount([g]))
    : t(`${T}.noFieldsPicked`)
const purposeCount = g => t(`${T}.purposeCount`, { count: g.purposes.length }, g.purposes.length)

const selectedCounts = computed(() => {
  const fields = fieldCount(items.value)
  const modules = pickedFields(items.value).length
  return {
    fields: t(`${T}.selectedFields`, { count: fields }, fields),
    modules: t(`${T}.selectedModules`, { count: modules }, modules),
  }
})

const shown = computed(() => items.value.filter(g => personalDataGroupMatches(g)))

// --- answers --------------------------------------------------------------------

// Controller and processor are typed, then saved when the field is left.
const text = reactive({ controller: '', processor: '' })
watch(
  () => props.answers,
  a => {
    text.controller = a.controller || ''
    text.processor = a.processor || ''
  },
  { immediate: true, deep: true },
)
const commitText = key => {
  if (!editable.value || text[key] === (props.answers[key] || '')) return
  emit('answer', { [key]: text[key] })
}

// --- panel ----------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

// What a group's Save compares: every written field but the stale-data
// guard. A group with no name is still savable: the title is its number.
const snapshot = g => {
  const { updatedAt: _u, ...fields } = personalDataGroupPayload(g)
  return JSON.stringify(fields)
}

const saving = usePanelSave({
  draft,
  editable,
  snapshot,
  write: records.save,
  meta: ['id', 'createdAt', 'updatedAt', 'updatedBy'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankGroup()
        saving.reset()
      }
      return
    }
    if (draft.value && draft.value.id === openId.value) return
    draft.value = original.value ? clone(original.value) : null
    saving.reset()
  },
  { immediate: true },
)

// --- field picker -----------------------------------------------------------------

const activeModule = ref('')
watch(
  [modules, draft],
  () => {
    if (!draft.value) return
    if (!activeModule.value || !modules.value.some(m => m.id === activeModule.value))
      activeModule.value = draft.value.picks[0]?.moduleID || modules.value[0]?.id || ''
  },
  { immediate: true },
)

const fieldQuery = ref('')
const activeFields = computed(() => {
  const q = fieldQuery.value.trim().toLowerCase()
  const fields = modules.value.find(m => m.id === activeModule.value)?.fields || []
  return q ? fields.filter(f => `${f.name} ${f.label}`.toLowerCase().includes(q)) : fields
})

const keys = computed(() => (draft.value ? pickKeys(draft.value) : new Set()))
const isPicked = (moduleID, field) => keys.value.has(`${moduleID}\u001f${field}`)
const pickedCount = (g, moduleID) => g.picks.find(p => p.moduleID === moduleID)?.fields.length || 0
const allPicked = computed(
  () =>
    activeFields.value.length > 0 &&
    activeFields.value.every(f => isPicked(activeModule.value, f.name)),
)

const pick = (moduleID, field, on) => {
  if (!editable.value) return
  draft.value = { ...draft.value, ...togglePick(draft.value, moduleID, field, on) }
}
const toggleAll = on => activeFields.value.forEach(f => pick(activeModule.value, f.name, on))

// --- purposes ----------------------------------------------------------------------

const openPurpose = ref(null)

const addPurpose = () => {
  const p = blankPurpose()
  draft.value.purposes.push(p)
  openPurpose.value = p.id
}

const basisLabel = key => {
  const path = `${T}.bases.${key}`
  return key && te(path) ? t(path) : key || ''
}
const basisOptions = value =>
  withValue(PD_BASES, value).map(k => ({ value: k, label: basisLabel(k) }))

const remove = () =>
  confirmDelete({
    message: t(`${T}.deleteConfirm`),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })
</script>
