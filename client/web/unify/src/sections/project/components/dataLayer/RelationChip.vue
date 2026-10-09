<template>
  <span
    class="inline-flex items-center rounded-full bg-emphasis px-2.5 py-0.5 text-xs font-semibold text-color whitespace-normal break-words"
    data-test-id="dl-relation-chip"
  >
    <span data-test-id="dl-relation-target">{{ target }}</span>
  </span>
</template>

<script setup>
// The module a relation links to, by name.
defineProps({
  target: { type: String, required: true },
})
</script>
