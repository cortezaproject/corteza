<template>
  <div class="flex flex-col min-h-full" :data-test-id="`approval-panel-${item.id}`">
    <PanelHeader
      :title="$t(`${BASE}.line.title`, { gate: gateTitle(item.gate) })"
      :subtitle="versionLabel"
      :icon="stage?.icon"
      :tint="stage?.hue || 'gray'"
      :back-label="$t(`${INBOX}.back`)"
      back-test-id="approval-panel-back"
      :editable="isDraft"
      @back="$emit('close')"
    >
      <template #tags>
        <StatusPill :tone="TONE[item.state]" :icon="ICON[item.state]">
          {{ stateText }}
        </StatusPill>
      </template>
      <template #actions>
        <Button
          v-for="a in actions"
          :key="a.key"
          :label="a.label"
          :icon="a.icon"
          size="small"
          :severity="a.secondary ? 'secondary' : undefined"
          :variant="a.secondary ? 'outlined' : undefined"
          :data-test-id="`approval-${a.key}`"
          @click="startAction(a.key, gate)"
        />
        <Button
          :label="$t(`${INBOX}.openGate`)"
          icon="pi pi-arrow-right"
          icon-pos="right"
          size="small"
          severity="secondary"
          variant="text"
          data-test-id="approval-open-gate"
          @click="$router.push(gateRoute)"
        />
      </template>
    </PanelHeader>

    <PanelBody>
      <section
        class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
      >
        <PartHeading :title="$t(`${INBOX}.request`)" />
        <RequestEntry :request="item" :state="item.state" :needed="item.needed" />
        <p v-if="item.state === 'lapsed'" class="text-xs text-muted-color">
          {{ $t(`${INBOX}.lapsedNote`) }}
        </p>
      </section>

      <template #aside>
        <aside class="flex flex-col gap-4">
          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-2 shadow-sm"
          >
            <PartHeading :title="$t(`${INBOX}.facts`)" />
            <dl class="grid grid-cols-1 gap-2 text-sm">
              <div v-for="row in facts" :key="row.key" class="flex flex-col">
                <dt class="text-xs text-muted-color">{{ row.label }}</dt>
                <dd class="text-color">{{ row.value }}</dd>
              </div>
            </dl>
          </section>

          <section
            class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm"
          >
            <PartHeading :title="$t(`${BASE}.panel.signers`)" />
            <div
              v-for="row in roleRows"
              :key="row.role"
              class="flex items-start gap-3"
              :data-test-id="`approval-role-${row.role}`"
            >
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tile(roleLook(row.role).hue)"
              >
                <i :class="roleLook(row.role).icon" />
              </span>
              <span class="min-w-0 flex flex-col gap-0.5">
                <span class="text-sm font-semibold text-color">{{ roleName(row.role) }}</span>
                <span class="text-xs whitespace-normal break-words" :class="row.tone">
                  {{ row.text }}
                </span>
                <span v-if="row.shared" class="text-xs text-muted-color">{{ row.shared }}</span>
              </span>
            </div>
          </section>
        </aside>
      </template>
    </PanelBody>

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
      @confirm="decide"
    />
  </div>
</template>

<script setup>
import { hue, tile } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import { roleLook } from '../../config/projectRoles'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import GateNoteDialog from '../gates/GateNoteDialog.vue'
import RequestEntry from '../gates/RequestEntry.vue'
import PartHeading from '../shared/PartHeading.vue'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import StatusPill from '../StatusPill.vue'

// One gate request open in Manage › Approvals: the request with its
// signatures, its facts, and where each named role stands. Someone who can
// answer it signs or sends it back here, as on the gate itself.
const props = defineProps({
  project: { type: Object, required: true },
  item: { type: Object, required: true },
})

const emit = defineEmits(['close', 'changed'])

const BASE = 'project.console.gates'
const INBOX = 'project.console.approvals'

const TONE = {
  open: 'governance',
  signed: 'live',
  'sent-back': 'blocked',
  lapsed: 'blocked',
  closed: 'neutral',
}
const ICON = {
  open: 'pi pi-clock',
  signed: 'pi pi-check-circle',
  'sent-back': 'pi pi-reply',
  lapsed: 'pi pi-history',
  closed: 'pi pi-minus-circle',
}

const { t, locale } = useI18n()
const { roleName } = useRoleText()
const store = useConsoleStore()

// The version the request was raised on, which is what its actions act on.
const version = computed(() => ({ projectID: props.item.versionID }))
const isDraft = computed(() => props.item.versionStatus === 'draft')

const { view, busy, dialog, userName, gateTitle, holders, actionsFor, startAction, confirmAction } =
  useGates(
    () => version.value,
    () => isDraft.value,
  )

onMounted(() => {
  if (isDraft.value) store.loadGates(version.value).catch(() => {})
})

const stage = computed(() => stageByKey(props.item.gate))

const gate = computed(() => view.value?.gates.find(g => g.key === props.item.gate) || null)

// Signing and sending back, while the request still stands; raising a new
// one belongs to the gate.
const actions = computed(() =>
  props.item.state === 'open' && gate.value
    ? actionsFor(gate.value).filter(a => a.key !== 'raise')
    : [],
)

const decide = async note => {
  await confirmAction(note)
  if (!dialog.open) emit('changed')
}

const versionLabel = computed(() =>
  t(
    `${INBOX}.version.${props.item.versionStatus === 'draft' ? 'draft' : props.item.versionStatus === 'active' ? 'live' : 'archive'}`,
    {
      n: (Number(props.item.revision) || 0) + 1,
    },
  ),
)

const stateText = computed(() =>
  props.item.state === 'open'
    ? t(`${BASE}.requests.progress`, {
        n: (props.item.signatures || []).length,
        of: props.item.needed,
      })
    : t(`${BASE}.requests.status.${props.item.state}`),
)

const when = iso => formatDate(iso, locale.value)

const facts = computed(() => [
  { key: 'gate', label: t(`${INBOX}.columns.gate`), value: gateTitle(props.item.gate) },
  { key: 'version', label: t(`${INBOX}.columns.version`), value: versionLabel.value },
  { key: 'by', label: t(`${INBOX}.columns.by`), value: userName(props.item.requestedBy) },
  { key: 'at', label: t(`${INBOX}.columns.at`), value: when(props.item.requestedAt) },
])

// Where each named role stands: who signed it, or who could and is awaited;
// a role several people hold is decided by whichever of them signs first.
const roleRows = computed(() =>
  (props.item.signatories || []).map(role => {
    const s = (props.item.signatures || []).find(x => x.role === role)
    const ids = holders(role)
    const names = ids.map(id =>
      String(id) === String(store.currentUserID) ? t(`${INBOX}.you`) : userName(id),
    )
    if (s)
      return {
        role,
        text: t(`${INBOX}.role.signed`, { name: userName(s.by), when: when(s.at) }),
        tone: hue('green').text,
      }
    if (props.item.state === 'sent-back' && ids.includes(String(props.item.sentBackBy)))
      return {
        role,
        text: t(`${INBOX}.role.sentBack`, { name: userName(props.item.sentBackBy) }),
        tone: hue('red').text,
      }
    if (props.item.state !== 'open')
      return { role, text: t(`${INBOX}.role.unsigned`), tone: 'text-muted-color' }
    return {
      role,
      text: ids.length
        ? t(`${INBOX}.role.awaiting`, { names: names.join(t(`${INBOX}.or`)) })
        : t(`${INBOX}.role.nobody`),
      tone: ids.length ? hue('amber').text : hue('red').text,
      shared: ids.length > 1 ? t(`${INBOX}.role.shared`) : '',
    }
  }),
)

const gateRoute = computed(() => ({
  name: 'project.stage',
  params: {
    projectId: String(props.item.versionID),
    stage: 'setup',
    section: 'gates',
  },
  query: { panel: props.item.gate },
}))
</script>
