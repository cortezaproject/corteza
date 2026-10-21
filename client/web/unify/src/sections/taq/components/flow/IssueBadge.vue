<template>
  <span
    v-if="issues.length"
    v-tooltip.top="issues.map(i => i.message).join('\n')"
    class="absolute -top-2 -right-2 z-10 w-6 h-6 rounded-full bg-surface shadow flex items-center justify-center"
    role="img"
    :aria-label="$t('builder.issues.badge', issues.length)"
    data-test-id="taq-node-issues"
  >
    <i class="pi pi-exclamation-triangle text-xs text-red-500" />
  </span>
</template>

<script setup>
import { computed, inject, ref } from 'vue'

// The issues of one canvas node, from the placement the builder provides.

const props = defineProps({
  nodeId: { type: String, required: true },
})

const byNode = inject('taq-issues-by-node', ref({}))

const issues = computed(() => byNode.value[props.nodeId] || [])
</script>
