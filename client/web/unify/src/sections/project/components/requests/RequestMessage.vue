<template>
  <li
    ref="root"
    class="flex flex-col gap-1 rounded-lg p-2 -mx-2"
    :class="{ 'bg-highlight': picked }"
    :data-test-id="`request-message-${message.id}`"
  >
    <p
      v-if="picked"
      class="text-xs font-semibold text-primary"
      :data-test-id="`request-message-picked-${message.id}`"
    >
      {{ $t(`${D}.${mentionsMe ? 'mentionedHere' : 'linkedHere'}`) }}
    </p>
    <div class="flex items-center gap-2 min-w-0">
      <CUserAvatar :userID="message.createdBy" :name="author" tooltip="" size="sm" />
      <div class="flex flex-col flex-1 min-w-0">
        <span class="text-sm font-semibold whitespace-normal break-words">{{ author }}</span>
        <span class="text-xs text-muted-color" :title="exactTime">
          {{ when }}
          <span v-if="message.updatedAt" :data-test-id="`request-message-edited-${message.id}`">
            · {{ $t(`${D}.edited`) }}
          </span>
        </span>
      </div>
      <Button
        v-if="mayEdit && !editing"
        icon="pi pi-pencil"
        text
        rounded
        size="small"
        severity="secondary"
        :aria-label="$t(`${D}.edit`)"
        v-tooltip.top="$t(`${D}.edit`)"
        :data-test-id="`request-message-edit-${message.id}`"
        @click="startEdit"
      />
    </div>

    <div v-if="editing" class="flex flex-col gap-2">
      <CRichTextInput
        v-model="text"
        hide-toolbar
        submit-on-enter
        min-body-height="3rem"
        max-body-height="12rem"
        body-class="overflow-auto"
        :mention-source="mentionSource"
        :data-test-id="`request-message-input-${message.id}`"
        @submit="save"
      />
      <div class="flex justify-end gap-2">
        <Button
          :label="$t(`${D}.cancel`)"
          severity="secondary"
          outlined
          size="small"
          @click="editing = false"
        />
        <Button
          :label="$t(`${D}.save`)"
          size="small"
          :loading="busy"
          :disabled="!changed"
          :data-test-id="`request-message-save-${message.id}`"
          @click="save"
        />
      </div>
    </div>
    <div
      v-else
      class="rt-content text-body whitespace-normal break-words"
      :data-test-id="`request-message-body-${message.id}`"
      v-html="body"
    />
    <div
      v-if="tools.length && !editing"
      class="flex flex-wrap gap-1 -ml-2"
      :aria-label="$t(`${D}.tools`)"
      :data-test-id="`request-message-tools-${message.id}`"
    >
      <Button
        v-for="tool in tools"
        :key="tool.key"
        :label="tool.label"
        :icon="tool.icon"
        text
        size="small"
        severity="secondary"
        :data-test-id="`request-message-${tool.key}-${message.id}`"
        @click="tool.command"
      />
    </div>
  </li>
</template>

<script setup>
import { sanitizeHtml } from '@planetcrust/human-js'
import { components, useDecoratedMentions } from '@planetcrust/human-vue'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { mentions, messageText } from '../../config/discussion'
import { formatDate, relativeTime } from '../../utils/time'

// One message of a request's team discussion: its author, when it was
// written and whether it was edited, its rich text, and what may be done
// with it — its author edits it; the tools turn it into a backlog item or
// the resolution note.
const props = defineProps({
  message: { type: Object, required: true },
  author: { type: String, required: true },
  me: { type: String, default: '' },
  // Whether the request takes posts and edits.
  live: { type: Boolean, default: false },
  // Picked out by the link that opened the request.
  picked: { type: Boolean, default: false },
  mayMakeBacklog: { type: Boolean, default: false },
  mayResolve: { type: Boolean, default: false },
  mentionSource: { type: Function, default: undefined },
  // (body) => Promise; saves an edit.
  onSave: { type: Function, required: true },
})

const emit = defineEmits(['make-backlog', 'use-as-resolution'])

const { CRichTextInput, CUserAvatar } = components
const D = 'project.console.requests.discussion'
const { t, locale } = useI18n()

const body = useDecoratedMentions(() => sanitizeHtml(props.message.body || ''))
const when = computed(() => relativeTime(props.message.createdAt, locale.value))
const exactTime = computed(() => formatDate(props.message.createdAt, locale.value))
const mentionsMe = computed(() => mentions(props.message.body, props.me))
const mayEdit = computed(() => props.live && !!props.me && props.message.createdBy === props.me)

const tools = computed(() =>
  [
    props.mayMakeBacklog && {
      key: 'make-backlog',
      label: t(`${D}.makeBacklog`),
      icon: 'pi pi-list',
      command: () => emit('make-backlog', messageText(props.message.body)),
    },
    props.mayResolve && {
      key: 'use-as-resolution',
      label: t(`${D}.useAsResolution`),
      icon: 'pi pi-check-circle',
      command: () => emit('use-as-resolution', messageText(props.message.body)),
    },
  ].filter(Boolean),
)

const editing = ref(false)
const text = ref('')
const busy = ref(false)
const changed = computed(() => !!messageText(text.value) && text.value !== props.message.body)

const startEdit = () => {
  text.value = props.message.body
  editing.value = true
}

const save = async () => {
  if (!changed.value || busy.value) return
  busy.value = true
  try {
    await props.onSave(text.value)
    editing.value = false
  } catch {
    // The parent says what went wrong; the edit stays open.
  } finally {
    busy.value = false
  }
}

const root = ref(null)
const reveal = () =>
  props.picked && nextTick(() => root.value?.scrollIntoView?.({ block: 'center' }))
onMounted(reveal)
watch(() => props.picked, reveal)
</script>
