<template>
  <CInputIconColor
    :icon="icon || ''"
    :color="color || ''"
    :icons="ITEM_ICONS"
    :icon-label="iconLabel ?? $t('navigation.tile.icon')"
    :color-label="$t('navigation.tile.color')"
    allow-none-icon
    :none-icon-label="$t('navigation.tile.noIcon')"
    :none-color-label="$t('navigation.tile.noColor')"
    :disabled="disabled"
    :color-disabled="colorNeedsIcon && !icon"
    :color-disabled-hint="$t('navigation.tile.colorNeedsIcon')"
    :icon-test-id="`${testId}-icon`"
    :color-test-id="`${testId}-color`"
    @update:icon="$emit('update:icon', $event)"
    @update:color="$emit('update:color', $event)"
  />
</template>

<script setup>
import { ITEM_ICONS, components } from '@planetcrust/human-vue'

// The icon and colour of any resource's tile, wherever the resource is shown;
// the one picker, offering the one list. Tiles draw what is picked here: no
// icon draws no tile, and an icon with no colour is drawn bare.
const { CInputIconColor } = components

defineProps({
  icon: { type: String, default: '' },
  color: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // A colour that means nothing without an icon of its own, as on a page.
  colorNeedsIcon: { type: Boolean, default: false },
  testId: { type: String, default: 'item' },
  // The icon grid's own label; empty where a heading above already names it.
  iconLabel: { type: String, default: undefined },
})

defineEmits(['update:icon', 'update:color'])
</script>
