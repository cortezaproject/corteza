<template>
  <div
    class="c-markdown-editor border border-surface rounded-border min-w-0"
    :class="{ 'opacity-60': disabled }"
  >
    <div
      v-if="editor && !disabled"
      class="flex flex-wrap items-center gap-0.5 p-1 border-b border-surface"
      role="toolbar"
      :aria-label="t('markdown.toolbar.label')"
      data-test-id="markdown-toolbar"
    >
      <Button
        v-for="a in ACTIONS"
        :key="a.key"
        v-tooltip.top="t(`markdown.toolbar.${a.key}`)"
        :aria-label="t(`markdown.toolbar.${a.key}`)"
        :aria-pressed="a.active() ? 'true' : 'false'"
        text
        size="small"
        :severity="a.active() ? 'primary' : 'secondary'"
        :data-test-id="`markdown-toolbar-${a.key}`"
        @mousedown.prevent
        @click="a.run()"
      >
        <template #icon><FontAwesomeIcon :icon="a.icon" /></template>
      </Button>
    </div>

    <div
      v-if="linking"
      class="flex flex-wrap items-center gap-2 p-2 border-b border-surface"
      data-test-id="markdown-link-form"
    >
      <InputText
        ref="linkInput"
        v-model="linkUrl"
        size="small"
        class="flex-1 min-w-0"
        :placeholder="t('markdown.toolbar.linkPlaceholder')"
        data-test-id="markdown-link-url"
        @keydown.enter.prevent="setLink"
        @keydown.esc.prevent="linking = false"
      />
      <Button
        size="small"
        :label="t('markdown.toolbar.linkApply')"
        data-test-id="markdown-link-apply"
        @click="setLink"
      />
      <Button
        size="small"
        text
        severity="secondary"
        :label="t('general.label.cancel')"
        @click="linking = false"
      />
    </div>

    <EditorContent
      v-if="editor"
      :editor="editor"
      class="c-markdown-editor-content p-3"
      :class="$attrs.class"
      :style="{ minHeight: `${Math.max(Number(rows) || 3, 2) * 1.6}rem` }"
    />
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useAttrs, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { EditorContent, useEditor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Placeholder from '@tiptap/extension-placeholder'
import { Markdown } from '@tiptap/markdown'
import { KeepCharacters } from './keepCharacters'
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

// A long text people write formatted — headings, bold, italic, lists, quotes
// and links from the toolbar or the usual shortcuts — and that is kept as
// Markdown: v-model reads and writes Markdown, so what Claude and the API
// read is what was written here. Text written elsewhere is tidied the first
// time it is changed here (list spacing, markers), never reworded.
// A class goes to the editing area, and data-test-id and aria-label to the
// editable element itself, where a test or a screen reader finds the text.
defineOptions({ name: 'CMarkdownEditor', inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    modelValue?: string
    placeholder?: string
    disabled?: boolean
    rows?: number | string
  }>(),
  { modelValue: '', placeholder: '', disabled: false, rows: 3 },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const { t } = useI18n()
const attrs = useAttrs()

// The Markdown last sent out, so the model coming back with it is not loaded
// again over what is being typed.
let sent: string | null = null

const editor = useEditor({
  extensions: [
    StarterKit.configure({
      heading: { levels: [2, 3] },
      link: { openOnClick: false },
    }),
    Placeholder.configure({ placeholder: () => props.placeholder }),
    Markdown,
    KeepCharacters,
  ],
  content: props.modelValue || '',
  contentType: 'markdown',
  editorProps: {
    attributes: Object.fromEntries(
      ['id', 'data-test-id', 'aria-label']
        .filter(k => attrs[k] !== undefined)
        .map(k => [k, String(attrs[k])]),
    ),
  },
  editable: !props.disabled,
  onUpdate: ({ editor: e }) => {
    sent = e.isEmpty ? '' : e.getMarkdown().replace(/\n+$/, '')
    emit('update:modelValue', sent)
  },
})

watch(
  () => props.modelValue,
  val => {
    if (!editor.value || val === sent) return
    sent = null
    editor.value.commands.setContent(val || '', { contentType: 'markdown', emitUpdate: false })
  },
)

watch(
  () => props.disabled,
  off => editor.value?.setEditable(!off),
)

onBeforeUnmount(() => editor.value?.destroy())

const chain = () => editor.value!.chain().focus()
const is = (name: string, attrs?: Record<string, unknown>) => !!editor.value?.isActive(name, attrs)

const linking = ref(false)
const linkUrl = ref('')
const linkInput = ref<{ $el: HTMLInputElement } | null>(null)

async function toggleLink() {
  if (is('link')) {
    chain().unsetLink().run()
    return
  }
  linkUrl.value = 'https://'
  linking.value = true
  await nextTick()
  linkInput.value?.$el.focus()
}

function setLink() {
  const href = linkUrl.value.trim()
  linking.value = false
  if (!href || href === 'https://') return
  const { empty } = editor.value!.state.selection
  if (empty) {
    chain()
      .insertContent({ type: 'text', text: href, marks: [{ type: 'link', attrs: { href } }] })
      .run()
  } else {
    chain().extendMarkRange('link').setLink({ href }).run()
  }
}

type Action = { key: string; icon: typeof faBold; active: () => boolean; run: () => void }

const ACTIONS: Action[] = [
  {
    key: 'heading',
    icon: faHeading,
    active: () => is('heading'),
    run: () => chain().toggleHeading({ level: 2 }).run(),
  },
  { key: 'bold', icon: faBold, active: () => is('bold'), run: () => chain().toggleBold().run() },
  {
    key: 'italic',
    icon: faItalic,
    active: () => is('italic'),
    run: () => chain().toggleItalic().run(),
  },
  {
    key: 'bulletList',
    icon: faListUl,
    active: () => is('bulletList'),
    run: () => chain().toggleBulletList().run(),
  },
  {
    key: 'numberedList',
    icon: faListOl,
    active: () => is('orderedList'),
    run: () => chain().toggleOrderedList().run(),
  },
  {
    key: 'quote',
    icon: faQuoteRight,
    active: () => is('blockquote'),
    run: () => chain().toggleBlockquote().run(),
  },
  { key: 'link', icon: faLink, active: () => is('link'), run: () => void toggleLink() },
]
</script>

<style>
/* Text in the form field's colour, as every other input draws it. */
.c-markdown-editor-content {
  color: var(--p-form-field-color);
}

.c-markdown-editor-content .tiptap {
  outline: none;
  min-height: inherit;
}

.c-markdown-editor-content .tiptap > * + * {
  margin-top: 0.5rem;
}

.c-markdown-editor-content .tiptap h2 {
  font-size: 1.125rem;
  font-weight: 600;
}

.c-markdown-editor-content .tiptap h3 {
  font-size: 1rem;
  font-weight: 600;
}

.c-markdown-editor-content .tiptap ul {
  list-style: disc;
  padding-inline-start: 1.5rem;
}

.c-markdown-editor-content .tiptap ol {
  list-style: decimal;
  padding-inline-start: 1.5rem;
}

.c-markdown-editor-content .tiptap blockquote {
  border-inline-start: 3px solid var(--p-content-border-color);
  padding-inline-start: 0.75rem;
  color: var(--p-text-muted-color);
}

.c-markdown-editor-content .tiptap a {
  color: var(--p-primary-color);
  text-decoration: underline;
}

/* Inline code as rendered Markdown shows it (rt-content.css). */
.c-markdown-editor-content .tiptap code {
  background-color: var(--p-content-hover-background);
  border-radius: 0.4rem;
  color: var(--p-text-color, #1e293b);
  font-size: 0.85rem;
  padding: 0.25em 0.3em;
}

.c-markdown-editor-content .tiptap p.is-editor-empty:first-child::before {
  color: var(--p-text-muted-color);
  content: attr(data-placeholder);
  float: inline-start;
  height: 0;
  pointer-events: none;
}
</style>
