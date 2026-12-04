<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="cdn-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="cdn-counts"
      >
        {{ $t(`${BASE}.count`, { approved: approvedCount, total: cdns.length }) }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="cdn-read-only">
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed && (loading || cdns.length || editable)"
      :searchable="loading || !!cdns.length"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="cdn"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="cdn-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CEmptyState v-if="failed" data-test-id="cdn-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <template v-else>
      <CPanel flush v-if="view === 'list'">
        <DataTable
          :pt="LIST_PT"
          :value="pending ? [] : listRows"
          data-key="id"
          row-hover
          :row-class="r => (r.builtIn ? '' : 'cursor-pointer')"
          data-test-id="cdn-table"
          @row-click="!$event.data.builtIn && open($event.data.id)"
        >
          <Column :header="$t(`${BASE}.columns.cdn`)">
            <template #body="{ data: c }">
              <div class="min-w-0" :data-test-id="`cdn-row-${c.id}`">
                <div class="text-item-title whitespace-normal break-words">{{ c.name }}</div>
                <div class="text-caption whitespace-normal break-words">{{ c.subtitle }}</div>
              </div>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.status`)">
            <template #body="{ data: c }">
              <CPill :tone="c.tone" :data-test-id="`cdn-row-status-${c.statusKey}`">
                {{ c.statusLabel }}
              </CPill>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.ai`)">
            <template #body="{ data: c }">
              <CTypeChip :icon="c.aiIcon" :label="c.aiLabel" />
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.usedBy`)">
            <template #body="{ data: c }">
              <span class="text-sm whitespace-normal break-words">{{ c.usedLabel }}</span>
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
                  :test-id="`cdn-row-menu-${c.id}`"
                />
              </span>
            </template>
          </Column>
          <template #empty>
            <CTableSkeleton v-if="pending" />
          </template>
        </DataTable>
      </CPanel>

      <CCardGrid
        v-else-if="pending"
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        loading
      />

      <CCardGrid
        v-else
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        data-test-id="cdn-grid"
      >
        <CCard
          v-if="cdnjsHere"
          :icon="CDN.icon"
          :hue="cdnjs.on ? CDN.hue : 'gray'"
          :meta="cdnjs.usedBy.length ? '' : $t(`${BASE}.notInUse`)"
          data-test-id="cdn-card-cdnjs"
        >
          <template #title>
            <span class="font-bold whitespace-normal break-words">
              {{ $t(`${BASE}.cdnjs.name`) }}
            </span>
          </template>
          <template #subtitle>
            <span class="whitespace-normal break-words">
              {{ CDNJS }} · {{ $t(`${BASE}.cdnjs.operator`) }}
            </span>
          </template>
          <template #aside>
            <CPill
              :tone="cdnjs.on ? 'positive' : 'neutral'"
              :data-test-id="`cdn-cdnjs-${cdnjs.on ? 'on' : 'off'}`"
            >
              {{ $t(`${BASE}.cdnjs.${cdnjs.on ? 'on' : 'off'}`) }}
            </CPill>
          </template>
          <p class="text-sm whitespace-normal break-words">
            {{ $t(`${BASE}.cdnjs.description`) }}
          </p>
          <CNotice v-if="!cdnjs.on" tone="attention" data-test-id="cdn-cdnjs-off-note">
            {{ $t(`${BASE}.cdnjs.offNote`) }}
          </CNotice>
          <template #chips>
            <CTypeChip icon="pi pi-verified" :label="$t(`${BASE}.cdnjs.chip`)" />
            <CTypeChip
              v-for="u in usesOf(cdnjs.usedBy)"
              :key="u.key"
              :icon="u.icon"
              :label="u.label"
            />
          </template>
          <template v-if="editable" #actions>
            <Button
              :label="$t(`${BASE}.cdnjs.${cdnjs.on ? 'switchOff' : 'switchOn'}`)"
              size="small"
              severity="secondary"
              outlined
              :loading="switching"
              data-test-id="cdn-cdnjs-switch"
              @click="switchCdnjs(!cdnjs.on)"
            />
          </template>
        </CCard>

        <CCard
          v-for="c in paged"
          :key="c.id"
          :items="menuOf(c)"
          :menu-label="menuLabel(c)"
          :menu-test-id="`cdn-menu-${c.id}`"
          :icon="CDN.icon"
          :hue="CDN.hue"
          clickable
          :data-test-id="`cdn-card-${c.id}`"
          @click="open(c.id)"
        >
          <template #title>
            <span class="font-bold whitespace-normal break-words" data-test-id="cdn-card-name">
              {{ c.name }}
            </span>
          </template>
          <template #subtitle>
            <span class="whitespace-normal break-words">{{ c.subtitle }}</span>
          </template>
          <template #aside>
            <CPill :tone="c.tone" :data-test-id="`cdn-card-status-${c.statusKey}`">
              {{ c.statusLabel }}
            </CPill>
          </template>
          <p v-if="c.purpose" class="text-sm whitespace-normal break-words">{{ c.purpose }}</p>
          <p class="text-caption whitespace-normal break-words">{{ c.assetsLabel }}</p>
          <template #chips>
            <CTypeChip :icon="c.aiIcon" :label="c.aiLabel" />
            <CTypeChip v-for="u in usesOf(c.usedBy)" :key="u.key" :icon="u.icon" :label="u.label" />
          </template>
          <template #footer>
            <span
              class="flex-1 min-w-0 whitespace-normal break-words"
              data-test-id="cdn-card-decided"
            >
              {{ c.decidedLabel }}
            </span>
          </template>
        </CCard>
      </CCardGrid>

      <CEmptyState v-if="!pending && cdns.length && !rows.length" data-test-id="cdn-none">
        {{ $t('project.console.register.none') }}
      </CEmptyState>

      <CEmptyState v-if="!pending && !cdns.length" data-test-id="cdn-empty">
        {{ $t(`${BASE}.${editable ? 'empty' : 'emptyReadOnly'}`) }}
      </CEmptyState>

      <RegisterPager :pages="pages" test-id="cdn" />
    </template>
  </div>

  <CdnPanel
    v-else-if="openId === 'new' || openCdn"
    :cdn="openCdn"
    :editable="openCdn ? editable && openCdn.canUpdate : editable"
    :deletable="editable && !!openCdn?.canDelete"
    :members="members"
    :ai-systems="aiSystems"
    :write="writeCdn"
    :reload="() => store.load(project)"
    @back="close"
    @created="c => replace(c.id)"
    @delete="remove"
  />

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="cdn-back"
    @back="close"
  />
</template>

<script setup>
import {
  components,
  resourceKind,
  useClientPages,
  useConfirmDelete,
  useHeldLoading,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { CDNJS, cdnPayload, STATUSES, cdnUseIcon } from '../../config/cdns'
import { namedLine } from '../../config/people'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { textMatches } from '../../config/registerFilters'
import { formatDay } from '../../utils/time'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useCdnsStore } from '../../stores/cdns'
import { useConsoleStore } from '../../stores/console'
import { stampOf } from '../../composables/usePaneForm'
import { useItemMenu } from '../../composables/useItemMenu'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import CdnPanel from './CdnPanel.vue'
import { listAll } from '@/utils/listAll'

// Setup › Content Delivery Networks: the external hosts this version's own
// code may load files from, as cards or a list — what each is, the files it
// serves, whether that is an AI system, where its approval stands and what of
// the version loads from it. cdnjs, the platform's default, leads as a card of
// its own that is switched rather than edited. Only a draft's CDNs change; one
// opens in the pane.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.cdns'
const TONES = { approved: 'positive', awaiting: 'attention', declined: 'negative' }
const CDN = resourceKind('system:project-cdn')

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CNotice,
  CPanel,
  CPill,
  CTableSkeleton,
  CTypeChip,
} = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const store = useCdnsStore()
const consoleStore = useConsoleStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const mayEdit = useAreaCapability(() => props.project, 'setup.cdn', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

const cdns = computed(() => store.cdnsFor(props.project))
const cdnjs = computed(() => store.cdnjsFor(props.project))
const members = computed(() => consoleStore.membersFor(props.project))
const aiSystems = ref([])

const approvedCount = computed(() => cdns.value.filter(c => c.status === 'approved').length)

const query = ref('')
const filter = ref({ status: '', ai: '' })

const filters = computed(() => [
  {
    key: 'status',
    quick: true,
    label: t(`${BASE}.columns.status`),
    all: t(`${BASE}.anyStatus`),
    options: STATUSES.map(value => ({
      value,
      label: t(`${BASE}.status.${value}`),
      count: cdns.value.filter(c => c.status === value).length,
    })),
  },
  {
    key: 'ai',
    label: t(`${BASE}.columns.ai`),
    all: t(`${BASE}.anyAi`),
    options: ['yes', 'no'].map(value => ({
      value,
      label: t(`${BASE}.ai.${value}`),
      count: cdns.value.filter(c => c.ai === (value === 'yes')).length,
    })),
  },
])

// The built-in cdnjs card shows unless a filter or search would leave it out.
const showCdnjs = computed(
  () =>
    !filter.value.status &&
    filter.value.ai !== 'yes' &&
    textMatches(query.value, t(`${BASE}.cdnjs.name`), CDNJS),
)

const memberOf = id => members.value.find(m => m.id === id) || consoleStore.userById(id)

const usesOf = uses =>
  uses.map(u => ({
    key: `${u.kind}-${u.id}`,
    icon: cdnUseIcon(u.kind),
    label: t(`${BASE}.uses.${u.kind}`, { name: u.name }),
  }))

const usedLabel = uses =>
  uses.length
    ? usesOf(uses)
        .map(u => u.label)
        .join(', ')
    : t(`${BASE}.notInUse`)

const decidedLabel = c => {
  if (c.status === 'awaiting') return t(`${BASE}.decided.awaiting`)
  const { key, name } = namedLine(c.status, `${c.status}Nameless`, c.approverID, memberOf)
  return t(`${BASE}.decided.${key}`, {
    name,
    date: c.decidedAt ? formatDay(c.decidedAt, locale.value) : '',
  })
}

const rows = computed(() =>
  cdns.value
    .filter(c => !filter.value.status || c.status === filter.value.status)
    .filter(c => !filter.value.ai || c.ai === (filter.value.ai === 'yes'))
    .filter(c => textMatches(query.value, c.name, c.operator, c.purpose, ...c.hosts))
    .map(c => ({
      ...c,
      subtitle: [c.hosts.join(' · ') || t(`${BASE}.noHosts`), c.operator]
        .filter(Boolean)
        .join(' · '),
      statusKey: c.status,
      statusLabel: t(`${BASE}.status.${c.status}`),
      tone: TONES[c.status],
      aiIcon: c.ai ? 'pi pi-sparkles' : 'pi pi-ban',
      aiLabel: t(`${BASE}.ai.${c.ai ? 'yes' : 'no'}`),
      assetsLabel: t(
        `${BASE}.assetsCount`,
        { count: c.assets.length, names: c.assets.map(a => a.name).join(', ') },
        c.assets.length,
      ),
      usedLabel: usedLabel(c.usedBy),
      decidedLabel: decidedLabel(c),
    })),
)

// The project's own CDNs in pages of 20; the built-in cdnjs entry heads the
// first page and is not counted.
const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows
const cdnjsHere = computed(() => showCdnjs.value && pages.page.value === 1)

const listRows = computed(() => [
  ...(cdnjsHere.value
    ? [
        {
          id: 'cdnjs',
          builtIn: true,
          name: t(`${BASE}.cdnjs.name`),
          subtitle: `${CDNJS} · ${t(`${BASE}.cdnjs.chip`)}`,
          statusKey: cdnjs.value.on ? 'on' : 'off',
          statusLabel: t(`${BASE}.cdnjs.${cdnjs.value.on ? 'on' : 'off'}`),
          tone: cdnjs.value.on ? 'positive' : 'neutral',
          aiIcon: 'pi pi-ban',
          aiLabel: t(`${BASE}.ai.no`),
          usedLabel: usedLabel(cdnjs.value.usedBy),
        },
      ]
    : []),
  ...paged.value,
])

const loadAiSystems = async () => {
  const { set = [] } = await listAll($SystemAPI, 'projectAiSystemList', {
    projectID: props.project.projectID,
    limit: 500,
  }).catch(() => ({}))
  aiSystems.value = set.map(s => ({
    id: String(s.projectAiSystemID),
    name: s.meta?.short || s.handle,
  }))
}

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([store.load(props.project), loadAiSystems()])
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(
  () => props.project?.projectID,
  (id, was) => id !== was && load(),
)

const switching = ref(false)

const switchCdnjs = async allowed => {
  switching.value = true
  try {
    await store.setCdnjs(props.project, allowed)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.cdnjsFailed`))(err)
  } finally {
    switching.value = false
  }
}

// --- the pane --------------------------------------------------------------

const { openId, open, replace, close } = useOpenPanel()

const openCdn = computed(() =>
  openId.value && openId.value !== 'new'
    ? cdns.value.find(c => c.id === openId.value) || null
    : null,
)

// Stores the pane's form: a new CDN, or the open one stamped with the version
// it was opened at.
const writeCdn = (form, opts) => {
  const projectID = props.project.projectID
  const cdn = openCdn.value
  return cdn
    ? store.update(props.project, {
        ...cdnPayload(form, { projectID, cdn }),
        updatedAt: stampOf(cdn, opts),
      })
    : store.create(props.project, cdnPayload(form, { projectID }))
}

const remove = c =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: c.name }),
    acceptProps: { label: t(`${BASE}.delete`), 'data-test-id': 'cdn-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.remove(props.project, c.id)
        if (openId.value === c.id) close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

// A CDN's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const menuLabel = c => itemMenu.label(c.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:project-cdn',
  idOf: c => c.id,
  nameOf: c => c.name,
  editable,
  canDelete: c => !!c.canDelete,
  onDelete: remove,
})
</script>
