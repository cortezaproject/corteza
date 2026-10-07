<template>
  <div
    class="flex flex-wrap items-center gap-0.5"
    role="toolbar"
    :aria-label="t('markdown.toolbar.label')"
    data-test-id="markdown-toolbar"
  >
    <Button
      v-for="a in ACTIONS"
      :key="a.key"
      v-tooltip.top="t(`markdown.toolbar.${a.key}`)"
      :aria-label="t(`markdown.toolbar.${a.key}`)"
      text
      size="small"
      severity="secondary"
      :disabled="disabled"
      :data-test-id="`markdown-toolbar-${a.key}`"
      @mousedown.prevent
      @click="apply(a)"
    >
      <template #icon><FontAwesomeIcon :icon="a.icon" /></template>
    </Button>
  </div>
</template>

<script setup lang="ts">
import { nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'
import {
  faBold,
  faHeading,
  faItalic,
  faLink,
  faListOl,
  faListUl,
  faQuoteRight,
} from '@fortawesome/free-solid-svg-icons'
import { insertLink, prefixLines, wrapSelection, type MarkdownEdit } from '../../utils/markdownEdit'

// Formatting buttons for a text box that holds Markdown: each writes the
// Markdown a person would have typed around the selection, then puts the
// selection back in the box. `target` returns the text box to edit.
defineOptions({ name: 'CMarkdownToolbar' })

const props = defineProps<{
  modelValue: string
  target: () => HTMLTextAreaElement | null | undefined
  disabled?: boolean
}>()

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()

const LIST = /^(\d+\.|[-*+]) /

type Action = {
  key: string
  icon: typeof faBold
  edit: (text: string, start: number, end: number) => MarkdownEdit
}

const ACTIONS: Action[] = [
  {
    key: 'heading',
    icon: faHeading,
    edit: (s, a, b) => prefixLines(s, a, b, () => '## ', /^#{1,6} /),
  },
  {
    key: 'bold',
    icon: faBold,
    edit: (s, a, b) => wrapSelection(s, a, b, '**', t('markdown.toolbar.boldText')),
  },
  {
    key: 'italic',
    icon: faItalic,
    edit: (s, a, b) => wrapSelection(s, a, b, '_', t('markdown.toolbar.italicText')),
  },
  {
    key: 'bulletList',
    icon: faListUl,
    edit: (s, a, b) => prefixLines(s, a, b, () => '- ', /^[-*+] /, LIST),
  },
  {
    key: 'numberedList',
    icon: faListOl,
    edit: (s, a, b) => prefixLines(s, a, b, i => `${i + 1}. `, /^\d+\. /, LIST),
  },
  { key: 'quote', icon: faQuoteRight, edit: (s, a, b) => prefixLines(s, a, b, () => '> ', /^> /) },
  {
    key: 'link',
    icon: faLink,
    edit: (s, a, b) => insertLink(s, a, b, t('markdown.toolbar.linkText')),
  },
]

async function apply(a: Action) {
  const box = props.target()
  const text = props.modelValue || ''
  const start = box ? box.selectionStart : text.length
  const end = box ? box.selectionEnd : text.length
  const e = a.edit(text, start, end)
  emit('update:modelValue', e.text)
  await nextTick()
  if (!box) return
  box.focus()
  box.setSelectionRange(e.start, e.end)
}
</script>
