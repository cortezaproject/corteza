<template>
  <span
    v-if="connector"
    class="relative inline-grid shrink-0"
    :data-taq-tile="logoShown ? 'logo' : 'initial'"
  >
    <CIconTile
      v-if="logoShown"
      :size="size"
      class="!bg-white ring-1 ring-inset ring-slate-300 dark:ring-slate-600"
    >
      <img :src="logoSrc" :alt="connector.name" :class="LOGO[size]" @error="failed = true" />
    </CIconTile>
    <CIconTile v-else :hue="hueForName(connector.name)" :size="size">
      <span class="font-semibold leading-none" data-taq-initial>{{ initial }}</span>
    </CIconTile>
    <span
      v-if="badge"
      class="absolute -right-[2px] -bottom-[2px] grid place-items-center rounded ring-[1.5px] ring-white dark:ring-surface-900"
      :class="[BADGE[size].box, hueOf(hue).solid]"
      data-taq-badge
    >
      <i :class="['pi pi-' + badge, BADGE[size].glyph]" aria-hidden="true" />
    </span>
  </span>
  <CIconTile
    v-else-if="logo"
    :size="size"
    class="!bg-white ring-1 ring-inset ring-slate-300 dark:ring-slate-600"
    data-taq-tile="logo"
  >
    <TaqIcon :icon="icon" :fallback="fallback" :class="LOGO_ICON[size]" />
  </CIconTile>
  <CIconTile
    v-else
    :icon="'pi pi-' + glyph"
    :hue="hue"
    :tile="solid ? 'solid' : 'soft'"
    :lift="lift && !solid"
    :size="size"
    :data-taq-tile="solid ? 'solid' : 'soft'"
  />
</template>

<script setup>
import CIconTile from '@planetcrust/human-vue/src/components/card/CIconTile.vue'
import { hue as hueOf, hueForName } from '@planetcrust/human-vue/src/utils/hues'
import { brandIconUrl } from '@planetcrust/human-js/src/automation/types/icon'
import { computed, ref, watch } from 'vue'
import TaqIcon from './TaqIcon.vue'

// A TAQ step, trigger or category as an icon tile in its category's hue: soft
// at rest, solid while it is the one picked or selected, lifting to solid on
// a `group` hover when `lift` is set. A connector's (`connector`: its name and
// logo) shows its logo on a white tile, or its initial on the hue fixed to its
// name when it has none or the logo fails to load; a step of it carries its
// own glyph (`icon`) as a corner badge in `hue`.

const props = defineProps({
  icon: { type: Object, default: undefined },
  fallback: { type: Object, default: undefined },
  hue: { type: String, default: 'orange' },
  solid: { type: Boolean, default: false },
  lift: { type: Boolean, default: false },
  size: { type: String, default: 'md' },
  connector: { type: Object, default: undefined },
})

const LOGO_ICON = { md: 'text-xl', sm: 'text-base', xs: 'text-[0.7rem]' }
const LOGO = { md: 'w-6 h-6', sm: 'w-5 h-5', xs: 'w-3 h-3' }
// The badge and its glyph; the glyph is sized on the icon itself, as the
// icon font sets its own size.
const BADGE = {
  md: { box: 'w-[18px] h-[18px]', glyph: 'block !text-[10px] !leading-none' },
  sm: { box: 'w-[14px] h-[14px]', glyph: 'block !text-[8px] !leading-none' },
}

const resolved = computed(() => props.icon ?? props.fallback)
const logo = computed(() => !!resolved.value && resolved.value.type !== 'name')
const glyph = computed(() => resolved.value?.value || 'cog')

const failed = ref(false)
const connectorLogo = computed(() => props.connector?.logo)
watch(connectorLogo, () => (failed.value = false))

const logoSrc = computed(() => {
  const l = connectorLogo.value
  if (!l || l.type === 'name' || !l.value) return ''
  return l.type === 'brand' ? brandIconUrl(l.value) : l.value
})
const logoShown = computed(() => !!logoSrc.value && !failed.value)
const initial = computed(() => (props.connector?.name || '?').trim().charAt(0).toUpperCase())
const badge = computed(() =>
  BADGE[props.size] && props.icon?.type === 'name' ? props.icon.value : '',
)
</script>
