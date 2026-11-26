<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-md border px-2 py-1 text-xs whitespace-normal break-words"
    :class="box"
  >
    <i v-if="glyph" :class="[glyph, tint]" class="text-[0.7rem] shrink-0" />
    <slot>{{ label }}</slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue as hueOf, isHue } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'

// A square chip naming what kind of thing something is: a field type, a
// record page's module. A state (Hidden, Draft, Active) is a rounded pill
// instead — CPill or a rounded Tag. `resource` (an RBAC type) supplies the
// kind's glyph, `icon` overrides it; `hue` tints the glyph. `filled` tints the
// whole chip in `hue`, for a link to another thing set beside plain chips.
// `brand` tints it in the theme's primary, for a thing @Human itself provides.
defineOptions({ name: 'CTypeChip' })

const props = withDefaults(
  defineProps<{
    icon?: string
    label?: string
    resource?: string
    hue?: string
    filled?: boolean
    brand?: boolean
  }>(),
  { icon: '', label: '', resource: '', hue: '', filled: false, brand: false },
)

const kind = computed(() => resourceKind(props.resource))
const glyph = computed(() => props.icon || kind.value?.icon || '')
const filledHue = computed(() => (props.filled && isHue(props.hue) ? hueOf(props.hue) : null))
const box = computed(() =>
  props.brand
    ? 'border-primary/30 bg-primary/10 text-primary font-semibold'
    : filledHue.value
      ? `${filledHue.value.bg} ${filledHue.value.border} ${filledHue.value.text} font-semibold`
      : 'border-surface text-color',
)
const tint = computed(() =>
  props.brand || filledHue.value
    ? ''
    : isHue(props.hue)
      ? hueOf(props.hue).text
      : 'text-muted-color',
)
</script>
