<template>
  <div class="flex flex-col" data-test-id="stage-signoff" :data-stage="stageKey">
    <SectionLead :text="leadText" />

    <CCardGrid v-if="loading" :min-width="CARD_MIN_WIDTH" loading :skeletons="2" />

    <CEmptyState v-else-if="failed" data-test-id="signoff-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!stageGate && !sectionGates.length" data-test-id="signoff-none">
      {{ $t(`${BASE}.none`, { stage: stageName(stageKey) }) }}
    </CEmptyState>

    <template v-else>
      <RouterLink
        v-if="focused"
        :to="{ query: {} }"
        class="self-start mb-3 inline-flex items-center gap-2 text-sm text-muted-color hover:text-color"
        data-test-id="signoff-back"
      >
        <i class="pi pi-arrow-left text-xs" aria-hidden="true" />
        {{ $t(`${BASE}.back`, { stage: stageName(stageKey) }) }}
      </RouterLink>
      <!-- The section gates sit in the gate's main column, under its requests;
           with no stage gate, in a body's main column of their own -->
      <component
        :is="shownGate ? GatePanel : PanelBody"
        :key="shownGate?.key || 'sections'"
        v-bind="shownGate ? { embedded: true, project, editable, gate: shownGate } : {}"
      >
        <CPanel
          v-if="sectionGates.length"
          :title="$t(`${BASE}.sections.title`)"
          :description="$t(`${BASE}.sections.lead`, { stage: stageName(stageKey) })"
          data-test-id="signoff-sections"
        >
          <ul class="flex flex-col divide-y divide-surface">
            <li v-for="g in sectionGates" :key="g.key">
              <RouterLink
                :to="gateRoute(project.projectID, g.key)"
                class="flex items-center gap-3 py-2.5 px-1 rounded-lg hover:bg-emphasis"
                :class="{ 'bg-emphasis': focused?.key === g.key }"
                :aria-current="focused?.key === g.key ? 'true' : undefined"
                :data-test-id="`signoff-section-${g.key}`"
                :data-state="g.state"
              >
                <CEntityLabel
                  lift
                  size="sm"
                  class="flex-1 min-w-0"
                  :icon="sectionLook(g.key)?.icon"
                  :hue="sectionLook(g.key)?.hue || 'gray'"
                  :title="gateTitle(g.key)"
                  :subtitle="metaOf(g) || signedLine(g)"
                />
                <StatusPill :tone="GATE_STATE_TONE[g.state]" :icon="GATE_STATE_ICON[g.state]">
                  {{ stateLabel(g.state) }}
                </StatusPill>
                <i class="pi pi-angle-right text-muted-color" aria-hidden="true" />
              </RouterLink>
            </li>
          </ul>
        </CPanel>
      </component>
    </template>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import {
  GATE_STATE_ICON,
  GATE_STATE_TONE,
  gateRoute,
  sectionOfGate,
  stageOfGate,
} from '../../config/gates'
import { CARD_MIN_WIDTH, projectName } from '../../config/projects'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import PanelBody from '../shared/PanelBody.vue'
import GatePanel from './GatePanel.vue'

// A stage's Sign-off: the stage's own approval gate, raised, signed and sent
// back here, and a row for each gate on one of its sections, which opens that
// section, where it is signed. A section gate's record shows in the stage
// gate's place while the `gate` query names it. Readers see it all; the
// actions show only to those who may take them.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

// The shell's other section props are not used.
defineOptions({ inheritAttrs: false })

const BASE = 'project.console.signoff'

const { CCardGrid, CEmptyState, CEntityLabel, CPanel } = components
const { t } = useI18n()
const store = useConsoleStore()
const { stageName } = useRoleText()

const { view, gateTitle, stateLabel, signedLine, metaOf } = useGates(
  () => props.project,
  () => props.editable,
)

// The stage it is the Sign-off of, from the route.
const route = useRoute()
const stageKey = computed(() => String(route.params.stage || ''))

const gates = computed(() =>
  (view.value?.gates || []).filter(g => stageOfGate(g.key) === stageKey.value),
)
const stageGate = computed(() => gates.value.find(g => g.key === stageKey.value) || null)
const sectionGates = computed(() => gates.value.filter(g => sectionOfGate(g.key)))
// A section gate's record, when the `gate` query names one; else the stage's own.
const focused = computed(
  () => sectionGates.value.find(g => g.key === String(route.query.gate || '')) || null,
)
const shownGate = computed(() => focused.value || stageGate.value)

const sectionLook = key =>
  stageByKey(stageOfGate(key))?.sections.find(s => s.key === sectionOfGate(key)) || null

const leadText = computed(() =>
  t(`${BASE}.lead`, { stage: stageName(stageKey.value), project: projectName(props.project, t) }),
)

const loading = ref(!view.value)
const failed = ref(false)

onMounted(async () => {
  try {
    await Promise.all([store.loadGates(props.project), store.loadRoles(props.project)])
  } catch {
    failed.value = !view.value
  } finally {
    loading.value = false
  }
})
</script>
