<template>
  <CInputIconColor
    :icon="icon || ''"
    :color="color || ''"
    :icons="ITEM_ICONS"
    :icon-label="iconLabel ?? t('navigation.tile.icon')"
    :color-label="t('navigation.tile.color')"
    allow-none-icon
    :none-icon-label="noneIconLabel || t('navigation.tile.noIcon')"
    :none-color-label="noneColorLabel || t('navigation.tile.noColor')"
    :disabled="disabled"
    :color-disabled="colorNeedsIcon && !icon"
    :color-disabled-hint="t('navigation.tile.colorNeedsIcon')"
    :icon-test-id="`${testId}-icon`"
    :color-test-id="`${testId}-color`"
    @update:icon="emit('update:icon', $event)"
    @update:color="emit('update:color', $event)"
  />
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ITEM_ICONS } from '../../utils/itemIcons'
import CInputIconColor from './CInputIconColor.vue'

// The icon and colour of any resource's tile, wherever the resource is shown;
// the one picker, offering the one list.
defineOptions({ name: 'CItemTileInput' })

defineProps({
  icon: { type: String, default: '' },
  color: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  // A colour that means nothing without an icon of its own, as on a page.
  colorNeedsIcon: { type: Boolean, default: false },
  testId: { type: String, default: 'item' },
  // The icon grid's own label; empty where a heading above already names it.
  iconLabel: { type: String, default: undefined },
  // What picking no icon or no colour draws, where it is not the kind's own.
  noneIconLabel: { type: String, default: '' },
  noneColorLabel: { type: String, default: '' },
})

const emit = defineEmits<{
  (_e: 'update:icon', _v: string): void
  (_e: 'update:color', _v: string): void
}>()

const { t } = useI18n()
</script>
