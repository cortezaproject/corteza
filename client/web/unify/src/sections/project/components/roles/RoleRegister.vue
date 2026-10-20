<template>
  <div v-if="!openId" class="p-5 flex flex-col gap-4" data-test-id="role-register">
    <SectionLead :text="$t('project.console.leads.members', { project: project.name })">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="roles-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div class="flex items-center gap-2 empty:hidden" data-test-id="roles-toolbar">
      <CompanionLauncher
        :flow="FLOW"
        :project="project"
        :editable="editable"
        :intro="!loading && !failed && isUntouchedRoster(roles)"
        :intro-scope="String(store.rootOf(project))"
      />
    </div>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-if="loading"
      loading
      :skeletons="6"
    />

    <CEmptyState v-else-if="failed" data-test-id="roles-failed">
      {{ $t('project.console.roles.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="roles-empty">
      {{ $t('project.console.roles.empty') }}
    </CEmptyState>

    <template v-else>
      <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
        <div
          class="flex items-center gap-x-4 gap-y-2 flex-wrap"
          :class="{ 'border-t border-surface px-3 py-3 lg:px-5': paneToolbar }"
          data-test-id="roles-filter"
        >
          <div class="flex items-center gap-2 flex-wrap text-sm text-color">
            <span>{{ $t('project.console.roles.filter.whoCan') }}</span>
            <IconSelect
              v-model="capFilter"
              :options="capOptions"
              size="small"
              class="min-w-44"
              :aria-label="$t('project.console.roles.filter.capLabel')"
              data-test-id="roles-filter-cap"
            />
            <span>{{ $t('project.console.roles.filter.in') }}</span>
            <IconSelect
              v-model="stageFilter"
              :options="stageOptions"
              size="small"
              class="min-w-44"
              :aria-label="$t('project.console.roles.filter.stageLabel')"
              data-test-id="roles-filter-stage"
            />
            <Button
              v-if="filtering"
              :label="$t('project.console.roles.filter.clear')"
              icon="pi pi-times"
              size="small"
              severity="secondary"
              variant="text"
              data-test-id="roles-filter-clear"
              @click="clearFilter"
            />
          </div>
          <div
            class="ml-auto flex items-center gap-3 flex-wrap text-xs text-muted-color"
            data-test-id="roles-legend"
          >
            <span v-for="cap in CAPS" :key="cap" class="inline-flex items-center gap-1">
              <i :class="CAP_ICON[cap]" class="text-xs" aria-hidden="true" />
              {{ capName(cap) }}
            </span>
          </div>
        </div>
      </Teleport>

      <div
        v-if="view === 'list'"
        class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
      >
        <DataTable
          :pt="LIST_PT"
          :value="shownRoles"
          data-key="role"
          row-hover
          :row-class="rowClass"
          data-test-id="roles-table"
          @row-click="open($event.data.role)"
        >
          <Column :header="$t('project.console.roles.columns.role')" style="min-width: 13rem">
            <template #body="{ data: r }">
              <div class="flex items-start gap-3 min-w-0" :data-test-id="`role-row-${r.role}`">
                <span
                  class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                  :class="hue(roleLook(r.role).hue).solid"
                >
                  <i :class="roleLook(r.role).icon" />
                </span>
                <div class="min-w-0 flex flex-col gap-0.5">
                  <span class="text-sm font-semibold text-color whitespace-normal break-words">
                    {{ roleName(r.role) }}
                  </span>
                  <span class="flex items-center gap-2 flex-wrap text-xs text-muted-color">
                    <span v-if="r.implicit" v-tooltip.bottom="$t('project.console.roles.implicit')">
                      {{ $t('project.console.roles.implicitTag') }}
                    </span>
                    <span v-else>{{ $t('project.console.roles.standard') }}</span>
                    <StatusPill v-if="r.customised" tone="governance" icon="pi pi-sliders-h">
                      {{ $t('project.console.roles.customised') }}
                    </StatusPill>
                  </span>
                </div>
              </div>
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
                  :text="chipText(chipFor(r.capabilities, stage))"
                  :tooltip="chipTooltip(r.capabilities, stage)"
                  :highlighted="cellMatches(r, stage)"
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
        </DataTable>
      </div>

      <CCardGrid
        v-else
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        data-test-id="roles-card"
      >
        <CCard
          v-for="r in shownRoles"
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
              <span
                v-if="r.implicit"
                v-tooltip.bottom="$t('project.console.roles.implicit')"
                :data-test-id="`role-implicit-${r.role}`"
              >
                {{ $t('project.console.roles.implicitTag') }}
              </span>
              <span v-else :data-test-id="`role-kind-${r.role}`">
                {{ $t('project.console.roles.standard') }}
              </span>
              <span
                v-if="r.customised"
                v-tooltip.bottom="$t('project.console.roles.customisedHint')"
                :data-test-id="`role-customised-${r.role}`"
              >
                <StatusPill tone="governance" icon="pi pi-sliders-h">
                  {{ $t('project.console.roles.customised') }}
                </StatusPill>
              </span>
            </div>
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
                :text="chipText(chipFor(r.capabilities, stage))"
                :tooltip="chipTooltip(r.capabilities, stage)"
                :highlighted="cellMatches(r, stage)"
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
              class="shrink-0 self-center text-right whitespace-nowrap"
              :data-test-id="`role-updated-${r.role}`"
            >
              {{ $t('project.console.card.updated', { when: relativeTime(r.updatedAt, locale) }) }}
            </span>
          </template>
        </CCard>
      </CCardGrid>
    </template>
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
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, hue, userAvatarPerson } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRoleText } from '../../composables/useRoleText'
import {
  CAP_ICON,
  roleCan,
  CAPS,
  holderCount,
  isUntouchedRoster,
  roleBlurbKey,
  roleLook,
  STAGE_KEYS,
} from '../../config/projectRoles'
import { relativeTime } from '../../utils/time'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import IconSelect from '../shared/IconSelect.vue'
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

const { CAvatarStack, CCard, CCardGrid, CEmptyState } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
// The Who can … filter renders in the pane's header card, like a register toolbar.
const paneToolbar = inject('projectPaneToolbar', null)
const store = useConsoleStore()
const { roleName, stageName, capName, chipFor, chipText, chipTooltip } = useRoleText()

const loading = ref(true)

// The role shown in the side panel, by key, so it follows a reload.
const { openId, open, close } = useOpenPanel()
const failed = ref(false)

const WARN = hue('amber').text

const companion = useCompanionStore()

const roles = computed(() => store.rolesFor(props.project))

const panelRole = computed(() => roles.value.find(r => r.role === openId.value) || null)

const shownRoles = computed(() => {
  const draft = companion.draftFor(store.rootOf(props.project), FLOW)
  if (!draft) return roles.value
  const set = roleSet(draft)
  return roles.value.filter(
    r => r.implicit || r.userIDs.length || isRequiredRole(r.role) || set.includes(r.role),
  )
})

// Who can …, in …: a capability and a stage, each optional. Every role's
// stage that answers it is ringed, and the stage asked about is marked as a
// column of the list.
const ANY = '-'
const capFilter = ref(ANY)
const stageFilter = ref(ANY)
const filtering = computed(() => capFilter.value !== ANY || stageFilter.value !== ANY)
const clearFilter = () => {
  capFilter.value = ANY
  stageFilter.value = ANY
}
const capOptions = computed(() => [
  { value: ANY, label: t('project.console.roles.filter.anyCap'), icon: 'pi pi-circle' },
  ...CAPS.map(cap => ({ value: cap, label: capName(cap), icon: CAP_ICON[cap] })),
])
const stageOptions = computed(() => [
  { value: ANY, label: t('project.console.roles.filter.anywhere'), icon: 'pi pi-globe' },
  ...STAGE_KEYS.map(stage => ({
    value: stage,
    label: stageName(stage),
    icon: stageByKey(stage)?.icon,
  })),
])
// Whether a role's stage answers the filter: the stage asked about, where
// the role may do the capability asked about.
const cellMatches = (r, stage) =>
  filtering.value &&
  (stageFilter.value === ANY || stageFilter.value === stage) &&
  roleCan(r, capFilter.value === ANY ? '' : capFilter.value, stage)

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

const userName = id => store.userById(id)?.name || id

const $SystemAPI = inject('$SystemAPI', null)
const holders = r =>
  r.userIDs.map(id =>
    userAvatarPerson($SystemAPI?.baseURL || '', {
      userID: id,
      name: userName(id),
      meta: store.userById(id)?.meta,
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
