<template>
  <div
    class="flex text-muted-color text-sm text-center motion-safe:animate-fadein"
    :class="[LAYOUT[size], bare ? '' : 'border rounded-lg bg-emphasis']"
    :data-empty-size="size"
  >
    <span class="whitespace-normal break-words" data-empty-part="message"><slot /></span>
    <span
      v-if="$slots.detail"
      class="text-xs whitespace-normal break-words"
      data-empty-part="detail"
    >
      <slot name="detail" />
    </span>
    <div v-if="$slots.action" class="flex flex-wrap justify-center gap-2" data-empty-part="action">
      <slot name="action" />
    </div>
  </div>
</template>

<script setup lang="ts">
// Shown in place of a list, table or block that has nothing in it: the message,
// an optional second line, and an optional next step, fading in. No icon, so it never
// repeats one the surrounding header already shows. Callers own the v-if that
// decides when it shows. `bare` drops the box, for inside a card, a table or a
// page block that already draws one; `sm` is one line, for a list in a form.
defineOptions({ name: 'CEmptyState' })

withDefaults(defineProps<{ bare?: boolean; size?: 'md' | 'sm' }>(), {
  bare: false,
  size: 'md',
})

const LAYOUT = {
  md: 'flex-col items-center gap-2 p-4',
  sm: 'flex-wrap items-center justify-center gap-x-3 gap-y-1 px-3 py-2',
}
</script>
