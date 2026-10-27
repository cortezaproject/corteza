<template>
  <section
    :aria-labelledby="hasHeader ? titleId : undefined"
    class="c-form-section flex flex-col gap-3 min-w-0"
    :class="{ 'c-form-section--inset bg-emphasis rounded-lg p-3': inset }"
    data-form-section
    :data-collapsed="isCollapsed || undefined"
  >
    <header v-if="hasHeader" class="flex items-start gap-2" data-section-part="header">
      <div class="flex-1 min-w-0">
        <h3
          :id="titleId"
          class="m-0 text-base font-semibold leading-tight text-color whitespace-normal break-words"
          data-section-part="title"
        >
          <button
            v-if="collapsible"
            type="button"
            class="inline-flex items-start gap-2 text-left font-semibold text-color bg-transparent border-0 p-0 cursor-pointer rounded focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary"
            :aria-expanded="!isCollapsed"
            :aria-controls="bodyId"
            data-section-part="toggle"
            @click="toggle"
          >
            <i
              class="pi text-xs text-muted-color mt-1 w-3 shrink-0"
              :class="isCollapsed ? 'pi-chevron-right' : 'pi-chevron-down'"
              aria-hidden="true"
            />
            <span>
              <slot name="title">{{ title }}</slot>
            </span>
          </button>
          <slot v-else name="title">{{ title }}</slot>
        </h3>
        <p
          v-if="isCollapsed && $slots.summary"
          class="m-0 mt-0.5 text-sm text-color whitespace-normal break-words"
          :class="{ 'pl-5': collapsible }"
          data-section-part="summary"
        >
          <slot name="summary" />
        </p>
        <p
          v-else-if="description || $slots.description"
          class="m-0 mt-0.5 text-sm text-muted-color whitespace-normal break-words"
          :class="{ 'pl-5': collapsible }"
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

    <transition name="p-collapsible">
      <div
        v-show="!isCollapsed"
        :id="bodyId"
        class="min-w-0"
        :class="columns === 2 ? 'grid grid-cols-1 md:grid-cols-2 gap-4' : 'flex flex-col gap-3'"
        data-section-part="body"
      >
        <slot />
      </div>
    </transition>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, useId, useSlots, watch, type PropType } from 'vue'

// One titled group of controls inside an editor section or a dialog: a
// heading, an optional description, actions on the right, then the body. It
// draws no box; a hairline separates it from a group directly before it, and
// the space above that line is the parent's gap.
// `inset` is a tinted panel for settings that depend on a control just above
// it, and is usually untitled. `collapsible` turns the heading into a toggle,
// and `#summary` stands in for the description while the body is hidden.
// `columns` 2 lays the body's controls out two to a row from the md width.
const props = defineProps({
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  inset: { type: Boolean, default: false },
  collapsible: { type: Boolean, default: false },
  collapsed: { type: Boolean, default: false },
  columns: { type: Number as PropType<1 | 2>, default: 1 },
})

const emit = defineEmits<{ 'update:collapsed': [value: boolean] }>()

const slots = useSlots()
const uid = useId()
const titleId = `form-section-${uid}-title`
const bodyId = `form-section-${uid}-body`

const hasHeader = computed(() => !!(props.title || slots.title || slots.actions))

const open = ref(!props.collapsed)
watch(
  () => props.collapsed,
  v => (open.value = !v),
)

const isCollapsed = computed(() => props.collapsible && !open.value)

const toggle = () => {
  open.value = !open.value
  emit('update:collapsed', !open.value)
}
</script>

<style scoped>
.c-form-section + .c-form-section:not(.c-form-section--inset) {
  border-top: 1px solid var(--p-content-border-color);
  padding-top: 1rem;
}
</style>
