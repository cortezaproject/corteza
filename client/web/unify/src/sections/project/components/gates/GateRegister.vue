<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="gate-register">
    <SectionLead :text="$t('project.console.gates.lead', { project: projectName(project, $t) })">
      <span
        v-if="gateView"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="gates-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <div
        class="flex items-center gap-2 empty:hidden"
        :class="{ 'border-t border-surface px-4 py-3': paneToolbar }"
        data-test-id="gates-toolbar"
      >
        <CompanionLauncher :flow="FLOW" :project="project" :editable="editable && mayEdit" />
        <StatusPill
          v-if="gateView"
          class="ms-auto"
          :tone="readiness.tone"
          :icon="readiness.icon"
          :data-state="readiness.key"
          data-test-id="gates-ready"
        >
          {{ $t(`project.console.gates.readiness.${readiness.key}`) }}
        </StatusPill>
      </div>
    </Teleport>

    <ReadOnlyNotice v-if="readOnly" data-test-id="gates-read-only">
      {{ $t('project.console.gates.readOnly') }}
    </ReadOnlyNotice>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CCardGrid
      v-if="pending"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
      :skeletons="4"
    />

    <CEmptyState v-else-if="failed" data-test-id="gates-failed">
      {{ $t('project.console.gates.loadFailed') }}
    </CEmptyState>

    <template v-else-if="gateView">
      <CPanel
        :title="$t(`project.console.gates.readiness.${isDraft ? 'title' : 'titlePublished'}`)"
        data-test-id="gates-readiness"
      >
        <template #description>
          <span data-test-id="gates-readiness-note">{{ readinessNote }}</span>
        </template>
        <div class="flex items-start w-full" role="list" data-test-id="gates-stepper">
          <template v-for="(c, n) in coverage" :key="c.stage">
            <span
              v-if="n > 0"
              class="flex-1 min-w-3 mt-4 border-t-2"
              :class="railInto(n)"
              aria-hidden="true"
            />
            <div
              v-tooltip.bottom="c.tip"
              role="listitem"
              class="flex flex-col items-center gap-1.5 shrink-0 px-1 text-center whitespace-nowrap"
              :data-test-id="`gates-coverage-${c.stage}`"
              :data-state="c.state"
            >
              <span
                class="w-9 h-9 rounded-full grid place-items-center shrink-0 text-sm border"
                :class="c.circle"
              >
                <i :class="c.icon" aria-hidden="true" />
              </span>
              <span class="flex items-center justify-center gap-1.5 text-sm font-medium text-color">
                <i
                  :class="c.stageIcon"
                  class="text-xs text-muted-color shrink-0"
                  aria-hidden="true"
                />
                <span>{{ c.label }}</span>
              </span>
              <span class="text-xs font-medium" :class="c.textClass">{{ c.stateLabel }}</span>
            </div>
          </template>
        </div>
      </CPanel>

      <CPanel v-if="view === 'list'" flush>
        <DataTable
          :pt="LIST_PT"
          :value="gateView.gates"
          data-key="key"
          row-hover
          :row-class="() => 'cursor-pointer'"
          data-test-id="gates-table"
          @row-click="open($event.data.key)"
        >
          <Column :header="$t(`${BASE}.columns.gate`)">
            <template #body="{ data: g }">
              <CEntityLabel
                lift
                class="min-w-48"
                size="sm"
                :icon="GATE.icon"
                :hue="GATE.hue"
                :title="gateTitle(g.key)"
                :subtitle="kindOf(g)"
                :data-test-id="`gate-row-${g.key}`"
              />
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.state`)">
            <template #body="{ data: g }">
              <div class="w-max">
                <StatusPill
                  :tone="GATE_STATE_TONE[g.state]"
                  :icon="GATE_STATE_ICON[g.state]"
                  :data-test-id="`gate-row-state-${g.key}`"
                >
                  {{ stateLabel(g.state) }}
                </StatusPill>
              </div>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.signatories`)">
            <template #body="{ data: g }">
              <div class="flex flex-wrap gap-1.5">
                <CTypeChip
                  v-for="role in g.signatories"
                  :key="role"
                  v-tooltip.bottom="signatoryTip(g, role)"
                  :icon="SIGNATORY_ICON[signatoryState(g, role)]"
                  :data-state="signatoryState(g, role)"
                >
                  {{ signatoryLabel(g, role) }}
                </CTypeChip>
              </div>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.basis`)">
            <template #body="{ data: g }">
              <span class="text-sm whitespace-normal break-words">{{ basisOf(g.key) }}</span>
            </template>
          </Column>
        </DataTable>
      </CPanel>

      <section v-else>
        <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
          <CCard
            v-for="g in gateView.gates"
            :key="g.key"
            :title="gateTitle(g.key)"
            :subtitle="kindOf(g)"
            :icon="GATE.icon"
            :hue="GATE.hue"
            clickable
            :data-test-id="`gate-card-${g.key}`"
            @click="open(g.key)"
            :data-state="g.state"
          >
            <template #aside>
              <StatusPill :tone="GATE_STATE_TONE[g.state]" :icon="GATE_STATE_ICON[g.state]">
                {{ stateLabel(g.state) }}
              </StatusPill>
            </template>
            <span class="block">{{ blurbOf(g.key) }}</span>
            <span class="block text-xs mt-1.5">{{ basisOf(g.key) }}</span>
            <template #chips>
              <CTypeChip
                v-for="role in g.signatories"
                :key="role"
                v-tooltip.bottom="signatoryTip(g, role)"
                :icon="SIGNATORY_ICON[signatoryState(g, role)]"
                :data-test-id="`gate-signatory-${g.key}-${role}`"
                :data-state="signatoryState(g, role)"
              >
                {{ signatoryLabel(g, role) }}
              </CTypeChip>
            </template>
            <template #meta>
              <span :data-test-id="`gate-meta-${g.key}`">{{ footOf(g) }}</span>
            </template>
          </CCard>
        </CCardGrid>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components, hue, resourceKind, useHeldLoading } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import {
  GATE_STATE_ICON,
  GATE_STATE_TONE,
  gateRoute,
  stageOfGate,
  stageSignoff,
  STEP_ICON,
} from '../../config/gates'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT, projectName } from '../../config/projects'
import { STAGE_KEYS } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import { useCompanionStore } from '../../stores/companion'
import { useConsoleStore } from '../../stores/console'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import { useRouter } from 'vue-router'

// Setup › Approval Gates: what a version must have signed before it can be
// published, as a stepper over the stages and a card or a row per gate. A card
// opens the gate where it is signed: its stage's Sign-off, or its section. The
// gate set changes through the companion.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  view: { type: String, default: 'cards' },
})

// The shell's other section props are not used.
defineOptions({ inheritAttrs: false })

const FLOW = '1.2'
const BASE = 'project.console.gates'

const { CCard, CCardGrid, CEmptyState, CEntityLabel, CPanel, CTypeChip } = components
const { t } = useI18n()
const store = useConsoleStore()
const companion = useCompanionStore()
const { stageName } = useRoleText()
const paneToolbar = inject('projectPaneToolbar', null)

// A gate opens where it is signed: its stage's Sign-off, or its section.
const router = useRouter()
const open = key => router.push(gateRoute(props.project.projectID, key))

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const {
  view: gateView,
  gateTitle,
  gateText,
  stateLabel,
  signedLine,
  signatoryLabel,
  signatoryState,
  signatoryTip,
  SIGNATORY_ICON,
  metaOf,
} = useGates(
  () => props.project,
  () => props.editable,
)

// The Companion changes the gate set, so it takes the right to edit Approval Gates.
const mayEdit = useAreaCapability(() => props.project, 'setup.gates', 'edit')
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([store.loadGates(props.project), store.loadRoles(props.project)])
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)

// The companion saves the gate set through the store; a banner after apply
// means the page shows what it saved.
watch(
  () => companion.bannerFor(store.rootOf(props.project), FLOW),
  banner => banner && load(),
)

// A stepper circle's icon: the state's.
const statusIcon = state => STEP_ICON[state] || GATE_STATE_ICON[state] || 'pi pi-minus'

const blurbOf = key => gateText(key, 'blurb')

// What kind of gate it is: a stage's, which blocks publication, or one on a
// section inside a stage.
const kindOf = g =>
  g.section ? t(`${BASE}.kind.section`, { stage: stageName(g.stage) }) : t(`${BASE}.kind.stage`)

const GATE = resourceKind('console:gate')

// A card's footer: how far its signatures have come, and who brought it there.
const footOf = g => [signedLine(g), metaOf(g, { beside: true })].filter(Boolean).join(' · ')

const basisOf = key => gateText(key, 'basis')

// One step per stage, read across every gate on it: signed only once all
// of them are. The circle shows the state; the stage's own icon sits by its
// name.
const CIRCLE = {
  signed: [hue('teal').bg, hue('teal').text, hue('teal').border].join(' '),
  awaiting: [hue('amber').bg, hue('amber').text, hue('amber').border].join(' '),
  'sent-back': [hue('rose').bg, hue('rose').text, hue('rose').border].join(' '),
  lapsed: [hue('rose').bg, hue('rose').text, hue('rose').border].join(' '),
  'not-requested': 'bg-surface text-muted-color border-surface',
  none: 'bg-emphasis text-muted-color border-dashed border-surface opacity-70',
}

const STATE_TEXT = {
  signed: hue('teal').text,
  awaiting: hue('amber').text,
  'sent-back': hue('rose').text,
  lapsed: hue('rose').text,
}

const coverage = computed(() => {
  const states = stageSignoff(gateView.value?.gates)
  return STAGE_KEYS.map(stage => {
    const state = states[stage]
    const gates = (gateView.value?.gates || []).filter(g => stageOfGate(g.key) === stage)
    return {
      stage,
      state,
      label: stageName(stage),
      icon: statusIcon(state),
      stageIcon: stageByKey(stage)?.icon,
      circle: CIRCLE[state],
      textClass: STATE_TEXT[state] || 'text-muted-color',
      stateLabel: stateLabel(state),
      tip: gates.length
        ? gates.map(g => `${gateTitle(g.key)}: ${stateLabel(g.state)}`).join('\n')
        : t(`${BASE}.readiness.noGate`),
    }
  })
})

// The rail into step `n`: none before the first or after the last, and none
// across the row break of the three-a-row stepper below lg.
const railInto = n => {
  if (n <= 0 || n >= coverage.value.length) return 'border-transparent'
  const signed = coverage.value[n - 1].state === 'signed' && coverage.value[n].state === 'signed'
  return [signed ? hue('teal').border : 'border-surface', n === 3 ? 'invisible lg:visible' : '']
}

const isDraft = computed(() => props.project.status === 'draft')

// The toolbar pill: whether the gates let this draft publish, or that a
// version past its draft already went live.
const readiness = computed(() => {
  if (!isDraft.value) return { key: 'published', tone: 'live', icon: 'pi pi-check-circle' }
  return gateView.value?.ready
    ? { key: 'ready', tone: 'live', icon: 'pi pi-check' }
    : { key: 'blocked', tone: 'blocked', icon: 'pi pi-lock' }
})

const readinessNote = computed(() => {
  if (!gateView.value) return ''
  if (!isDraft.value) return t(`${BASE}.readiness.publishedNote`)
  if (gateView.value.ready) return t(`${BASE}.readiness.allSigned`)
  const open = gateView.value.gates.filter(g => g.state !== 'signed').length
  return t(`${BASE}.readiness.unsigned`, { count: open }, open)
})

const countsLabel = computed(() => {
  const gates = gateView.value?.gates || []
  const signed = gates.filter(g => g.state === 'signed').length
  return t(`${BASE}.counts`, { signed, total: gates.length }, gates.length)
})
</script>
