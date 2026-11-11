<template>
  <span
    v-if="issues.length"
    v-tooltip.top="issues.map(i => i.message).join('\n')"
    class="absolute -top-2 -right-2 z-10 w-6 h-6 rounded-full shadow flex items-center justify-center ring-2 ring-white dark:ring-surface-900"
    :class="NEGATIVE"
    role="img"
    :aria-label="$t('builder.issues.badge', issues.length)"
    data-test-id="taq-node-issues"
  >
    <i class="pi pi-exclamation-triangle !text-[11px] !leading-none" />
  </span>
</template>

<script setup>
import { PILL_MEANINGS } from '@planetcrust/human-vue/src/components/chip/pillTones'
import { hue } from '@planetcrust/human-vue/src/utils/hues'
import { computed, inject, ref } from 'vue'

// The issues of one canvas node, from the placement the builder provides: a
// filled badge in the console's negative hue with a white warning glyph.

const NEGATIVE = hue(PILL_MEANINGS.negative).solid

const props = defineProps({
  nodeId: { type: String, required: true },
})

const byNode = inject('taq-issues-by-node', ref({}))

const issues = computed(() => byNode.value[props.nodeId] || [])
</script>
