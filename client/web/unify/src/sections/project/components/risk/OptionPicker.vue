<template>
  <div
    :class="cards ? 'grid gap-2 md:grid-cols-2 xl:grid-cols-3' : 'flex flex-wrap gap-2'"
    :data-test-id="testId"
  >
    <button
      v-for="o in options"
      :key="o.key"
      type="button"
      :disabled="disabled"
      class="text-left border rounded-lg transition-colors disabled:cursor-default"
      :class="[
        cards ? 'p-3 flex flex-col gap-0.5' : 'px-3 py-1.5 text-sm',
        picked(o.key)
          ? 'border-primary bg-emphasis text-color'
          : 'border-surface text-muted-color hover:text-color',
      ]"
      :aria-pressed="picked(o.key)"
      :data-test-id="`${testId}-option`"
      @click="toggle(o.key)"
    >
      <span class="flex items-center gap-2" :class="cards ? 'text-sm font-semibold' : ''">
        <i v-if="picked(o.key)" class="pi pi-check text-xs text-primary" />
        {{ o.label }}
        <i v-if="o.unknown" v-tooltip.bottom="unknownHint" class="pi pi-question-circle text-xs" />
      </span>
      <span v-if="cards && o.blurb" class="text-xs text-muted-color">{{ o.blurb }}</span>
    </button>
    <span v-if="!options.length" class="text-sm text-muted-color">{{ emptyText }}</span>
  </div>
</template>

<script setup>
// A multi-select over a framework's options, as chips or as cards with a
// blurb. The value is the list of selected option keys.
const props = defineProps({
  options: { type: Array, required: true },
  modelValue: { type: Array, default: () => [] },
  cards: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  emptyText: { type: String, default: '' },
  unknownHint: { type: String, default: '' },
  testId: { type: String, default: 'options' },
})

const emit = defineEmits(['update:modelValue'])

const picked = key => props.modelValue.includes(key)

const toggle = key =>
  emit(
    'update:modelValue',
    picked(key) ? props.modelValue.filter(k => k !== key) : [...props.modelValue, key],
  )
</script>
