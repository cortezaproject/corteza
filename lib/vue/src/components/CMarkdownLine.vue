<template>
  <span class="c-markdown-line rt-content" v-html="html" @click="onClick" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { renderMarkdownInline } from '@planetcrust/human-js'

// A Markdown text as one line in a row, caption or picker option: bold,
// italics, code and links show, everything else runs together as text. The
// HTML is sanitised.
const props = defineProps<{ source?: string }>()

const html = computed(() => renderMarkdownInline(props.source || ''))

// A link opens on its own, without also clicking the row it sits in.
function onClick(e: MouseEvent) {
  if ((e.target as Element | null)?.closest?.('a')) e.stopPropagation()
}
</script>

<style scoped>
.c-markdown-line :deep(code) {
  font-size: 0.9em;
  padding: 0 0.25em;
}
</style>
