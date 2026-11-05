<template>
  <div class="flex w-fit shrink-0 gap-0.5 rounded-lg bg-emphasis p-0.5" role="tablist">
    <button
      v-for="v in views"
      :key="v"
      type="button"
      role="tab"
      :aria-selected="modelValue === v"
      class="h-8 px-3 rounded-md text-sm font-semibold transition-colors"
      :class="
        modelValue === v ? 'bg-surface text-color shadow-sm' : 'text-muted-color hover:text-color'
      "
      :data-test-id="`comply-view-${v}`"
      @click="$emit('update:modelValue', v)"
    >
      {{ w(`views.${v}`) }}
    </button>
  </div>
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'

// The segmented switch between a regime's two lists.
defineProps({
  modelValue: { type: String, required: true },
  views: { type: Array, required: true },
})
defineEmits(['update:modelValue'])

const { w } = useComplyWords()
</script>
