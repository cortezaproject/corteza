<template>
  <div class="flex flex-col gap-1">
    <div class="flex items-center gap-2">
      <span
        v-if="n != null"
        class="w-6 h-6 rounded-full grid place-items-center text-xs font-bold bg-emphasis text-color"
      >
        {{ n }}
      </span>
      <span class="text-base font-semibold text-color">{{ title }}</span>
      <span
        v-if="count != null"
        class="text-xs font-semibold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
      >
        {{ count }}
      </span>
    </div>
    <div v-if="text" class="text-sm text-muted-color">{{ text }}</div>
  </div>
</template>

<script setup>
// Heading of one part of a register record, numbered when `n` is given,
// with its lead line and an optional count.
defineProps({
  n: { type: Number, default: null },
  title: { type: String, required: true },
  text: { type: String, default: '' },
  count: { type: Number, default: null },
})
</script>
