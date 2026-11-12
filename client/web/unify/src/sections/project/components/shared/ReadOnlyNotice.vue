<template>
  <CNotice tone="neutral" icon="pi pi-lock">
    <slot />
  </CNotice>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// The line over a draft section the signed-in user may read but not change,
// saying why. A live or archived version has the shell's lock band instead.
const { CNotice } = components
</script>
