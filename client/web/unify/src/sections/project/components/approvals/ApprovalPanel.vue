<template>
  <div class="flex flex-col min-h-full" :data-test-id="`approval-panel-${item.id}`">
    <PanelHeader
      :title="title"
      :subtitle="subtitle"
      :icon="stage?.icon"
      :tint="stage?.hue || 'gray'"
      :back-label="$t(`${INBOX}.back`)"
      back-test-id="approval-panel-back"
      :editable="isDraft"
      @back="$emit('close')"
    >
      <template v-if="emergency" #description>
        <span class="max-sm:hidden mx-1" aria-hidden="true">·</span>
        <CTypeChip hue="red" filled icon="pi pi-bolt" data-test-id="approval-emergency">
          {{ $t(`${INBOX}.emergency`) }}
        </CTypeChip>
      </template>
      <template #tags>
        <StatusPill :tone="TONE[item.state]" :icon="ICON[item.state]">
          {{ stateText }}
        </StatusPill>
      </template>
      <template #actions>
        <Button
          :label="$t(`${INBOX}.openGate`)"
          icon="pi pi-arrow-right"
          icon-pos="right"
          size="small"
          severity="secondary"
          variant="text"
          data-test-id="approval-open-gate"
          as="router-link"
          :to="gateRoute"
        />
      </template>
    </PanelHeader>

    <PanelBody>
      <div class="flex flex-col gap-4 min-w-0">
        <p
          v-if="item.state === 'lapsed'"
          class="flex items-start gap-2 px-3 py-2 rounded-xl border border-surface bg-emphasis text-body"
          data-test-id="approval-lapsed"
        >
          <i class="pi pi-lock text-muted-color mt-0.5" aria-hidden="true" />
          {{ $t(`${INBOX}.lapsedNote`) }}
        </p>

        <section :class="CARD" data-test-id="approval-context">
          <dl
            class="grid gap-x-4 gap-y-2 [grid-template-columns:repeat(auto-fit,minmax(min(100%,150px),1fr))]"
            data-test-id="approval-facts"
          >
            <div v-for="f in facts" :key="f.key" class="flex flex-col gap-1 min-w-0">
              <dt :class="LABEL">{{ f.label }}</dt>
              <dd :class="VALUE" :data-test-id="`approval-fact-${f.key}`">
                {{ f.value }}
                <span
                  v-if="f.clock"
                  class="block text-sm font-semibold"
                  :class="SLA_TEXT[f.clock.state]"
                  data-test-id="approval-clock"
                  :data-state="f.clock.state"
                >
                  {{ f.clock.text }}
                </span>
              </dd>
            </div>
          </dl>
          <p
            v-if="emergency"
            class="m-0 px-3 py-2 rounded-lg border text-sm whitespace-normal break-words"
            :class="EMERGENCY"
            data-test-id="approval-emergency-note"
          >
            {{ emergencyNote }}
          </p>
          <div
            class="flex rounded-lg overflow-hidden border border-surface"
            data-test-id="approval-steps"
          >
            <span
              v-for="(s, i) in steps"
              :key="s.key"
              class="flex-1 px-2 py-1.5 text-xs font-semibold text-center whitespace-normal break-words"
              :class="
                i < stepAt
                  ? 'bg-emphasis text-color'
                  : i === stepAt
                    ? hue(STEP_HUE[item.state] || 'blue').solid
                    : 'text-muted-color'
              "
              :data-test-id="`approval-step-${s.key}`"
            >
              {{ s.label }}
            </span>
          </div>
        </section>

        <section :class="CARD" data-test-id="approval-request">
          <PartHeading :title="$t(`${INBOX}.request`)" />
          <MarkdownText v-if="item.note" class="text-sm text-color" :source="item.note" />
          <span v-else class="text-sm text-muted-color">{{ $t(`${INBOX}.noNote`) }}</span>
        </section>

        <section :class="CARD" data-test-id="approval-approvers">
          <PartHeading :title="$t(`${INBOX}.approvers`)" />
          <div
            v-for="row in roleRows"
            :key="row.role"
            class="flex items-start gap-3"
            :data-test-id="`approval-role-${row.role}`"
          >
            <CEntityLabel
              size="sm"
              :icon="roleLook(row.role).icon"
              :hue="roleLook(row.role).hue"
              :title="roleName(row.role)"
            >
              <template #subtitle>
                <span class="flex flex-col gap-1">
                  <span class="flex items-center gap-2">
                    <span class="w-2 h-2 rounded-full shrink-0" :class="row.dot" />
                    <span
                      class="text-xs font-semibold whitespace-normal break-words"
                      :class="row.tone"
                    >
                      {{ row.text }}
                    </span>
                  </span>
                  <span v-if="row.shared" class="text-xs text-muted-color">{{ row.shared }}</span>
                  <blockquote
                    v-if="row.quote"
                    class="border-s-4 ps-3 py-1"
                    :class="row.state === 'sentBack' ? QUOTE.back : QUOTE.signed"
                    :data-test-id="`approval-role-${row.role}-note`"
                  >
                    <MarkdownText class="text-sm text-color" :source="row.quote" />
                  </blockquote>
                  <span
                    v-if="row.yours"
                    class="text-caption"
                    :data-test-id="`approval-role-${row.role}-yours`"
                  >
                    {{ row.yours }}
                  </span>
                </span>
              </template>
            </CEntityLabel>
          </div>

          <div
            v-if="canDecide"
            class="flex flex-col gap-2 pt-3 border-t border-surface"
            data-test-id="approval-decide"
          >
            <template v-if="!deciding">
              <span class="text-caption">
                {{ $t(`${INBOX}.decide.lead`) }}
              </span>
              <div class="flex flex-wrap gap-2">
                <Button
                  :label="$t(`${INBOX}.decide.sign`, { roles: myRoles })"
                  icon="pi pi-check"
                  size="small"
                  :loading="busy && !deciding"
                  data-test-id="approval-sign"
                  @click="startDecide('sign')"
                />
                <Button
                  :label="$t(`${INBOX}.decide.back`)"
                  icon="pi pi-reply"
                  size="small"
                  severity="danger"
                  variant="outlined"
                  data-test-id="approval-back"
                  @click="startDecide('back')"
                />
              </div>
            </template>
            <template v-else>
              <MarkdownTextarea
                v-model="note"
                rows="3"
                auto-resize
                :placeholder="$t(`${INBOX}.decide.note.${deciding}`)"
                data-test-id="approval-note"
              />
              <div class="flex flex-wrap gap-2">
                <Button
                  :label="$t(`${INBOX}.decide.confirm.${deciding}`)"
                  :icon="deciding === 'back' ? 'pi pi-reply' : 'pi pi-check'"
                  size="small"
                  :severity="deciding === 'back' ? 'danger' : undefined"
                  :disabled="noteRequired && !note.trim()"
                  :loading="busy"
                  data-test-id="approval-confirm"
                  @click="submit(deciding)"
                />
                <Button
                  :label="$t(`${INBOX}.decide.cancel`)"
                  size="small"
                  severity="secondary"
                  variant="outlined"
                  :disabled="busy"
                  data-test-id="approval-cancel"
                  @click="deciding = ''"
                />
              </div>
            </template>
          </div>
        </section>
      </div>
    </PanelBody>
  </div>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { components, hue } from '@planetcrust/human-vue'
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalLines } from '../../composables/useApprovalLines'
import { useChangeTypes } from '../../composables/useChangeTypes'
import { useGates } from '../../composables/useGates'
import { useRoleText } from '../../composables/useRoleText'
import { changeTypeOf, decisionClock } from '../../config/approvals'
import { gateRoute as gateRouteOf, stageOfGate } from '../../config/gates'
import { roleLook } from '../../config/projectRoles'
import { SLA_TEXT } from '../../config/sla'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import { useMinuteNow } from '../requests/useSla'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PartHeading from '../shared/PartHeading.vue'
import StatusPill from '../StatusPill.vue'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

// One gate request open in Manage › Approvals, as a ticket: its facts and
// where it stands on the steps, the request itself, and every named role
// with its decision. Someone who may answer it signs or sends it back at the
// foot of the approvers, once for every role they hold.
const props = defineProps({
  project: { type: Object, required: true },
  item: { type: Object, required: true },
})

const emit = defineEmits(['close', 'changed'])

const BASE = 'project.console.gates'
const INBOX = 'project.console.approvals'

const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
// A field's label and a read-only value, as a form's own fields draw them.
const LABEL = 'text-sm font-semibold uppercase tracking-wide text-muted-color'
const VALUE = 'text-base text-color whitespace-normal break-words'
const QUOTE = {
  back: 'border-red-300 dark:border-red-700',
  signed: 'border-green-300 dark:border-green-700',
}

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
const STEP_HUE = { signed: 'green', 'sent-back': 'red', lapsed: 'red', closed: 'gray' }
const EMERGENCY = `${hue('red').bg} ${hue('red').border} ${hue('red').text}`

const { CEntityLabel, CTypeChip } = components
const { t, locale } = useI18n()
const { roleName } = useRoleText()
const store = useConsoleStore()

// The version the request was raised on, which is what its actions act on.
const version = computed(() => ({ projectID: props.item.versionID }))
const isDraft = computed(() => props.item.versionStatus === 'draft')

const { view, busy, dialog, userName, gateTitle, holders, actionsFor, confirmAction } = useGates(
  () => version.value,
  () => isDraft.value,
)

// Opened from the Service Desk, the version may be one whose roles nothing
// has read yet.
onMounted(() => {
  if (!isDraft.value) return
  store.loadGates(version.value).catch(() => {})
  if (!store.rolesFor(version.value).length) store.loadRoles(version.value).catch(() => {})
})

const stage = computed(() => stageByKey(stageOfGate(props.item.gate)))

const gate = computed(() => view.value?.gates.find(g => g.key === props.item.gate) || null)

const gateLine = computed(() => t(`${BASE}.line.title`, { gate: gateTitle(props.item.gate) }))

// The note's first line, else the gate; under it the kind, then the gate
// when a note took the title.
const title = computed(() => markdownLine(props.item.note) || gateLine.value)
const subtitle = computed(() =>
  [t(`${INBOX}.kind`), markdownLine(props.item.note) ? gateLine.value : '']
    .filter(Boolean)
    .join(' · '),
)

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

const stateLabel = computed(() => t(`${INBOX}.states.${props.item.state}`))

const when = iso => formatDate(iso, locale.value)

const mine = id => String(id) === String(store.currentUserID)

const facts = computed(() => [
  { key: 'gate', label: t(`${INBOX}.columns.gate`), value: gateTitle(props.item.gate) },
  { key: 'version', label: t(`${INBOX}.columns.version`), value: versionLabel.value },
  {
    key: 'by',
    label: t(`${INBOX}.columns.by`),
    value: mine(props.item.requestedBy)
      ? t(`${INBOX}.youNamed`, { name: userName(props.item.requestedBy) })
      : userName(props.item.requestedBy),
  },
  { key: 'at', label: t(`${INBOX}.columns.at`), value: when(props.item.requestedAt) },
  {
    key: 'changeType',
    label: t(`${INBOX}.columns.changeType`),
    value: t(`${BASE}.changeType.${changeTypeOf(props.item)}.name`),
  },
  ...(clock.value
    ? [
        {
          key: 'target',
          label: t(`${INBOX}.columns.target`),
          value: targetText(clock.value.target),
          clock: { state: clock.value.state, text: clockText(clock.value) },
        },
      ]
    : []),
])

const emergency = computed(() => changeTypeOf(props.item) === 'emergency')

// Where the decision stands against the target it was raised with.
const minuteNow = useMinuteNow()
const { targetOf, targetText, clockText } = useChangeTypes()
const clock = computed(() => decisionClock(props.item, minuteNow.value, store.deskWarn))

const emergencyNote = computed(() =>
  t(`${INBOX}.emergencyNote`, {
    target: clock.value ? targetText(clock.value.target) : targetOf('emergency'),
    normal: targetOf('normal'),
  }),
)

// Raised, then awaiting sign-off, then how it ended.
const steps = computed(() => [
  { key: 'raised', label: t(`${INBOX}.steps.raised`) },
  { key: 'open', label: t(`${INBOX}.steps.open`) },
  {
    key: 'decided',
    label: props.item.state === 'open' ? t(`${INBOX}.steps.decided`) : stateLabel.value,
  },
])
const stepAt = computed(() => (props.item.state === 'open' ? 1 : 2))

const { linesOf } = useApprovalLines(holders)

// Each role's line with what was said with its decision, and, for the person
// who sent the request, who must decide it in their place.
const roleRows = computed(() =>
  linesOf(props.item).map(line => {
    const quote =
      line.state === 'signed'
        ? line.signature.note
        : line.state === 'sentBack'
          ? props.item.sentBackNote
          : ''
    const own =
      props.item.state === 'open' &&
      mine(props.item.requestedBy) &&
      [...holders(line.role), ...holders('organisation-owner')].some(mine) &&
      ['awaiting', 'nobody'].includes(line.state)
    const others = line.ids.map(userName)
    return {
      ...line,
      quote,
      yours: own
        ? others.length
          ? t(`${INBOX}.role.yours`, { names: others.join(t(`${INBOX}.or`)) })
          : t(`${INBOX}.role.yoursAlone`)
        : '',
    }
  }),
)

const canDecide = computed(() =>
  props.item.state === 'open' && gate.value
    ? actionsFor(gate.value).some(a => a.key === 'sign')
    : false,
)

// The roles a signature from this person counts for.
const myRoles = computed(() =>
  new Intl.ListFormat(locale.value, { type: 'conjunction' }).format(
    roleRows.value
      .filter(r => r.state === 'awaiting' && r.ids.includes(String(store.currentUserID)))
      .map(r => roleName(r.role)),
  ),
)

const deciding = ref('')
const note = ref('')
const evidence = computed(() => view.value?.settings?.evidence || 'required')
const noteRequired = computed(() => deciding.value === 'back' || evidence.value === 'required')

// Signing takes no note when the gate asks for no evidence; anything else
// asks for one here first.
const startDecide = action => {
  note.value = ''
  if (action === 'sign' && evidence.value === 'none') return submit('sign')
  deciding.value = action
}

// The decision goes through the gates' own action, which closes its dialog
// once it has gone through.
const submit = async action => {
  Object.assign(dialog, { open: true, action, gate: gate.value })
  await confirmAction(note.value.trim())
  if (dialog.open) return (dialog.open = false)
  deciding.value = ''
  emit('changed')
}

// Where the request's gate is signed: its stage's Sign-off, or its section.
const gateRoute = computed(() => gateRouteOf(props.item.versionID, props.item.gate))
</script>
