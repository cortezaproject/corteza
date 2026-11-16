<template>
  <CFormGroup :label="label" :description="description" :input-id="groupId" :required="required">
    <div
      :role="multiple || flags ? 'group' : 'radiogroup'"
      :aria-labelledby="label ? `${groupId}-label` : undefined"
      :class="direction"
      :style="
        layout === 'grid' && !columns
          ? { gridTemplateColumns: 'repeat(auto-fill, minmax(min(100%, 16rem), 1fr))' }
          : undefined
      "
      data-choices
      @keydown="onKeydown"
    >
      <template v-for="(item, i) in items" :key="String(item.value)">
        <button
          v-if="buttons"
          :id="optionId(item.value, i)"
          type="button"
          :role="multiple || flags ? 'checkbox' : 'radio'"
          :aria-checked="item.on"
          :tabindex="multiple || flags || item.on || (!hasChoice && i === firstEnabled) ? 0 : -1"
          :disabled="disabled || item.disabled"
          class="inline-flex gap-2 min-h-9 px-3.5 py-1.5 rounded-lg border text-sm text-start transition-colors disabled:cursor-default"
          :class="[
            layout === 'grid' ? 'items-start' : 'items-center',
            item.on
              ? 'border-primary bg-highlight'
              : 'bg-surface border-surface text-color enabled:hover:bg-emphasis',
            item.disabled && !disabled ? 'opacity-50' : '',
          ]"
          :data-state="item.on ? 'on' : 'off'"
          :data-choice="String(item.value)"
          :data-test-id="item.testId"
          data-choice-button
          @click="press(item)"
        >
          <i v-if="item.icon" :class="item.icon" class="text-sm shrink-0" />
          <span class="flex-1 min-w-0 flex flex-col gap-0.5">
            <span class="whitespace-normal break-words">
              <slot name="option" :option="item.option">{{ item.label }}</slot>
            </span>
            <span v-if="item.hint" class="text-caption">
              {{ item.hint }}
            </span>
          </span>
        </button>
        <CChoiceCard
          v-else-if="cards"
          :type="multiple || flags ? 'checkbox' : 'radio'"
          :name="groupId"
          :model-value="
            flags ? Boolean(flagsModel[item.value as string]) : multiple ? listModel : modelValue
          "
          :value="flags ? undefined : item.value"
          :label="item.label"
          :hint="item.hint"
          :disabled="disabled || item.disabled"
          :input-id="optionId(item.value, i)"
          :data-choice="String(item.value)"
          :data-test-id="item.testId"
          @update:model-value="
            flags ? setFlag(item.value as string, $event) : emit('update:modelValue', $event)
          "
        >
          <slot name="option" :option="item.option">{{ item.label }}</slot>
        </CChoiceCard>
        <CCheckbox
          v-else-if="flags"
          :model-value="Boolean(flagsModel[item.value as string])"
          :label="item.label"
          :hint="item.hint"
          :disabled="disabled || item.disabled"
          :input-id="optionId(item.value, i)"
          :data-choice="String(item.value)"
          :data-test-id="item.testId"
          @update:model-value="setFlag(item.value as string, $event)"
        />
        <CCheckbox
          v-else-if="multiple"
          :model-value="listModel"
          :value="item.value"
          :label="item.label"
          :hint="item.hint"
          :disabled="disabled || item.disabled"
          :input-id="optionId(item.value, i)"
          :data-choice="String(item.value)"
          :data-test-id="item.testId"
          @update:model-value="emit('update:modelValue', $event)"
        >
          <slot name="option" :option="item.option">{{ item.label }}</slot>
        </CCheckbox>
        <div
          v-else
          class="flex items-start gap-2 min-w-0"
          :data-choice="String(item.value)"
          :data-test-id="item.testId"
        >
          <RadioButton
            :input-id="optionId(item.value, i)"
            :name="groupId"
            :value="item.value"
            :model-value="modelValue"
            :disabled="disabled || item.disabled"
            class="shrink-0"
            @update:model-value="emit('update:modelValue', $event)"
          />
          <div class="flex flex-col min-w-0">
            <label
              :for="optionId(item.value, i)"
              class="whitespace-normal break-words select-none"
              :class="
                disabled || item.disabled ? 'cursor-not-allowed text-muted-color' : 'cursor-pointer'
              "
            >
              <slot name="option" :option="item.option">{{ item.label }}</slot>
            </label>
            <small v-if="item.hint" class="text-muted-color whitespace-normal break-words">
              {{ item.hint }}
            </small>
          </div>
        </div>
      </template>
    </div>
  </CFormGroup>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import CFormGroup from './CFormGroup.vue'
import CCheckbox from './CCheckbox.vue'
import CChoiceCard from './CChoiceCard.vue'

// Several options of one thing under one label. A radio list picks one value;
// `multiple` ticks any number into an array; `flags` ticks the boolean keys of
// one object, each option naming a key, written in place. `cards` draws each
// option as a CChoiceCard instead of a plain row. `buttons` draws each as a
// bordered answer button, the chosen ones outlined and tinted like a chosen
// card, in a wrapping row unless `layout` is 'column' or 'grid' (columns at
// least 16rem wide, or `columns` of them side by side from md up and one on a
// phone, for a short scale read across); a pick-one list of them has nothing chosen while its
// value matches no option, moves its choice with the arrow keys and,
// `clearable`, clears to null on a second press of the chosen one. Options are objects (read through optionLabel / optionValue /
// optionHint / optionIcon / optionDisabled / optionTestId) or plain values
// that are their own label; an icon shows on buttons only.
defineOptions({ name: 'CInputChoices' })

type Option = Record<string, unknown> | string | number | boolean

const props = withDefaults(
  defineProps<{
    modelValue?: unknown
    options: Option[]
    optionLabel?: string
    optionValue?: string
    optionHint?: string
    optionIcon?: string
    optionDisabled?: string
    optionTestId?: string
    multiple?: boolean
    flags?: boolean
    cards?: boolean
    buttons?: boolean
    clearable?: boolean
    label?: string
    description?: string
    required?: boolean
    disabled?: boolean
    layout?: 'column' | 'row' | 'grid'
    columns?: 2 | 3 | 4
    inputId?: string
  }>(),
  {
    optionLabel: 'label',
    optionValue: 'value',
    optionHint: 'hint',
    optionIcon: 'icon',
    optionDisabled: 'disabled',
    optionTestId: 'testId',
  },
)

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>()

const generated = useId()
const groupId = computed(() => props.inputId || generated)

// Fixed grid columns, written out so the stylesheet keeps them.
const COLUMNS: Record<number, string> = {
  2: 'grid-cols-1 md:grid-cols-2',
  3: 'grid-cols-1 md:grid-cols-3',
  4: 'grid-cols-1 md:grid-cols-4',
}

const direction = computed(() => {
  const layout = props.layout ?? (props.buttons ? 'row' : 'column')
  if (layout === 'grid') return ['grid gap-2', COLUMNS[props.columns ?? 0] ?? '']
  if (layout === 'column') return 'flex flex-col gap-2'
  return props.buttons ? 'flex flex-row flex-wrap gap-2' : 'flex flex-row flex-wrap gap-x-6 gap-y-2'
})

const listModel = computed(() => (Array.isArray(props.modelValue) ? props.modelValue : []))
const flagsModel = computed(() => (props.modelValue ?? {}) as Record<string, unknown>)

function isOn(value: unknown) {
  if (props.flags) return Boolean(flagsModel.value[value as string])
  if (props.multiple) return listModel.value.includes(value)
  return props.modelValue === value
}

const items = computed(() =>
  props.options.map(option => {
    if (option === null || typeof option !== 'object') {
      return {
        option,
        value: option,
        label: String(option),
        hint: '',
        icon: undefined,
        disabled: false,
        testId: undefined,
        on: isOn(option),
      }
    }
    const value = option[props.optionValue]
    return {
      option,
      value,
      label: String(option[props.optionLabel] ?? ''),
      hint: String(option[props.optionHint] ?? ''),
      icon: option[props.optionIcon] as string | undefined,
      disabled: Boolean(option[props.optionDisabled]),
      testId: option[props.optionTestId] as string | undefined,
      on: isOn(value),
    }
  }),
)

type Item = (typeof items.value)[number]

const hasChoice = computed(() => items.value.some(i => i.on))
const firstEnabled = computed(() => items.value.findIndex(i => !i.disabled))

// An option's input id: the group id and its value when the value is a plain
// word, its position otherwise.
function optionId(value: unknown, i: number) {
  const word =
    (typeof value === 'string' || typeof value === 'number') && /^[\w-]+$/.test(String(value))
  return `${groupId.value}-${word ? value : i}`
}

function setFlag(key: string, on: unknown) {
  const target = props.modelValue as Record<string, unknown> | undefined
  if (!target) return
  target[key] = Boolean(on)
  emit('update:modelValue', target)
}

// A press on an answer button: ticks it in or out of a many list, picks it in
// a pick-one list, or clears a clearable one's chosen answer.
function press(item: Item) {
  if (props.disabled || item.disabled) return
  if (props.flags) return setFlag(item.value as string, !item.on)
  if (props.multiple) {
    const list = listModel.value
    const next = item.on ? list.filter(v => v !== item.value) : [...list, item.value]
    return emit('update:modelValue', next)
  }
  if (!item.on) return emit('update:modelValue', item.value)
  if (props.clearable) emit('update:modelValue', null)
}

// Arrow keys move a pick-one row of buttons to the next or previous enabled
// answer.
const STEPS: Record<string, number> = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }

function onKeydown(e: KeyboardEvent) {
  const step = STEPS[e.key]
  if (!step || !props.buttons || props.multiple || props.flags || props.disabled) return
  const enabled = items.value.filter(i => !i.disabled)
  if (!enabled.length) return
  e.preventDefault()
  const n = enabled.length
  const at = enabled.findIndex(i => i.on)
  const next = enabled[at < 0 ? (step > 0 ? 0 : n - 1) : (at + step + n) % n]
  if (!next.on) emit('update:modelValue', next.value)
  const buttons = (e.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="radio"]')
  buttons[items.value.indexOf(next)]?.focus()
}
</script>
