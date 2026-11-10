<template>
  <CIconTile
    v-if="image"
    hue="gray"
    tile="soft"
    :size="size"
    class="overflow-hidden"
    data-test-id="namespace-tile"
    data-namespace-tile="logo"
  >
    <img :src="image" alt="" class="w-full h-full object-contain" />
  </CIconTile>
  <CIconTile
    v-else-if="icon"
    :icon="icon"
    :hue="hue"
    :tile="lift ? 'soft' : 'solid'"
    :lift="lift"
    :size="size"
    data-test-id="namespace-tile"
    data-namespace-tile="icon"
  />
  <CIconTile
    v-else
    hue="gray"
    tile="soft"
    :size="size"
    class="font-bold"
    :class="TEXT[size]"
    data-test-id="namespace-tile"
    data-namespace-tile="initials"
  >
    {{ initials }}
  </CIconTile>
</template>

<script setup>
import { components, isHue, resourceKind, useBrandLogo } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { namespaceIcon, namespaceInitials } from '../utils/namespaceTile'

// A namespace's tile wherever it is named: its logo when it shows one, else
// the icon and colour it picked, else its initials.
const { CIconTile } = components

const props = defineProps({
  namespace: { type: Object, default: null },
  size: { type: String, default: 'md' },
  // Inside something clickable: the icon tile rests soft and fills on hover.
  lift: { type: Boolean, default: false },
})

const TEXT = { xs: 'text-[0.5rem]', sm: 'text-xs', md: 'text-sm' }

const mainLogo = useBrandLogo('main')

const image = computed(() =>
  props.namespace?.meta?.logoEnabled ? props.namespace.meta.logo || mainLogo.value : '',
)

const hue = computed(() => {
  const color = props.namespace?.meta?.color
  return isHue(color) ? color : resourceKind('compose:namespace')?.hue || 'gray'
})

const icon = computed(() => namespaceIcon(props.namespace))

const initials = computed(() => namespaceInitials(props.namespace))
</script>
