<template>
  <div v-if="gates.length" class="flex flex-col" data-test-id="gate-line">
    <div
      v-for="(g, n) in gates"
      :key="g.key"
      class="flex items-center gap-x-3 gap-y-2 flex-wrap px-5 py-2.5 border-t border-surface bg-emphasis"
      :data-test-id="`gate-line-${g.key}`"
      :data-state="g.state"
    >
      <i class="pi pi-verified text-muted-color" aria-hidden="true" />
      <span class="text-sm font-semibold text-color">
        {{ $t('project.console.gates.line.title', { gate: gateTitle(g.key) }) }}
      </span>
      <StatusPill :tone="GATE_STATE_TONE[g.state]" :icon="GATE_STATE_ICON[g.state]">
        {{ stateLabel(g.state) }}
      </StatusPill>
      <span class="text-xs text-muted-color min-w-0 whitespace-normal break-words">
        {{ metaOf(g) }}
      </span>
      <span class="ml-auto flex items-center gap-2 flex-wrap">
        <Button
          v-for="a in actionsFor(g)"
          :key="a.key"
          :label="a.label"
          :icon="a.icon"
          size="small"
          :severity="a.secondary ? 'secondary' : undefined"
          :variant="a.secondary ? 'outlined' : undefined"
          :data-test-id="`gate-line-${a.key}-${g.key}`"
          @click="startAction(a.key, g)"
        />
        <Button
          v-if="n === gates.length - 1"
          :label="$t('project.console.gates.line.all')"
          icon="pi pi-arrow-right"
          icon-pos="right"
          size="small"
          severity="secondary"
          variant="text"
          data-test-id="gate-line-all"
          @click="$router.push(allGates)"
        />
      </span>
    </div>

    <GateNoteDialog
      v-model:visible="dialog.open"
      :title="dialog.title"
      :lead="dialog.lead"
      :note-label="dialog.noteLabel"
      :initial="dialog.initial"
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
import { useGates } from '../../composables/useGates'
import { GATE_STATE_ICON, GATE_STATE_TONE } from '../../config/gates'
import StatusPill from '../StatusPill.vue'
import GateNoteDialog from './GateNoteDialog.vue'

// The approval gate of the open section's stage, at the top of its pane: its
// state, who brought it there, and what the viewer may do now. Approval Gates
// itself lists them all.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  stage: { type: String, required: true },
})

const {
  view,
  busy,
  dialog,
  gateTitle,
  stateLabel,
  metaOf,
  actionsFor,
  startAction,
  confirmAction,
} = useGates(
  () => props.project,
  () => props.editable,
)

const gates = computed(() => (view.value?.gates || []).filter(g => g.key === props.stage))

const allGates = computed(() => ({
  name: 'project.stage',
  params: { projectId: String(props.project.projectID), stage: 'setup', section: 'gates' },
}))
</script>
