<template>
  <div class="flex flex-col min-h-full" :data-test-id="`gate-panel-${gate.key}`">
    <RecordHeader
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
    </RecordHeader>

    <div class="p-5 grid gap-5 lg:grid-cols-3">
      <div class="lg:col-span-2 flex flex-col gap-5">
        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2">
          <PartHeading :title="$t(`${BASE}.panel.covers`)" />
          <p class="text-sm text-color">{{ $t(`${BASE}.catalogue.${gate.key}.blurb`) }}</p>
          <p class="text-xs text-muted-color">{{ $t(`${BASE}.catalogue.${gate.key}.basis`) }}</p>
          <p class="text-xs text-muted-color" data-test-id="gate-panel-meta">{{ metaOf(gate) }}</p>
        </section>

        <section class="flex flex-col gap-3" data-test-id="gate-panel-requests">
          <PartHeading
            :title="$t(`${BASE}.panel.requests`)"
            :count="requests.length"
            :text="$t(`${BASE}.panel.requestsLead`)"
          />
          <CEmptyState v-if="!requests.length" data-test-id="gate-panel-no-requests">
            {{ $t(`${BASE}.panel.noRequests`) }}
          </CEmptyState>
          <div
            v-for="(r, n) in requests"
            :key="r.id"
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3"
            :class="n > 0 && 'opacity-80'"
            :data-test-id="`gate-request-${r.id}`"
            :data-status="r.status"
          >
            <div class="flex items-center gap-2 flex-wrap">
              <i class="pi pi-send text-xs text-muted-color" aria-hidden="true" />
              <span class="text-xs text-muted-color">{{ requestedLine(r) }}</span>
              <StatusPill class="ml-auto" :tone="requestTone(r)" :icon="requestIcon(r)">
                {{ requestStatus(r) }}
              </StatusPill>
            </div>
            <MarkdownText v-if="r.note" class="text-sm text-color" :source="r.note" />
            <div v-for="s in r.signatures || []" :key="s.role" class="flex items-start gap-2">
              <i class="pi pi-check-circle text-xs mt-1 shrink-0" :class="OK" aria-hidden="true" />
              <div class="min-w-0 flex flex-col gap-0.5">
                <span class="flex items-center gap-1.5 flex-wrap text-xs text-muted-color">
                  <CTypeChip :icon="roleLook(s.role).icon">{{ roleName(s.role) }}</CTypeChip>
                  {{ signatureLine(s) }}
                </span>
                <MarkdownText v-if="s.note" class="text-sm text-color" :source="s.note" />
              </div>
            </div>
            <div v-if="r.status === 'sent-back'" class="flex items-start gap-2">
              <i class="pi pi-reply text-xs mt-1 shrink-0" :class="WARN" aria-hidden="true" />
              <div class="min-w-0 flex flex-col gap-0.5">
                <span class="text-xs font-medium" :class="WARN">{{ sentBackLine(r) }}</span>
                <MarkdownText
                  v-if="r.sentBackNote"
                  class="text-sm text-color"
                  :source="r.sentBackNote"
                />
              </div>
            </div>
          </div>
        </section>
      </div>

      <aside class="flex flex-col gap-5">
        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3">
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
              :class="hue(roleLook(role).hue).solid"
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

        <section class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2">
          <PartHeading :title="$t(`${BASE}.panel.rules`)" />
          <dl class="grid grid-cols-1 gap-2 text-sm">
            <div v-for="row in rules" :key="row.key" class="flex flex-col">
              <dt class="text-xs text-muted-color">{{ row.label }}</dt>
              <dd class="text-color">{{ row.value }}</dd>
            </div>
          </dl>
        </section>
      </aside>
    </div>

    <GateNoteDialog
      v-model:visible="dialog.open"
      :title="dialog.title"
      :lead="dialog.lead"
      :note-label="dialog.noteLabel"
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
import { GATE_STATE_ICON, GATE_STATE_TONE } from '../../config/gates'
import { roleLook } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import PartHeading from '../shared/PartHeading.vue'
import RecordHeader from '../shared/RecordHeader.vue'
import StatusPill from '../StatusPill.vue'
import GateNoteDialog from './GateNoteDialog.vue'
import MarkdownText from '@/components/MarkdownText.vue'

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

const { CEmptyState, CTypeChip } = components
const { t } = useI18n()
const { roleName } = useRoleText()

const OK = hue('green').text
const WARN = hue('red').text
const SIGNATORY_TONE = { signed: hue('green').text, waiting: hue('amber').text, nobody: WARN }

const {
  view,
  busy,
  dialog,
  userName,
  when,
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

const requestStatus = r =>
  r.status === 'open'
    ? t(`${BASE}.requests.progress`, { n: (r.signatures || []).length, of: props.gate.needed })
    : t(`${BASE}.requests.status.${r.status}`)

const requestTone = r => ({ open: 'governance', signed: 'live', 'sent-back': 'blocked' })[r.status]
const requestIcon = r =>
  ({ open: 'pi pi-clock', signed: 'pi pi-check-circle', 'sent-back': 'pi pi-reply' })[r.status]

const requestedLine = r =>
  t(`${BASE}.requests.by`, { name: userName(r.requestedBy), when: when(r.requestedAt) })

const signatureLine = s =>
  t(`${BASE}.requests.signature`, { name: userName(s.by), when: when(s.at) })

const sentBackLine = r =>
  t(`${BASE}.requests.sentBack`, { name: userName(r.sentBackBy), when: when(r.sentBackAt) })
</script>
