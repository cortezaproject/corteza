<template>
  <span
    class="flex items-center justify-center rounded-md shrink-0 overflow-hidden"
    :class="[sizeClass, showImg ? LOGO_TILE : initialTile]"
  >
    <img
      v-if="showImg"
      :src="src"
      :alt="name || slug"
      class="w-2/3 h-2/3 object-contain"
      @error="failed = true"
    />
    <span v-else class="font-semibold" :class="textClass">{{ initial }}</span>
  </span>
</template>

<script setup>
import { computed, ref } from 'vue'
import { brandIconUrl } from '@planetcrust/human-js/src/automation/types/icon'
import { hueForName, tile } from '@planetcrust/human-vue/src/utils/hues'

const props = defineProps({
  // Brand slug from the catalog meta.icon (e.g. "google-sheets").
  icon: { type: String, default: '' },
  name: { type: String, default: '' },
  size: { type: String, default: 'md' }, // md | lg
})

const failed = ref(false)
const slug = computed(() => (props.icon || '').trim().toLowerCase())
const showImg = computed(() => !!slug.value && !failed.value)
const src = computed(() => brandIconUrl(slug.value))
const initial = computed(() => (props.name || slug.value || '?').charAt(0).toUpperCase())

const LOGO_TILE =
  'bg-surface-50 dark:bg-surface-800 border border-surface-200 dark:border-surface-700'
const sizeClass = computed(() => (props.size === 'lg' ? 'w-12 h-12' : 'w-10 h-10'))
const textClass = computed(() => (props.size === 'lg' ? 'text-xl' : 'text-base'))

// A connector without a logo: its initial on the hue fixed to its name.
const initialTile = computed(() => tile(hueForName(props.name || slug.value)))
</script>
