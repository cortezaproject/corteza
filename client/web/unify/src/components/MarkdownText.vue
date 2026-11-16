<template>
  <div
    class="markdown-text rt-content whitespace-normal break-words"
    :class="{ 'markdown-excerpt': excerpt }"
    v-html="html"
  />
</template>

<script setup>
import { renderMarkdown } from '@planetcrust/human-js'
import { computed } from 'vue'

// Text someone wrote in Markdown, shown rendered; the HTML is sanitised. As an
// excerpt it is the opening of the text on a card, fading out where it is cut.
// Without html, raw HTML in the source shows as the text it is.
const props = defineProps({
  source: { type: String, default: '' },
  excerpt: { type: Boolean, default: false },
  html: { type: Boolean, default: true },
})

const html = computed(() => renderMarkdown(props.source || '', { html: props.html }))
</script>

<style scoped>
.markdown-text :deep(p + p),
.markdown-text :deep(ul),
.markdown-text :deep(ol) {
  margin-top: 0.75rem !important;
}

.markdown-text :deep(ul),
.markdown-text :deep(ol) {
  padding-inline-start: 1.25rem;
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

.markdown-excerpt {
  max-height: 8.5rem;
  overflow: hidden;
  mask-image: linear-gradient(to bottom, black 65%, transparent);
}

.markdown-excerpt :deep(h1),
.markdown-excerpt :deep(h2),
.markdown-excerpt :deep(h3) {
  font-size: inherit;
  margin-top: 0.5rem;
  margin-bottom: 0.25rem;
}

.markdown-excerpt > :deep(:first-child) {
  margin-top: 0;
}
</style>
