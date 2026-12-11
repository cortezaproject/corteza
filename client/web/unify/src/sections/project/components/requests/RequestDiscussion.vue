<template>
  <section :class="card" data-test-id="request-discussion">
    <div class="flex flex-wrap items-center gap-2">
      <PartHeading class="flex-1" :title="$t(`${D}.title`)" :count="messages.length || null" />
      <CPill tone="neutral" icon="pi pi-lock" data-test-id="request-discussion-staff-only">
        {{ $t(`${D}.staffOnly`) }}
      </CPill>
    </div>
    <p class="text-description" data-test-id="request-discussion-lead">{{ lead }}</p>

    <p
      v-if="privacy"
      class="flex items-start gap-2 rounded-lg border px-3 py-2 text-sm"
      :class="[TEAL.bg, TEAL.border, TEAL.text]"
      data-test-id="request-discussion-privacy"
    >
      <i class="pi pi-shield mt-0.5" aria-hidden="true" />
      <span>{{ $t(`${D}.privacyNote`) }}</span>
    </p>

    <p v-if="failed" class="text-sm text-muted-color" data-test-id="request-discussion-failed">
      {{ $t(`${D}.failed`) }}
    </p>
    <p
      v-else-if="loaded && !messages.length"
      class="text-sm text-muted-color"
      data-test-id="request-discussion-empty"
    >
      {{ $t(`${D}.empty`) }}
    </p>
    <ul
      v-else
      ref="list"
      class="flex flex-col gap-2.5 max-h-[360px] overflow-y-auto p-1 [scrollbar-gutter:stable]"
      data-test-id="request-messages"
    >
      <RequestMessage
        v-for="m in messages"
        :key="m.id"
        :message="m"
        :author="nameOf(m.createdBy)"
        :me="me"
        :live="live"
        :picked="m.id === picked"
        :may-make-backlog="mayMakeBacklog"
        :may-resolve="mayResolve"
        :mention-source="mentionSource"
        :on-save="body => edit(m, body)"
        @make-backlog="makeBacklog"
        @use-as-resolution="$emit('use-as-resolution', $event)"
      />
    </ul>

    <div v-if="live" class="flex flex-col gap-2">
      <CRichTextInput
        :key="composerKey"
        v-model="draft"
        hide-toolbar
        submit-on-enter
        min-body-height="4.5rem"
        max-body-height="12rem"
        body-class="overflow-auto"
        :placeholder="$t(`${D}.placeholder`)"
        :mention-source="mentionSource"
        data-test-id="request-discussion-input"
        @submit="post"
      />
      <div class="flex flex-wrap items-center gap-2.5">
        <Button
          :label="$t(`${D}.post`)"
          icon="pi pi-send"
          size="small"
          :loading="posting"
          :disabled="!messageText(draft)"
          data-test-id="request-discussion-post"
          @click="post"
        />
        <CKeysText class="text-caption" :text="$t(`${D}.postHint`)" />
      </div>
    </div>
  </section>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { mentionMatches, messageText, backlogTitle } from '../../config/discussion'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useConsoleStore } from '../../stores/console'
import PartHeading from '../shared/PartHeading.vue'
import RequestMessage from './RequestMessage.vue'

// A request's team discussion: messages between the people who work it,
// never shown to its requester. Whoever reads the request posts and @mentions
// others who read it; the mentioned are notified. A message can become one
// of the request's backlog items, or its resolution note while it is in
// progress.
const props = defineProps({
  project: { type: Object, required: true },
  request: { type: Object, required: true },
  members: { type: Array, default: () => [] },
  // Whether the viewer may change the request, and so fill its resolution.
  editable: { type: Boolean, default: false },
  // A privacy request's, or a backlog item's under one: says to share only
  // the personal data the discussion needs.
  privacy: { type: Boolean, default: false },
  card: { type: String, default: '' },
})

// `stored` when a message was posted or edited, which saves on its own.
const emit = defineEmits(['use-as-resolution', 'backlog-made', 'stored'])

const { CKeysText, CPill, CRichTextInput } = components
const D = 'project.console.requests.discussion'
const BACKLOG = 'issue_backlog'
const TEAL = hue('teal')

const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const route = useRoute()
const store = useConsoleStore()
const me = computed(() => String(store.currentUserID || ''))

const messages = ref([])
const eligible = ref([])
// Names the server gives, which a viewer who may not look users up reads
// in place of a masked user.
const names = ref({})
const loaded = ref(false)
const failed = ref(false)

const ids = () => ({ projectID: String(props.project.projectID), requestID: props.request.id })

const fromApi = m => ({
  id: String(m.messageID),
  body: m.body || '',
  createdBy: String(m.createdBy || ''),
  createdAt: m.createdAt,
  updatedAt: m.updatedAt || null,
})

const load = async () => {
  failed.value = false
  try {
    const [list, people] = await Promise.all([
      $SystemAPI.projectRequestMessages(ids()),
      $SystemAPI.projectRequestPeople(ids()).catch(() => null),
    ])
    messages.value = (Array.isArray(list) ? list : []).map(fromApi)
    eligible.value = (people?.eligible || []).map(String)
    names.value = people?.names || {}
    store.ensureUsers([...eligible.value, ...messages.value.map(m => m.createdBy)])
    toNewest()
  } catch {
    failed.value = true
  } finally {
    loaded.value = true
  }
}
watch(
  () => props.request.id,
  id => {
    messages.value = []
    loaded.value = false
    if (id) load()
  },
  { immediate: true },
)

const nameOf = id =>
  names.value[id] ||
  store.userById(id)?.name ||
  props.members.find(m => m.id === id)?.name ||
  t(`${D}.someone`)

const live = computed(() => !!props.request.id && !props.request.archived)
const picked = computed(() => String(route.query.message || ''))

// The first role a member holds on the chain, by its label.
const roleOf = id => {
  const role = props.members.find(m => m.id === id)?.roles?.[0]
  if (!role) return ''
  const key = `project.roles.${role}.label`
  return te(key) ? t(key) : role
}

const mentionSource = async query =>
  mentionMatches(
    eligible.value
      .filter(id => id !== me.value)
      .map(id => ({ id, label: nameOf(id), hint: roleOf(id) })),
    query,
  )

// Who sees the discussion: everyone who can read the request.
const lead = computed(() =>
  t(`${D}.lead`, {
    names: eligible.value
      .map(nameOf)
      .sort((a, b) => a.localeCompare(b))
      .join(', '),
  }),
)

// The newest message in view, unless a link picked one out.
const list = ref(null)
const toNewest = () =>
  nextTick(() => {
    if (list.value && !picked.value) list.value.scrollTop = list.value.scrollHeight
  })

// --- posting and editing ----------------------------------------------------------

const draft = ref('')
const composerKey = ref(0)
const posting = ref(false)

const post = async () => {
  if (!messageText(draft.value) || posting.value) return
  posting.value = true
  try {
    const m = await $SystemAPI.projectRequestPostMessage({ ...ids(), body: draft.value })
    messages.value = [...messages.value, fromApi(m)]
    emit('stored')
    toNewest()
    draft.value = ''
    composerKey.value++
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.postFailed`))(err)
  } finally {
    posting.value = false
  }
}

const edit = async (m, body) => {
  try {
    const saved = fromApi(
      await $SystemAPI.projectRequestEditMessage({ ...ids(), messageID: m.id, body }),
    )
    messages.value = messages.value.map(x => (x.id === saved.id ? saved : x))
    emit('stored')
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.saveFailed`))(err)
    throw err
  }
}

// --- tools --------------------------------------------------------------------------

const mayRaiseBacklog = useAreaCapability(() => props.project, 'manage.backlog', 'edit')
const mayMakeBacklog = computed(
  () => live.value && props.request.type !== BACKLOG && mayRaiseBacklog.value,
)
const mayResolve = computed(
  () => live.value && props.editable && props.request.status === 'in_progress',
)

const makeBacklog = async text => {
  try {
    const item = await $SystemAPI.projectRequestCreate({
      projectID: String(props.project.projectID),
      type: BACKLOG,
      parentID: props.request.id,
      title: backlogTitle(text),
      description: text,
    })
    $toast?.toastSuccess?.(t(`${D}.backlogMade`, { ref: item.ref || '' }))
    emit('backlog-made', item)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.backlogFailed`))(err)
  }
}
</script>
