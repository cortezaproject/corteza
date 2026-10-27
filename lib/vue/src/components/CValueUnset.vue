<template>
  <span class="text-muted-color whitespace-normal break-words" data-value-unset>
    <slot />
  </span>
</template>

<script setup lang="ts">
// Stands where a value would be when there is none to show: not set, not
// permitted, empty. Muted and upright at the surrounding text's size; the
// caller passes the words.
defineOptions({ name: 'CValueUnset' })
</script>
