<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-md border border-surface px-2 py-1 text-xs text-color whitespace-normal break-words"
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
// kind's icon in its hue; `icon` and `hue` override it.
defineOptions({ name: 'CTypeChip' })

const props = withDefaults(
  defineProps<{ icon?: string; label?: string; resource?: string; hue?: string }>(),
  { icon: '', label: '', resource: '', hue: '' },
)

const kind = computed(() => resourceKind(props.resource))
const glyph = computed(() => props.icon || kind.value?.icon || '')
const tint = computed(() => {
  const name = props.hue || kind.value?.hue
  return isHue(name) ? hueOf(name).text : 'text-muted-color'
})
</script>
