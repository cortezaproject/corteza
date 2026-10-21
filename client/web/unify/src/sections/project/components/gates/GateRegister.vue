<template>
  <GatePanel
    v-if="openGate"
    :project="project"
    :editable="editable"
    :gate="openGate"
    @close="close"
  />
  <div v-else class="p-5 flex flex-col gap-6" data-test-id="gate-register">
    <SectionLead :text="$t('project.console.gates.lead', { project: project.name })">
      <span
        v-if="view"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="gates-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <div
        class="flex items-center gap-2 empty:hidden"
        :class="{ 'border-t border-surface px-3 py-3 lg:px-5': paneToolbar }"
        data-test-id="gates-toolbar"
      >
        <CompanionLauncher :flow="FLOW" :project="project" :editable="editable" />
        <StatusPill
          v-if="view"
          class="ml-auto"
          :tone="readiness.tone"
          :icon="readiness.icon"
          :data-state="readiness.key"
          data-test-id="gates-ready"
        >
          {{ $t(`project.console.gates.readiness.${readiness.key}`) }}
        </StatusPill>
      </div>
    </Teleport>

    <CompanionBanner :flow="FLOW" :project="project" />

    <CCardGrid
      v-if="loading"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
      :skeletons="4"
    />

    <CEmptyState v-else-if="failed" data-test-id="gates-failed">
      {{ $t('project.console.gates.loadFailed') }}
    </CEmptyState>

    <template v-else-if="view">
      <section class="flex flex-col gap-3" data-test-id="gates-readiness">
        <PartHeading
          :title="$t(`project.console.gates.readiness.${isDraft ? 'title' : 'titlePublished'}`)"
          :text="readinessNote"
          data-test-id="gates-readiness-note"
        />
        <div class="bg-surface border border-surface rounded-xl p-4 shadow-sm">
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
                <span
                  class="flex items-center justify-center gap-1.5 text-sm font-medium text-color"
                >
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
        </div>
      </section>

      <section class="flex flex-col gap-3">
        <PartHeading
          :title="$t('project.console.gates.list.title')"
          :count="view.gates.length"
          :text="settingsLine"
        />
        <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
          <CCard
            v-for="g in view.gates"
            :key="g.key"
            :title="gateTitle(g.key)"
            :subtitle="signedLine(g)"
            :icon="stageByKey(g.stage)?.icon"
            :hue="stageByKey(g.stage)?.hue || 'gray'"
            tile="soft"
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
              <span :data-test-id="`gate-meta-${g.key}`">{{ metaOf(g, { beside: true }) }}</span>
            </template>
          </CCard>
        </CCardGrid>
      </section>
    </template>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import {
  GATE_STATE_ICON,
  GATE_STATE_TONE,
  stageOfGate,
  stageSignoff,
  STEP_ICON,
} from '../../config/gates'
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../config/projects'
import { STAGE_KEYS } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import { useCompanionStore } from '../../stores/companion'
import { useConsoleStore } from '../../stores/console'
import PartHeading from '../shared/PartHeading.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import { useOpenPanel } from '../../composables/useOpenPanel'
import GatePanel from './GatePanel.vue'

// Setup › Approval Gates: what a version must have signed before it can be
// published, as a stepper over the stages and a card per gate. A card opens
// the gate's panel, where its requests are raised, signed and sent back. The
// gate set changes through the companion.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

// The shell's other section props are not used.
defineOptions({ inheritAttrs: false })

const FLOW = '1.2'
const BASE = 'project.console.gates'

const { CCard, CCardGrid, CEmptyState, CTypeChip } = components
const { t } = useI18n()
const store = useConsoleStore()
const companion = useCompanionStore()
const { roleName, stageName } = useRoleText()
const paneToolbar = inject('projectPaneToolbar', null)

const { openId, open, close } = useOpenPanel()

const openGate = computed(() => view.value?.gates.find(g => g.key === openId.value) || null)

const loading = ref(true)
const failed = ref(false)
const {
  view,
  gateTitle,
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

const blurbOf = key => t(`${BASE}.catalogue.${key}.blurb`)

const basisOf = key => t(`${BASE}.catalogue.${key}.basis`)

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
  const states = stageSignoff(view.value?.gates)
  return STAGE_KEYS.map(stage => {
    const state = states[stage]
    const gates = (view.value?.gates || []).filter(g => stageOfGate(g.key) === stage)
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
  return view.value?.ready
    ? { key: 'ready', tone: 'live', icon: 'pi pi-check' }
    : { key: 'blocked', tone: 'blocked', icon: 'pi pi-lock' }
})

const readinessNote = computed(() => {
  if (!view.value) return ''
  if (!isDraft.value) return t(`${BASE}.readiness.publishedNote`)
  if (view.value.ready) return t(`${BASE}.readiness.allSigned`)
  const open = view.value.gates.filter(g => g.state !== 'signed').length
  return t(`${BASE}.readiness.unsigned`, { count: open }, open)
})

const settingsLine = computed(() => {
  const s = view.value?.settings || {}
  return [
    t(`${BASE}.settings.quorum.${s.quorum || 'all'}`),
    s.signatory
      ? t(`${BASE}.settings.signatory.one`, { role: roleName(s.signatory) })
      : t(`${BASE}.settings.signatory.perCategory`),
    t(`${BASE}.settings.evidence.${s.evidence || 'required'}`),
    t(`${BASE}.settings.lapse.${s.lapse || 'change'}`),
  ].join(' · ')
})

const countsLabel = computed(() => {
  const gates = view.value?.gates || []
  const signed = gates.filter(g => g.state === 'signed').length
  return t(`${BASE}.counts`, { signed, total: gates.length })
})
</script>
