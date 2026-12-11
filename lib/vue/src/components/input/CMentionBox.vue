<template>
  <div class="c-mention-box" data-testid="mention-box">
    <EditorContent :editor="editor" class="c-mention-box-content rt-content" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, watch, type PropType } from 'vue'
import { Editor, EditorContent, VueNodeViewRenderer } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Mention from '@tiptap/extension-mention'
import Placeholder from '@tiptap/extension-placeholder'
import CMentionBoxChip from './CMentionBox/CMentionBoxChip.vue'
import { mentionText, type MentionAvatar, type MentionPick } from '../../utils/mentions'
import { textToNodes } from './CMentionBox/content'

// A message box whose text is plain Markdown and whose picked mentions are
// chips drawn as the sent message draws them. Its value is the text, each chip
// written "@Name", the way a textarea would hold it; `picks` says which
// "@Name"s are chips. Nothing typed turns into formatting. `field` stands in
// for a textarea (selectionStart, selectionEnd, setSelectionRange, focus,
// value) in text offsets, so the @ list and the ":" list work over it as they
// do over a textarea. Enter and the other keys are the host's: it listens on
// the box with a capture listener and stops what it handles.
defineOptions({ name: 'CMentionBox' })

const text = defineModel<string>({ default: '' })

const props = defineProps({
  picks: {
    type: Array as PropType<MentionPick[]>,
    default: () => [],
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  label: {
    type: String,
    default: '',
  },
  // What a chip shows in front of its name; null draws "@Name".
  faceOf: {
    type: Function as PropType<(_userID: string) => MentionAvatar | null | undefined>,
    default: () => null,
  },
  // Lines shown before the box scrolls.
  maxRows: {
    type: Number,
    default: 6,
  },
  // The list open over the box, for its aria wiring.
  activeDescendant: {
    type: String,
    default: '',
  },
  controls: {
    type: String,
    default: '',
  },
})

const emit = defineEmits<{
  // the text or the caret moved
  (_e: 'caret'): void
  (_e: 'blur'): void
  // files pasted into the box
  (_e: 'paste-files', _files: File[]): void
}>()

// The text the editor holds, as last read from it or put into it.
let shown = ''

// A document node, as the editor holds it.
type PMNode = Editor['state']['doc']

// The length one node stands for in the text.
const lengthOf = (n: PMNode) =>
  n.isText
    ? (n.text || '').length
    : n.type.name === 'mention'
      ? mentionText(String(n.attrs.label ?? '')).length
      : 1

function readText(doc: PMNode): string {
  let out = ''
  doc.forEach((para: PMNode, _o: number, i: number) => {
    if (i) out += '\n'
    para.forEach((n: PMNode) => {
      if (n.isText) out += n.text
      else if (n.type.name === 'mention') out += mentionText(String(n.attrs.label ?? ''))
      else if (n.type.name === 'hardBreak') out += '\n'
    })
  })
  return out
}

// A text offset as a position in the document; an offset inside a chip's
// "@Name" lands after the chip.
function posAt(offset: number): number {
  const para = editor.state.doc.firstChild
  if (!para) return 1
  let pos = 1
  let at = 0
  for (let i = 0; i < para.childCount; i++) {
    const n = para.child(i)
    const len = lengthOf(n)
    if (offset <= at + len) {
      if (n.isText) return pos + (offset - at)
      return offset === at ? pos : pos + n.nodeSize
    }
    at += len
    pos += n.nodeSize
  }
  return pos
}

// A position in the document as a text offset.
function offsetAt(pos: number): number {
  const para = editor.state.doc.firstChild
  if (!para) return 0
  let start = 1
  let at = 0
  for (let i = 0; i < para.childCount; i++) {
    const n = para.child(i)
    if (pos <= start) return at
    if (n.isText && pos < start + n.nodeSize) return at + (pos - start)
    at += lengthOf(n)
    start += n.nodeSize
  }
  return at
}

const editor = new Editor({
  editable: !props.disabled,
  extensions: [
    StarterKit.configure({
      blockquote: false,
      bold: false,
      bulletList: false,
      code: false,
      codeBlock: false,
      dropcursor: false,
      gapcursor: false,
      heading: false,
      horizontalRule: false,
      italic: false,
      listItem: false,
      listKeymap: false,
      link: false,
      orderedList: false,
      strike: false,
      underline: false,
      trailingNode: false,
    }),
    Placeholder.configure({ placeholder: () => props.placeholder }),
    Mention.extend<any>({
      addOptions() {
        return { ...this.parent?.(), faceOf: () => null }
      },
      addNodeView() {
        return VueNodeViewRenderer(CMentionBoxChip as any)
      },
    }).configure({
      HTMLAttributes: { class: 'mention' },
      // Backspace takes a chip whole, its @ included
      deleteTriggerWithBackspace: true,
      faceOf: (id: string) => props.faceOf(id),
      renderText: ({ node }: { node: PMNode }) =>
        mentionText(String(node.attrs.label ?? node.attrs.id ?? '')),
      // the @ list is the host's, so the extension's own never opens
      suggestion: { char: '@', allow: () => false },
    }),
  ],
  content: { type: 'doc', content: [{ type: 'paragraph' }] },
  editorProps: {
    attributes: {
      role: 'textbox',
      'aria-multiline': 'true',
      'data-testid': 'mention-box-input',
    },
    // Pasted text goes in as text, files to the host.
    handlePaste(_view, event) {
      const files = Array.from(event.clipboardData?.files || [])
      if (files.length) {
        event.preventDefault()
        emit('paste-files', files)
        return true
      }
      const pasted = event.clipboardData?.getData('text/plain') ?? ''
      event.preventDefault()
      const start = field.selectionStart
      const end = field.selectionEnd
      text.value = text.value.slice(0, start) + pasted + text.value.slice(end)
      const caret = start + pasted.length
      Promise.resolve().then(() => field.setSelectionRange(caret, caret))
      return true
    },
    // Only files are dropped on the box; the conversation takes them.
    handleDrop: (_view, event) => !(event as DragEvent).dataTransfer?.files?.length,
  },
  onUpdate: ({ editor: ed }) => {
    shown = readText(ed.state.doc)
    if (shown !== text.value) text.value = shown
    emit('caret')
  },
  onSelectionUpdate: () => emit('caret'),
  onBlur: () => emit('blur'),
})

// A textarea's caret and focus, in text offsets.
const field = {
  get value() {
    return text.value
  },
  get selectionStart() {
    return offsetAt(editor.state.selection.from)
  },
  get selectionEnd() {
    return offsetAt(editor.state.selection.to)
  },
  setSelectionRange(start: number, end: number) {
    editor.commands.setTextSelection({ from: posAt(start), to: posAt(end) })
  },
  focus(opts?: { preventScroll?: boolean }) {
    editor.view.focus()
    if (opts?.preventScroll === false) editor.commands.scrollIntoView()
  },
}

// Puts the text and its chips into the editor when they change from outside.
function show(value: string) {
  shown = value
  editor.commands.setContent(
    { type: 'doc', content: [{ type: 'paragraph', content: textToNodes(value, props.picks) }] },
    { emitUpdate: false },
  )
}
// The text changed from outside (a pick, an emoji, a draft, a send), or the
// picks did: the editor is drawn again, the caret kept where it was.
function redraw(value: string) {
  const caret = field.selectionStart
  const focused = editor.isFocused
  show(value)
  if (focused) {
    const at = Math.min(caret, value.length)
    field.setSelectionRange(at, at)
  }
}
watch(
  text,
  value => {
    if (value !== shown) redraw(value)
  },
  { immediate: true, flush: 'sync' },
)
watch(
  () => props.picks,
  () => redraw(text.value),
  { flush: 'sync' },
)

watch(
  () => props.disabled,
  off => editor.setEditable(!off),
)
watch(
  () => [props.label, props.activeDescendant, props.controls, props.disabled],
  () => {
    const el = editor.view.dom
    const set = (k: string, v: string) => (v ? el.setAttribute(k, v) : el.removeAttribute(k))
    set('aria-label', props.label)
    set('aria-activedescendant', props.activeDescendant)
    set('aria-controls', props.controls)
    set('aria-autocomplete', 'list')
    set('aria-disabled', props.disabled ? 'true' : '')
  },
  { immediate: true },
)

const maxRowsCss = computed(() => props.maxRows)

defineExpose({ field, editor })

onBeforeUnmount(() => editor.destroy())
</script>

<style scoped>
.c-mention-box :deep(.tiptap) {
  min-height: 35px;
  max-height: calc(v-bind(maxRowsCss) * 1.5rem + 1rem);
  overflow-y: auto;
  padding: 0.5rem 0;
  outline: none;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.5rem;
}
.c-mention-box :deep(.tiptap p) {
  margin: 0;
}
.c-mention-box :deep(.tiptap p.is-editor-empty:first-child::before) {
  content: attr(data-placeholder);
  float: inline-start;
  height: 0;
  pointer-events: none;
  color: var(--p-form-field-placeholder-color);
}
</style>
