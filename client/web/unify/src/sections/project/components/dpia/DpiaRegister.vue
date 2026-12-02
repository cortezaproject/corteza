<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="dpia-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="dpia-counts"
      >
        {{ $t('project.console.dpia.count', { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t('project.console.dpia.search')"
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

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="dpia-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t('project.console.dpia.columns.process')">
          <template #body="{ data: d }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`dpia-row-${d.id}`">
              <span class="text-item-title">
                {{ d.name || $t('project.console.dpia.untitled') }}
              </span>
              <MarkdownText
                v-if="d.purpose.trim()"
                excerpt
                class="text-caption"
                :source="d.purpose"
              />
              <span v-else class="text-caption">{{ $t('project.console.dpia.noPurpose') }}</span>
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
            <span class="text-caption">
              {{ d.subjects.trim() || $t('project.console.dpia.noSubjectsShort') }}
            </span>
          </template>
        </Column>
        <Column :header="$t('project.console.dpia.columns.updated')">
          <template #body="{ data: d }">
            <span class="text-xs text-muted-color">{{ updatedLine(d) }}</span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: d }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(d)"
                :label="menuLabel(d)"
                :test-id="`dpia-row-menu-${d.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="dpia-grid"
    >
      <CCard
        v-for="d in paged"
        :key="d.id"
        :items="menuOf(d)"
        :menu-label="menuLabel(d)"
        :menu-test-id="`dpia-menu-${d.id}`"
        :title="d.name || $t('project.console.dpia.untitled')"
        :subtitle="componentsLine(d)"
        :icon="ownOver(d, DPIA).icon"
        :hue="ownOver(d, DPIA).hue"
        :meta="subjectsLine(d)"
        clickable
        :data-test-id="`dpia-card-${d.id}`"
        @click="open(d.id)"
      >
        <MarkdownText v-if="d.purpose.trim()" excerpt :source="d.purpose" />
        <template v-else>{{ $t('project.console.dpia.noPurpose') }}</template>
        <template #aside>
          <StatusPill
            :tone="RESULT_TONE[d.result] || 'neutral'"
            :icon="`pi ${resultIcon(d)}`"
            :data-test-id="`dpia-result-${d.id}`"
          >
            {{ resultLabel(d) }}
          </StatusPill>
        </template>
        <template #chips>
          <CPill
            :tone="hasAgent(d.resources) ? AGENT.hue : 'neutral'"
            :icon="hasAgent(d.resources) ? AGENT.icon : 'pi pi-minus'"
            :data-test-id="`dpia-agent-${d.id}`"
          >
            {{ agentLine(d) }}
          </CPill>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="dpia" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="dpia-panel">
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
      :subtitle="$t(`project.console.dpia.${draft.id ? 'subtitle' : 'newSubtitle'}`)"
      :icon="ownOver(draft, DPIA).icon"
      :tint="ownOver(draft, DPIA).hue"
      :back-label="$t('project.console.dpia.back')"
      :delete-label="$t('project.console.dpia.delete')"
      :deletable="!!draft.id && itemDeletable"
      :editable="itemEditable"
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

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{ $t(`project.console.panel.readOnlyItem.dpia${itemDeletable ? '' : 'NoDelete'}`) }}
    </ReadOnlyNotice>

    <PanelBody v-if="tab === 'components'" role="tabpanel" aside-first>
      <template #aside>
        <div class="flex flex-col gap-4 min-w-0">
          <CPanel :title="$t('project.console.dpia.operation')" data-test-id="dpia-operation">
            <CFormGroup input-id="dpia-name" :label="$t('project.console.dpia.fields.name')">
              <InputText
                id="dpia-name"
                v-model="draft.name"
                :placeholder="$t('project.console.dpia.fields.namePlaceholder')"
                :disabled="!itemEditable"
                data-test-id="dpia-name"
              />
            </CFormGroup>
            <ItemTileInput
              :icon="draft.icon"
              :color="draft.color"
              :disabled="!itemEditable"
              test-id="dpia"
              @update:icon="draft.icon = $event || ''"
              @update:color="draft.color = $event || ''"
            />
            <CFormGroup input-id="dpia-purpose" :label="$t('project.console.dpia.fields.purpose')">
              <MarkdownTextarea
                id="dpia-purpose"
                v-model="draft.purpose"
                rows="4"
                auto-resize
                :placeholder="$t('project.console.dpia.fields.purposePlaceholder')"
                :disabled="!itemEditable"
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
                :disabled="!itemEditable"
                data-test-id="dpia-subjects"
              />
            </CFormGroup>
            <CFormGroup input-id="dpia-basis" :label="$t('project.console.dpia.fields.basis')">
              <CInputSelect
                v-model="draft.basis"
                input-id="dpia-basis"
                :options="basisOptions"
                option-label="label"
                option-value="value"
                :disabled="!itemEditable"
                data-test-id="dpia-basis"
              />
            </CFormGroup>
          </CPanel>

          <CPanel
            :icon="AGENT.icon"
            hue="violet"
            :title="$t('project.console.dpia.agent.title')"
            data-test-id="dpia-ai"
          >
            <template #actions>
              <CPill :tone="agents ? 'violet' : 'neutral'" data-test-id="dpia-agent-pill">
                {{ $t('project.console.dpia.agent.count', { count: agents }, agents) }}
              </CPill>
            </template>
            <p class="text-sm text-muted-color" data-test-id="dpia-agent-note">
              {{ $t(`project.console.dpia.agent.${agents ? 'noteWith' : 'noteWithout'}`) }}
            </p>
          </CPanel>
        </div>
      </template>

      <ComponentPicker
        v-model="draft.resources"
        :nodes="nodes"
        :edges="edges"
        :editable="itemEditable"
        :project="project"
        copy="project.console.dpia.picker"
        test-id="dpia-picker"
      />
    </PanelBody>

    <DpiaClassificationTab
      v-else
      v-model="draft.classification"
      role="tabpanel"
      :has-agent="agents > 0"
      :editable="itemEditable"
    />
  </div>

  <PanelMissing v-else-if="!loading" :back-label="$t('project.console.dpia.back')" @back="close" />
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import {
  components,
  resourceKind,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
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
import { useItemMenu } from '../../composables/useItemMenu'
import { useRecords } from '../../composables/useRecords'
import { relativeTime } from '../../utils/time'
import ComponentPicker from '../aiSystems/ComponentPicker.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import DpiaClassificationTab from './DpiaClassificationTab.vue'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

const { CInputSelect } = components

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

// The open item changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CPanel,
  CPill,
  CSaveConflictDialog,
  CTableSkeleton,
} = components

const AGENT = resourceKind('system:agent')

const DPIA = resourceKind('system:project-dpia')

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
const { items, loading, failed } = records
const pending = useHeldLoading(loading)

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

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'dpia-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'dpia-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`project.console.dpia.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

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
usePresence(() => (draft.value?.id ? [`corteza::system:project-dpia/${draft.value.id}`] : []), {
  reload: reloadOpen,
})

const saving = usePanelSave({
  draft,
  editable: itemEditable,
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

// A DPIA's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = d => d.name || t(`${T}.untitled`)
const menuLabel = d => itemMenu.label(nameOf(d))
const menuOf = itemMenu.recordsMenu(records, {
  type: 'corteza::system:project-dpia',
  nameOf,
  editable,
  header: () => t(`${T}.deleteHeader`),
  message: name => t(`${T}.deleteConfirm`, { name }),
})
</script>
