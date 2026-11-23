<template>
  <component
    :is="multiple ? MultiSelect : Select"
    v-bind="passed"
    :model-value="modelValue"
    @update:model-value="onSelect"
    :options="options"
    :option-label="primeLabel"
    :option-value="optionValue"
    :option-group-children="optionGroupChildren"
    :placeholder="placeholder"
    :disabled="disabled"
    :loading="loading"
    fluid
    :filter="!hideSearch"
    :showClear="showClear"
    :display="multiple ? attrs.display || 'chip' : undefined"
    :pt="pt"
    @filter="onFilter"
  >
    <template #option="slotProps">
      <slot name="option" :option="slotProps.option">
        <span class="flex items-center gap-2 min-w-0 w-full" :data-option-look="look">
          <OptionLook :option="slotProps.option" />
          <span
            v-if="countOf(slotProps.option) != null"
            class="ms-auto shrink-0 text-xs text-muted-color"
            data-option-part="count"
          >
            {{ countOf(slotProps.option) }}
          </span>
        </span>
      </slot>
    </template>
    <template v-if="!multiple || $slots.value" #value="slotProps">
      <slot name="value" v-bind="slotProps">
        <span
          v-if="chosen(slotProps.value)"
          class="inline-flex items-center gap-2 max-w-full min-w-0"
          :class="VALUE_FIT[look]"
          :data-option-look="look"
          data-option-part="value"
        >
          <OptionLook :option="chosen(slotProps.value)" />
        </span>
        <template v-else>{{ slotProps.placeholder || '\u00a0' }}</template>
      </slot>
    </template>
    <template v-if="multiple && look !== 'plain'" #chip="{ value, removeCallback }">
      <OptionLook
        :option="chosen(value) ?? value"
        :remove="disabled ? null : removeCallback"
        data-option-part="value"
      />
    </template>
    <template v-for="name in forwarded()" :key="name" #[name]="slotProps">
      <slot :name="name" v-bind="slotProps || {}" />
    </template>
  </component>
</template>

<script setup>
import { computed, getCurrentInstance, h, inject, resolveComponent, useAttrs, useSlots } from 'vue'
import { useGroupLabel } from './formGroupLabel'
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
// wrap. `multiple` picks several into an array, each chosen value drawn in the
// look with a remove button (the plain look keeps PrimeVue's chip). Other
// attributes reach the PrimeVue select; a caller's `pt` merges with the
// wrapping it sets, and `#value`, `#header`, `#footer` and `#empty` pass through.
defineOptions({ name: 'CInputSelect', inheritAttrs: false })

const LOOKS = ['plain', 'tile', 'chip', 'pill']

const props = defineProps({
  modelValue: {
    type: [String, Number, Object, Boolean, Array],
    default: null,
  },
  multiple: {
    type: Boolean,
    default: false,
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
  // The key of a group's options; set, `options` is a list of groups.
  optionGroupChildren: { type: String, default: undefined },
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
    default: false,
  },
  hideSearch: {
    type: Boolean,
    default: true,
  },
})

const emit = defineEmits(['update:modelValue', 'search'])

const WRAP = {
  label: { class: 'whitespace-normal break-words' },
  option: { class: 'group whitespace-normal break-words' },
}

const FORWARDED = ['header', 'footer', 'empty']

// PrimeVue's selects as the app registers them.
const Select = resolveComponent('Select')
const MultiSelect = resolveComponent('MultiSelect')

const attrs = useAttrs()
const slots = useSlots()
const vm = getCurrentInstance()
const t = (key, params) => vm.proxy.$t(key, params)

// The label of the form group this select sits in, when it has one.
const groupLabel = useGroupLabel()

// A select the caller did not name is named by its form group's label;
// PrimeVue would otherwise announce it by its placeholder.
const passed = computed(() => {
  const { pt, ...rest } = attrs
  const named = ['aria-label', 'ariaLabel', 'aria-labelledby', 'ariaLabelledby'].some(k => rest[k])
  return !named && groupLabel?.value ? { ...rest, 'aria-labelledby': groupLabel.value } : rest
})

// The wrapping above, with a caller's own `pt` laid over it section by section.
const pt = computed(() => {
  const own = attrs.pt || {}
  const merged = { ...own }
  for (const [section, wrap] of Object.entries(WRAP)) {
    const theirs = own[section]
    merged[section] = theirs ? { ...wrap, ...theirs, class: [wrap.class, theirs.class] } : wrap
  }
  return merged
})

// Read on every render: `slots` is not reactive, and a slot behind a `v-if`
// can turn up after the first one.
const forwarded = () => FORWARDED.filter(name => slots[name])

// PrimeVue reads a label off object options only; plain values are their own.
const primeLabel = computed(() =>
  props.options.some(o => o !== null && typeof o === 'object') ? props.optionLabel : undefined,
)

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

// Every option, the groups' options when `options` is a list of groups.
const flat = computed(() =>
  props.optionGroupChildren
    ? props.options.flatMap(g => g?.[props.optionGroupChildren] || [])
    : props.options,
)

// The option the value names; with no `optionValue` an object value is the
// option itself. '' and null are nothing chosen.
function chosen(value) {
  if (value === '' || value == null) return null
  if (!props.optionValue && typeof value === 'object') return value
  return flat.value.find(o => valueOf(o) === value) ?? null
}

const LABEL = 'flex-1 min-w-0 whitespace-normal break-words'

// One option, or the chosen value, in the look; given `remove`, a chosen value
// in a multiple select with its remove button.
function OptionLook({ option, remove }) {
  const label = getLabel(option)
  const icon = iconOf(option)
  const x = remove
    ? h(
        'button',
        {
          type: 'button',
          class: 'inline-grid place-items-center w-4 h-4 rounded-full opacity-70 hover:opacity-100',
          'aria-label': t('general.label.removeTag', { tag: label }),
          'data-option-part': 'remove',
          onClick: remove,
        },
        [h('i', { class: 'pi pi-times text-[0.6rem]', 'aria-hidden': 'true' })],
      )
    : null
  switch (look.value) {
    case 'tile':
      return remove
        ? h(
            'span',
            {
              class: 'inline-flex items-center gap-1.5 rounded-2xl bg-emphasis px-2 py-0.5 text-sm',
            },
            [
              icon ? h('i', { class: [icon, 'shrink-0 text-xs'], 'aria-hidden': 'true' }) : null,
              label,
              x,
            ],
          )
        : h(CEntityLabel, {
            size: 'sm',
            tile: 'soft',
            lift: true,
            icon,
            hue: hueOf(option),
            title: label,
          })
    case 'chip':
      return h(
        CTypeChip,
        { icon, hue: hueOf(option), label },
        remove ? () => [label, x] : undefined,
      )
    case 'pill':
      return h(CPill, { tone: toneOf(option), icon }, () =>
        remove ? [label, h('span', { class: 'inline-flex ml-1 align-middle' }, [x])] : label,
      )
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
OptionLook.props = ['option', 'remove']

function onSelect(value) {
  emit('update:modelValue', value)
}

function onFilter(event) {
  emit('search', event.value || '')
}
</script>
