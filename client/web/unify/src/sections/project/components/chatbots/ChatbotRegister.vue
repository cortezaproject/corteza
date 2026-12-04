<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="cb-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="cb-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="cb-read-only">
      {{ $t('project.console.chatbots.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.chatbots.search')"
      test-id="cb"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t('project.console.chatbots.new')"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="cb-new"
          @click="dialogOpen = true"
        />
        <span class="contents" data-test-id="cb-companion">
          <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        </span>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="chatbotID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="cb-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t('project.console.chatbots.columns.chatbot')">
          <template #body="{ data: c }">
            <CEntityLabel
              lift
              size="sm"
              :icon="c.tile.icon"
              :hue="c.tile.hue"
              :subtitle="excerptOf(c.facts)"
              :data-test-id="`cb-row-${c.chatbotID}`"
            >
              <template v-if="c.tile.image" #icon>
                <img :src="c.tile.image" alt="" class="w-full h-full object-contain p-1 bg-white" />
              </template>
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  {{ c.facts.name }}
                  <CLabelList :labels="c.facts.labels" :projectID="project.projectID" small />
                </span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t('project.console.chatbots.columns.status')">
          <template #body="{ data: c }">
            <CPill :tone="c.facts.enabled ? 'positive' : 'neutral'">{{ statusOf(c.facts) }}</CPill>
          </template>
        </Column>
        <Column :header="$t('project.console.chatbots.columns.journey')">
          <template #body="{ data: c }">
            <span class="text-sm text-color whitespace-nowrap">{{ stepsOf(c.facts) }}</span>
          </template>
        </Column>
        <Column :header="$t('project.console.chatbots.columns.handoff')">
          <template #body="{ data: c }">
            <CPill variant="outline" :tone="c.facts.handoff ? 'red' : 'plain'">
              {{ handoffOf(c.facts) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t('project.console.chatbots.columns.reach')">
          <template #body="{ data: c }">
            <span
              v-tooltip.bottom="missingOf(c.facts)"
              class="text-sm text-color whitespace-nowrap"
            >
              {{ metaOf(c.facts) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: c }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(c)"
                :label="menuLabel(c)"
                :test-id="`cb-row-menu-${c.chatbotID}`"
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

    <CEmptyState v-else-if="failed" data-test-id="cb-failed">
      {{ $t('project.console.chatbots.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="cb-grid"
    >
      <CCard
        v-for="c in paged"
        :key="c.chatbotID"
        :items="menuOf(c)"
        :menu-label="menuLabel(c)"
        :menu-test-id="`cb-menu-${c.chatbotID}`"
        :icon="c.tile.icon"
        :hue="c.tile.hue"
        clickable
        :data-test-id="`cb-card-${c.chatbotID}`"
        @click="openEditor(c)"
      >
        <template v-if="c.tile.image" #icon>
          <img :src="c.tile.image" alt="" class="w-full h-full object-contain p-1 bg-white" />
        </template>
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="cb-card-name">{{ c.facts.name }}</span>
            <CLabelList :labels="c.facts.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <template #subtitle>
          <span data-test-id="cb-card-kind">{{ kindOf(c.facts) }}</span>
        </template>
        <template #aside>
          <CPill :tone="c.facts.enabled ? 'positive' : 'neutral'" data-test-id="cb-card-status">
            {{ statusOf(c.facts) }}
          </CPill>
        </template>
        <span
          v-if="c.facts.description"
          class="block whitespace-normal break-words"
          data-test-id="cb-card-description"
        >
          <CMarkdownLine :source="c.facts.description" />
        </span>
        <span data-test-id="cb-card-excerpt">{{ excerptOf(c.facts) }}</span>
        <template #chips>
          <CPill
            variant="outline"
            :tone="c.facts.handoff ? 'red' : 'plain'"
            data-test-id="cb-card-handoff"
          >
            {{ handoffOf(c.facts) }}
          </CPill>
        </template>
        <template #footer>
          <span
            v-tooltip.bottom="missingOf(c.facts)"
            class="flex-1 min-w-0 whitespace-normal break-words"
            data-test-id="cb-card-meta"
          >
            {{ metaOf(c.facts) }}
          </span>
          <i
            v-tooltip.bottom="$t('project.console.chatbots.openEditor')"
            class="pi pi-external-link text-xs"
            :aria-label="$t('project.console.chatbots.openEditor')"
            data-test-id="cb-card-open"
          />
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="cb" />

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t(`${BASE}.newTitle`)"
      :default-name="defaultName"
      kind="system:chatbot"
      :creating="creating"
      test-id="cb-new-dialog"
      @create="createChatbot"
    />
  </div>
</template>

<script setup>
import { cardTile } from '@/utils/itemNav'
import { openInNewTab } from '../../utils/newTab'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, useHeldLoading, useClientPages } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  chatbotFacts,
  chatbotName,
  newChatbotPayload,
  nextChatbotNumber,
  sortChatbots,
} from '../../config/chatbots'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { useCompanionStore } from '../../stores/companion'
import {
  useAreaCapability,
  useReadOnlyLine,
  useSectionRead,
} from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useItemMenu } from '../../composables/useItemMenu'
import { REGISTER_SECTIONS } from '../../config/projectRoles'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import NewItemDialog from '../shared/NewItemDialog.vue'
import SectionLead from '../shared/SectionLead.vue'
import { listAll } from '@/utils/listAll'

// Build › Chatbots: the chatbots of the shown version as cards or a list, each
// with its labels, its journey, whether it is enabled, whether it hands off to
// a person, the agents it runs and whether a site's chat can reach it. One
// opens in the chatbot editor in a new tab. On the draft, New chatbot adds a
// disabled "Chatbot N", and the companion (flow 3.5) builds a configured one;
// the list is read again after each companion apply.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'build.chatbots', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const FLOW = '3.5'
const BASE = 'project.console.chatbots'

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

const chatbots = ref([])
const agents = ref([])
const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const creating = ref(false)

const projectID = computed(() => String(props.project.projectID))

const all = computed(() =>
  chatbots.value.map(c => ({
    chatbotID: String(c.chatbotID),
    name: chatbotName(c),
    canGrant: !!c.canGrant,
    canDelete: !!c.canDeleteChatbot,
    facts: chatbotFacts(c, agents.value),
    tile: cardTile({ icon: c.icon, color: c.color, kind: 'system:chatbot', active: !!c.enabled }),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const statusKey = facts => (facts.enabled ? 'enabled' : 'disabled')

const filters = computed(() => [
  statusFilter({
    quick: true,
    label: t(`${BASE}.columns.status`),
    all: t('project.console.register.allStatuses'),
    items: all.value,
    statusOf: r => statusKey(r.facts),
    labelOf: key => t(`${BASE}.status.${key}`),
    order: ['enabled', 'disabled'],
  }),
])

const rows = computed(() =>
  all.value.filter(
    r =>
      (!filter.value.status || statusKey(r.facts) === filter.value.status) &&
      textMatches(query.value, r.facts.name, r.facts.journey),
  ),
)

const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!rows.value.length)
    return {
      id: 'cb-empty',
      text: chatbots.value.length
        ? t('project.console.register.none')
        : t('project.console.chatbots.empty'),
    }
  return null
})

const countsLabel = computed(() => {
  const n = chatbots.value.length
  const enabled = all.value.filter(r => r.facts.enabled).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.enabledCount`, { count: enabled })].join(
    ' · ',
  )
})

const kindOf = facts =>
  facts.steps
    ? t(`${BASE}.kind`, { steps: t(`${BASE}.steps`, { count: facts.steps }, facts.steps) })
    : t(`${BASE}.kind`, { steps: t(`${BASE}.noJourney`) })

const stepsOf = facts =>
  facts.steps ? t(`${BASE}.steps`, { count: facts.steps }, facts.steps) : t(`${BASE}.noJourney`)

const excerptOf = facts => facts.journey || t(`${BASE}.noJourneyExcerpt`)

const statusOf = facts => t(`${BASE}.status.${facts.enabled ? 'enabled' : 'disabled'}`)

const handoffOf = facts => t(`${BASE}.${facts.handoff ? 'handoff' : 'noHandoff'}`)

// The agents a chatbot runs, unnamed when the viewer's project roles hide Agents.
const readsAgents = useSectionRead(() => props.project, REGISTER_SECTIONS.agents)

const metaOf = facts =>
  [
    !facts.agents.length
      ? t(`${BASE}.noAgent`)
      : readsAgents.value
        ? t(`${BASE}.runs`, { agents: facts.agents.join(', ') })
        : t(`${BASE}.runsRestricted`),
    t(`${BASE}.${facts.live ? 'live' : 'notReachable'}`),
  ].join(' · ')

const missingOf = facts =>
  facts.missing.length
    ? t(`${BASE}.missing.lead`, {
        reasons: facts.missing.map(m => t(`${BASE}.missing.${m}`)).join(' '),
      })
    : undefined

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [list, agentList] = await Promise.all([
      listAll($SystemAPI, 'chatbotList', { projectID: projectID.value, limit: 1000 }),
      listAll($SystemAPI, 'agentList', { projectID: projectID.value, limit: 1000 }).catch(() => ({
        set: [],
      })),
    ])
    chatbots.value = sortChatbots(list?.set || [])
    agents.value = agentList?.set || []
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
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

const openEditor = c => {
  const { href } = router.resolve({ name: 'chatbot.edit', params: { chatbotID: c.chatbotID } })
  window.open(href, '_blank')
}

// New chatbot: the dialog names it, then it is made and its editor opens
// in a new tab.
const dialogOpen = ref(false)
const nameOfNew = n => t(`${BASE}.newName`, { n })
const defaultName = computed(() => nameOfNew(nextChatbotNumber(chatbots.value, nameOfNew)))

const createChatbot = async ({ name, description, icon, color }) => {
  if (creating.value) return
  creating.value = true
  try {
    await openInNewTab(async () => {
      const payload = newChatbotPayload({
        projectID: projectID.value,
        name,
        description,
        icon,
        color,
        chatbots: chatbots.value,
      })
      const made = await $SystemAPI.chatbotCreate(payload)
      chatbots.value = [...chatbots.value, made]
      dialogOpen.value = false
      return router.resolve({ name: 'chatbot.edit', params: { chatbotID: made.chatbotID } }).href
    })
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.createFailed`))(err)
  } finally {
    creating.value = false
  }
}

// A chatbot's ⋮: Permissions and Delete, each by the chatbot's own rights.
const itemMenu = useItemMenu()
const menuLabel = c => itemMenu.label(c.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:chatbot',
  idOf: c => c.chatbotID,
  nameOf: c => c.name,
  editable,
  canGrant: c => c.canGrant,
  canDelete: c => c.canDelete,
  remove: async c => {
    await $SystemAPI.chatbotDelete({ chatbotID: c.chatbotID })
    chatbots.value = chatbots.value.filter(x => String(x.chatbotID) !== c.chatbotID)
  },
})
</script>
