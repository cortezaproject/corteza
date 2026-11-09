<template>
  <div class="flex flex-col gap-3" data-test-id="home-now-actions">
    <!-- A request: a note to the people who work it, drafted by Human on ask -->
    <template v-if="item.kind === 'request'">
      <Textarea
        v-model="text"
        auto-resize
        rows="2"
        :placeholder="$t('home.today.act.notePlaceholder', { ref: request.ref })"
        :aria-label="$t('home.today.act.notePlaceholder', { ref: request.ref })"
        :disabled="busy !== ''"
        data-test-id="home-now-note"
      />
      <span class="text-caption">{{ $t('home.today.act.noteHint') }}</span>
    </template>

    <!-- An approval: what was checked, then the signature -->
    <template v-else-if="item.kind === 'approval'">
      <Textarea
        v-model="text"
        auto-resize
        rows="2"
        :placeholder="
          evidence === 'required'
            ? $t('home.today.act.signNote')
            : $t('home.today.act.signNoteOptional')
        "
        :aria-label="$t('home.today.act.signNote')"
        :disabled="busy !== ''"
        data-test-id="home-now-sign-note"
      />
    </template>

    <div class="flex flex-wrap items-center gap-2">
      <template v-if="item.kind === 'request'">
        <Button
          size="small"
          :label="$t('home.today.act.post')"
          icon="pi pi-send"
          :disabled="!text.trim() || busy !== ''"
          :loading="busy === 'post'"
          data-test-id="home-now-post"
          @click="post"
        />
        <Button
          size="small"
          v-if="agentID"
          :label="busy === 'draft' ? $t('home.today.act.drafting') : $t('home.today.act.draft')"
          icon="pi pi-sparkles"
          severity="secondary"
          variant="outlined"
          :disabled="busy !== ''"
          :loading="busy === 'draft'"
          data-test-id="home-now-draft"
          @click="draft"
        />
        <Button
          size="small"
          v-if="request.status === 'new'"
          :label="$t('home.today.act.start')"
          icon="pi pi-play"
          severity="secondary"
          variant="outlined"
          :disabled="busy !== ''"
          :loading="busy === 'start'"
          data-test-id="home-now-start"
          @click="start"
        />
      </template>

      <Button
        size="small"
        v-else-if="item.kind === 'approval'"
        :label="$t('home.today.act.sign')"
        icon="pi pi-check"
        :disabled="(evidence === 'required' && !text.trim()) || busy !== ''"
        :loading="busy === 'sign'"
        data-test-id="home-now-sign"
        @click="sign"
      />

      <template v-else>
        <Button
          size="small"
          :label="$t('home.today.act.done')"
          icon="pi pi-check"
          :disabled="busy !== ''"
          :loading="busy === 'dismiss'"
          data-test-id="home-now-done"
          @click="dismiss"
        />
        <Button
          size="small"
          :label="$t('home.today.act.snoozeHour')"
          icon="pi pi-clock"
          severity="secondary"
          variant="outlined"
          :disabled="busy !== ''"
          data-test-id="home-now-snooze-hour"
          @click="snooze(inAnHour())"
        />
        <Button
          size="small"
          :label="$t('home.today.act.snoozeTomorrow')"
          severity="secondary"
          variant="outlined"
          :disabled="busy !== ''"
          data-test-id="home-now-snooze-tomorrow"
          @click="snooze(tomorrowMorning())"
        />
      </template>

      <div class="ml-auto flex flex-wrap items-center gap-2">
        <Button
          size="small"
          :label="$t('home.today.act.notNow')"
          severity="secondary"
          variant="text"
          :disabled="busy !== ''"
          data-test-id="home-now-later"
          @click="$emit('later', item)"
        />
        <Button
          size="small"
          v-if="openTo"
          :label="openLabel"
          severity="secondary"
          variant="outlined"
          icon="pi pi-arrow-up-right"
          icon-pos="right"
          data-test-id="home-now-open"
          @click="$emit('go', item)"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { useAgentChatStore } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestFromApi, requestPayload } from '../../project/config/requests'
import { itemRoute } from '../yourWork'

// What the person can do about the Now item without leaving Home: a note to
// a request's team (Human drafts one on ask) and starting a new request; a
// signature on a gate request; a reminder done or snoozed; and putting any of
// them off. `done` asks Home to read Today again.
const props = defineProps({
  item: { type: Object, required: true },
  messages: { type: Array, default: () => [] },
})

const emit = defineEmits(['go', 'later', 'done'])

const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { t } = useI18n()
const agents = useAgentChatStore()

const A = 'home.today.act'
const request = computed(() => props.item.row?.request || {})
const approval = computed(() => props.item.approval || {})
const reminder = computed(() => props.item.reminder || {})

const text = ref('')
const busy = ref('')
watch(
  () => props.item.key,
  () => {
    text.value = ''
    busy.value = ''
  },
)

const openTo = computed(() => itemRoute(props.item))
const openLabel = computed(() =>
  t(
    {
      request: 'home.today.openRequest',
      approval: 'home.today.openApproval',
      reminder: 'home.today.openReminder',
    }[props.item.kind],
  ),
)

async function act(name, call, success, failure) {
  busy.value = name
  try {
    await call()
    $toast?.toastSuccess?.(t(`${A}.${success}`))
    text.value = ''
    emit('done', props.item)
  } catch (err) {
    $toast?.toastErrorHandler?.(t(`${A}.${failure}`))(err)
  } finally {
    busy.value = ''
  }
}

// ── A request ────────────────────────────────────────────────
const ids = () => ({
  projectID: String(request.value.projectID),
  requestID: String(request.value.requestID),
})

const post = () =>
  act(
    'post',
    () => $SystemAPI.projectRequestPostMessage({ ...ids(), body: text.value.trim() }),
    'posted',
    'postFailed',
  )

// Leaving New is the request's first response; a save of the request as
// listed, refused when it changed since.
const start = () =>
  act(
    'start',
    () => {
      const r = requestFromApi(request.value)
      return $SystemAPI.projectRequestUpdate({
        ...ids(),
        ...requestPayload({ ...r, status: 'in_progress' }),
        updatedAt: r.updatedAt || r.createdAt,
      })
    },
    'started',
    'startFailed',
  )

// The assistant the drawer would open.
const agentID = computed(() => agents.activeAgentID || agents.availableAgents[0]?.agentID || '')

// Human writes a first draft of the note from the request and its latest
// messages; the person edits it before posting.
async function draft() {
  busy.value = 'draft'
  try {
    const r = request.value
    const latest = [...props.messages]
      .sort((a, b) => new Date(a.createdAt) - new Date(b.createdAt))
      .slice(-5)
      .map(m => `- ${markdownLine(m.body || '')}`)
      .join('\n')
    const res = await $SystemAPI.agentExec({
      agentID: String(agentID.value),
      input: t(`${A}.draftPrompt`, {
        ref: r.ref,
        title: r.title,
        status: t(`project.console.requests.statuses.${r.status}`),
        description: markdownLine(r.description || '') || '—',
        latest: latest || '—',
      }),
    })
    const out = String(res?.output || '').trim()
    if (!out) throw new Error(t(`${A}.draftEmpty`))
    text.value = out
  } catch (err) {
    $toast?.toastErrorHandler?.(t(`${A}.draftFailed`))(err)
  } finally {
    busy.value = ''
  }
}

// ── An approval ──────────────────────────────────────────────
// Whether the gate asks for a note with a signature: required unless its
// settings say otherwise.
const evidence = ref('required')
watch(
  () => props.item.kind === 'approval' && String(approval.value.versionID),
  async versionID => {
    evidence.value = 'required'
    if (!versionID) return
    try {
      const view = await $SystemAPI.projectGates({ projectID: versionID })
      evidence.value = view?.settings?.evidence || 'required'
    } catch {
      // asks for a note, as a required gate would
    }
  },
  { immediate: true },
)

const sign = () =>
  act(
    'sign',
    () =>
      $SystemAPI.projectSignGateRequest({
        projectID: String(approval.value.versionID),
        requestID: String(approval.value.id),
        note: text.value.trim(),
      }),
    'signed',
    'signFailed',
  )

// ── A reminder ───────────────────────────────────────────────
const dismiss = () =>
  act(
    'dismiss',
    () => $SystemAPI.reminderDismiss({ reminderID: String(reminder.value.reminderID) }),
    'dismissed',
    'failed',
  )

const inAnHour = () => new Date(Date.now() + 36e5)
const tomorrowMorning = () => {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  d.setHours(9, 0, 0, 0)
  return d
}

const snooze = when =>
  act(
    'snooze',
    () =>
      $SystemAPI.reminderSnooze({
        reminderID: String(reminder.value.reminderID),
        remindAt: when.toISOString(),
      }),
    'snoozed',
    'failed',
  )
</script>
