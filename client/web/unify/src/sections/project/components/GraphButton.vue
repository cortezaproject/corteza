<template>
  <Button
    size="small"
    severity="secondary"
    class="graph-button"
    :class="{ 'graph-button-open': open }"
    :aria-label="ariaLabel"
    :aria-pressed="open ? 'true' : 'false'"
    v-tooltip.bottom="problems ? problemsText : null"
    :data-test-id="testId"
    @click="$emit('toggle')"
  >
    <CIconTile
      icon="pi pi-sitemap"
      :hue="open ? 'violet' : 'gray'"
      :tile="open ? 'solid' : 'soft'"
      size="xs"
      data-test-id="dependency-graph-open-icon"
    />
    <span :class="{ 'max-lg:hidden': compact }">{{ t('project.console.graph.title') }}</span>
    <CPill v-if="problems" tone="negative" :data-test-id="`${testId}-problems`">
      {{ problems }}
    </CPill>
  </Button>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// Opens the project's dependency graph: white like the version picker, its
// icon tile grey while closed and violet while the graph is open, with a red
// pill counting its problems.
// `compact` hides the label below the large breakpoint.
const props = defineProps({
  open: { type: Boolean, default: false },
  problems: { type: Number, default: 0 },
  compact: { type: Boolean, default: false },
  testId: { type: String, default: 'dependency-graph-open' },
})

defineEmits(['toggle'])

const { CIconTile, CPill } = components
const { t } = useI18n()

const problemsText = computed(() =>
  t('project.console.graph.problems.inGraph', { count: props.problems }, props.problems),
)
const ariaLabel = computed(() =>
  props.problems
    ? `${t('project.console.graph.title')}, ${problemsText.value}`
    : t('project.console.graph.title'),
)
</script>

<style scoped>
.graph-button {
  background: var(--p-content-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
.graph-button:not(:disabled):hover {
  background: var(--p-content-hover-background);
  border-color: var(--p-content-border-color);
  color: var(--p-text-color);
}
.graph-button-open,
.graph-button-open:not(:disabled):hover {
  background: var(--p-content-hover-background);
}
</style>
