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

    <div class="flex items-center gap-2" data-test-id="roles-toolbar">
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
      <div
        v-tooltip.bottom="$t('project.console.roles.capFilter')"
        class="flex items-center gap-1.5 flex-wrap"
        data-test-id="roles-legend"
      >
        <button
          v-for="cap in CAPS"
          :key="cap"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 text-xs whitespace-nowrap transition-colors"
          :class="
            capFilter.includes(cap)
              ? 'border-primary bg-emphasis text-color'
              : 'border-surface bg-surface text-muted-color hover:bg-emphasis'
          "
          :aria-pressed="capFilter.includes(cap)"
          :data-test-id="`roles-legend-${cap}`"
          @click="toggleCap(cap)"
        >
          <i :class="CAP_ICON[cap]" class="text-xs" aria-hidden="true" />
          <span class="font-semibold">{{ capName(cap) }}</span>
        </button>
      </div>

      <div
        v-if="view === 'list'"
        class="bg-surface border border-surface rounded-xl overflow-hidden"
      >
        <DataTable
          :pt="LIST_PT"
          :value="shownRoles"
          data-key="role"
          row-hover
          :row-class="r => ['cursor-pointer transition-opacity', !matchesFilter(r) && 'opacity-40']"
          data-test-id="roles-table"
          @row-click="open($event.data.role)"
        >
          <Column :header="$t('project.console.roles.columns.role')" style="min-width: 15rem">
            <template #body="{ data: r }">
              <div
                class="flex items-start gap-3 min-w-0"
                :data-test-id="`role-row-${r.role}`"
                :data-dimmed="!matchesFilter(r) || undefined"
              >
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
              <div class="flex flex-wrap gap-1.5">
                <RoleChip
                  v-for="stage in STAGE_KEYS"
                  :key="stage"
                  :chip="chipFor(r.capabilities, stage)"
                  :label="stageName(stage)"
                  :icon="stageByKey(stage)?.icon"
                  :text="chipText(chipFor(r.capabilities, stage))"
                  :tooltip="chipTooltip(r.capabilities, stage)"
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
                <i
                  v-if="isRequiredRole(r.role)"
                  class="pi pi-exclamation-triangle text-xs"
                  aria-hidden="true"
                />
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
          class="transition-opacity"
          :class="{ 'opacity-40': !matchesFilter(r) }"
          :data-dimmed="!matchesFilter(r) || undefined"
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
            <RoleChip
              v-for="stage in STAGE_KEYS"
              :key="stage"
              :chip="chipFor(r.capabilities, stage)"
              :label="stageName(stage)"
              :icon="stageByKey(stage)?.icon"
              :text="chipText(chipFor(r.capabilities, stage))"
              :tooltip="chipTooltip(r.capabilities, stage)"
              :test-id="`role-chip-${r.role}-${stage}`"
            />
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
                v-else-if="isRequiredRole(r.role)"
                class="flex items-center gap-1.5 font-semibold"
                :class="WARN"
                :data-test-id="`role-nobody-required-${r.role}`"
              >
                <i class="pi pi-exclamation-triangle text-xs" />
                {{ $t('project.console.roles.nobodyRequired') }}
              </p>
              <p v-else-if="!r.implicit" :data-test-id="`role-unused-${r.role}`">
                {{ $t('project.console.roles.optionalUnused') }}
              </p>
              <p v-else>{{ $t('project.console.roles.nobody') }}</p>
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
  <RecordMissing
    v-else-if="!loading"
    :back-label="$t('project.console.roles.panel.back')"
    back-test-id="role-panel-close"
    @back="close"
  />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { useRoleText } from '../../composables/useRoleText'
import {
  CAP_ICON,
  roleHoldsCaps,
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
import RoleChip from './RoleChip.vue'
import RecordMissing from '../shared/RecordMissing.vue'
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
const store = useConsoleStore()
const { roleName, stageName, capName, chipFor, chipText, chipTooltip } = useRoleText()

const loading = ref(true)

// The role shown in the side panel, by key, so it follows a reload.
const { openId, open, close } = useOpenRecord()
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

// Capabilities picked in the legend; a role holding them all stays in full,
// the rest are dimmed.
const capFilter = ref([])
const toggleCap = cap =>
  (capFilter.value = capFilter.value.includes(cap)
    ? capFilter.value.filter(c => c !== cap)
    : [...capFilter.value, cap])
const matchesFilter = r => roleHoldsCaps(r, capFilter.value)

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

const holders = r => r.userIDs.map(id => ({ id, name: userName(id) }))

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
