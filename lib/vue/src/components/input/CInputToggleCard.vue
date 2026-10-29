<template>
  <div
    class="flex gap-3 h-fit border border-surface rounded-lg transition-colors max-w-2xl"
    :class="[
      described ? 'p-3' : 'items-center min-h-10 px-3 py-2',
      disabled ? 'cursor-not-allowed' : 'cursor-pointer hover:bg-emphasis',
    ]"
    :data-look="described ? 'card' : 'row'"
    @pointerdown="onPointerDown"
    @click="onClick"
  >
    <div class="flex flex-col flex-1 min-w-0" :class="textOpacityClass">
      <div class="flex items-center gap-1">
        <span class="font-medium text-muted-color text-sm uppercase tracking-wide">
          <slot name="label">{{ label }}</slot>
        </span>
        <i
          v-if="warning"
          v-tooltip.top="warning"
          class="pi pi-exclamation-triangle text-orange-500 text-xs cursor-help"
          @click.stop
        />
        <i
          v-if="hint"
          v-tooltip.top="hint"
          class="pi pi-question-circle text-muted-color text-xs cursor-help"
          @click.stop
        />
      </div>
      <small v-if="described" class="text-muted-color">
        <slot name="description">{{ description }}</slot>
      </small>
    </div>
    <ToggleSwitch
      :modelValue="modelValue"
      class="shrink-0"
      :class="disabled ? 'opacity-50 pointer-events-none' : ''"
      @click.stop
      @update:modelValue="!disabled && $emit('update:modelValue', $event)"
    />
  </div>
</template>

<script setup>
import { computed, useSlots } from 'vue'

// One setting that changes how something behaves. With a description it is a
// card: label, description and switch. Without one it is a single row the
// height of an input. Either way it is as tall as its content, never stretched
// to a neighbour in a grid row.

const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false,
  },
  label: {
    type: String,
    default: '',
  },
  description: {
    type: String,
    default: '',
  },
  warning: {
    type: String,
    default: '',
  },
  hint: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  dimWhenOff: {
    type: Boolean,
    default: false,
  },
  dim: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

// A press and release on the same element is a click on the card. A drag that
// starts on a control in a slot and ends off it fires its click on the two
// targets' common ancestor instead, which is the card itself.
let pressed = null

function onPointerDown(event) {
  pressed = event.target
}

function onClick(event) {
  const from = pressed
  pressed = null
  if (props.disabled || (from && from !== event.target)) return
  emit('update:modelValue', !props.modelValue)
}

const slots = useSlots()
const described = computed(() => Boolean(props.description || slots.description))

const textOpacityClass = computed(() => {
  if (props.dim) return 'opacity-50'
  if (props.dimWhenOff && !props.modelValue) return 'opacity-50'
  return ''
})
</script>
