<template>
  <div class="px-3 pb-3 pt-1 shrink-0">
    <!-- One rounded box, as on Home: the text without a border of its own,
         the send (or Stop) button in its bottom-right corner; `inline` puts
         the button beside the text, on its last line. -->
    <div
      class="flex rounded-2xl border border-surface bg-[var(--p-content-background)] shadow-sm transition-colors focus-within:border-primary"
      :class="
        inline
          ? 'flex-row items-end gap-2 py-1.5 ps-3.5 pe-1.5'
          : 'flex-col gap-1.5 px-3.5 pt-3 pb-2.5'
      "
      :data-inline="inline || undefined"
      data-testid="chat-composer-box"
    >
      <Textarea
        ref="taRef"
        v-model="text"
        :placeholder="placeholder"
        :disabled="disabled"
        class="w-full resize-none !border-0 !bg-transparent !p-0 !shadow-none"
        :class="[
          scrollable ? '!overflow-y-auto' : '!overflow-y-hidden',
          inline ? 'my-1 min-w-0 flex-1' : '',
        ]"
        :style="{ maxHeight: `calc(${maxRows} * 1.5rem)` }"
        rows="1"
        autoResize
        @input="updateScrollable"
        @keydown.enter.exact.prevent="submit"
        @keydown.up.exact="onUp"
      />
      <div class="flex justify-end">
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
          :severity="inline && !text.trim() ? 'secondary' : undefined"
          :variant="inline && !text.trim() ? 'text' : undefined"
          :class="inline ? '!h-8 !w-8' : ''"
          :disabled="disabled || !text.trim()"
          :loading="loading"
          data-testid="chat-composer-send"
          @click="submit"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, watch } from 'vue'

// Shared chat composer, drawn as Home's Ask box. Auto-growing textarea: grows with typed lines up to
// `maxRows`, then scrolls internally. Enter sends, Shift+Enter inserts a newline.
const props = defineProps({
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
})

const emit = defineEmits<{
  (_e: 'send', _input: string): void
  (_e: 'stop'): void
  // ↑ pressed in an empty box
  (_e: 'up'): void
}>()

const text = ref('')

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

function submit() {
  const txt = text.value.trim()
  if (!txt || props.disabled) return
  emit('send', text.value)
  text.value = ''
}
</script>
