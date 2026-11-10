<template>
  <div
    class="flex items-center gap-x-3 gap-y-2 flex-wrap border-t border-surface px-3 py-2.5 lg:px-5"
    :data-test-id="`section-gate-${gate.key}`"
    :data-state="gate.state"
  >
    <RouterLink
      :to="recordRoute"
      class="rounded-full shrink-0"
      :title="$t(`${BASE}.record`, { gate: gateTitle(gate.key) })"
      data-test-id="section-gate-state"
    >
      <StatusPill :tone="GATE_STATE_TONE[gate.state]" :icon="GATE_STATE_ICON[gate.state]">
        {{ $t(`${BASE}.pill`, { state: stateLabel(gate.state) }) }}
      </StatusPill>
    </RouterLink>
    <span
      class="flex-1 min-w-48 text-description whitespace-normal break-words"
      data-test-id="section-gate-line"
    >
      {{ lineOf(gate) }}
    </span>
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
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import { GATE_STATE_ICON, GATE_STATE_TONE, stageOfGate } from '../../config/gates'
import StatusPill from '../StatusPill.vue'
import GateNoteDialog from './GateNoteDialog.vue'

// A section's own approval gate, as a band in the section's header: where it
// stands, who signs it or who brought it there, and requesting, signing and
// sending it back for those who may. The pill opens the gate's record in its
// stage's Sign-off: every request raised on it, who signs it and by which
// rules.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  gate: { type: Object, required: true },
})

const BASE = 'project.console.signoff.section'

const { t } = useI18n()

const { roleName } = useRoleText()

const {
  busy,
  dialog,
  gateTitle,
  stateLabel,
  signedLine,
  metaOf,
  actionsFor,
  startAction,
  confirmAction,
} = useGates(
  () => props.project,
  () => props.editable,
)

// Who brought the gate where it stands; on one never requested, who signs it.
const lineOf = g =>
  metaOf(g) ||
  t(`${BASE}.signs`, {
    roles: g.signatories.map(roleName).join(', '),
    needs: signedLine(g),
  })

const recordRoute = computed(() => ({
  name: 'project.stage',
  params: {
    projectId: String(props.project.projectID),
    stage: stageOfGate(props.gate.key),
    section: 'signoff',
  },
  query: { gate: props.gate.key },
}))
</script>
