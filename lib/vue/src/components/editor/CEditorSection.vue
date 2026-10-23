<template>
  <section
    :id="domId"
    ref="el"
    :aria-labelledby="`${domId}-title`"
    class="bg-surface border border-surface rounded-xl scroll-mt-4 min-w-0"
    :data-editor-section="id"
  >
    <header class="flex items-start gap-3 px-4 py-3 border-b border-surface">
      <span
        v-if="entry.icon"
        class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg transition-colors"
        :class="tileClass"
        :data-current="current || undefined"
        data-section-part="icon"
      >
        <i :class="entry.icon" />
      </span>
      <div class="flex-1 min-w-0 self-center">
        <h2
          :id="`${domId}-title`"
          class="text-base font-semibold leading-tight whitespace-normal break-words transition-colors"
          :class="current ? 'text-primary' : 'text-color'"
          :data-current="current || undefined"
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

    <div :class="flush ? 'overflow-hidden rounded-b-xl' : 'p-4'" data-section-part="body">
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, inject, reactive, ref, toRef } from 'vue'
import { tile } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'
import { editorSectionsKey, useEditorSection } from './context'

// One titled card of an editor: icon, title, one-line description, then the
// body. Inside a CEditorSections it also lists itself in the section rail,
// and its icon and title take the rail's current colours while it is the
// section in view. A `resource` (RBAC type) gives the icon tile its kind's
// icon and hue; `icon` overrides the glyph. A section naming no kind takes
// the hue of the enclosing CEditorSections' resource.
// `flush` drops the body padding, for a body that opens with tabs or a table
// running edge to edge.
const props = defineProps({
  id: { type: String, required: true },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  icon: { type: String, default: '' },
  resource: { type: String, default: '' },
  flush: { type: Boolean, default: false },
})

const el = ref<HTMLElement | null>(null)
const domId = computed(() => `section-${props.id}`)

const stack = inject(editorSectionsKey, null)
const kind = computed(() => resourceKind(props.resource))
const entry = reactive({
  id: toRef(props, 'id'),
  title: toRef(props, 'title'),
  icon: computed(() => props.icon || kind.value?.icon || ''),
  hue: computed(() => kind.value?.hue || stack?.hue.value || ''),
})

const current = useEditorSection(entry, el)

const tileClass = computed(() => {
  if (entry.hue) return tile(entry.hue)
  return current.value ? 'bg-primary text-primary-contrast' : 'bg-emphasis text-muted-color'
})
</script>
