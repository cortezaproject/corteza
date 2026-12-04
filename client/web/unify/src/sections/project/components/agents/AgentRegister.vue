<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="ag-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ag-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="ag-read-only">
      {{ $t('project.console.agents.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.agents.search')"
      test-id="ag"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t('project.console.agents.new')"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="ag-new"
          @click="dialogOpen = true"
        />
        <span class="contents" data-test-id="ag-companion">
          <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        </span>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="agentID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="ag-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t('project.console.agents.columns.agent')">
          <template #body="{ data: a }">
            <CEntityLabel
              lift
              size="sm"
              :icon="a.tile.icon"
              :hue="a.tile.hue"
              :subtitle="$t('project.console.agents.noDescription')"
              :data-test-id="`ag-row-${a.agentID}`"
            >
              <template v-if="a.tile.image" #icon>
                <img :src="a.tile.image" alt="" class="w-full h-full object-contain p-1 bg-white" />
              </template>
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  {{ a.facts.name }}
                  <CLabelList :labels="a.facts.labels" :projectID="project.projectID" small />
                </span>
              </template>
              <template v-if="a.facts.description" #subtitle>
                <CMarkdownLine :source="a.facts.description" />
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t('project.console.agents.columns.status')">
          <template #body="{ data: a }">
            <CPill v-tooltip.bottom="stateTip(a.facts)" :tone="toneOf(a.facts)">
              {{ statusOf(a.facts) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t('project.console.agents.columns.invocable')">
          <template #body="{ data: a }">
            <CPill
              v-tooltip.bottom="missingOf(a.facts)"
              variant="outline"
              :tone="a.facts.invocable ? 'violet' : 'plain'"
            >
              {{ invocableOf(a.facts) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t('project.console.agents.columns.rules')">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-nowrap">{{ rulesOf(a.facts) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.agents.columns.tools')">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-nowrap">{{ toolsOf(a.facts) }}</span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: a }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(a)"
                :label="menuLabel(a)"
                :test-id="`ag-row-menu-${a.agentID}`"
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

    <CEmptyState v-else-if="failed" data-test-id="ag-failed">
      {{ $t('project.console.agents.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="ag-grid"
    >
      <CCard
        v-for="a in paged"
        :key="a.agentID"
        :items="menuOf(a)"
        :menu-label="menuLabel(a)"
        :menu-test-id="`ag-menu-${a.agentID}`"
        :icon="a.tile.icon"
        :hue="a.tile.hue"
        :subtitle="$t('project.console.agents.agent')"
        clickable
        :data-test-id="`ag-card-${a.agentID}`"
        @click="openEditor(a)"
      >
        <template v-if="a.tile.image" #icon>
          <img :src="a.tile.image" alt="" class="w-full h-full object-contain p-1 bg-white" />
        </template>
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="ag-card-name">{{ a.facts.name }}</span>
            <CLabelList :labels="a.facts.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <template #aside>
          <CPill
            v-tooltip.bottom="stateTip(a.facts)"
            :tone="toneOf(a.facts)"
            data-test-id="ag-card-status"
          >
            {{ statusOf(a.facts) }}
          </CPill>
        </template>
        <span data-test-id="ag-card-description">
          <CMarkdownLine v-if="a.facts.description" :source="a.facts.description" />
          <template v-else>{{ $t('project.console.agents.noDescription') }}</template>
        </span>
        <template #chips>
          <CPill
            v-if="agentState(a.facts).key !== 'needs'"
            v-tooltip.bottom="missingOf(a.facts)"
            variant="outline"
            :tone="a.facts.invocable ? 'violet' : 'plain'"
            data-test-id="ag-card-invocable"
          >
            {{ invocableOf(a.facts) }}
          </CPill>
        </template>
        <template #footer>
          <span class="flex-1 min-w-0 whitespace-normal break-words" data-test-id="ag-card-meta">
            {{ rulesOf(a.facts) }} · {{ toolsOf(a.facts) }}
          </span>
          <i
            v-tooltip.bottom="$t('project.console.agents.openEditor')"
            class="pi pi-external-link text-xs"
            :aria-label="$t('project.console.agents.openEditor')"
            data-test-id="ag-card-open"
          />
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="ag" />

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t('project.console.agents.newTitle')"
      :default-name="defaultName"
      kind="system:agent"
      :with-description="true"
      :creating="creating"
      test-id="ag-new-dialog"
      @create="createAgent"
    />
  </div>
</template>

<script setup>
import { cardTile } from '@/utils/itemNav'
import { openInNewTab } from '../../utils/newTab'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, useHeldLoading, useClientPages } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useItemMenu } from '../../composables/useItemMenu'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  agentFacts,
  agentName,
  agentState,
  newAgentPayload,
  nextAgentNumber,
  sortAgents,
} from '../../config/agents'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { defaultAiProviderID } from '../../config/aiProviders'
import { useCompanionStore } from '../../stores/companion'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import NewItemDialog from '../shared/NewItemDialog.vue'
import SectionLead from '../shared/SectionLead.vue'
import { listAll } from '@/utils/listAll'

// Build › Agents: the agents of the shown version as cards or a list, each
// with its labels, its status, whether it can be invoked, its rules and its
// tool grants. One opens in the agent editor in a new tab. On the draft, New
// agent adds an inactive "Agent N", and the companion (flow 3.4) builds a
// configured one; the list is read again after each companion apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'build.agents', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const FLOW = '3.4'

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CEntityLabel,
  CLabelList,
  CMarkdownLine,
  CPanel,
  CPill,
  CTableSkeleton,
} = components
const { t } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const agents = ref([])
const providers = ref([])
// The Project AI, which a new agent starts on.
const defaultProviderID = ref('')
const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const creating = ref(false)

const projectID = computed(() => String(props.project.projectID))

const all = computed(() =>
  agents.value.map(a => ({
    agentID: String(a.agentID),
    name: agentName(a),
    canGrant: !!a.canGrant,
    canDelete: !!a.canDeleteAgent,
    facts: agentFacts(a, providers.value),
    tile: cardTile({
      icon: a.meta?.icon,
      color: a.meta?.color,
      kind: 'system:agent',
      active: a.status === 'active',
    }),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const filters = computed(() => [
  statusFilter({
    quick: true,
    label: t('project.console.agents.columns.status'),
    all: t('project.console.register.allStatuses'),
    items: all.value,
    statusOf: r => agentState(r.facts).key,
    labelOf: key => t(`project.console.agents.status.${key === 'needs' ? 'notInvocableYet' : key}`),
    order: ['active', 'needs', 'inactive'],
  }),
])

const rows = computed(() =>
  all.value.filter(
    r =>
      (!filter.value.status || agentState(r.facts).key === filter.value.status) &&
      textMatches(query.value, r.facts.name, r.facts.description),
  ),
)

const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!rows.value.length)
    return {
      id: 'ag-empty',
      text: agents.value.length
        ? t('project.console.register.none')
        : t('project.console.agents.empty'),
    }
  return null
})

const countsLabel = computed(() => {
  const n = agents.value.length
  const active = all.value.filter(r => r.facts.active).length
  return [
    t('project.console.agents.count', { count: n }, n),
    t('project.console.agents.activeCount', { count: active }),
  ].join(' · ')
})

// One state: inactive, active, or active but not yet invocable and why.
const statusOf = facts => {
  const { key, needs } = agentState(facts)
  return key === 'needs'
    ? t('project.console.agents.status.needs', {
        what: t(`project.console.agents.status.needsWhat.${needs || 'model'}`),
      })
    : t(`project.console.agents.status.${key}`)
}

const toneOf = facts =>
  ({ active: 'positive', needs: 'attention', inactive: 'neutral' })[agentState(facts).key]

const stateTip = facts => (agentState(facts).key === 'needs' ? missingOf(facts) : undefined)

const invocableOf = facts =>
  facts.invocable ? t('project.console.agents.invocable') : t('project.console.agents.notInvocable')

const missingOf = facts =>
  facts.missing.length
    ? t('project.console.agents.missing.lead', {
        reasons: facts.missing.map(m => t(`project.console.agents.missing.${m}`)).join(' '),
      })
    : undefined

const rulesOf = facts =>
  facts.rules
    ? t('project.console.agents.rules', { count: facts.rules }, facts.rules)
    : t('project.console.agents.noRules')

const toolsOf = facts =>
  facts.tools ? t('project.console.agents.tools') : t('project.console.agents.noTools')

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [list, active, permits] = await Promise.all([
      listAll($SystemAPI, 'agentList', { projectID: projectID.value, limit: 1000 }),
      $SystemAPI.llmProviderList({ status: 'active' }).catch(() => ({ set: [] })),
      $SystemAPI.projectListAiProviders({ projectID: projectID.value }).catch(() => ({ set: [] })),
    ])
    agents.value = sortAgents(list?.set || [])
    providers.value = (active?.set || []).filter(
      p => !p.deletedAt && p.status === 'active' && !p.isGuard,
    )
    defaultProviderID.value = defaultAiProviderID(permits?.set)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t('project.console.agents.loadFailed'))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

const companion = useCompanionStore()

watch(
  () => companion.applying,
  (now, was) => {
    if (was && !now) load()
  },
)

const openEditor = a => {
  const { href } = router.resolve({ name: 'agentic.edit', params: { agentID: a.agentID } })
  window.open(href, '_blank')
}

// New agent: the dialog names it, then it is made and its editor opens
// in a new tab.
const dialogOpen = ref(false)
const nameOfNew = n => t('project.console.agents.newName', { n })
const defaultName = computed(() => nameOfNew(nextAgentNumber(agents.value, nameOfNew)))

const createAgent = async ({ name, description, icon, color }) => {
  if (creating.value) return
  creating.value = true
  try {
    await openInNewTab(async () => {
      const payload = newAgentPayload({
        projectID: projectID.value,
        name,
        description,
        icon,
        color,
        agents: agents.value,
        llmProviderID: defaultProviderID.value,
      })
      const made = await $SystemAPI.agentCreate(payload)
      agents.value = [...agents.value, made]
      dialogOpen.value = false
      return router.resolve({ name: 'agentic.edit', params: { agentID: made.agentID } }).href
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.agents.createFailed'))(err)
  } finally {
    creating.value = false
  }
}

// An agent's ⋮: Permissions and Delete, each by the agent's own rights.
const itemMenu = useItemMenu()
const menuLabel = a => itemMenu.label(a.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:agent',
  idOf: a => a.agentID,
  nameOf: a => a.name,
  editable,
  canGrant: a => a.canGrant,
  canDelete: a => a.canDelete,
  remove: async a => {
    await $SystemAPI.agentDelete({ agentID: a.agentID })
    agents.value = agents.value.filter(x => String(x.agentID) !== a.agentID)
  },
})
</script>
