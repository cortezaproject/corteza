<template>
  <Select
    :model-value="modelValue"
    @update:model-value="onSelect"
    :options="options"
    :option-label="optionLabel"
    :option-value="optionValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :loading="loading"
    fluid
    :filter="!hideSearch"
    :showClear="showClear"
    :pt="WRAP"
    @filter="onFilter"
  >
    <template #option="slotProps">
      <slot name="option" :option="slotProps.option">
        <span class="flex items-center gap-2 min-w-0 w-full" :data-option-look="look">
          <OptionLook :option="slotProps.option" />
          <span
            v-if="countOf(slotProps.option) != null"
            class="ml-auto shrink-0 text-xs text-muted-color"
            data-option-part="count"
          >
            {{ countOf(slotProps.option) }}
          </span>
        </span>
      </slot>
    </template>
    <template #value="{ value, placeholder: empty }">
      <span
        v-if="chosen(value)"
        class="inline-flex items-center gap-2 max-w-full min-w-0"
        :class="VALUE_FIT[look]"
        :data-option-look="look"
        data-option-part="value"
      >
        <OptionLook :option="chosen(value)" />
      </span>
      <template v-else>{{ empty || '\u00a0' }}</template>
    </template>
  </Select>
</template>

<script setup>
import { computed, h } from 'vue'
import CEntityLabel from '../card/CEntityLabel.vue'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'

// A PrimeVue Select over `options`, each option and the chosen value drawn in
// `optionLook`, the way the item is drawn elsewhere: `plain` its glyph and
// label, `tile` a soft CIconTile in its hue beside the label (CEntityLabel
// `sm`), `chip` a CTypeChip for a type or kind, `pill` a CPill in its tone for
// a status. Icon, hue, tone and count are read through `optionIcon`,
// `optionHue`, `optionTone` and `optionCount`, each a key or a function; a
// count shows muted in the list only. The placeholder stays plain and labels
// wrap.
defineOptions({ name: 'CInputSelect' })

const LOOKS = ['plain', 'tile', 'chip', 'pill']

const props = defineProps({
  modelValue: {
    type: [String, Number, Object, Boolean],
    default: null,
  },
  options: {
    type: Array,
    default: () => [],
  },
  optionLabel: {
    type: [String, Function],
    default: 'label',
  },
  // Unset, the value is the whole option.
  optionValue: { type: [String, Function], default: undefined },
  optionLook: {
    type: String,
    default: 'plain',
  },
  optionIcon: { type: [String, Function], default: 'icon' },
  optionHue: { type: [String, Function], default: 'hue' },
  optionTone: { type: [String, Function], default: 'tone' },
  optionCount: { type: [String, Function], default: 'count' },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  loading: {
    type: Boolean,
    default: false,
  },
  showClear: {
    type: Boolean,
    default: true,
  },
  hideSearch: {
    type: Boolean,
    default: true,
  },
})

const emit = defineEmits(['update:modelValue', 'search'])

const WRAP = {
  label: { class: 'whitespace-normal break-words' },
  option: { class: 'whitespace-normal break-words' },
}

// How the chosen value sits in the closed select so it keeps a text input's
// height: a tile or chip taller than a line overlaps the label's padding.
const VALUE_FIT = {
  plain: 'align-top',
  tile: 'align-top -my-1',
  chip: 'align-middle -my-1',
  pill: 'align-middle',
}

const look = computed(() => (LOOKS.includes(props.optionLook) ? props.optionLook : 'plain'))

function read(option, key) {
  if (option == null || !key) return undefined
  if (typeof key === 'function') return key(option)
  return typeof option === 'object' ? option[key] : undefined
}

function getLabel(option) {
  if (option == null) return ''
  if (typeof option !== 'object') return String(option)
  const label = read(option, props.optionLabel)
  return label == null ? '' : String(label)
}

const iconOf = option => read(option, props.optionIcon) || ''
const hueOf = option => read(option, props.optionHue) || undefined
const toneOf = option => read(option, props.optionTone) || undefined
const countOf = option => read(option, props.optionCount) ?? null

const valueOf = option => (props.optionValue ? read(option, props.optionValue) : option)

// The option the value names; with no `optionValue` an object value is the
// option itself. '' and null are nothing chosen.
function chosen(value) {
  if (value === '' || value == null) return null
  if (!props.optionValue && typeof value === 'object') return value
  return props.options.find(o => valueOf(o) === value) ?? null
}

const LABEL = 'flex-1 min-w-0 whitespace-normal break-words'

// One option, or the chosen value, in the look.
function OptionLook({ option }) {
  const label = getLabel(option)
  const icon = iconOf(option)
  switch (look.value) {
    case 'tile':
      return h(CEntityLabel, { size: 'sm', tile: 'soft', icon, hue: hueOf(option), title: label })
    case 'chip':
      return h(CTypeChip, { icon, hue: hueOf(option), label })
    case 'pill':
      return h(CPill, { tone: toneOf(option), icon }, () => label)
    default:
      return [
        icon
          ? h('i', {
              class: [icon, 'shrink-0 text-sm'],
              'aria-hidden': 'true',
              'data-option-part': 'icon',
            })
          : null,
        h('span', { class: LABEL }, label),
      ]
  }
}
OptionLook.props = ['option']

function onSelect(value) {
  emit('update:modelValue', value)
}

function onFilter(event) {
  emit('search', event.value || '')
}
</script>
