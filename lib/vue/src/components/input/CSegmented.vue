<template>
  <div
    role="radiogroup"
    class="bg-emphasis border border-surface p-0.5 gap-0.5"
    :class="[fluid ? 'flex w-full' : 'inline-flex w-fit', small ? 'rounded-md' : 'rounded-lg']"
    data-segmented
    @keydown="onKeydown"
  >
    <button
      v-for="(item, i) in items"
      :key="i"
      type="button"
      role="radio"
      :aria-checked="item.selected"
      :tabindex="item.selected || (!hasSelection && item.first) ? 0 : -1"
      :disabled="disabled || item.disabled"
      class="flex items-center font-medium transition-colors disabled:cursor-default"
      :class="[
        sizeClass,
        fluid
          ? `flex-auto min-w-0 ${height.min} py-1 justify-center text-center whitespace-normal break-words`
          : `${height.fixed} whitespace-nowrap`,
        item.selected
          ? 'bg-surface text-color shadow-sm'
          : 'text-muted-color enabled:hover:text-color',
        item.disabled && !disabled ? 'opacity-50' : '',
      ]"
      :data-test-id="`${testId}-${item.testKey}`"
      @click="pick(item.value)"
    >
      <slot name="option" :option="item.option" :selected="item.selected">
        <i v-if="item.icon" :class="item.icon" class="text-xs" />
        {{ item.label }}
        <span
          v-if="item.count != null"
          class="text-xs font-semibold rounded-full px-1.5 bg-emphasis text-muted-color"
        >
          {{ item.count }}
        </span>
      </slot>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Segmented switch: one value out of a short row of options on a grey track,
// the chosen one a raised tab. Options are objects read through optionLabel
// and optionValue, each with an optional icon, count and disabled. Picking
// never clears the value. An option valued '' or null is tested as
// `<testId>-all`. Disabled, it shows the choice and takes no clicks. Fluid, it
// fills its container's width and wraps long labels; otherwise it is as wide
// as its options, even in a column that stretches its children. Small, it is
// as tall as a type chip, for a card's header row; medium sits between it and
// the usual size.
defineOptions({ name: 'CSegmented' })

type Option = Record<string, unknown>

const props = withDefaults(
  defineProps<{
    options: Option[]
    modelValue?: unknown
    optionLabel?: string
    optionValue?: string
    testId?: string
    disabled?: boolean
    fluid?: boolean
    size?: 'small' | 'medium'
  }>(),
  {
    modelValue: undefined,
    optionLabel: 'label',
    optionValue: 'value',
    testId: 'segment',
  },
)

const small = computed(() => props.size === 'small')
const sizeClass = computed(() =>
  small.value ? 'gap-1.5 px-2 rounded text-xs' : 'gap-2 px-3 rounded-md text-sm',
)
// A segment's height: small 20px, medium 28px, otherwise 32px.
const height = computed(() =>
  props.size === 'small'
    ? { fixed: 'h-5', min: 'min-h-5' }
    : props.size === 'medium'
      ? { fixed: 'h-7', min: 'min-h-7' }
      : { fixed: 'h-8', min: 'min-h-8' },
)

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>()

const items = computed(() =>
  props.options.map((option, i) => {
    const value = option[props.optionValue]
    return {
      option,
      value,
      label: String(option[props.optionLabel] ?? ''),
      icon: option.icon as string | undefined,
      count: option.count as number | string | null | undefined,
      disabled: Boolean(option.disabled),
      selected: value === props.modelValue,
      first: i === 0,
      testKey: value === '' || value == null ? 'all' : String(value),
    }
  }),
)

const hasSelection = computed(() => items.value.some(i => i.selected))

function pick(value: unknown) {
  if (props.disabled || value === props.modelValue) return
  emit('update:modelValue', value)
}

// Arrow keys move the choice to the next or previous enabled option.
const STEPS: Record<string, number> = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }

function onKeydown(e: KeyboardEvent) {
  const step = STEPS[e.key]
  if (!step || props.disabled) return
  const enabled = items.value.filter(i => !i.disabled)
  if (!enabled.length) return
  e.preventDefault()
  const n = enabled.length
  const at = enabled.findIndex(i => i.selected)
  const next = enabled[at < 0 ? (step > 0 ? 0 : n - 1) : (at + step + n) % n]
  pick(next.value)
  const buttons = (e.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="radio"]')
  buttons[items.value.indexOf(next)]?.focus()
}
</script>
