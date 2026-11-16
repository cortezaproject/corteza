<template>
  <CFormSection :columns="2" class="col-span-full">
    <CFormGroup :label="iconLabel">
      <div class="flex flex-wrap gap-1" :data-test-id="`${iconTestId}s`">
        <button
          v-if="allowNoneIcon"
          type="button"
          :disabled="disabled"
          class="w-8 h-8 rounded-md text-base grid place-items-center border border-dashed transition-colors disabled:cursor-default"
          :class="
            !icon
              ? 'border-primary bg-emphasis text-color'
              : 'border-surface text-muted-color hover:bg-emphasis'
          "
          :aria-pressed="!icon"
          :aria-label="noneIconLabel"
          :data-test-id="`${iconTestId}-none`"
          @click="$emit('update:icon', '')"
        >
          <i class="pi pi-ban" />
        </button>
        <button
          v-for="name in icons"
          :key="name"
          type="button"
          :disabled="disabled"
          class="w-8 h-8 rounded-md text-base grid place-items-center border transition-colors disabled:cursor-default"
          :class="
            name === icon
              ? isHue(color)
                ? `${tile(color)} border-transparent`
                : 'border-primary text-color'
              : 'border-surface text-muted-color hover:bg-emphasis'
          "
          :aria-pressed="name === icon"
          :aria-label="name.replace('pi pi-', '')"
          :data-test-id="`${iconTestId}-${name.replace('pi pi-', '')}`"
          @click="$emit('update:icon', name)"
        >
          <i :class="name" />
        </button>
      </div>
    </CFormGroup>

    <CFormGroup :label="colorLabel" :description="colorDisabled ? colorDisabledHint : ''">
      <div class="flex flex-wrap items-center gap-1.5" :data-test-id="`${colorTestId}s`">
        <button
          v-for="name in colors"
          :key="name || 'none'"
          type="button"
          :disabled="disabled || colorDisabled"
          class="w-6 h-6 rounded-full border disabled:cursor-default disabled:opacity-40"
          :class="[
            name ? `${tile(name)} border-transparent` : 'bg-surface border-surface',
            name === (color || '') ? 'ring-2 ring-primary' : '',
          ]"
          :aria-pressed="name === (color || '')"
          :aria-label="name || noneColorLabel"
          :data-test-id="`${colorTestId}-${name || 'none'}`"
          @click="$emit('update:color', name)"
        />
      </div>
    </CFormGroup>
  </CFormSection>
</template>

<script setup>
import { computed } from 'vue'
import { HUE_NAMES, isHue, tile } from '../../utils/hues'
import CFormGroup from './CFormGroup.vue'
import CFormSection from './CFormSection.vue'

// An icon and the palette hue it is drawn in, picked as two form groups on one
// row, one above the other below the md width: a grid of `icons`, the picked
// one on its hue's tile, and a row of the palette's hues. The row spans its
// parent's grid; picked with no hue, its icon is bare, as tiles draw it.
// `allowNoneIcon` and `allowNoneColor` add a "none" choice, which reads as ''.
const props = defineProps({
  icon: { type: String, default: '' },
  color: { type: String, default: '' },
  icons: { type: Array, required: true },
  iconLabel: { type: String, default: '' },
  colorLabel: { type: String, default: '' },
  allowNoneIcon: { type: Boolean, default: false },
  noneIconLabel: { type: String, default: '' },
  allowNoneColor: { type: Boolean, default: true },
  noneColorLabel: { type: String, default: '' },
  colorDisabled: { type: Boolean, default: false },
  colorDisabledHint: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  iconTestId: { type: String, default: 'icon' },
  colorTestId: { type: String, default: 'color' },
})

defineEmits(['update:icon', 'update:color'])

const colors = computed(() => (props.allowNoneColor ? ['', ...HUE_NAMES] : HUE_NAMES))
</script>
