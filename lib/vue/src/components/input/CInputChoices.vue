<template>
  <CFormGroup :label="label" :description="description" :input-id="groupId" :required="required">
    <div
      :role="multiple || flags ? 'group' : 'radiogroup'"
      :aria-labelledby="label ? `${groupId}-label` : undefined"
      class="flex"
      :class="layout === 'row' ? 'flex-row flex-wrap gap-x-6 gap-y-2' : 'flex-col gap-2'"
      data-choices
    >
      <template v-for="(item, i) in items" :key="String(item.value)">
        <CChoiceCard
          v-if="cards"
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
// option as a CChoiceCard instead of a plain row. Options are objects
// (read through optionLabel / optionValue / optionHint / optionDisabled /
// optionTestId) or plain values that are their own label.
defineOptions({ name: 'CInputChoices' })

type Option = Record<string, unknown> | string | number | boolean

const props = withDefaults(
  defineProps<{
    modelValue?: unknown
    options: Option[]
    optionLabel?: string
    optionValue?: string
    optionHint?: string
    optionDisabled?: string
    optionTestId?: string
    multiple?: boolean
    flags?: boolean
    cards?: boolean
    label?: string
    description?: string
    required?: boolean
    disabled?: boolean
    layout?: 'column' | 'row'
    inputId?: string
  }>(),
  {
    optionLabel: 'label',
    optionValue: 'value',
    optionHint: 'hint',
    optionDisabled: 'disabled',
    optionTestId: 'testId',
    layout: 'column',
  },
)

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>()

const generated = useId()
const groupId = computed(() => props.inputId || generated)

const items = computed(() =>
  props.options.map(option => {
    if (option === null || typeof option !== 'object') {
      return {
        option,
        value: option,
        label: String(option),
        hint: '',
        disabled: false,
        testId: undefined,
      }
    }
    return {
      option,
      value: option[props.optionValue],
      label: String(option[props.optionLabel] ?? ''),
      hint: String(option[props.optionHint] ?? ''),
      disabled: Boolean(option[props.optionDisabled]),
      testId: option[props.optionTestId] as string | undefined,
    }
  }),
)

// An option's input id: the group id and its value when the value is a plain
// word, its position otherwise.
function optionId(value: unknown, i: number) {
  const word =
    (typeof value === 'string' || typeof value === 'number') && /^[\w-]+$/.test(String(value))
  return `${groupId.value}-${word ? value : i}`
}

const listModel = computed(() => (Array.isArray(props.modelValue) ? props.modelValue : []))
const flagsModel = computed(() => (props.modelValue ?? {}) as Record<string, unknown>)

function setFlag(key: string, on: unknown) {
  const target = props.modelValue as Record<string, unknown> | undefined
  if (!target) return
  target[key] = Boolean(on)
  emit('update:modelValue', target)
}
</script>
