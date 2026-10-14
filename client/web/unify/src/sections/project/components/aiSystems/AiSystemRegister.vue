<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="ais-register">
    <SectionLead :text="lead">
      <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="ais-counts">
        {{ $t('project.console.aiSystems.count', { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t('project.console.aiSystems.search')"
      :shown="$t('project.console.register.shown', { shown: shown.length, total: items.length })"
      test-id="ais"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t('project.console.aiSystems.new')"
          icon="pi pi-plus"
          size="small"
          data-test-id="ais-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="ais-empty">
      {{
        items.length
          ? $t('project.console.register.none')
          : $t(`project.console.aiSystems.${editable ? 'empty' : 'emptyReadOnly'}`)
      }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="ais-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.aiSystems.columns.system')">
          <template #body="{ data: s }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`ais-row-${s.id}`">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ s.name || $t('project.console.aiSystems.untitled') }}
                </span>
                <StatusPill :tone="stageTone(s)">{{ stageLabel(s) }}</StatusPill>
              </div>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ s.intendedPurpose || $t('project.console.aiSystems.noPurpose') }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.aiSystems.columns.resources')">
          <template #body="{ data: s }">
            <span class="text-xs text-muted-color">{{ componentsLine(s) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.aiSystems.columns.updated')">
          <template #body="{ data: s }">
            <span class="text-xs text-muted-color">{{ updatedLine(s) }}</span>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="ais-grid"
    >
      <CCard
        v-for="s in shown"
        :key="s.id"
        :title="s.name || $t('project.console.aiSystems.untitled')"
        :subtitle="componentsLine(s)"
        icon="pi pi-microchip"
        hue="violet"
        :meta="updatedLine(s)"
        clickable
        :data-test-id="`ais-card-${s.id}`"
        @click="open(s.id)"
      >
        <template #aside>
          <StatusPill :tone="stageTone(s)" :data-test-id="`ais-stage-${s.id}`">
            {{ stageLabel(s) }}
          </StatusPill>
        </template>
        {{ s.intendedPurpose || $t('project.console.aiSystems.noPurpose') }}
        <template #chips>
          <StatusPill :data-test-id="`ais-kb-${s.id}`">{{ knowledgeBasesLine(s) }}</StatusPill>
          <StatusPill>{{ $t('project.console.aiSystems.tags.personalData') }}</StatusPill>
          <StatusPill v-if="!hasAgent(s)" tone="governance" :data-test-id="`ais-no-agent-${s.id}`">
            {{ $t('project.console.aiSystems.noAgent') }}
          </StatusPill>
        </template>
      </CCard>
      <button
        v-if="editable"
        type="button"
        class="rounded-xl border-2 border-dashed border-surface p-4 flex flex-col gap-1 text-left transition-colors hover:border-primary"
        data-test-id="ais-define"
        @click="open('new')"
      >
        <span class="text-base font-semibold text-color">
          {{ $t('project.console.aiSystems.define.title') }}
        </span>
        <span class="text-sm text-muted-color">
          {{ $t('project.console.aiSystems.define.text') }}
        </span>
      </button>
    </CCardGrid>
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="ais-record">
    <RecordHeader
      :title="draft.name || $t('project.console.aiSystems.untitled')"
      :subtitle="$t('project.console.aiSystems.subtitle')"
      icon="pi pi-microchip"
      tint="violet"
      :back-label="$t('project.console.aiSystems.back')"
      :delete-label="$t('project.console.aiSystems.delete')"
      :deletable="!!draft.id"
      :editable="editable"
      savable
      :save-label="draft.id ? '' : $t('project.console.record.create')"
      :dirty="dirty"
      :status="saveStatus"
      :saved-at="savedAt"
      :error="saveError"
      @back="close"
      @save="saving.save"
      @delete="remove"
    >
      <template #tags>
        <StatusPill :tone="stageTone(draft)" data-test-id="ais-record-stage">
          {{ stageLabel(draft) }}
        </StatusPill>
        <StatusPill v-if="!hasAgent(draft)" tone="governance" data-test-id="ais-record-no-agent">
          {{ $t('project.console.aiSystems.noAgent') }}
        </StatusPill>
      </template>
    </RecordHeader>

    <RecordTabs v-model="tab" :tabs="tabs" test-id="ais" />

    <div
      v-if="tab === 'components'"
      role="tabpanel"
      class="grid gap-4 p-5 items-start xl:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"
    >
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-4"
        data-test-id="ais-identity"
      >
        <div class="text-base font-semibold text-color">
          {{ $t('project.console.aiSystems.identity') }}
        </div>
        <CFormGroup input-id="ais-name" :label="$t('project.console.aiSystems.fields.name')">
          <InputText
            id="ais-name"
            v-model="draft.name"
            :placeholder="$t('project.console.aiSystems.fields.namePlaceholder')"
            :disabled="!editable"
            data-test-id="ais-name"
          />
        </CFormGroup>
        <CFormGroup input-id="ais-purpose" :label="$t('project.console.aiSystems.fields.purpose')">
          <Textarea
            id="ais-purpose"
            v-model="draft.intendedPurpose"
            rows="3"
            auto-resize
            :placeholder="$t('project.console.aiSystems.fields.purposePlaceholder')"
            :disabled="!editable"
            data-test-id="ais-purpose"
          />
        </CFormGroup>
        <CFormGroup
          input-id="ais-end-users"
          :label="$t('project.console.aiSystems.fields.endUsers')"
          :description="$t('project.console.aiSystems.fields.endUsersHint')"
        >
          <Textarea
            id="ais-end-users"
            v-model="draft.expectedEndUsers"
            rows="2"
            auto-resize
            :placeholder="$t('project.console.aiSystems.fields.endUsersPlaceholder')"
            :disabled="!editable"
            data-test-id="ais-end-users"
          />
        </CFormGroup>
        <div
          class="flex flex-col gap-1 border-t border-surface pt-3"
          data-test-id="ais-governance-knowledgeBases"
        >
          <div class="text-sm font-semibold text-color">
            {{ $t('project.console.aiSystems.governance.knowledgeBases') }}
          </div>
          <ul v-if="usedKnowledgeBases.length" class="flex flex-col gap-0.5">
            <li
              v-for="kb in usedKnowledgeBases"
              :key="kb.id"
              class="text-sm text-color whitespace-normal break-words"
            >
              {{ kb.name }}
            </li>
          </ul>
          <p v-else class="text-xs text-muted-color">
            {{ $t('project.console.aiSystems.governance.notRecorded') }}
          </p>
        </div>
        <div
          class="flex flex-col gap-1 border-t border-surface pt-3"
          data-test-id="ais-governance-personalData"
        >
          <div class="text-sm font-semibold text-color">
            {{ $t('project.console.aiSystems.governance.personalData') }}
          </div>
          <p class="text-xs text-muted-color">
            {{ $t('project.console.aiSystems.governance.notRecorded') }}
          </p>
        </div>
      </section>

      <ComponentPicker
        v-model="draft.entries"
        :nodes="nodes"
        :edges="edges"
        :editable="editable"
        test-id="ais-picker"
      />
    </div>

    <div
      v-else
      role="tabpanel"
      class="flex flex-col gap-4 p-5 max-w-6xl"
      data-test-id="ais-scenarios"
    >
      <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="flex flex-col gap-0.5">
            <div class="flex items-center gap-2 text-base font-semibold text-color">
              {{ $t('project.console.aiSystems.scenarios.title') }}
              <span
                v-if="draft.id"
                class="text-xs font-bold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
                data-test-id="ais-scenarios-count"
              >
                {{ related.length }}
              </span>
            </div>
            <p class="text-sm text-muted-color max-w-prose">
              {{ $t('project.console.aiSystems.scenarios.intro') }}
            </p>
          </div>
          <div v-if="editable && draft.id" class="flex gap-2">
            <Button
              :label="$t('project.console.aiSystems.scenarios.newHarm')"
              icon="pi pi-plus"
              size="small"
              severity="secondary"
              data-test-id="ais-new-harm"
              @click="newScenario('harm')"
            />
            <Button
              :label="$t('project.console.aiSystems.scenarios.newBenefit')"
              icon="pi pi-plus"
              size="small"
              severity="secondary"
              data-test-id="ais-new-benefit"
              @click="newScenario('benefit')"
            />
          </div>
        </div>
        <p v-if="!draft.id" class="text-sm text-muted-color">
          {{ $t('project.console.aiSystems.scenarios.saveFirst') }}
        </p>
        <p
          v-else-if="!related.length"
          class="text-sm text-muted-color"
          data-test-id="ais-scenarios-empty"
        >
          {{ $t('project.console.aiSystems.scenarios.empty') }}
        </p>
        <ul v-else class="flex flex-col gap-2">
          <li v-for="s in related" :key="s.id">
            <RouterLink
              :to="scenarioLink(s)"
              class="flex items-start justify-between gap-3 rounded-lg border border-surface px-3 py-2.5 transition-colors hover:border-primary"
              :data-test-id="`ais-scenario-${s.id}`"
            >
              <span class="flex flex-col gap-0.5 min-w-0">
                <span class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ s.title || $t('project.console.risk.untitled') }}
                </span>
                <span class="text-xs text-muted-color">{{ scenarioLine(s) }}</span>
              </span>
              <StatusPill :tone="s.kind === 'benefit' ? 'live' : 'high'">
                {{ $t(`project.console.risk.kinds.${s.kind}`) }}
              </StatusPill>
            </RouterLink>
          </li>
        </ul>
      </section>
    </div>
  </div>

  <RecordMissing
    v-else-if="!loading"
    :back-label="$t('project.console.aiSystems.back')"
    @back="close"
  />
</template>

<script setup>
import { components, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  aiSystemFromApi,
  aiSystemMatches,
  aiSystemPayload,
  aiSystemSnapshot,
  aiSystemStage,
  blankAiSystem,
  entryChanges,
  hasAgent,
  knowledgeBaseIDs,
  pickableNodes,
} from '../../config/aiSystems'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { scenarioFromApi } from '../../config/riskFrameworks'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRecordSave } from '../../composables/useRecordSave'
import { useRecords } from '../../composables/useRecords'
import { relativeTime } from '../../utils/time'
import RecordHeader from '../shared/RecordHeader.vue'
import RecordMissing from '../shared/RecordMissing.vue'
import RecordTabs from '../shared/RecordTabs.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ComponentPicker from './ComponentPicker.vue'

// Govern › AI Systems: the project's AI systems as cards or a list, each the
// set of this project's resources that serve one intended purpose. One opens
// as a record: its purpose and expected end users and the resources it is
// built from, then the risk scenarios attributed to it.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Writable on a draft by a role whose matrix allows edit here.
const mayEdit = useAreaCapability(() => props.project, 'govern.aiSystems', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const { CCard, CCardGrid, CEmptyState } = components
const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenRecord()

const project = toRef(props, 'project')
const projectID = computed(() => String(props.project?.projectID || ''))

const records = useRecords(project, {
  list: 'projectAiSystemList',
  create: 'projectAiSystemCreate',
  update: 'projectAiSystemUpdate',
  remove: 'projectAiSystemDelete',
  idKey: 'projectAiSystemID',
  fromApi: aiSystemFromApi,
  toPayload: aiSystemPayload,
})
const { items, loading } = records

// The project's resources and their links, and its risk scenarios.
const graph = ref({ nodes: [], edges: [] })
const scenarios = ref([])
const knowledgeBases = ref([])

const loadGraph = async () => {
  const g = await $SystemAPI.projectGraph({ projectID: projectID.value })
  graph.value = {
    nodes: g?.nodes || [],
    edges: (g?.edges || []).map(e => ({ source: String(e.sourceID), target: String(e.targetID) })),
  }
}

const loadScenarios = async () => {
  const { set = [] } = await $SystemAPI.projectFriaScenarioList({
    projectID: projectID.value,
    limit: 500,
  })
  scenarios.value = (set || []).map(scenarioFromApi)
}

const loadKnowledgeBases = async () => {
  const { set = [] } = await $SystemAPI.knowledgeBaseList({
    projectID: projectID.value,
    limit: 500,
  })
  knowledgeBases.value = (set || []).map(kb => ({
    id: String(kb.knowledgeBaseID),
    name: kb.title || kb.handle || String(kb.knowledgeBaseID),
  }))
}

onMounted(() =>
  Promise.all([records.load(), loadGraph(), loadScenarios(), loadKnowledgeBases()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.record.loadFailed'))(err),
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
    .filter(s => aiSystemMatches(s, query.value))
    .sort((a, b) => (a.name || '').localeCompare(b.name || '')),
)

const stageTone = s => (aiSystemStage(s) === 'defined' ? 'live' : 'draft')
const stageLabel = s => t(`project.console.aiSystems.stages.${aiSystemStage(s)}`)

const componentsLine = s => {
  const count = s.entries.length - knowledgeBaseIDs(s.entries).length
  return t('project.console.aiSystems.componentsIncluded', { count }, count)
}

const knowledgeBasesLine = s => {
  const count = knowledgeBaseIDs(s.entries).length
  return t('project.console.aiSystems.tags.knowledgeBases', { count }, count)
}

// "High · 3 rights": the scenario's severity or magnitude and how many
// rights it engages.
const scenarioLine = s =>
  [
    s.severity && t(`project.console.risk.severity.${s.kind}.${s.severity}.label`),
    t('project.console.aiSystems.scenarios.rights', { count: s.rights.length }, s.rights.length),
  ]
    .filter(Boolean)
    .join(' · ')

const updatedLine = s =>
  t('project.console.aiSystems.updated', {
    when: relativeTime(s.updatedAt || s.createdAt, locale.value),
  })

// --- record -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

// The fields, then the entries that changed against the stored system.
const write = async s => {
  const before = s.id ? records.byId(s.id)?.entries || [] : []
  const saved = await records.save(s)
  const { add, remove } = entryChanges(before, s.entries)
  const base = { projectID: projectID.value, projectAiSystemID: saved.id }
  for (const resourceRef of add) await $SystemAPI.projectAiSystemEntryAdd({ ...base, resourceRef })
  for (const resourceRef of remove)
    await $SystemAPI.projectAiSystemEntryRemove({ ...base, resourceRef })
  saved.entries = [...s.entries]
  return saved
}

const saving = useRecordSave({
  draft,
  editable,
  snapshot: aiSystemSnapshot,
  write,
  meta: ['id', 'createdAt', 'updatedAt'],
  onCreated: saved => replace(saved.id),
  onError: err => $toast?.toastErrorHandler(t('project.console.record.saveFailed'))(err),
})
const { status: saveStatus, savedAt, error: saveError, dirty } = saving

const clone = v => JSON.parse(JSON.stringify(v))

watch(
  [openId, () => records.loaded.value],
  () => {
    if (!openId.value) return (draft.value = null)
    if (openId.value === 'new') {
      if (!draft.value || draft.value.id) {
        draft.value = blankAiSystem()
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

// The knowledge bases the open system's entries name, by name; one the
// project no longer holds shows by id.
const usedKnowledgeBases = computed(() =>
  knowledgeBaseIDs(draft.value?.entries || []).map(
    id => knowledgeBases.value.find(kb => kb.id === id) || { id, name: id },
  ),
)

const tab = ref('components')
watch(openId, () => (tab.value = 'components'))

const related = computed(() =>
  draft.value?.id ? scenarios.value.filter(s => s.aiSystemID === draft.value.id) : [],
)

const tabs = computed(() => [
  { key: 'components', label: t('project.console.aiSystems.tabs.components') },
  {
    key: 'scenarios',
    label: t('project.console.aiSystems.tabs.scenarios'),
    count: draft.value?.id ? related.value.length : null,
  },
])

const scenarioRoute = query => ({
  name: 'project.stage',
  params: { ...route.params, stage: 'govern', section: 'riskScenarios' },
  query,
})

const scenarioLink = s => scenarioRoute({ framework: s.framework, record: s.id })

const newScenario = kind =>
  router.push(scenarioRoute({ record: 'new', kind, aiSystem: draft.value.id }))

const remove = () =>
  confirmDelete({
    message: t('project.console.aiSystems.deleteConfirm', {
      name: draft.value.name || t('project.console.aiSystems.untitled'),
    }),
    onConfirm: async () => {
      try {
        await records.destroy(draft.value.id)
        saving.reset()
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.record.deleteFailed'))(err)
      }
    },
  })
</script>
