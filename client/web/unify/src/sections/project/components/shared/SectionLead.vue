<template>
  <div class="flex items-center gap-4 flex-wrap" data-test-id="section-lead">
    <p class="flex-1 min-w-64 text-sm text-muted-color">{{ text }}</p>
    <div class="flex items-center gap-3 shrink-0">
      <slot />
    </div>
  </div>
</template>

<script setup>
// A section's lead line at the top of its body, its primary actions on the
// right.
defineProps({
  text: { type: String, default: '' },
})
</script>
