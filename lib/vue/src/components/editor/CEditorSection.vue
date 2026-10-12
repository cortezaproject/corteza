<template>
  <section
    :id="domId"
    ref="el"
    class="bg-surface border border-surface rounded-xl scroll-mt-4 min-w-0"
    :data-editor-section="id"
  >
    <header class="flex items-start gap-3 px-4 py-3 border-b border-surface">
      <span
        v-if="icon"
        class="w-8 h-8 rounded-lg grid place-items-center shrink-0 bg-emphasis text-muted-color"
        data-section-part="icon"
      >
        <i :class="icon" />
      </span>
      <div class="flex-1 min-w-0 self-center">
        <h2
          class="text-base font-semibold leading-tight text-color whitespace-normal break-words"
          data-section-part="title"
        >
          <slot name="title">{{ title }}</slot>
        </h2>
        <p
          v-if="description || $slots.description"
          class="text-sm text-muted-color mt-0.5 whitespace-normal break-words"
          data-section-part="description"
        >
          <slot name="description">{{ description }}</slot>
        </p>
      </div>
      <div
        v-if="$slots.actions"
        class="shrink-0 flex flex-wrap items-center justify-end gap-2"
        data-section-part="actions"
      >
        <slot name="actions" />
      </div>
    </header>

    <div class="p-4" data-section-part="body">
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref, toRef, watch } from 'vue'
import { editorSectionsKey } from './context'

// One titled card of an editor: icon, title, one-line description, then the
// body. Inside a CEditorSections it also lists itself in the section rail.
const props = defineProps({
  id: { type: String, required: true },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  icon: { type: String, default: '' },
})

const el = ref<HTMLElement | null>(null)
const domId = computed(() => `section-${props.id}`)
const ctx = inject(editorSectionsKey, null)

const register = () =>
  ctx?.register({
    id: props.id,
    title: props.title,
    icon: props.icon || undefined,
    el,
  })

onMounted(register)
watch([toRef(props, 'title'), toRef(props, 'icon')], register)
onBeforeUnmount(() => ctx?.unregister(props.id))
</script>
