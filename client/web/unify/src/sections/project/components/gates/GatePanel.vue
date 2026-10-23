<template>
  <div class="flex flex-col min-h-full" :data-test-id="`gate-panel-${gate.key}`">
    <PanelHeader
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

    <PanelBody>
      <div class="flex flex-col gap-4">
        <section
          class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2 shadow-sm"
        >
          <PartHeading :title="$t(`${BASE}.panel.covers`)" />
          <p class="text-sm text-color">{{ $t(`${BASE}.catalogue.${gate.key}.blurb`) }}</p>
          <p class="text-xs text-muted-color">{{ $t(`${BASE}.catalogue.${gate.key}.basis`) }}</p>
          <p class="text-xs text-muted-color" data-test-id="gate-panel-meta">{{ metaOf(gate) }}</p>
        </section>

        <section
          class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
          data-test-id="gate-panel-requests"
        >
          <PartHeading
            :title="$t(`${BASE}.panel.requests`)"
            :count="requests.length"
            :text="$t(`${BASE}.panel.requestsLead`)"
          />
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
        </section>
      </div>

      <template #aside>
        <aside class="flex flex-col gap-4">
          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
          >
            <PartHeading :title="$t(`${BASE}.panel.signers`)" />
            <div
              v-for="role in gate.signatories"
              :key="role"
              v-tooltip.bottom="signatoryTip(gate, role)"
              class="flex items-start gap-3"
              :data-test-id="`gate-signatory-${gate.key}-${role}`"
              :data-state="signatoryState(gate, role)"
            >
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tile(roleLook(role).hue)"
              >
                <i :class="roleLook(role).icon" />
              </span>
              <span class="min-w-0 flex flex-col">
                <span class="text-sm font-semibold text-color">{{ roleName(role) }}</span>
                <span class="text-xs text-muted-color whitespace-normal break-words">
                  {{ holderLine(role) }}
                </span>
              </span>
              <i
                v-if="SIGNATORY_ICON[signatoryState(gate, role)]"
                class="ml-auto mt-1 text-sm"
                :class="[
                  SIGNATORY_ICON[signatoryState(gate, role)],
                  SIGNATORY_TONE[signatoryState(gate, role)],
                ]"
                aria-hidden="true"
              />
            </div>
          </section>

          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2 shadow-sm"
          >
            <PartHeading :title="$t(`${BASE}.panel.rules`)" />
            <dl class="grid grid-cols-1 gap-2 text-sm">
              <div v-for="row in rules" :key="row.key" class="flex flex-col">
                <dt class="text-xs text-muted-color">{{ row.label }}</dt>
                <dd class="text-color">{{ row.value }}</dd>
              </div>
            </dl>
          </section>
        </aside>
      </template>
    </PanelBody>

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
import { components, hue, tile } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import { GATE_STATE_ICON, GATE_STATE_TONE } from '../../config/gates'
import { roleLook } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import PartHeading from '../shared/PartHeading.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import StatusPill from '../StatusPill.vue'
import GateNoteDialog from './GateNoteDialog.vue'
import RequestEntry from './RequestEntry.vue'

// One approval gate open in the Approval Gates pane: what it covers, every
// request raised on it with who signed for which role, who signs it and the
// rules they sign by. Requesting, signing and sending back sit in its header.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  gate: { type: Object, required: true },
})

defineEmits(['close'])

const BASE = 'project.console.gates'

const { CEmptyState } = components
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

const stage = computed(() => stageByKey(props.gate.key))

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
