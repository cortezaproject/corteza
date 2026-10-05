<template>
  <div class="markdown-text rt-content whitespace-normal break-words" v-html="html" />
</template>

<script setup>
import { renderMarkdown } from '@planetcrust/human-js'
import { computed } from 'vue'

// Text someone wrote in Markdown, shown rendered; the HTML is sanitised.
const props = defineProps({
  source: { type: String, default: '' },
})

const html = computed(() => renderMarkdown(props.source || ''))
</script>

<style scoped>
.markdown-text :deep(p + p),
.markdown-text :deep(ul),
.markdown-text :deep(ol) {
  margin-top: 0.75rem !important;
}

.markdown-text :deep(ul),
.markdown-text :deep(ol) {
  padding-left: 1.25rem;
}

.markdown-text :deep(ul) {
  list-style: disc;
}

.markdown-text :deep(ol) {
  list-style: decimal;
}

.markdown-text :deep(h1),
.markdown-text :deep(h2),
.markdown-text :deep(h3) {
  margin-top: 1.25rem;
  margin-bottom: 0.5rem;
  font-weight: 600;
}

.markdown-text :deep(a) {
  text-decoration: underline;
}
</style>
