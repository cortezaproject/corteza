<template>
  <section :class="card" data-test-id="request-discussion">
    <div class="flex flex-wrap items-center gap-2">
      <PartHeading class="flex-1" :title="$t(`${D}.title`)" :count="messages.length || null" />
      <CPill
        tone="neutral"
        icon="pi pi-lock"
        v-tooltip.top="$t(`${D}.staffOnlyHint`)"
        data-test-id="request-discussion-staff-only"
      >
        {{ $t(`${D}.staffOnly`) }}
      </CPill>
    </div>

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
    <ul v-else class="flex flex-col gap-2" data-test-id="request-messages">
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
      <Button
        :label="$t(`${D}.post`)"
        icon="pi pi-send"
        size="small"
        class="self-end"
        :loading="posting"
        :disabled="!messageText(draft)"
        data-test-id="request-discussion-post"
        @click="post"
      />
    </div>
  </section>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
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
  card: { type: String, default: '' },
})

const emit = defineEmits(['use-as-resolution', 'backlog-made'])

const { CPill, CRichTextInput } = components
const D = 'project.console.requests.discussion'
const BACKLOG = 'issue_backlog'

const { t } = useI18n()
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

const mentionSource = async query =>
  mentionMatches(
    eligible.value.filter(id => id !== me.value).map(id => ({ id, label: nameOf(id) })),
    query,
  )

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
