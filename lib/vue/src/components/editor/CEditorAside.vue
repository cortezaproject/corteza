<template>
  <Transition name="c-editor-aside-scrim" :css="!docked">
    <div
      v-if="!docked"
      v-show="open"
      class="fixed inset-0 z-40 bg-black/50"
      aria-hidden="true"
      data-editor-aside-scrim
      @click="close"
    />
  </Transition>
  <Transition name="c-editor-aside" :css="!docked">
    <div
      v-show="docked || open"
      ref="panel"
      v-bind="docked ? $attrs : drawerAttrs"
      :data-editor-aside="docked ? 'docked' : 'drawer'"
    >
      <div v-if="!docked" class="flex items-center gap-2 shrink-0 ps-1" data-editor-aside-header>
        <span class="flex-1 min-w-0 whitespace-normal break-words font-semibold">
          {{ label }}
        </span>
        <Button
          class="!w-8 !h-8"
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          size="small"
          :aria-label="$t('general.label.close')"
          data-editor-aside-close
          @click="close"
        />
      </div>
      <slot />
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import Button from 'primevue/button'

// The page's own column right of a CEditorSections (a chat, a preview). Docked,
// it is that column, drawn by the classes and styles it is given. Not docked,
// the same element is a drawer from the right over a scrim, shown while `open`
// and closed by its close button, Escape or a click on the scrim. Its content
// stays mounted through both, so whatever it holds keeps its state.
defineOptions({ inheritAttrs: false })

const props = defineProps({
  docked: { type: Boolean, default: true },
  // The drawer's heading and accessible name
  label: { type: String, default: '' },
})

const open = defineModel<boolean>('open', { default: false })

const panel = ref<HTMLElement | null>(null)

const drawerAttrs = computed(() => ({
  class:
    'fixed inset-y-0 right-0 z-50 flex flex-col gap-2 p-3 body-bg border-l border-surface shadow-2xl',
  style: { width: 'min(480px, 100vw - 2rem)' },
  role: 'dialog',
  'aria-modal': 'true' as const,
  'aria-label': props.label || undefined,
  tabindex: '-1',
}))

function close() {
  open.value = false
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') close()
}

const drawn = computed(() => !props.docked && open.value)

watch(
  drawn,
  shown => {
    if (shown) {
      document.addEventListener('keydown', onKeydown)
      nextTick(() => panel.value?.focus())
    } else {
      document.removeEventListener('keydown', onKeydown)
    }
  },
  { immediate: true },
)

watch(
  () => props.docked,
  docked => {
    if (docked) close()
  },
)

onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))
</script>

<style>
.c-editor-aside-enter-active,
.c-editor-aside-leave-active {
  transition: transform 0.2s ease;
}
.c-editor-aside-enter-from,
.c-editor-aside-leave-to {
  transform: translateX(100%);
}
.c-editor-aside-scrim-enter-active,
.c-editor-aside-scrim-leave-active {
  transition: opacity 0.2s ease;
}
.c-editor-aside-scrim-enter-from,
.c-editor-aside-scrim-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .c-editor-aside-enter-active,
  .c-editor-aside-leave-active,
  .c-editor-aside-scrim-enter-active,
  .c-editor-aside-scrim-leave-active {
    transition: none;
  }
}
</style>
