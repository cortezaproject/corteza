<template>
  <span class="flex items-center gap-2 min-w-0 w-full">
    <i v-if="icon" :class="icon" class="shrink-0 text-sm" data-test-id="option-icon" />
    <span class="flex-1 min-w-0 whitespace-normal break-words">{{ label }}</span>
    <span v-if="count != null" class="text-xs text-muted-color">{{ count }}</span>
  </span>
</template>

<script setup>
// An option's icon and label, and its count muted when it has one.
defineProps({
  icon: { type: String, default: '' },
  label: { type: String, default: '' },
  count: { type: Number, default: null },
})
</script>
