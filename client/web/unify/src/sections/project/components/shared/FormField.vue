<template>
  <div class="flex flex-col gap-1 min-w-0">
    <label :for="id" class="text-xs font-bold tracking-wide uppercase text-muted-color">
      {{ label }}
    </label>
    <slot />
    <div v-if="hint" class="text-xs text-muted-color">{{ hint }}</div>
  </div>
</template>

<script setup>
// A labelled form field in a register record.
defineProps({
  id: { type: String, default: undefined },
  label: { type: String, required: true },
  hint: { type: String, default: '' },
})
</script>
