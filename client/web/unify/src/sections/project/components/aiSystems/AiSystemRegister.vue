<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="ais-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ais-counts"
      >
        {{ $t('project.console.aiSystems.count', { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t('project.console.aiSystems.search')"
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

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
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
                <span class="text-item-title">
                  {{ s.name || $t('project.console.aiSystems.untitled') }}
                </span>
                <StatusPill :tone="stageTone(s)">{{ stageLabel(s) }}</StatusPill>
              </div>
              <MarkdownText
                v-if="s.intendedPurpose"
                excerpt
                class="text-caption"
                :source="s.intendedPurpose"
              />
              <span v-else class="text-caption">
                {{ $t('project.console.aiSystems.noPurpose') }}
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
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: s }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(s)"
                :label="menuLabel(s)"
                :test-id="`ais-row-menu-${s.id}`"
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
      data-test-id="ais-grid"
    >
      <CCard
        v-for="s in paged"
        :key="s.id"
        :items="menuOf(s)"
        :menu-label="menuLabel(s)"
        :menu-test-id="`ais-menu-${s.id}`"
        :title="s.name || $t('project.console.aiSystems.untitled')"
        :subtitle="componentsLine(s)"
        :icon="ownOver(s, AI_SYSTEM).icon"
        :hue="ownOver(s, AI_SYSTEM).hue"
        :meta="governanceLine(s)"
        clickable
        :data-test-id="`ais-card-${s.id}`"
        @click="open(s.id)"
      >
        <template #aside>
          <StatusPill :tone="stageTone(s)" :data-test-id="`ais-stage-${s.id}`">
            {{ stageLabel(s) }}
          </StatusPill>
        </template>
        <MarkdownText v-if="s.intendedPurpose" excerpt :source="s.intendedPurpose" />
        <template v-else>{{ $t('project.console.aiSystems.noPurpose') }}</template>
        <template #chips>
          <CPill
            :tone="knowledgeBasesOf(s.entries, registerEntries).length ? 'violet' : 'neutral'"
            :icon="
              !readsRegister
                ? 'pi pi-lock'
                : knowledgeBasesOf(s.entries, registerEntries).length
                  ? KB.icon
                  : 'pi pi-minus'
            "
            :data-test-id="`ais-kb-${s.id}`"
          >
            {{ knowledgeBasesLine(s) }}
          </CPill>
          <CPill
            :tone="personalOn(s).length ? 'teal' : 'neutral'"
            :icon="
              !readsData ? 'pi pi-lock' : personalOn(s).length ? 'pi pi-shield' : 'pi pi-minus'
            "
            :data-test-id="`ais-pd-${s.id}`"
          >
            {{ personalDataLine(s) }}
          </CPill>
          <CPill
            v-if="!hasAgent(s)"
            tone="attention"
            icon="pi pi-exclamation-triangle"
            :data-test-id="`ais-no-agent-${s.id}`"
          >
            {{ $t('project.console.aiSystems.noAgent') }}
          </CPill>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="ais" />
  </div>

  <div v-else-if="draft" class="flex flex-col" data-test-id="ais-panel">
    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.projectAiSystem')"
      :conflict="saving.conflict.value"
      :busy="saveStatus === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
    <PanelHeader
      :title="draft.name || $t('project.console.aiSystems.untitled')"
      :subtitle="$t(`project.console.aiSystems.${draft.id ? 'subtitle' : 'newSubtitle'}`)"
      :icon="ownOver(draft, AI_SYSTEM).icon"
      :tint="ownOver(draft, AI_SYSTEM).hue"
      :back-label="$t('project.console.aiSystems.back')"
      :delete-label="$t('project.console.aiSystems.delete')"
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
      <template #tags>
        <StatusPill :tone="stageTone(draft)" data-test-id="ais-panel-stage">
          {{ stageLabel(draft) }}
        </StatusPill>
        <StatusPill v-if="!hasAgent(draft)" tone="governance" data-test-id="ais-panel-no-agent">
          {{ $t('project.console.aiSystems.noAgent') }}
        </StatusPill>
      </template>
      <template #tabs>
        <PanelTabs v-model="tab" :tabs="tabs" test-id="ais" />
      </template>
    </PanelHeader>

    <ReadOnlyNotice
      v-if="editable && draft.id && !itemEditable"
      class="mt-3"
      data-test-id="item-read-only"
    >
      {{ $t(`project.console.panel.readOnlyItem.aiSystem${itemDeletable ? '' : 'NoDelete'}`) }}
    </ReadOnlyNotice>

    <PanelBody v-if="tab === 'components'" role="tabpanel" aside-first>
      <template #aside>
        <div class="flex flex-col gap-4 min-w-0">
          <CPanel :title="$t('project.console.aiSystems.identity')" data-test-id="ais-identity">
            <CFormGroup input-id="ais-name" :label="$t('project.console.aiSystems.fields.name')">
              <InputText
                id="ais-name"
                v-model="draft.name"
                :placeholder="$t('project.console.aiSystems.fields.namePlaceholder')"
                :disabled="!itemEditable"
                data-test-id="ais-name"
              />
            </CFormGroup>
            <ItemTileInput
              :icon="draft.icon"
              :color="draft.color"
              :disabled="!itemEditable"
              test-id="ais"
              @update:icon="draft.icon = $event || ''"
              @update:color="draft.color = $event || ''"
            />
            <CFormGroup
              input-id="ais-purpose"
              :label="$t('project.console.aiSystems.fields.purpose')"
            >
              <MarkdownTextarea
                id="ais-purpose"
                v-model="draft.intendedPurpose"
                rows="3"
                auto-resize
                :placeholder="$t('project.console.aiSystems.fields.purposePlaceholder')"
                :disabled="!itemEditable"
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
                :disabled="!itemEditable"
                data-test-id="ais-end-users"
              />
            </CFormGroup>
          </CPanel>

          <GovernanceCard
            :title="$t('project.console.aiSystems.governance.knowledgeBases')"
            :text="$t('project.console.aiSystems.governance.knowledgeBasesText')"
            :empty-text="
              readsRegister
                ? $t(
                    `project.console.aiSystems.governance.${knowledgeBasesDeclared ? 'knowledgeBasesEmpty' : 'knowledgeBasesNone'}`,
                  )
                : $t('project.console.restricted.inline')
            "
            :icon="KB.icon"
            :hue="KB.hue"
            :items="usedKnowledgeBases"
            test-id="ais-governance-knowledgeBases"
          />
          <GovernanceCard
            :title="$t('project.console.aiSystems.governance.personalData')"
            :text="$t('project.console.aiSystems.governance.personalDataText')"
            :empty-text="
              readsData
                ? $t(
                    `project.console.aiSystems.governance.${sensitiveEntries.length ? 'personalDataEmpty' : 'personalDataNone'}`,
                  )
                : $t('project.console.restricted.inline')
            "
            icon="pi pi-shield"
            hue="teal"
            :items="usedPersonalData"
            test-id="ais-governance-personalData"
          />
        </div>
      </template>

      <ComponentPicker
        v-model="draft.entries"
        :nodes="nodes"
        :edges="edges"
        :editable="itemEditable"
        :project="project"
        test-id="ais-picker"
      />
    </PanelBody>

    <ClassificationTab
      v-else-if="tab === 'classification'"
      v-model="draft.classification"
      role="tabpanel"
      :editable="itemEditable"
    />

    <DocumentationTab
      v-else-if="tab === 'oversight'"
      v-model="draft.oversight"
      role="tabpanel"
      section="oversight"
      :points="OVERSIGHT_POINTS"
      icon="pi pi-user-edit"
      hue="blue"
      :editable="itemEditable"
      test-id="ais-oversight"
    />

    <DocumentationTab
      v-else-if="tab === 'transparency'"
      v-model="draft.transparency"
      role="tabpanel"
      section="transparency"
      :points="TRANSPARENCY_POINTS"
      icon="pi pi-eye"
      hue="purple"
      :editable="itemEditable"
      test-id="ais-transparency"
    />

    <PanelBody v-else role="tabpanel" data-test-id="ais-scenarios">
      <CPanel
        class="w-full"
        icon="pi pi-exclamation-circle"
        hue="red"
        :title="$t('project.console.aiSystems.scenarios.title')"
        :description="$t('project.console.aiSystems.scenarios.intro')"
      >
        <template #actions>
          <span
            v-if="draft.id"
            class="shrink-0 text-xs font-bold rounded-full px-2 py-0.5"
            :class="related.length ? RED.pill : 'bg-emphasis text-muted-color'"
            data-test-id="ais-scenarios-count"
          >
            {{ related.length }}
          </span>
          <template v-if="itemEditable && draft.id">
            <Button
              size="small"
              aria-haspopup="true"
              aria-controls="ais-add-scenario-menu"
              data-test-id="ais-add-scenario"
              @click="addMenu.toggle($event)"
            >
              <i class="pi pi-plus" />
              <span>{{ $t('project.console.risk.addScenario') }}</span>
              <i class="pi pi-chevron-down text-xs" />
            </Button>
            <Menu id="ais-add-scenario-menu" ref="addMenu" :model="addItems" popup>
              <template #item="{ item, props: itemProps }">
                <a
                  v-bind="itemProps.action"
                  class="flex items-center gap-2"
                  :data-test-id="`ais-new-${item.kind}`"
                >
                  <i :class="item.icon" />
                  <span>{{ item.label }}</span>
                </a>
              </template>
            </Menu>
          </template>
        </template>
        <p
          v-if="!draft.id || !readsScenarios"
          class="rounded-lg border border-surface bg-emphasis/40 p-3.5 text-xs text-muted-color"
          data-test-id="ais-scenarios-empty"
        >
          {{
            readsScenarios
              ? $t('project.console.aiSystems.scenarios.saveFirst')
              : $t('project.console.restricted.inline')
          }}
        </p>
        <template v-else>
          <section class="flex flex-col gap-2" data-test-id="ais-scenarios-linked">
            <h3 class="text-xs font-semibold text-muted-color">
              {{ $t('project.console.aiSystems.scenarios.linked') }}
            </h3>
            <p
              v-if="!related.length"
              class="rounded-lg border border-surface bg-emphasis/40 p-3.5 text-xs text-muted-color"
              data-test-id="ais-scenarios-none-linked"
            >
              {{ $t('project.console.aiSystems.scenarios.empty') }}
            </p>
            <ul v-else class="flex flex-col gap-2">
              <li v-for="s in related" :key="s.id">
                <RouterLink
                  :to="scenarioLink(s)"
                  class="flex flex-col gap-1 rounded-lg border border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
                  :data-test-id="`ais-scenario-${s.id}`"
                >
                  <span class="flex items-center gap-2">
                    <span class="flex-1 min-w-0 text-item-title">
                      {{ s.title || $t('project.console.risk.untitled') }}
                    </span>
                    <CPill
                      :tone="s.kind === 'benefit' ? 'green' : 'red'"
                      :icon="s.kind === 'benefit' ? 'pi pi-arrow-up' : 'pi pi-arrow-down'"
                    >
                      {{ $t(`project.console.risk.kinds.${s.kind}`) }}
                    </CPill>
                    <i class="pi pi-chevron-right text-xs text-muted-color" />
                  </span>
                  <span class="text-xs text-muted-color">{{ linkedLine(s) }}</span>
                </RouterLink>
              </li>
            </ul>
          </section>
          <section
            v-if="unlinked.length"
            class="flex flex-col gap-2"
            data-test-id="ais-scenarios-unlinked"
          >
            <h3 class="flex items-center gap-2 text-xs font-semibold text-muted-color">
              {{ $t('project.console.aiSystems.scenarios.unlinked') }}
              <span class="rounded-full bg-emphasis px-2 py-0.5 text-xs font-bold">
                {{ unlinked.length }}
              </span>
            </h3>
            <ul class="flex flex-col gap-2">
              <li
                v-for="s in unlinked"
                :key="s.id"
                class="flex items-center gap-2 rounded-lg border border-dashed border-surface px-3 py-2.5 transition-colors hover:bg-emphasis"
              >
                <RouterLink
                  :to="scenarioLink(s)"
                  class="flex flex-1 min-w-0 flex-col gap-1"
                  :data-test-id="`ais-unlinked-${s.id}`"
                >
                  <span class="text-item-title whitespace-normal break-words">
                    {{ s.title || $t('project.console.risk.untitled') }}
                  </span>
                  <span class="text-xs text-muted-color">{{ scenarioLine(s) }}</span>
                </RouterLink>
                <CPill
                  :tone="s.kind === 'benefit' ? 'green' : 'red'"
                  :icon="s.kind === 'benefit' ? 'pi pi-arrow-up' : 'pi pi-arrow-down'"
                >
                  {{ $t(`project.console.risk.kinds.${s.kind}`) }}
                </CPill>
                <Button
                  v-if="mayLink"
                  :label="$t('project.console.aiSystems.scenarios.linkHere')"
                  size="small"
                  severity="secondary"
                  variant="outlined"
                  :loading="linking === s.id"
                  :disabled="!!linking"
                  :data-test-id="`ais-link-${s.id}`"
                  @click="linkHere(s)"
                />
                <RouterLink
                  :to="scenarioLink(s)"
                  :aria-label="s.title || $t('project.console.risk.untitled')"
                  tabindex="-1"
                >
                  <i class="pi pi-chevron-right text-xs text-muted-color" />
                </RouterLink>
              </li>
            </ul>
          </section>
        </template>
      </CPanel>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.aiSystems.back')"
    @back="close"
  />
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import { ownOver } from '@/utils/itemNav'
import {
  components,
  hue,
  resourceKind,
  useConfirmDelete,
  usePresence,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { entriesInSystem, LEVEL_TONE, sensitiveDataFromApi } from '../../config/sensitiveData'
import {
  knowledgeRegisterFromApi,
  STATUS_TONE as KR_STATUS_TONE,
} from '../../config/knowledgeRegister'
import { useRoute, useRouter } from 'vue-router'
import {
  aiSystemFromApi,
  aiSystemMatches,
  aiSystemPayload,
  aiSystemSnapshot,
  aiSystemStage,
  blankAiSystem,
  componentCount,
  entryChanges,
  hasAgent,
  knowledgeBasesOf,
  parseEntry,
  pickableNodes,
} from '../../config/aiSystems'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import { scenarioFromApi, scenarioKindIcon, scenarioPayload } from '../../config/riskFrameworks'
import { useAreaCapability, useSectionRead } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useProjectModules } from '../../composables/useProjectModules'
import { usePanelSave } from '../../composables/usePanelSave'
import { useRecords } from '../../composables/useRecords'
import { useItemMenu } from '../../composables/useItemMenu'
import { relativeTime } from '../../utils/time'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import { classify, progress } from '../../config/aiClassification'
import { OVERSIGHT_POINTS, recordedLabel, TRANSPARENCY_POINTS } from '../../config/aiDocumentation'
import ClassificationTab from './ClassificationTab.vue'
import ComponentPicker from './ComponentPicker.vue'
import DocumentationTab from './DocumentationTab.vue'
import GovernanceCard from './GovernanceCard.vue'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { listAll } from '@/utils/listAll'

// Govern › AI Systems: the project's AI systems as cards or a list, each the
// set of this project's resources that serve one intended purpose. One opens
// in a panel: its purpose and expected end users and the resources it is
// built from, its EU AI Act classification, what is recorded about its human
// oversight and transparency, then the risk scenarios attributed to it.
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

// The open item changes, and goes, only as far as the server lets the person:
// its own canUpdate and canDelete; a new one is the register's to create.
const itemEditable = computed(() => editable.value && (!original.value || original.value.canUpdate))
const itemDeletable = computed(() => editable.value && !!original.value?.canDelete)

// The registers this one shows from, each hidden when the viewer's project
// roles do not read it.
const readsScenarios = useSectionRead(() => props.project, REGISTER_SECTIONS.riskScenarios)
const readsRegister = useSectionRead(() => props.project, REGISTER_SECTIONS.knowledgeRegister)
const readsData = useSectionRead(() => props.project, REGISTER_SECTIONS.sensitiveData)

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

const AI_SYSTEM = resourceKind('system:project-ai-system')
const KB = resourceKind('system:knowledge-base')

// The scenario card's red, as the Risk Registry's own.
const RED = hue('red')
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()
const { openId, open, replace, close } = useOpenPanel()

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
const { items, loading, failed } = records
const pending = useHeldLoading(loading)

// The project's resources and their links, and its risk scenarios.
const graph = ref({ nodes: [], edges: [] })
const scenarios = ref([])
const registerEntries = ref([])

const loadGraph = async () => {
  const g = await $SystemAPI.projectGraph({ projectID: projectID.value })
  graph.value = {
    nodes: g?.nodes || [],
    edges: (g?.edges || []).map(e => ({ source: String(e.sourceID), target: String(e.targetID) })),
  }
}

const loadScenarios = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectFriaScenarioList', {
    projectID: projectID.value,
    limit: 500,
  })
  scenarios.value = (set || []).map(scenarioFromApi)
}

// The Data Governance knowledge register: the governance record of each
// knowledge base, matched to a system by the modules it is built on.
const loadRegister = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectKnowledgeRegisterList', {
    projectID: projectID.value,
    limit: 500,
  })
  registerEntries.value = (set || []).map(knowledgeRegisterFromApi)
}

// Whether the project records any knowledge base at all.
const knowledgeBasesDeclared = computed(() => registerEntries.value.length > 0)

// The Sensitive Data Registry, matched to a system by where each entry's data
// appears among the system's components.
const sensitiveEntries = ref([])
const loadSensitiveData = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectSensitiveDataList', {
    projectID: projectID.value,
    limit: 500,
  })
  sensitiveEntries.value = (set || []).map(sensitiveDataFromApi)
}

// The project's modules with their fields, for the module chips and field
// chips the governance cards show.
const { load: loadModules, moduleOf } = useProjectModules(toRef(props, 'project'))

const moduleIDsOf = entries =>
  entries
    .map(parseEntry)
    .filter(e => e?.kind === 'module')
    .map(e => e.id)

// The names of the agents, chatbots and connections a system includes, from
// the project graph.
const componentNames = entries => {
  const keys = new Set(
    entries
      .map(parseEntry)
      .filter(e => e && e.kind !== 'module')
      .map(e => `${e.kind}:${e.id}`),
  )
  return graph.value.nodes.filter(n => keys.has(`${n.kind}:${n.id}`)).map(n => n.name)
}

const personalOn = s =>
  entriesInSystem(sensitiveEntries.value, {
    modules: moduleIDsOf(s.entries).map(moduleOf),
    names: componentNames(s.entries),
  })

onMounted(() =>
  Promise.all([
    records.load(),
    loadGraph(),
    loadScenarios(),
    loadRegister(),
    loadSensitiveData(),
    loadModules(),
  ]).catch(err => $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)),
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

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'ais-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'ais-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`project.console.aiSystems.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

const stageTone = s => (aiSystemStage(s) === 'defined' ? 'live' : 'draft')
const stageLabel = s => t(`project.console.aiSystems.stages.${aiSystemStage(s)}`)

const componentsLine = s => {
  const count = componentCount(s.entries)
  return t('project.console.aiSystems.componentsIncluded', { count }, count)
}

// The card footer: whether governed data is linked to the system.
const governanceLine = s =>
  t(
    `project.console.aiSystems.governance.${knowledgeBasesOf(s.entries, registerEntries.value).length || personalOn(s).length ? 'linked' : 'unlinked'}`,
  )

const personalDataLine = s => {
  if (!readsData.value) return t('project.console.restricted.inline')
  const count = personalOn(s).length
  return t('project.console.aiSystems.tags.personalData', { count }, count)
}

const knowledgeBasesLine = s => {
  if (!readsRegister.value) return t('project.console.restricted.inline')
  const count = knowledgeBasesOf(s.entries, registerEntries.value).length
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

// --- panel -------------------------------------------------------------------

const draft = ref(null)
const original = computed(() =>
  openId.value && openId.value !== 'new' ? records.byId(openId.value) : null,
)

// The fields, then the entries that changed against the stored system.
const write = async (s, opts) => {
  const before = s.id ? records.byId(s.id)?.entries || [] : []
  const saved = await records.save(s, opts)
  const { add, remove } = entryChanges(before, s.entries)
  const base = { projectID: projectID.value, projectAiSystemID: saved.id }
  for (const resourceRef of add) await $SystemAPI.projectAiSystemEntryAdd({ ...base, resourceRef })
  for (const resourceRef of remove)
    await $SystemAPI.projectAiSystemEntryRemove({ ...base, resourceRef })
  saved.entries = [...s.entries]
  return saved
}

// The stored item again: for the conflict dialog's Reload and the shell's
// live-change strip.
async function reloadOpen() {
  await records.load()
  draft.value = original.value ? clone(original.value) : null
  saving.reset()
}

// Who else has the open item open, for the topbar pill.
usePresence(
  () => (draft.value?.id ? [`corteza::system:project-ai-system/${draft.value.id}`] : []),
  { reload: reloadOpen },
)

const saving = usePanelSave({
  draft,
  editable: itemEditable,
  snapshot: aiSystemSnapshot,
  write,
  meta: ['id', 'createdAt', 'updatedAt'],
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

// The register entries built on the modules the open system includes, each
// with those modules by name, its lifecycle status and its use and
// languages; none while the version has not declared knowledge bases.
const usedKnowledgeBases = computed(() =>
  knowledgeBasesDeclared.value
    ? knowledgeBasesOf(draft.value?.entries || [], registerEntries.value).map(kb => ({
        id: kb.id,
        name: kb.name,
        status: {
          label: krLabel('statuses', kb.status),
          tone: KR_STATUS_TONE[kb.status] || 'draft',
        },
        meta: [krLabel('uses', kb.intendedUse), ...kb.languages].filter(Boolean).join(' · '),
        modules: kb.modules.map(moduleOf),
      }))
    : [],
)

// The Sensitive Data Registry entries whose data appears in the open
// system: each with its level, category and subject, its purpose, and the
// system's modules it is held in.
const usedPersonalData = computed(() => {
  if (!draft.value) return []
  const ids = new Set(moduleIDsOf(draft.value.entries))
  return personalOn(draft.value).map(e => ({
    id: e.id,
    name: e.name,
    status: { label: sdLabel('levels', e.level), tone: LEVEL_TONE[e.level] || 'draft' },
    meta: [sdLabel('categories', e.category), e.subject].filter(Boolean).join(' · '),
    detail: e.purpose,
    modules: [...new Set(e.locations.map(l => l.moduleID).filter(id => ids.has(id)))].map(moduleOf),
  }))
})

const sdLabel = (group, key) => {
  const path = `project.console.sensitiveData.${group}.${key}`
  return key && te(path) ? t(path) : key || ''
}

const krLabel = (group, key) => {
  const path = `project.console.knowledgeRegister.${group}.${key}`
  return key && te(path) ? t(path) : key || ''
}

const tab = ref('components')
watch(openId, () => (tab.value = 'components'))

// The scenarios linked to this system by name, and those linked to none,
// which are considered against every system.
const related = computed(() =>
  draft.value?.id ? scenarios.value.filter(s => s.aiSystemIDs.includes(draft.value.id)) : [],
)
const unlinked = computed(() =>
  draft.value?.id ? scenarios.value.filter(s => !s.aiSystemIDs.length) : [],
)

// A linked scenario's line, naming the other systems it is linked to.
const linkedLine = s => {
  const others = s.aiSystemIDs
    .filter(id => id !== draft.value?.id)
    .map(id => items.value.find(x => x.id === id)?.name || t('project.console.aiSystems.untitled'))
  return [
    scenarioLine(s),
    others.length && t('project.console.aiSystems.scenarios.also', { names: others.join(', ') }),
  ]
    .filter(Boolean)
    .join(' · ')
}

// Linking writes the scenario itself, so it takes the right to edit the Risk
// Registry on a draft.
const mayEditContextScenarios = useAreaCapability(
  () => props.project,
  'context.riskScenarios',
  'edit',
)
const mayEditGovernScenarios = useAreaCapability(
  () => props.project,
  'govern.riskScenarios',
  'edit',
)
const mayLink = computed(
  () => props.editable && (mayEditContextScenarios.value || mayEditGovernScenarios.value),
)

const linking = ref('')
const linkHere = async s => {
  linking.value = s.id
  try {
    const saved = await $SystemAPI.projectFriaScenarioUpdate({
      projectID: projectID.value,
      projectFriaScenarioID: s.id,
      ...scenarioPayload({ ...s, aiSystemIDs: [draft.value.id] }),
    })
    const next = scenarioFromApi(saved)
    scenarios.value = scenarios.value.map(x => (x.id === next.id ? next : x))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.aiSystems.scenarios.linkFailed'))(err)
  } finally {
    linking.value = ''
  }
}

// The classification tab's badge: the result once settled, in its tone,
// otherwise how many of the questions that apply are answered.
const classificationBadge = computed(() => {
  const c = draft.value?.classification || {}
  const { riskClass, tone } = classify(c)
  if (riskClass)
    return { count: t(`project.console.aiSystems.classification.short.${riskClass}`), tone }
  const { done, live } = progress(c)
  return { count: `${done}/${live}` }
})

const tabs = computed(() => [
  { key: 'components', label: t('project.console.aiSystems.tabs.components') },
  {
    key: 'classification',
    label: t('project.console.aiSystems.classification.tab'),
    ...classificationBadge.value,
  },
  {
    key: 'oversight',
    label: t('project.console.aiSystems.oversight.tab'),
    count: recordedLabel(draft.value?.oversight, OVERSIGHT_POINTS),
  },
  {
    key: 'transparency',
    label: t('project.console.aiSystems.transparency.tab'),
    count: recordedLabel(draft.value?.transparency, TRANSPARENCY_POINTS),
  },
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

const scenarioLink = s => scenarioRoute({ framework: s.framework, panel: s.id })

// The two kinds a new scenario can be, as the Risk Registry offers them.
const addMenu = ref(null)
const addItems = computed(() =>
  ['harm', 'benefit'].map(kind => ({
    kind,
    label: t(kind === 'harm' ? 'project.console.risk.addHarm' : 'project.console.risk.addBenefit'),
    icon: scenarioKindIcon(kind),
    command: () => newScenario(kind),
  })),
)

const newScenario = kind =>
  router.push(scenarioRoute({ panel: 'new', kind, aiSystem: draft.value.id }))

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
        $toast?.toastErrorHandler(t('project.console.panel.deleteFailed'))(err)
      }
    },
  })

// An AI system's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const nameOf = s => s.name || t('project.console.aiSystems.untitled')
const menuLabel = s => itemMenu.label(nameOf(s))
const menuOf = itemMenu.recordsMenu(records, {
  type: 'corteza::system:project-ai-system',
  nameOf,
  editable,
  message: name => t('project.console.aiSystems.deleteConfirm', { name }),
})
</script>
