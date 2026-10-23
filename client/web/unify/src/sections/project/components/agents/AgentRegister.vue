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
          <CompanionLauncher
            :flow="FLOW"
            :project="project"
            :editable="editable"
            :intro="!loading && !agents.length"
          />
        </span>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="ag-failed">
      {{ $t('project.console.agents.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!rows.length" data-test-id="ag-empty">
      {{ agents.length ? $t('project.console.register.none') : $t('project.console.agents.empty') }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <DataTable
        :pt="LIST_PT"
        :value="rows"
        data-key="agentID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="ag-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t('project.console.agents.columns.agent')">
          <template #body="{ data: a }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`ag-row-${a.agentID}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tileOf(a.facts)"
              >
                <i :class="ICON" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ a.facts.name }}
                </div>
                <div class="text-xs text-muted-color whitespace-normal break-words">
                  {{ a.facts.description || $t('project.console.agents.noDescription') }}
                </div>
              </div>
            </div>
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
        <Column :header="$t('project.console.agents.columns.guardrails')">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-nowrap">{{ guardrailsOf(a.facts) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.agents.columns.tools')">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-nowrap">{{ toolsOf(a.facts) }}</span>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="ag-grid"
    >
      <CCard
        v-for="a in rows"
        :key="a.agentID"
        :icon="ICON"
        :hue="a.facts.active ? AGENT.hue : 'gray'"
        :subtitle="$t('project.console.agents.agent')"
        clickable
        :data-test-id="`ag-card-${a.agentID}`"
        @click="openEditor(a)"
      >
        <template #title>
          <span data-test-id="ag-card-name">{{ a.facts.name }}</span>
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
          {{ a.facts.description || $t('project.console.agents.noDescription') }}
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
            {{ guardrailsOf(a.facts) }} · {{ toolsOf(a.facts) }}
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

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t('project.console.agents.newTitle')"
      :default-name="defaultName"
      :with-description="true"
      :creating="creating"
      test-id="ag-new-dialog"
      @create="createAgent"
    />
  </div>
</template>

<script setup>
import { openInNewTab } from '../../utils/newTab'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, resourceKind, tile } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  agentFacts,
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
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import NewItemDialog from '../shared/NewItemDialog.vue'
import SectionLead from '../shared/SectionLead.vue'

// Build › Agents: the agents of the shown version as cards or a list, each
// with its status, whether it can be invoked, its guardrails and its tool
// grants. One opens in the agent editor in a new tab. On the draft, New
// agent adds an inactive "Agent N", and the companion (flow 3.4) builds a
// configured one; the list is read again after each companion apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const FLOW = '3.4'
const AGENT = resourceKind('system:agent')
const ICON = AGENT.icon

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const agents = ref([])
const providers = ref([])
// The Project AI, which a new agent starts on.
const defaultProviderID = ref('')
const loading = ref(true)
const failed = ref(false)
const creating = ref(false)

const projectID = computed(() => String(props.project.projectID))

const all = computed(() =>
  agents.value.map(a => ({
    agentID: String(a.agentID),
    facts: agentFacts(a, providers.value),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const filters = computed(() => [
  statusFilter({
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

const countsLabel = computed(() => {
  const n = agents.value.length
  const active = all.value.filter(r => r.facts.active).length
  return [
    t('project.console.agents.count', { count: n }, n),
    t('project.console.agents.activeCount', { count: active }),
  ].join(' · ')
})

const tileOf = facts => tile(facts.active ? AGENT.hue : 'gray')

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
  ({ active: 'green', needs: 'amber', inactive: 'neutral' })[agentState(facts).key]

const stateTip = facts => (agentState(facts).key === 'needs' ? missingOf(facts) : undefined)

const invocableOf = facts =>
  facts.invocable ? t('project.console.agents.invocable') : t('project.console.agents.notInvocable')

const missingOf = facts =>
  facts.missing.length
    ? t('project.console.agents.missing.lead', {
        reasons: facts.missing.map(m => t(`project.console.agents.missing.${m}`)).join(' '),
      })
    : undefined

const guardrailsOf = facts =>
  facts.guardrails
    ? t('project.console.agents.guardrails', { count: facts.guardrails }, facts.guardrails)
    : t('project.console.agents.noGuardrails')

const toolsOf = facts =>
  facts.tools ? t('project.console.agents.tools') : t('project.console.agents.noTools')

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [list, active, permits] = await Promise.all([
      $SystemAPI.agentList({ projectID: projectID.value, limit: 1000 }),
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

const createAgent = async ({ name, description }) => {
  if (creating.value) return
  creating.value = true
  try {
    await openInNewTab(async () => {
      const payload = newAgentPayload({
        projectID: projectID.value,
        name,
        description,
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
</script>
