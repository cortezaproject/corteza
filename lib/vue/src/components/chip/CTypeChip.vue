<template>
  <span
    class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-normal break-words"
  >
    <i v-if="icon" :class="icon" class="text-[0.7rem] text-muted-color shrink-0" />
    <slot>{{ label }}</slot>
  </span>
</template>

<script setup lang="ts">
// A square chip naming what kind of thing something is: a field type, a
// record page's module. A state (Hidden, Draft, Active) is a rounded pill
// instead — CPill or a rounded Tag.
defineOptions({ name: 'CTypeChip' })

withDefaults(defineProps<{ icon?: string; label?: string }>(), { icon: '', label: '' })
</script>
