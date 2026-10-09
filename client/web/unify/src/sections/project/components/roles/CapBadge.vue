<template>
  <span
    class="inline-flex items-center justify-center min-w-5 h-5 px-1 rounded text-[0.65rem] font-bold leading-none"
    :class="hue('green').solid"
    data-test-id="cap-badge"
  >
    <slot />
  </span>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// A held capability's short form, drawn like a filled cell of the role matrix.
</script>
