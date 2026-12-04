<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="role-register">
    <SectionLead :text="$t('project.console.leads.members', { project: projectName(project, $t) })">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="roles-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="roles-read-only">
      {{ $t('project.console.roles.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t('project.console.roles.search')"
      test-id="roles"
    >
      <template #actions>
        <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        <div
          class="flex items-center gap-3 flex-wrap text-xs text-muted-color"
          data-test-id="roles-legend"
        >
          <span
            v-for="cap in CAPS"
            :key="cap"
            tabindex="0"
            class="inline-flex items-center gap-1.5 rounded px-1 py-0.5 cursor-default transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary"
            :class="spotlight === cap && 'bg-emphasis text-color'"
            :data-test-id="`roles-legend-${cap}`"
            @mouseenter="spotlight = cap"
            @mouseleave="spotlight = ''"
            @focus="spotlight = cap"
            @blur="spotlight = ''"
          >
            <span
              class="size-[22px] shrink-0 grid place-items-center rounded-[3px] bg-[var(--p-button-success-background)] text-[0.625rem] font-bold leading-none text-[var(--p-button-success-color)]"
              aria-hidden="true"
            >
              {{ CAP_ABBR[cap] }}
            </span>
            {{ capName(cap) }}
          </span>
        </div>
      </template>
    </RegisterToolbar>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="role"
        row-hover
        :row-class="rowClass"
        data-test-id="roles-table"
        @row-click="open($event.data.role)"
      >
        <Column :header="$t('project.console.roles.columns.role')" style="min-width: 13rem">
          <template #body="{ data: r }">
            <CEntityLabel
              lift
              size="sm"
              :icon="roleLook(r.role).icon"
              :hue="roleLook(r.role).hue"
              :title="roleName(r.role)"
              :data-test-id="`role-row-${r.role}`"
            >
              <template #subtitle>
                <span class="flex items-center gap-2 flex-wrap">
                  <CTypeChip
                    v-if="r.implicit"
                    v-tooltip.bottom="$t('project.console.roles.implicit')"
                  >
                    {{ $t('project.console.roles.implicitTag') }}
                  </CTypeChip>
                  <CTypeChip v-else>{{ $t('project.console.roles.standard') }}</CTypeChip>
                  <StatusPill v-if="r.customised" tone="governance" icon="pi pi-sliders-h">
                    {{ $t('project.console.roles.customised') }}
                  </StatusPill>
                </span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t('project.console.roles.columns.capabilities')">
          <template #body="{ data: r }">
            <div class="flex flex-wrap gap-1.5" :data-test-id="`role-stages-${r.role}`">
              <RoleChip
                v-for="stage in STAGE_KEYS"
                :key="stage"
                :chip="chipFor(r.capabilities, stage)"
                :label="stageName(stage)"
                :icon="stageByKey(stage)?.icon"
                :stage-hue="stageByKey(stage)?.hue"
                :text="chipText(chipFor(r.capabilities, stage))"
                :tooltip="chipTooltip(r.capabilities, stage)"
                :highlighted="cellMatches(r, stage)"
                :spotlight="spotlight"
                compact
                :test-id="`role-cell-${r.role}-${stage}`"
              />
            </div>
          </template>
        </Column>
        <Column :header="$t('project.console.roles.columns.members')">
          <template #body="{ data: r }">
            <CAvatarStack
              v-if="r.userIDs.length"
              :people="holders(r)"
              :label="
                $t(
                  'project.console.roles.memberCount',
                  { count: r.userIDs.length },
                  r.userIDs.length,
                )
              "
            />
            <span
              v-else
              class="flex items-center gap-1.5 text-xs whitespace-normal break-words"
              :class="isRequiredRole(r.role) ? [WARN, 'font-semibold'] : 'text-muted-color'"
            >
              <span
                v-if="isRequiredRole(r.role)"
                class="w-7 h-7 rounded-full grid place-items-center shrink-0"
                :class="hue('amber').bg"
              >
                <i class="pi pi-exclamation-triangle text-sm" aria-hidden="true" />
              </span>
              {{ nobodyNote(r) }}
            </span>
          </template>
        </Column>
        <Column :header="$t('project.console.roles.columns.updated')">
          <template #body="{ data: r }">
            <span v-if="r.updatedAt" class="text-xs text-muted-color whitespace-nowrap">
              {{ relativeTime(r.updatedAt, locale) }}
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
      :skeletons="6"
    />

    <CEmptyState v-else-if="failed" data-test-id="roles-failed">
      {{ $t('project.console.roles.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      v-else
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      data-test-id="roles-card"
    >
      <CCard
        v-for="r in paged"
        :key="r.role"
        :title="roleName(r.role)"
        :icon="roleLook(r.role).icon"
        :hue="roleLook(r.role).hue"
        clickable
        @click="open(r.role)"
        :data-test-id="`role-row-${r.role}`"
      >
        <template #subtitle>
          <div class="flex items-center gap-2 flex-wrap">
            <CTypeChip
              v-if="r.implicit"
              v-tooltip.bottom="$t('project.console.roles.implicit')"
              :data-test-id="`role-implicit-${r.role}`"
            >
              {{ $t('project.console.roles.implicitTag') }}
            </CTypeChip>
            <CTypeChip v-else :data-test-id="`role-kind-${r.role}`">
              {{ $t('project.console.roles.standard') }}
            </CTypeChip>
          </div>
        </template>
        <template #aside>
          <span
            v-if="r.customised"
            v-tooltip.bottom="$t('project.console.roles.customisedHint')"
            :data-test-id="`role-customised-${r.role}`"
          >
            <StatusPill tone="governance" icon="pi pi-sliders-h">
              {{ $t('project.console.roles.customised') }}
            </StatusPill>
          </span>
          <StatusPill v-else :data-test-id="`role-default-${r.role}`">
            {{ $t('project.console.roles.default') }}
          </StatusPill>
        </template>

        {{ $t(roleBlurbKey(r.role)) }}

        <template #chips>
          <div
            class="w-full grid grid-cols-[1fr_1.4fr_1fr] gap-1.5"
            :data-test-id="`role-stages-${r.role}`"
          >
            <RoleChip
              v-for="stage in STAGE_KEYS"
              :key="stage"
              :chip="chipFor(r.capabilities, stage)"
              :label="stageName(stage)"
              :icon="stageByKey(stage)?.icon"
              :stage-hue="stageByKey(stage)?.hue"
              :text="chipText(chipFor(r.capabilities, stage))"
              :tooltip="chipTooltip(r.capabilities, stage)"
              :highlighted="cellMatches(r, stage)"
              :spotlight="spotlight"
              :test-id="`role-chip-${r.role}-${stage}`"
            />
          </div>
        </template>

        <template #footer>
          <div class="flex-1 min-w-0 flex flex-col gap-2">
            <CAvatarStack
              v-if="r.userIDs.length"
              :people="holders(r)"
              :label="
                $t(
                  'project.console.roles.memberCount',
                  { count: r.userIDs.length },
                  r.userIDs.length,
                )
              "
              :data-test-id="`role-holders-${r.role}`"
            />
            <p
              v-else
              class="min-h-7 flex items-center gap-2"
              :class="isRequiredRole(r.role) && [WARN, 'font-semibold']"
              :data-test-id="
                isRequiredRole(r.role)
                  ? `role-nobody-required-${r.role}`
                  : !r.implicit
                    ? `role-unused-${r.role}`
                    : undefined
              "
            >
              <span
                v-if="isRequiredRole(r.role)"
                class="w-7 h-7 rounded-full grid place-items-center shrink-0"
                :class="hue('amber').bg"
              >
                <i class="pi pi-exclamation-triangle text-sm" aria-hidden="true" />
              </span>
              {{ nobodyNote(r) }}
            </p>
          </div>
          <span
            v-if="r.updatedAt"
            class="shrink-0 self-center text-end whitespace-nowrap"
            :data-test-id="`role-updated-${r.role}`"
          >
            {{ $t('project.console.card.updated', { when: relativeTime(r.updatedAt, locale) }) }}
          </span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="role" />
  </div>

  <RolePanel
    v-else-if="panelRole"
    :role="panelRole"
    :project="project"
    :editable="editable"
    @close="close"
  />
  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.roles.panel.back')"
    back-test-id="role-panel-close"
    @back="close"
  />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT, projectName } from '../../config/projects'
import { isHidden, listedName } from '../../config/people'
import {
  components,
  hue,
  userAvatarPerson,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useReadOnlyLine } from '../../composables/useAreaCapability'
import { useRoleText } from '../../composables/useRoleText'
import {
  CAP_ABBR,
  CAP_ICON,
  roleCan,
  CAPS,
  holderCount,
  roleBlurbKey,
  roleLook,
  STAGE_KEYS,
} from '../../config/projectRoles'
import { relativeTime } from '../../utils/time'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import { textMatches } from '../../config/registerFilters'
import RoleChip from './RoleChip.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RolePanel from './RolePanel.vue'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { isRequiredRole, roleSet } from '../../companion/flows/roles'
import { useCompanionStore } from '../../stores/companion'

// Setup › Project roles and members: the six roles a person can hold on the
// project chain, one read-only card each with what it may do per stage and
// who holds it, a required role nobody holds marked. An optional role nobody
// holds and the companion's draft leaves out of the set is not shown. Holders
// and capabilities change through the companion.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  view: { type: String, default: 'cards' },
})

// The shell's other section props (members, lead) are not used.
defineOptions({ inheritAttrs: false })

const FLOW = '1.1'

const {
  CAvatarStack,
  CCard,
  CCardGrid,
  CEmptyState,
  CEntityLabel,
  CPanel,
  CTableSkeleton,
  CTypeChip,
} = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { roleName, stageName, capName, chipFor, chipText, chipTooltip } = useRoleText()

const loading = ref(true)
const pending = useHeldLoading(loading)

// The role shown in the side panel, by key, so it follows a reload.
const { openId, open, close } = useOpenPanel()
const failed = ref(false)

const WARN = hue('amber').text

const companion = useCompanionStore()

const roles = computed(() => store.rolesFor(props.project))

// Holders change on any version, and only for whoever manages the members.
const readOnly = useReadOnlyLine(
  () => props.project,
  true,
  () => !!props.project?.canManageMembers,
)

const panelRole = computed(() => roles.value.find(r => r.role === openId.value) || null)

// The roles in the set: an optional role nobody holds and the companion's
// draft leaves out is not.
const listed = computed(() => {
  const draft = companion.draftFor(store.rootOf(props.project), FLOW)
  if (!draft) return roles.value
  const set = roleSet(draft)
  return roles.value.filter(
    r => r.implicit || r.userIDs.length || isRequiredRole(r.role) || set.includes(r.role),
  )
})

const query = ref('')

const shownRoles = computed(() =>
  listed.value.filter(r => textMatches(query.value, roleName(r.role), t(roleBlurbKey(r.role)))),
)

const pages = useClientPages(shownRoles, { resetOn: () => query.value })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!roles.value.length) return { id: 'roles-empty', text: t('project.console.roles.empty') }
  if (!shownRoles.value.length)
    return { id: 'roles-none', text: t('project.console.register.none') }
  return null
})

// Who can …, in …: a capability and a stage, each optional. Every role's
// stage that answers it is ringed, and the stage asked about is marked as a
// column of the list.
const filter = ref({ cap: '', stage: '' })
// The capability hovered or focused in the legend, lit on every stage chip.
const spotlight = ref('')
const filters = computed(() => [
  {
    key: 'cap',
    quick: true,
    label: t('project.console.roles.filter.capLabel'),
    all: t('project.console.roles.filter.anyCap'),
    options: CAPS.map(cap => ({ value: cap, label: capName(cap), icon: CAP_ICON[cap] })),
  },
  {
    key: 'stage',
    label: t('project.console.roles.filter.stageLabel'),
    all: t('project.console.roles.filter.anywhere'),
    options: STAGE_KEYS.map(stage => ({
      value: stage,
      label: stageName(stage),
      icon: stageByKey(stage)?.icon,
    })),
  },
])
const filtering = computed(() => !!(filter.value.cap || filter.value.stage))
// Whether a role's stage answers the filter: the stage asked about, where
// the role may do the capability asked about.
const cellMatches = (r, stage) =>
  filtering.value &&
  (!filter.value.stage || filter.value.stage === stage) &&
  roleCan(r, filter.value.cap, stage)

const rowClass = () => 'cursor-pointer'

// What the list says of a role nobody holds.
const nobodyNote = r =>
  isRequiredRole(r.role)
    ? t('project.console.roles.nobodyRequired')
    : r.implicit
      ? t('project.console.roles.nobody')
      : t('project.console.roles.optionalUnused')

const countsLabel = computed(() => {
  const members = holderCount(roles.value)
  return [
    t('project.console.roles.roleCount', { count: roles.value.length }, roles.value.length),
    t('project.console.roles.memberCount', { count: members }, members),
  ].join(' · ')
})

const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

const $SystemAPI = inject('$SystemAPI', null)
const holders = r =>
  r.userIDs.map(id =>
    userAvatarPerson($SystemAPI?.baseURL || '', {
      userID: id,
      name: userName(id),
      meta: store.userById(id)?.meta,
      hidden: isHidden(id, store.userById),
    }),
  )

onMounted(async () => {
  try {
    await store.loadRoles(props.project)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t('project.console.roles.loadFailed'))(err)
  } finally {
    loading.value = false
  }
})
</script>
