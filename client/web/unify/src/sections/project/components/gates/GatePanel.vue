<template>
  <div class="flex flex-col min-h-full" :data-test-id="`gate-panel-${gate.key}`">
    <PanelHeader
      v-if="!embedded"
      :title="gateTitle(gate.key)"
      :subtitle="signedLine(gate)"
      :icon="stage?.icon"
      :tint="stage?.hue || 'gray'"
      :back-label="$t(`${BASE}.panel.back`)"
      back-test-id="gate-panel-back"
      :editable="editable"
      @back="$emit('close')"
    >
      <template #tags>
        <StatusPill
          :tone="GATE_STATE_TONE[gate.state]"
          :icon="GATE_STATE_ICON[gate.state]"
          data-test-id="gate-panel-state"
        >
          {{ stateLabel(gate.state) }}
        </StatusPill>
      </template>
      <template #actions>
        <Button
          v-for="a in actionsFor(gate)"
          :key="a.key"
          :label="a.label"
          :icon="a.icon"
          size="small"
          :severity="a.secondary ? 'secondary' : undefined"
          :variant="a.secondary ? 'outlined' : undefined"
          :data-test-id="`gate-${a.key}-${gate.key}`"
          @click="startAction(a.key, gate)"
        />
      </template>
    </PanelHeader>

    <!-- In a stage's Sign-off the pane names the section; the gate heads its own card -->
    <CPanel
      v-else
      class="mb-4"
      :icon="stage?.icon"
      :hue="stage?.hue || 'gray'"
      :title="gateTitle(gate.key)"
      :description="signedLine(gate)"
      :data-test-id="`gate-head-${gate.key}`"
    >
      <div class="flex flex-col gap-2">
        <p class="text-sm text-color">{{ blurb }}</p>
        <p class="text-xs text-muted-color">{{ basis }}</p>
        <p v-if="metaOf(gate)" class="text-xs text-muted-color" data-test-id="gate-panel-meta">
          {{ metaOf(gate) }}
        </p>
      </div>
      <template #actions>
        <StatusPill
          :tone="GATE_STATE_TONE[gate.state]"
          :icon="GATE_STATE_ICON[gate.state]"
          data-test-id="gate-panel-state"
        >
          {{ stateLabel(gate.state) }}
        </StatusPill>
        <Button
          v-for="a in actionsFor(gate)"
          :key="a.key"
          :label="a.label"
          :icon="a.icon"
          size="small"
          :severity="a.secondary ? 'secondary' : undefined"
          :variant="a.secondary ? 'outlined' : undefined"
          :data-test-id="`gate-${a.key}-${gate.key}`"
          @click="startAction(a.key, gate)"
        />
      </template>
    </CPanel>

    <PanelBody>
      <div class="flex flex-col gap-4">
        <CPanel v-if="!embedded" :title="$t(`${BASE}.panel.covers`)">
          <div class="flex flex-col gap-2">
            <p class="text-sm text-color">{{ blurb }}</p>
            <p class="text-xs text-muted-color">{{ basis }}</p>
            <p class="text-xs text-muted-color" data-test-id="gate-panel-meta">
              {{ metaOf(gate) }}
            </p>
          </div>
        </CPanel>

        <CPanel :description="$t(`${BASE}.panel.requestsLead`)" data-test-id="gate-panel-requests">
          <template #title>
            <span class="inline-flex items-center gap-2">
              {{ $t(`${BASE}.panel.requests`) }}
              <CCount :value="requests.length" />
            </span>
          </template>
          <CEmptyState v-if="!requests.length" data-test-id="gate-panel-no-requests">
            {{ $t(`${BASE}.panel.noRequests`) }}
          </CEmptyState>
          <RequestEntry
            v-for="(r, n) in requests"
            :key="r.id"
            :request="r"
            :needed="gate.needed"
            :faded="n > 0"
          />
        </CPanel>

        <!-- What the page adds under the requests -->
        <slot />
      </div>

      <template #aside>
        <aside class="flex flex-col gap-4">
          <CPanel :title="$t(`${BASE}.panel.signers`)">
            <div
              v-for="role in gate.signatories"
              :key="role"
              v-tooltip.bottom="signatoryTip(gate, role)"
              class="flex items-start gap-3"
              :data-test-id="`gate-signatory-${gate.key}-${role}`"
              :data-state="signatoryState(gate, role)"
            >
              <CEntityLabel
                size="sm"
                :icon="roleLook(role).icon"
                :hue="roleLook(role).hue"
                :title="roleName(role)"
                :subtitle="holderLine(role)"
              />
              <i
                v-if="SIGNATORY_ICON[signatoryState(gate, role)]"
                class="ms-auto mt-1 text-sm"
                :class="[
                  SIGNATORY_ICON[signatoryState(gate, role)],
                  SIGNATORY_TONE[signatoryState(gate, role)],
                ]"
                aria-hidden="true"
              />
            </div>
          </CPanel>

          <CPanel :title="$t(`${BASE}.panel.rules`)">
            <dl class="grid grid-cols-1 gap-2 text-sm">
              <div v-for="row in rules" :key="row.key" class="flex flex-col">
                <dt class="text-xs text-muted-color">{{ row.label }}</dt>
                <dd class="text-color">{{ row.value }}</dd>
              </div>
            </dl>
          </CPanel>
        </aside>
      </template>
    </PanelBody>

    <GateNoteDialog
      v-model:visible="dialog.open"
      :title="dialog.title"
      :lead="dialog.lead"
      :note-label="dialog.noteLabel"
      :initial="dialog.initial"
      :change-type="dialog.changeType"
      :confirm-label="dialog.confirmLabel"
      :icon="dialog.icon"
      :required="dialog.required"
      :danger="dialog.danger"
      :busy="busy"
      @confirm="confirmAction"
    />
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import { GATE_STATE_ICON, GATE_STATE_TONE, sectionOfGate, stageOfGate } from '../../config/gates'
import { roleLook } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import StatusPill from '../StatusPill.vue'
import GateNoteDialog from './GateNoteDialog.vue'
import RequestEntry from './RequestEntry.vue'

// One approval gate: what it covers, every request raised on it with who
// signed for which role, who signs it and the rules they sign by. Requesting,
// signing and sending back sit in its header: an item header with a way back,
// or, `embedded` in a stage's Sign-off, a card heading the gate that also
// says what it covers. The default slot lands in the main column, under the
// requests.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  gate: { type: Object, required: true },
  embedded: { type: Boolean, default: false },
})

defineEmits(['close'])

const BASE = 'project.console.gates'

const { CCount, CEmptyState, CEntityLabel, CPanel } = components
const { t } = useI18n()
const { roleName } = useRoleText()

const WARN = hue('red').text
const SIGNATORY_TONE = { signed: hue('green').text, waiting: hue('amber').text, nobody: WARN }

const {
  view,
  busy,
  dialog,
  userName,
  gateTitle,
  gateText,
  stateLabel,
  signedLine,
  holders,
  signatoryState,
  signatoryTip,
  SIGNATORY_ICON,
  metaOf,
  actionsFor,
  startAction,
  confirmAction,
} = useGates(
  () => props.project,
  () => props.editable,
)

// The stage the gate is on, or its section; its icon and hue head the gate.
const stage = computed(() => {
  const st = stageByKey(stageOfGate(props.gate.key))
  return st?.sections.find(s => s.key === sectionOfGate(props.gate.key)) || st
})

const blurb = computed(() => gateText(props.gate.key, 'blurb'))
const basis = computed(() => gateText(props.gate.key, 'basis'))

const requests = computed(() => (view.value?.requests || []).filter(r => r.gate === props.gate.key))

const holderLine = role => {
  const ids = holders(role)
  return ids.length ? ids.map(userName).join(', ') : t(`${BASE}.panel.nobody`)
}

const rules = computed(() => {
  const s = view.value?.settings || {}
  return [
    {
      key: 'quorum',
      label: t(`${BASE}.settings.quorum.label`),
      value: t(`${BASE}.settings.quorum.${s.quorum || 'all'}`),
    },
    {
      key: 'requester',
      label: t(`${BASE}.settings.requester.label`),
      value: s.requester ? roleName(s.requester) : t(`${BASE}.settings.requester.any`),
    },
    {
      key: 'evidence',
      label: t(`${BASE}.settings.evidence.label`),
      value: t(`${BASE}.settings.evidence.${s.evidence || 'required'}`),
    },
    {
      key: 'lapse',
      label: t(`${BASE}.settings.lapse.label`),
      value: t(`${BASE}.settings.lapse.${s.lapse || 'change'}`),
    },
  ]
})
</script>
