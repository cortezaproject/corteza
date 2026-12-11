<template>
  <span class="c-keys-text">
    <template v-for="(part, at) in parts" :key="at">
      <span v-if="part.keys" class="whitespace-nowrap">
        <CKeys :keys="part.keys" :mac="mac" />
        <span v-if="part.after">{{ part.after }}</span>
      </span>
      <template v-else>{{ part.text }}</template>
    </template>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CKeys from './CKeys.vue'
import { splitKeys } from './keys'

// A sentence that names keys, each combination in square brackets as the
// locale writes it: "[Enter] to save · [Esc] to cancel". Punctuation right
// after a combination stays on its line.
defineOptions({ name: 'CKeysText' })

const props = withDefaults(defineProps<{ text: string; mac?: boolean }>(), { mac: undefined })

const parts = computed(() => {
  const out: { text?: string; keys?: string; after?: string }[] = []
  for (const part of splitKeys(props.text)) {
    const last = out[out.length - 1]
    const stuck = part.text && last?.keys ? /^[.,;:!?)]+/.exec(part.text)?.[0] : undefined
    if (stuck && last) {
      last.after = stuck
      const rest = part.text!.slice(stuck.length)
      if (rest) out.push({ text: rest })
    } else out.push({ ...part })
  }
  return out
})
</script>
