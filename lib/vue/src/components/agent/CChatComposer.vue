<template>
  <div class="px-3 pb-3 pt-1 shrink-0">
    <!-- The files picked for the message, each with its progress, what is
         happening to it, and ✕ -->
    <ul
      v-if="attachable && files.length"
      class="mb-1.5 flex list-none flex-wrap gap-1.5 p-0"
      data-testid="chat-composer-files"
    >
      <li
        v-for="f in files"
        :key="f.key"
        class="flex max-w-full items-center gap-1.5 rounded-border border bg-[var(--p-content-background)] py-1 ps-1 pe-0.5 text-xs"
        :class="f.failed ? 'border-red-400' : 'border-surface'"
        data-testid="chat-composer-file"
      >
        <img
          v-if="f.previewURL && !f.busy"
          :src="f.previewURL"
          alt=""
          class="h-8 w-8 shrink-0 rounded-border object-cover"
        />
        <span
          v-else
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-border bg-emphasis text-muted-color"
          aria-hidden="true"
        >
          <i class="pi" :class="f.busy ? 'pi-spin pi-spinner' : 'pi-file'" />
        </span>
        <span class="flex min-w-0 flex-col">
          <span class="whitespace-normal break-words [overflow-wrap:anywhere]">{{ f.name }}</span>
          <span v-if="f.failed" class="text-red-600" role="alert">{{ f.error }}</span>
          <span
            v-else-if="f.progress < 1"
            class="mt-0.5 block h-0.5 w-16 overflow-hidden rounded-full bg-emphasis"
            role="progressbar"
            :aria-valuenow="Math.round(f.progress * 100)"
            aria-valuemin="0"
            aria-valuemax="100"
          >
            <span
              class="block h-full bg-primary"
              :style="{ width: `${Math.round(f.progress * 100)}%` }"
            />
          </span>
          <span
            v-else-if="f.note"
            class="text-muted-color"
            :role="f.busy ? 'status' : undefined"
            data-testid="chat-composer-file-note"
          >
            {{ f.note }}
          </span>
        </span>
        <Button
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          rounded
          size="small"
          class="!h-6 !w-6 shrink-0"
          :aria-label="`${removeLabel} ${f.name}`"
          data-testid="chat-composer-file-remove"
          @click="emit('remove', f.key)"
        />
      </li>
    </ul>
    <!-- One rounded box, as on Home: the text without a border of its own,
         the send (or Stop) button in its bottom-right corner; `inline` puts
         the button beside the text, on its last line. -->
    <div
      class="relative flex rounded-2xl border border-surface bg-[var(--p-content-background)] shadow-sm transition-colors focus-within:border-primary"
      :class="
        inline
          ? 'flex-row items-end gap-2 py-1.5 ps-3.5 pe-1.5'
          : 'flex-col gap-1.5 px-3.5 pt-3 pb-2.5'
      "
      :data-inline="inline || undefined"
      data-testid="chat-composer-box"
    >
      <CEmojiShortcodeList
        v-if="shortcodes.open.value && !mentions.open.value"
        :id="emojiListID"
        :items="shortcodes.items.value"
        :active="shortcodes.active.value"
        :label="emojiListLabel"
        @pick="shortcodes.pick"
        @hover="i => (shortcodes.active.value = i)"
      />
      <CMentionList
        v-if="mentions.open.value"
        :id="listID"
        :items="mentions.items.value"
        :active="mentions.active.value"
        :label="mentionLabel"
        @pick="mentions.pick"
        @hover="i => (mentions.active.value = i)"
      />
      <!-- At least 35px tall, the size writing assistants (Grammarly) need;
           a negative margin keeps the padding out of the layout. -->
      <Textarea
        ref="taRef"
        v-model="text"
        :placeholder="placeholder"
        :disabled="disabled"
        :aria-autocomplete="mentionable.length || emojiShortcodes ? 'list' : undefined"
        :aria-controls="openList?.id"
        :aria-activedescendant="openList ? `${openList.id}-${openList.active}` : undefined"
        class="w-full resize-none !border-0 !bg-transparent !px-0 !py-2 !shadow-none"
        :class="[
          scrollable ? '!overflow-y-auto' : '!overflow-y-hidden',
          inline ? '-my-1 min-w-0 flex-1' : '-my-2',
        ]"
        :style="{ maxHeight: `calc(${maxRows} * 1.5rem + 1rem)` }"
        rows="1"
        autoResize
        @input="onInput"
        @keydown="onKeydown"
        @keyup="onCaret"
        @click="mentions.update"
        @blur="onBlur"
        @paste="onPaste"
      />
      <div class="flex items-center justify-end gap-0.5">
        <!-- An emoji, put in at the caret -->
        <template v-if="emojiPicker">
          <Button
            icon="pi pi-face-smile"
            severity="secondary"
            variant="text"
            rounded
            size="small"
            :class="inline ? '!h-8 !w-8' : ''"
            :disabled="disabled"
            :aria-label="emojiLabel"
            aria-haspopup="dialog"
            v-tooltip.top="{ value: emojiLabel, showDelay: 500 }"
            data-testid="chat-composer-emoji"
            @mousedown.prevent
            @click="openEmoji"
          />
          <Popover ref="emojiPop" @show="onEmojiShow">
            <div data-testid="chat-composer-emoji-picker">
              <CEmojiPicker
                ref="emojiPickerRef"
                :emojis="emojiData"
                :item-size="36"
                :viewport-width="304"
                :viewport-height="300"
                :show-quick-reactions="false"
                :labels="{ search: emojiSearchLabel }"
                @select="putEmoji"
              />
            </div>
          </Popover>
        </template>
        <!-- The device's own picker: files, and on a phone the camera and
             photos as well -->
        <template v-if="attachable">
          <input
            ref="fileInput"
            type="file"
            multiple
            class="hidden"
            tabindex="-1"
            data-testid="chat-composer-file-input"
            @change="onPicked"
          />
          <Button
            icon="pi pi-paperclip"
            severity="secondary"
            variant="text"
            rounded
            size="small"
            :class="inline ? '!h-8 !w-8' : ''"
            :disabled="disabled"
            :aria-label="attachLabel"
            v-tooltip.top="{ value: attachLabel, showDelay: 500 }"
            data-testid="chat-composer-attach"
            @click="fileInput?.click()"
          />
        </template>
        <Button
          v-if="stoppable && loading"
          icon="pi pi-stop-circle"
          severity="secondary"
          size="small"
          :aria-label="stopLabel"
          v-tooltip.top="stopLabel"
          data-testid="chat-composer-stop"
          @click="emit('stop')"
        />
        <Button
          v-else
          icon="pi pi-send"
          size="small"
          :rounded="inline"
          :severity="inline && !canSend ? 'secondary' : undefined"
          :variant="inline && !canSend ? 'text' : undefined"
          :class="inline ? '!h-8 !w-8' : ''"
          :disabled="disabled || !canSend"
          :loading="loading"
          data-testid="chat-composer-send"
          @click="submit"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef, nextTick, watch, type PropType } from 'vue'
import CMentionList from '../input/CMentionList.vue'
import CEmojiShortcodeList from '../input/CEmojiShortcodeList.vue'
import CEmojiPicker from '../CEmojiPicker.vue'
import { useMentionPicker, type Mentionable } from '../../composables/useMentionPicker'
import { useEmojiShortcodes } from '../../composables/useEmojiShortcodes'
import { type MentionPick } from '../../utils/mentions'
import { insertEmoji, loadEmojiData, type EmojiEntry } from '../../utils/emoji'
import { readDraft, writeDraft } from '../../utils/chatDrafts'

// A file picked for the message: its upload's progress (0 to 1), for a
// picture a preview from the device, and once uploaded a line on what is
// happening to it (busy while the server still works on it).
export interface ComposerFile {
  key: string
  name: string
  progress: number
  failed?: boolean
  error?: string
  previewURL?: string
  busy?: boolean
  note?: string
}

// Shared chat composer, drawn as Home's Ask box. Auto-growing textarea: grows with typed lines up to
// `maxRows`, then scrolls internally. Enter sends, Shift+Enter inserts a newline. `attachable` adds
// files: the host uploads what `attach` hands it and shows them back through `files`.
// `mentionable` opens an @ list over those people; `send` then also carries the picks still
// named in the text, for the host to turn into mentions. `emojiPicker` offers an emoji button
// that puts the pick in at the caret; `emojiShortcodes` opens a ":" list as ":word" is typed.
// `draftKey` keeps what is typed and not sent under that key in this browser: each
// conversation its own, back when its key comes back, gone once sent.
const props = defineProps({
  draftKey: {
    type: String,
    default: '',
  },
  placeholder: {
    type: String,
    default: '',
  },
  // Disables typing and sending (e.g. while executing or when send not allowed).
  disabled: {
    type: Boolean,
    default: false,
  },
  // Shows a spinner on the send button without disabling typing.
  loading: {
    type: Boolean,
    default: false,
  },
  // One line with the send button beside it, growing as lines are typed; the
  // box with the button under the text otherwise.
  inline: {
    type: Boolean,
    default: false,
  },
  // Max visible rows before the textarea scrolls internally.
  maxRows: {
    type: Number,
    default: 6,
  },
  // While loading, offers Stop in place of the send button.
  stoppable: {
    type: Boolean,
    default: false,
  },
  stopLabel: {
    type: String,
    default: 'Stop',
  },
  // Offers a paperclip left of send, and takes files pasted into the box.
  attachable: {
    type: Boolean,
    default: false,
  },
  files: {
    type: Array as PropType<ComposerFile[]>,
    default: () => [],
  },
  // The picked files have all uploaded, so the message can go.
  filesReady: {
    type: Boolean,
    default: true,
  },
  attachLabel: {
    type: String,
    default: 'Attach files',
  },
  removeLabel: {
    type: String,
    default: 'Remove',
  },
  // Who "@" offers; nobody, and no list, when empty.
  mentionable: {
    type: Array as PropType<Mentionable[]>,
    default: () => [],
  },
  mentionLabel: {
    type: String,
    default: 'Mention someone',
  },
  emojiPicker: {
    type: Boolean,
    default: false,
  },
  emojiLabel: {
    type: String,
    default: 'Add an emoji',
  },
  emojiSearchLabel: {
    type: String,
    default: 'Search',
  },
  emojiShortcodes: {
    type: Boolean,
    default: false,
  },
  emojiListLabel: {
    type: String,
    default: 'Emoji',
  },
})

const emit = defineEmits<{
  (_e: 'send', _input: string, _mentions?: MentionPick[]): void
  (_e: 'stop'): void
  // ↑ pressed in an empty box
  (_e: 'up'): void
  // files picked or pasted
  (_e: 'attach', _files: File[]): void
  (_e: 'remove', _key: string): void
}>()

const text = ref('')

const listID = `chat-mentions-${Math.random().toString(36).slice(2, 9)}`
const mentions = useMentionPicker({
  text,
  textarea: () => taRef.value?.$el as HTMLTextAreaElement | undefined,
  candidates: () => props.mentionable,
})

// The draft of the conversation on screen: kept as it is typed, put back when
// the key changes.
// The key the text in the box belongs to.
let textKey = ''
function keep() {
  if (textKey) writeDraft(textKey, { text: text.value, picks: mentions.picks.value })
}
watch(
  () => props.draftKey,
  key => {
    keep()
    const draft = readDraft(key)
    textKey = key
    text.value = draft?.text || ''
    mentions.reset(draft?.picks || [])
  },
  { immediate: true },
)
watch([text, () => mentions.picks.value], keep)

// The emoji list, loaded only by a composer that offers emoji.
const emojiData = shallowRef<EmojiEntry[]>([])
watch(
  () => props.emojiPicker || props.emojiShortcodes,
  on => {
    if (!on || emojiData.value.length) return
    loadEmojiData().then(list => {
      emojiData.value = list
    })
  },
  { immediate: true },
)

const emojiListID = `chat-emoji-${Math.random().toString(36).slice(2, 9)}`
const shortcodes = useEmojiShortcodes({
  text,
  textarea: () => taRef.value?.$el as HTMLTextAreaElement | undefined,
  emojis: emojiData,
  enabled: () => props.emojiShortcodes,
})

// The list open over the box, for its aria wiring: the @ list wins.
const openList = computed(() => {
  if (mentions.open.value) return { id: listID, active: mentions.active.value }
  if (shortcodes.open.value) return { id: emojiListID, active: shortcodes.active.value }
  return null
})

function onInput() {
  updateScrollable()
  mentions.update()
  shortcodes.update()
}

// Caret moves that do not type: the list follows the word under the caret.
function onCaret(e: KeyboardEvent) {
  if (['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) {
    mentions.update()
    shortcodes.update()
  }
}

function onBlur() {
  mentions.reset(mentions.picks.value)
  shortcodes.reset()
}

const emojiPop = ref<any>(null)
const emojiPickerRef = ref<any>(null)
// Where the emoji goes: the selection when the button was pressed.
const emojiAt = ref({ start: 0, end: 0 })

function openEmoji(e: Event) {
  const el = taRef.value?.$el as HTMLTextAreaElement | undefined
  emojiAt.value = {
    start: el?.selectionStart ?? text.value.length,
    end: el?.selectionEnd ?? text.value.length,
  }
  emojiPop.value?.toggle(e)
}

function onEmojiShow() {
  nextTick(() => emojiPickerRef.value?.reset?.())
}

// Puts the picked emoji in place of the selection and puts the caret after it.
function putEmoji(picked: { emoji?: string }) {
  if (!picked?.emoji) return
  const { start, end } = emojiAt.value
  const done = insertEmoji(text.value, start, end, picked.emoji, false)
  text.value = done.text
  emojiAt.value = { start: done.caret, end: done.caret }
  emojiPop.value?.hide()
  nextTick(() => {
    const box = taRef.value?.$el as HTMLTextAreaElement | undefined
    if (!box) return
    box.focus()
    box.setSelectionRange(done.caret, done.caret)
  })
}

const plain = (e: KeyboardEvent) => !e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey

function onKeydown(e: KeyboardEvent) {
  if (mentions.onKeydown(e)) return
  if (!mentions.open.value && shortcodes.onKeydown(e)) return
  if (e.key === 'Enter' && plain(e)) {
    e.preventDefault()
    submit()
  } else if (e.key === 'ArrowUp' && plain(e)) {
    onUp(e)
  }
}

const hasFiles = computed(() => props.attachable && props.files.length > 0)
// Text, or files that have all uploaded.
const canSend = computed(() =>
  hasFiles.value ? props.filesReady && !props.files.some(f => f.failed) : !!text.value.trim(),
)

const fileInput = ref<HTMLInputElement | null>(null)

function onPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const picked = Array.from(input.files || [])
  // the same file can be picked again after it was removed
  input.value = ''
  if (picked.length) emit('attach', picked)
}

function onPaste(e: ClipboardEvent) {
  if (!props.attachable) return
  const pasted = Array.from(e.clipboardData?.files || [])
  if (!pasted.length) return
  e.preventDefault()
  emit('attach', pasted)
}

// Show the scrollbar only when the textarea is actually capped at maxHeight and
// has overflowing content — autoResize otherwise leaves a permanent 1px scroll.
const taRef = ref()
const scrollable = ref(false)
function updateScrollable() {
  nextTick(() => {
    const el = taRef.value?.$el
    if (!el) return
    scrollable.value = el.scrollHeight > el.clientHeight + 1
  })
}
// Recompute after the text is cleared on send (textarea shrinks back).
watch(text, updateScrollable)

function onUp(e: KeyboardEvent) {
  if (text.value) return
  e.preventDefault()
  emit('up')
}

// Puts the caret at the end of the box, without scrolling the page to it.
function focus() {
  const box = taRef.value?.$el as HTMLTextAreaElement | undefined
  if (!box || props.disabled) return
  box.focus({ preventScroll: true })
  box.setSelectionRange(text.value.length, text.value.length)
}

defineExpose({ focus })

function submit() {
  if (!canSend.value || props.disabled) return
  if (props.mentionable.length) {
    emit('send', text.value, mentions.picks.value)
  } else {
    emit('send', text.value)
  }
  text.value = ''
  mentions.reset()
  shortcodes.reset()
}
</script>
