<template>
  <CInputIconColor
    :icon="icon || ''"
    :color="color || ''"
    :icons="ITEM_ICONS"
    :icon-label="$t('navigation.tile.icon')"
    :color-label="$t('navigation.tile.color')"
    allow-none-icon
    :none-icon-label="$t('navigation.tile.noIcon')"
    :none-color-label="$t('navigation.tile.noColor')"
    :disabled="disabled"
    icon-test-id="item-icon"
    color-test-id="item-color"
    @update:icon="$emit('update:icon', $event)"
    @update:color="$emit('update:color', $event)"
  />
</template>

<script setup>
import { ITEM_ICONS, components } from '@planetcrust/human-vue'

// The icon and colour of an agent's, chatbot's, TAQ's or workflow's tile in
// its section's navigation; none of either draws the kind's icon in the
// concern's colour.
const { CInputIconColor } = components

defineProps({
  icon: { type: String, default: '' },
  color: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

defineEmits(['update:icon', 'update:color'])
</script>
