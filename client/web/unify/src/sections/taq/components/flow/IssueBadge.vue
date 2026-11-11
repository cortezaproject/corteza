<template>
  <!-- A frame over the card that grows with it, so the badge rides its corner -->
  <div
    v-if="issues.length"
    class="absolute inset-0 pointer-events-none transition-transform peer-hover:scale-[1.02]"
    :class="{ 'scale-[1.02]': selected }"
  >
    <span
      v-tooltip.top="issues.map(i => i.message).join('\n')"
      class="absolute -top-3 -right-3 z-10 w-6 h-6 rounded-full shadow flex items-center justify-center ring-2 ring-white dark:ring-surface-900 pointer-events-auto"
      :class="NEGATIVE"
      role="img"
      :aria-label="$t('builder.issues.badge', issues.length)"
      data-test-id="taq-node-issues"
    >
      <i class="pi pi-exclamation-triangle !text-[11px] !leading-none" />
    </span>
  </div>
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
  selected: { type: Boolean, default: false },
})

const byNode = inject('taq-issues-by-node', ref({}))

const issues = computed(() => byNode.value[props.nodeId] || [])
</script>
