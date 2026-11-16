<template>
  <section
    class="bg-surface border border-surface rounded-xl min-w-0"
    :class="{ 'flex flex-col min-h-0': fill }"
    :aria-labelledby="hasHeader ? titleId : undefined"
    data-panel
  >
    <header
      v-if="hasHeader"
      class="flex flex-wrap items-start gap-3 px-4 py-3 border-b border-surface"
      data-section-part="header"
    >
      <CIconTile
        v-if="icon && hue && !current"
        :icon="icon"
        :hue="hue"
        tile="soft"
        data-section-part="icon"
      />
      <span
        v-else-if="icon"
        class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg transition-colors"
        :class="current ? 'bg-primary text-primary-contrast' : 'bg-emphasis text-muted-color'"
        :data-current="current || undefined"
        data-section-part="icon"
      >
        <i :class="icon" />
      </span>
      <div class="flex-1 basis-48 min-w-0 self-center">
        <h2
          :id="titleId"
          class="text-base font-semibold leading-tight whitespace-normal break-words transition-colors"
          :class="current ? 'text-primary' : 'text-color'"
          :data-current="current || undefined"
          data-section-part="title"
        >
          <slot name="title">{{ title }}</slot>
        </h2>
        <p
          v-if="description || $slots.description"
          class="text-description mt-0.5"
          data-section-part="description"
        >
          <slot name="description">{{ description }}</slot>
        </p>
      </div>
      <div
        v-if="$slots.actions"
        class="shrink-0 ms-auto flex flex-wrap items-center justify-end gap-2"
        data-section-part="actions"
      >
        <slot name="actions" />
      </div>
    </header>

    <div
      :class="[
        flush
          ? ['overflow-hidden', hasHeader ? 'rounded-b-xl' : 'rounded-xl']
          : 'p-4 flex flex-col gap-4',
        { 'flex-1 min-h-0 flex flex-col': fill },
      ]"
      data-section-part="body"
    >
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, useId, useSlots } from 'vue'
import CIconTile from './CIconTile.vue'

// A titled card of related content: a header strip with an optional icon
// tile, the title, a one-line description and actions, a hairline, then the
// body, whose children stack with a gap. The actions drop under the title,
// still on the right, when the title would be left less than 12rem. Without a title it is just the
// card. `flush` drops the body padding, for a table or tabs running edge to
// edge. `fill` stretches the panel to its container's height and makes the
// body a column, for a table that scrolls inside it. `hue` tints the icon tile in a thing's own colour, muted without
// one. `current` takes the primary colour on the icon and title, the way an
// editor rail marks the section in view. A step number or count beside the
// title goes in the `#title` slot.
defineOptions({ name: 'CPanel' })

const props = defineProps({
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  icon: { type: String, default: '' },
  hue: { type: String, default: '' },
  flush: { type: Boolean, default: false },
  fill: { type: Boolean, default: false },
  current: { type: Boolean, default: false },
  headingId: { type: String, default: '' },
})

const slots = useSlots()
const generated = useId()
const titleId = computed(() => props.headingId || `${generated}-title`)
const hasHeader = computed(
  () => !!(props.title || props.icon || slots.title || slots.actions || props.description),
)
</script>
