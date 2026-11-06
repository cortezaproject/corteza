<template>
  <div class="flex flex-col gap-4" :data-test-id="`${testId}-tile`">
    <CFormGroup :label="$t('navigation.tile.label')">
      <CSegmented
        :options="modes"
        :model-value="mode"
        :disabled="disabled"
        :test-id="`${testId}-tile-mode`"
        @update:model-value="$emit('update:mode', $event)"
      />
    </CFormGroup>

    <ItemTileInput
      v-if="mode === 'icon'"
      :icon="icon"
      :color="color"
      :disabled="disabled"
      :test-id="testId"
      icon-label=""
      @update:icon="$emit('update:icon', $event)"
      @update:color="$emit('update:color', $event)"
    />

    <CFileDropZone
      v-else
      accept="image/*"
      :uploading="logoUploading"
      :error="logoError"
      :preview-url="logoUrl"
      :clearable="logoClearable"
      :disabled="disabled"
      :drop-label="$t('navigation.tile.logoDrop')"
      :label="$t('navigation.tile.logo')"
      compact
      preview-max-width="100%"
      preview-max-height="200px"
      :data-test-id="`${testId}-logo`"
      @select="$emit('logo-select', $event)"
      @clear="$emit('logo-clear')"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ItemTileInput from '@/components/ItemTileInput.vue'

// What a resource with a logo shows on its tile: a preset icon in a colour, or
// its logo. Only the setter of the one chosen is on screen; the other keeps its
// value. The upload itself is the editor's, through logo-select and logo-clear.
const { CFileDropZone, CSegmented } = components

defineProps({
  mode: { type: String, default: 'icon' },
  icon: { type: String, default: '' },
  color: { type: String, default: '' },
  logoUrl: { type: String, default: '' },
  logoClearable: { type: Boolean, default: false },
  logoUploading: { type: Boolean, default: false },
  logoError: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'item' },
})

defineEmits(['update:mode', 'update:icon', 'update:color', 'logo-select', 'logo-clear'])

const { t } = useI18n()

const modes = computed(() => [
  { label: t('navigation.tile.useIcon'), value: 'icon', icon: 'pi pi-th-large' },
  { label: t('navigation.tile.useLogo'), value: 'logo', icon: 'pi pi-image' },
])
</script>
