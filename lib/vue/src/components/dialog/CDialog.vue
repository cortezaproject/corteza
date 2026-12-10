<template>
  <Dialog :header="title" modal :draggable="false" :style="sizeStyle" :data-dialog-size="size">
    <template v-for="(_, slot) in $slots" #[slot]="scope">
      <slot :name="slot" v-bind="scope ?? {}" />
    </template>
  </Dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { DIALOG_WIDTHS, type DialogSize } from './dialogSizes'

// The dialog shell: a modal titled by `title`, one of five widths or as wide
// as its content (`fit`), never wider than the screen, and not draggable. Everything else (v-model:visible, @hide, pt,
// closable, the #footer of small buttons, cancel before the primary action)
// passes through to PrimeVue's Dialog.
defineOptions({ name: 'CDialog' })

const props = withDefaults(defineProps<{ title?: string; size?: DialogSize }>(), {
  title: undefined,
  size: 'md',
})

const sizeStyle = computed(() => {
  if (props.size === 'full') return { width: '90vw', height: '90vh' }
  if (props.size === 'fit')
    return {
      width: 'fit-content',
      minWidth: `min(${DIALOG_WIDTHS.sm}, 95vw)`,
      maxWidth: '95vw',
      maxHeight: '95vh',
    }
  return { width: `min(${DIALOG_WIDTHS[props.size] ?? DIALOG_WIDTHS.md}, 95vw)` }
})
</script>
