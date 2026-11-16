<template>
  <div class="flex items-center gap-1.5 flex-wrap" :data-test-id="testId" data-filter-chips>
    <button
      v-for="option in options"
      :key="option.key"
      type="button"
      class="inline-flex items-center gap-1.5 min-h-8 px-3 py-1 rounded-full border text-sm text-start transition-colors"
      :class="
        selected(option.key)
          ? 'bg-primary border-transparent text-primary-contrast font-semibold'
          : 'bg-surface border-surface text-color hover:bg-emphasis'
      "
      :aria-pressed="selected(option.key)"
      :data-test-id="`${testId}-${option.key || 'all'}`"
      @click="toggle(option.key)"
    >
      <span v-if="option.dot" class="w-2 h-2 shrink-0 rounded-full" :class="option.dot" />
      <i v-if="option.icon" :class="option.icon" class="text-xs" />
      <span class="whitespace-normal break-words">{{ option.label }}</span>
      <span
        v-if="option.count != null"
        class="text-xs font-semibold rounded-full px-1.5 bg-emphasis text-muted-color"
      >
        {{ option.count }}
      </span>
    </button>
  </div>
</template>

<script setup lang="ts">
// Pill filters over a set of options, the chosen ones filled in the primary
// colour. Single, it holds one key ('' is the "all" option, tested as
// `<testId>-all`) and a press on the chosen pill keeps it; `multiple` holds an
// array and toggles each key in and out. A pill may carry an icon, a coloured
// dot (its classes) and a count.
defineOptions({ name: 'CFilterChips' })

type FilterOption = {
  key: string
  label: string
  icon?: string
  dot?: string
  count?: number | string | null
}

const props = withDefaults(
  defineProps<{
    options: FilterOption[]
    modelValue?: string | string[]
    multiple?: boolean
    testId?: string
  }>(),
  { modelValue: '', testId: 'filter' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string | string[]] }>()

const list = () => (Array.isArray(props.modelValue) ? props.modelValue : [])

const selected = (key: string) => (props.multiple ? list().includes(key) : props.modelValue === key)

function toggle(key: string) {
  if (!props.multiple) {
    if (props.modelValue !== key) emit('update:modelValue', key)
    return
  }
  const cur = list()
  emit('update:modelValue', cur.includes(key) ? cur.filter(k => k !== key) : [...cur, key])
}
</script>
