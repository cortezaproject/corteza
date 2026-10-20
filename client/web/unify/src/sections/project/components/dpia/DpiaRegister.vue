<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="dpia-register">
    <SectionLead :text="lead">
      <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="dpia-counts">
        {{ $t('project.console.dpia.count', { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t('project.console.dpia.search')"
      :shown="$t('project.console.register.shown', { shown: shown.length, total: items.length })"
      test-id="dpia"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t('project.console.dpia.new')"
          icon="pi pi-plus"
          size="small"
          data-test-id="dpia-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="dpia-empty">
      {{
        items.length
          ? $t('project.console.register.none')
          : $t(`project.console.dpia.${editable ? 'empty' : 'emptyReadOnly'}`)
      }}
    </CEmptyState>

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
        data-test-id="dpia-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.dpia.columns.process')">
          <template #body="{ data: d }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`dpia-row-${d.id}`">
              <span class="text-sm font-semibold text-color whitespace-normal break-words">
                {{ d.name || $t('project.console.dpia.untitled') }}
              </span>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ d.purpose.trim() || $t('project.console.dpia.noPurpose') }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.dpia.columns.classification')">
          <template #body="{ data: d }">
            <StatusPill :tone="RESULT_TONE[d.result] || 'neutral'">
              {{ resultLabel(d) }}
            </StatusPill>
          </template>
        </Column>
        <Column :header="$t('project.console.dpia.columns.components')">
          <template #body="{ data: d }">
            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">{{ componentsLine(d) }}</span>
              <span class="text-xs text-muted-color">{{ agentLine(d) }}</span>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.dpia.columns.subjects')">
          <template #body="{ data: d }">
            <span class="text-xs text-muted-color whitespace-normal break-words">
              {{ d.subjects.trim() || $t('project.console.dpia.noSubjectsShort') }}
            </span>
          </template>
        </Column>
        <Column :header="$t('project.console.dpia.columns.updated')">
          <template #body="{ data: d }">
            <span class="text-xs text-muted-color">{{ updatedLine(d) }}</span>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="dpia-grid"
    >
      <CCard
        v-for="d in shown"
        :key="d.id"
        :title="d.name || $t('project.console.dpia.untitled')"
        :subtitle="componentsLine(d)"
        icon="pi pi-clipboard"
        hue="teal"
        :meta="subjectsLine(d)"
        clickable
        :data-test-id="`dpia-card-${d.id}`"
        @click="open(d.id)"
      >
        {{ d.purpose.trim() || $t('project.console.dpia.noPurpose') }}
        <template #chips>
          <StatusPill
            :tone="RESULT_TONE[d.result] || 'neutral'"
            :icon="`pi ${resultIcon(d)}`"
            :data-test-id="`dpia-result-${d.id}`"
          >
            {{ resultLabel(d) }}
          </StatusPill>
          <CPill
            :tone="hasAgent(d.resources) ? 'violet' : 'neutral'"
            :icon="hasAgent(d.resources) ? 'pi pi-sparkles' : 'pi pi-minus'"
            :data-test-id="`dpia-agent-${d.id}`"
          >
            {{ agentLine(d) }}
          </CPill>
        </template>
      </CCard>
      <button
        v-if="editable"
        type="button"
        class="rounded-xl border-2 border-dashed border-surface p-4 flex flex-col gap-1 text-left transition-colors hover:border-primary"
        data-test-id="dpia-define"
        @click="open('new')"
      >
        <span class="text-base font-semibold text-color">
          {{ $t('project.console.dpia.define.title') }}
        </span>
        <span class="text-sm text-muted-color">
          {{ $t('project.console.dpia.define.text') }}
        </span>
      </button>
    </CCardGrid>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="dpia-panel">
    <Teleport to="#topbar-tools" defer>
      <CPresencePill v-if="draft.id" :people="othersHere" />
    </Teleport>
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectDpia')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.name || $t('project.console.dpia.untitled')"
      :subtitle="$t('project.console.dpia.subtitle')"
      icon="pi pi-clipboard"
      tint="teal"
      :back-label="$t('project.console.dpia.back')"
      :delete-label="$t('project.console.dpia.delete')"
      :deletable="!!draft.id"
      :editable="editable"
      savable
      :save-label="draft.id ? '' : $t('project.console.panel.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    >
      <template #tabs>
        <PanelTabs v-model="tab" :tabs="tabs" test-id="dpia" />
      </template>
    </PanelHeader>

    <PanelBody v-if="tab === 'components'" role="tabpanel" aside-first>
      <template #aside>
        <div class="flex flex-col gap-4 min-w-0">
          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4 shadow-sm"
            data-test-id="dpia-operation"
          >
            <div class="text-base font-semibold text-color">
              {{ $t('project.console.dpia.operation') }}
            </div>
            <CFormGroup input-id="dpia-name" :label="$t('project.console.dpia.fields.name')">
              <InputText
                id="dpia-name"
                v-model="draft.name"
                :placeholder="$t('project.console.dpia.fields.namePlaceholder')"
                :disabled="!editable"
                data-test-id="dpia-name"
              />
            </CFormGroup>
            <CFormGroup input-id="dpia-purpose" :label="$t('project.console.dpia.fields.purpose')">
              <Textarea
                id="dpia-purpose"
                v-model="draft.purpose"
                rows="4"
                auto-resize
                :placeholder="$t('project.console.dpia.fields.purposePlaceholder')"
                :disabled="!editable"
                data-test-id="dpia-purpose"
              />
            </CFormGroup>
            <CFormGroup
              input-id="dpia-subjects"
              :label="$t('project.console.dpia.fields.subjects')"
            >
              <InputText
                id="dpia-subjects"
                v-model="draft.subjects"
                :placeholder="$t('project.console.dpia.fields.subjectsPlaceholder')"
                :disabled="!editable"
                data-test-id="dpia-subjects"
              />
            </CFormGroup>
            <CFormGroup input-id="dpia-basis" :label="$t('project.console.dpia.fields.basis')">
              <Select
                v-model="draft.basis"
                input-id="dpia-basis"
                :options="basisOptions"
                option-label="label"
                option-value="value"
                :disabled="!editable"
                data-test-id="dpia-basis"
              />
            </CFormGroup>
          </section>

          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2 shadow-sm"
            data-test-id="dpia-ai"
          >
            <div class="flex items-center gap-2.5">
              <span
                class="w-7 h-7 shrink-0 grid place-items-center rounded-md ring-1"
                :class="[VIOLET.bg, VIOLET.text, VIOLET.ring]"
              >
                <i class="pi pi-sparkles text-sm" />
              </span>
              <span class="flex-1 min-w-0 text-base font-semibold text-color">
                {{ $t('project.console.dpia.agent.title') }}
              </span>
              <CPill :tone="agents ? 'violet' : 'neutral'" data-test-id="dpia-agent-pill">
                {{ $t('project.console.dpia.agent.count', { count: agents }, agents) }}
              </CPill>
            </div>
            <p class="text-sm text-muted-color" data-test-id="dpia-agent-note">
              {{ $t(`project.console.dpia.agent.${agents ? 'noteWith' : 'noteWithout'}`) }}
            </p>
          </section>
        </div>
      </template>

      <ComponentPicker
        v-model="draft.resources"
        :nodes="nodes"
        :edges="edges"
        :editable="editable"
        copy="project.console.dpia.picker"
        test-id="dpia-picker"
      />
    </PanelBody>

    <DpiaClassificationTab
      v-else
      v-model="draft.classification"
      role="tabpanel"
      :has-agent="agents > 0"
      :editable="editable"
    />
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t('project.console.dpia.back')" @back="close" />
</template>

<script setup>
import { components, hue, useConfirmDelete, usePresence } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { componentCount, pickableNodes } from '../../config/aiSystems'
import {
  agentCount,
  BASES,
  blankDpia,
  dpiaFromApi,
  dpiaMatches,
  dpiaPayload,
  dpiaSnapshot,
  hasAgent,
  RESULT_TONE,
} from '../../config/dpia'
import { classify, outcomeOf, progress } from '../../config/dpiaClassification'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import { relativeTime } from '../../utils/time'
import ComponentPicker from '../aiSystems/ComponentPicker.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import DpiaClassificationTab from './DpiaClassificationTab.vue'

// Govern › DPIA: the project's processing operations as cards or a list, each
// the set of this project's resources that process personal data for one
// purpose, with or without an AI agent. One opens in a panel: what the
// processing is, its lawful basis and the resources that carry it out, then
// its GDPR Art. 35 classification.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit here.
const mayEdit = useAreaCapability(() => props.project, 'govern.dpia', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const { CCard, CCardGrid, CEmptyState, CPill, CSaveConflictDialog, CPresencePill } = components

const VIOLET = hue('violet')
const T = 'project.console.dpia'
const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

const project = toRef(props, 'project')
const projectID = computed(() => String(props.project?.projectID || ''))

const records = useRecords(project, {
  list: 'projectDpiaList',
  create: 'projectDpiaCreate',
  update: 'projectDpiaUpdate',
  remove: 'projectDpiaDelete',
  idKey: 'projectDpiaID',
  fromApi: dpiaFromApi,
  toPayload: dpiaPayload,
})
const { items, loading } = records

// The project's resources and their links, for the component picker.
const graph = ref({ nodes: [], edges: [] })

const loadGraph = async () => {
  const g = await $SystemAPI.projectGraph({ projectID: projectID.value })
  graph.value = {
    nodes: g?.nodes || [],
    edges: (g?.edges || []).map(e => ({ source: String(e.sourceID), target: String(e.targetID) })),
  }
}

onMounted(() =>
  Promise.all([records.load(), loadGraph()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const nodes = computed(() => pickableNodes(graph.value))
const edges = computed(() => {
  const ids = new Set(nodes.value.map(n => n.id))
  return graph.value.edges.filter(e => ids.has(e.source) && ids.has(e.target))
})

// --- list ---------------------------------------------------------------------

const query = ref('')

const shown = computed(() =>
  items.value
    .filter(d => dpiaMatches(d, query.value))
    .sort((a, b) => (a.name || '').localeCompare(b.name || '')),
)

// The stored result, as the server classified the saved answers.
const resultLabel = d => t(`${T}.classification.results.${d.result || 'pending'}`)
const resultIcon = d => outcomeOf(d.result).icon

const componentsLine = d => {
  const count = componentCount(d.resources)
  return t(`${T}.componentsIncluded`, { count }, count)
}

const agentLine = d => t(`${T}.agent.${hasAgent(d.resources) ? 'included' : 'none'}`)

const subjectsLine = d =>
  d.subjects.trim() ? t(`${T}.subjectsLine`, { subjects: d.subjects.trim() }) : t(`${T}.noSubjects`)

const updatedLine = d =>
  t(`${T}.updated`, { when: relativeTime(d.updatedAt || d.createdAt, locale.value) })

// --- panel -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
const { others: othersHere } = usePresence(
  () => (draft.value?.id ? [`corteza::system:project-dpia/${draft.value.id}`] : []),
  { reload: reloadOpen },
)

const saving = usePanelSave({
  draft,
  editable,
  snapshot: dpiaSnapshot,
  write: (d, opts) => records.save(d, opts),
  meta: ['id', 'result', 'createdAt', 'updatedAt'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.panel.saveFailed'))(err),
  reload: reloadOpen,
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankDpia()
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

const agents = computed(() => agentCount(draft.value?.resources || []))

const basisOptions = computed(() => [
  { value: '', label: t(`${T}.bases.none`) },
  ...BASES.map(b => ({ value: b, label: t(`${T}.bases.${b}`) })),
])

const tab = ref('components')
watch(openId, () => (tab.value = 'components'))

// The classification tab's badge: the result once settled, in its tone,
// otherwise how many of the questions that apply are answered.
const classificationBadge = computed(() => {
  const c = draft.value?.classification || {}
  const { result, tone } = classify(c)
  if (result) return { count: t(`${T}.classification.short.${result}`), tone }
  const { done, live } = progress(c)
  return { count: `${done}/${live}` }
})

const tabs = computed(() => [
  { key: 'components', label: t(`${T}.tabs.components`) },
  {
    key: 'classification',
    label: t(`${T}.classification.tab`),
    ...classificationBadge.value,
  },
])

const remove = () =>
  confirmDelete({
    header: t(`${T}.deleteHeader`),
    message: t(`${T}.deleteConfirm`, { name: draft.value.name || t(`${T}.untitled`) }),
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
