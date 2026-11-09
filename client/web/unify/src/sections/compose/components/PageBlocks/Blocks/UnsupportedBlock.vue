<template>
  <CEmptyState bare class="h-full justify-center">
    {{ text }}
  </CEmptyState>
</template>

<script setup>
// What stands in for a block whose kind has no renderer: a kind @Human removed
// says so by name, any other names its kind, and a block with no kind at all
// shows the caller's own text.
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEmptyState } = components

const REMOVED_KINDS = ['SocialFeed', 'Report']

const props = defineProps({
  kind: { type: String, default: '' },
  empty: { type: String, default: '' },
})

const { t } = useI18n()

const text = computed(() => {
  if (!props.kind) return props.empty
  if (REMOVED_KINDS.includes(props.kind)) return t(`block.unsupported.${props.kind}`)
  return t('block.unsupported.other', { kind: props.kind })
})
</script>
