<template>
  <div class="icon-color col-span-full min-w-0" data-icon-color>
    <div class="icon-color__groups">
      <CFormGroup :label="iconLabel">
        <div class="flex flex-wrap gap-1 p-0.5" :data-test-id="`${iconTestId}s`">
          <button
            v-if="allowNoneIcon"
            type="button"
            :disabled="disabled"
            class="w-8 h-8 rounded-md text-base grid place-items-center border transition-[transform,box-shadow] duration-150 ease-out motion-safe:hover:-translate-y-0.5 hover:shadow-sm disabled:cursor-default disabled:hover:translate-y-0 disabled:hover:shadow-none"
            :class="
              !icon
                ? 'border-primary text-primary'
                : 'border-surface text-muted-color hover:bg-emphasis'
            "
            :aria-pressed="!icon"
            :aria-label="noneIconLabel"
            :title="noneIconLabel"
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
            class="w-8 h-8 rounded-md text-base grid place-items-center border transition-[transform,box-shadow] duration-150 ease-out motion-safe:hover:-translate-y-0.5 hover:shadow-sm disabled:cursor-default disabled:hover:translate-y-0 disabled:hover:shadow-none"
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
        <div class="flex flex-wrap items-center gap-1.5 p-0.5" :data-test-id="`${colorTestId}s`">
          <button
            v-for="name in colors"
            :key="name || 'none'"
            type="button"
            :disabled="disabled || colorDisabled"
            class="w-6 h-6 rounded-full inline-flex items-center justify-center transition-[transform,box-shadow] duration-150 ease-out motion-safe:hover:-translate-y-0.5 hover:shadow-sm disabled:cursor-default disabled:opacity-40 disabled:hover:translate-y-0 disabled:hover:shadow-none"
            :class="[
              name
                ? `${tile(name)} border border-transparent`
                : color
                  ? 'text-muted-color'
                  : 'text-primary',
              name && name === color ? 'ring-2 ring-primary' : '',
            ]"
            :aria-pressed="name === (color || '')"
            :aria-label="name || noneColorLabel"
            :title="name ? undefined : noneColorLabel"
            :data-test-id="`${colorTestId}-${name || 'none'}`"
            @click="$emit('update:color', name)"
          >
            <i v-if="!name" class="pi pi-ban !text-2xl !leading-none" data-swatch-strike />
          </button>
        </div>
      </CFormGroup>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { HUE_NAMES, isHue, tile } from '../../utils/hues'
import CFormGroup from './CFormGroup.vue'

// An icon and the palette hue it is drawn in, picked as two form groups side
// by side where the picker itself is at least 34rem wide, else one above the
// other — its own width, not the screen's, so a narrow pane or panel stacks
// them: a grid of `icons`, the picked one on its hue's tile, and a row of the
// palette's hues. It spans its parent's grid; picked with no hue, its icon is
// bare, as tiles draw it.
// `allowNoneIcon` and `allowNoneColor` add a "none" choice, which reads as '';
// each "none" choice is shaped like its neighbours and marked by a crossed
// circle: a bordered box among the icons, the circle itself among the swatches;
// muted, or in the selection's colour while picked.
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

<style scoped>
.icon-color {
  container-type: inline-size;
}
.icon-color__groups {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1rem;
}
@container (min-width: 34rem) {
  .icon-color__groups {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
