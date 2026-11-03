<template>
  <li ref="root" class="flex items-start gap-2.5" :data-test-id="`request-message-${message.id}`">
    <CUserAvatar
      :userID="message.createdBy"
      :name="author"
      tooltip=""
      size="sm"
      class="shrink-0 mt-0.5"
    />
    <div
      class="group relative flex flex-col flex-1 min-w-0 gap-1.5 rounded-xl border px-3 py-2.5 transition-colors"
      :class="picked ? PICKED : 'bg-surface border-surface'"
      :data-test-id="`request-message-bubble-${message.id}`"
    >
      <Button
        v-if="tools.length && !editing"
        icon="pi pi-ellipsis-v"
        text
        rounded
        size="small"
        severity="secondary"
        class="!absolute top-1 right-1 opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
        :class="{ '!opacity-100': menuOpen }"
        :aria-label="$t(`${D}.tools`)"
        :data-test-id="`request-message-tools-${message.id}`"
        @click="openMenu"
      />
      <Menu
        v-if="tools.length"
        ref="menu"
        :model="tools"
        popup
        :data-test-id="`request-message-menu-${message.id}`"
        @show="menuOpen = true"
        @hide="menuOpen = false"
      />
      <div class="flex flex-wrap items-baseline gap-x-2 gap-y-1 min-w-0 pr-7">
        <span class="text-item-title whitespace-normal break-words">
          {{ author }}
        </span>
        <CPill
          v-if="picked"
          tone="attention"
          :data-test-id="`request-message-picked-${message.id}`"
        >
          {{ $t(`${D}.${mentionsMe ? 'mentionedHere' : 'linkedHere'}`) }}
        </CPill>
        <span class="text-xs text-muted-color" :title="exactTime">{{ when }}</span>
        <span
          v-if="message.updatedAt"
          v-tooltip.top="$t(`${D}.previousKept`)"
          class="text-xs text-muted-color"
          :data-test-id="`request-message-edited-${message.id}`"
        >
          · {{ $t(`${D}.edited`) }}
        </span>
      </div>

      <div v-if="editing" class="flex flex-col gap-2">
        <CRichTextInput
          v-model="text"
          hide-toolbar
          submit-on-enter
          min-body-height="4.5rem"
          max-body-height="12rem"
          body-class="overflow-auto"
          :mention-source="mentionSource"
          :data-test-id="`request-message-input-${message.id}`"
          @submit="save"
        />
        <div class="flex flex-wrap items-center gap-2">
          <Button
            :label="$t(`${D}.save`)"
            size="small"
            :loading="busy"
            :disabled="!changed"
            :data-test-id="`request-message-save-${message.id}`"
            @click="save"
          />
          <Button
            :label="$t(`${D}.cancel`)"
            severity="secondary"
            outlined
            size="small"
            @click="editing = false"
          />
          <span class="text-caption">{{ $t(`${D}.previousKept`) }}</span>
        </div>
      </div>
      <div
        v-else
        class="rt-content text-body whitespace-normal break-words"
        :data-test-id="`request-message-body-${message.id}`"
        v-html="body"
      />
    </div>
  </li>
</template>

<script setup>
import { sanitizeHtml } from '@planetcrust/human-js'
import { components, hue, useDecoratedMentions } from '@planetcrust/human-vue'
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

const { CPill, CRichTextInput, CUserAvatar } = components
const D = 'project.console.requests.discussion'
const PICKED = `${hue('amber').bg} ${hue('amber').border} ring-2 ${hue('amber').ring}`
const { t, locale } = useI18n()

const body = useDecoratedMentions(() => sanitizeHtml(props.message.body || ''))
const when = computed(() => relativeTime(props.message.createdAt, locale.value))
const exactTime = computed(() => formatDate(props.message.createdAt, locale.value))
const mentionsMe = computed(() => mentions(props.message.body, props.me))
const mayEdit = computed(() => props.live && !!props.me && props.message.createdBy === props.me)

const menu = ref(null)
const menuOpen = ref(false)
const openMenu = event => menu.value?.show(event, event.currentTarget)

const tools = computed(() =>
  [
    mayEdit.value && {
      key: 'edit',
      label: t(`${D}.edit`),
      icon: 'pi pi-pencil',
      command: startEdit,
    },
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
// Centres the message in the list that scrolls it, leaving the page where it is.
const reveal = () =>
  props.picked &&
  nextTick(() => {
    const el = root.value
    const list = el?.closest?.('[data-test-id="request-messages"]')
    if (!el || !list) return
    const at = el.getBoundingClientRect()
    const box = list.getBoundingClientRect()
    list.scrollTop += at.top - box.top - (box.height - at.height) / 2
  })
onMounted(reveal)
watch(() => props.picked, reveal)
</script>
