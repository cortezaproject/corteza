<script setup>
import { RouterLink } from 'vue-router'

// A link to another view that opens in a new tab and ends with the small
// arrow out (`c-new-tab`). Records, rows and links within a project open in
// place and never use it.
defineOptions({ name: 'CNewTabLink' })

defineProps({
  to: {
    type: [String, Object],
    required: true,
  },
})
</script>

<template>
  <RouterLink :to="to" target="_blank" rel="noopener" class="c-new-tab">
    <slot />
  </RouterLink>
</template>
