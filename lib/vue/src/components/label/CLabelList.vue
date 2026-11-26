<template>
  <span v-if="shown.length" class="inline-flex flex-wrap items-center gap-1" data-label-list>
    <CLabel
      v-for="d in shown"
      :key="d.key"
      :name="d.name"
      :color="d.color"
      :icon="d.icon"
      :small="small"
    />
  </span>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import CLabel from './CLabel.vue'
import { useLabelCatalogue } from '../../composables/useLabelCatalogue'
import { labelKeys, type LabelSet } from './labels'

// The labels a resource carries, as pills; keys the catalogue does not hold
// (bookkeeping, unknown) are not shown. `projectID` is the resource's project,
// whose own labels apply next to the global ones.
defineOptions({ name: 'CLabelList' })

const props = withDefaults(
  defineProps<{
    labels?: LabelSet
    projectID?: string | number | null
    small?: boolean
  }>(),
  { labels: () => ({}), projectID: null, small: true },
)

const { resolve } = useLabelCatalogue(toRef(props, 'projectID'), {
  when: () => labelKeys(props.labels).length > 0,
})
const shown = computed(() => resolve(props.labels))
</script>
