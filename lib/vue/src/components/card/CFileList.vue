<template>
  <ul
    v-if="files.length"
    class="file-list m-0 list-none overflow-hidden rounded-border border border-surface bg-surface p-0"
    :class="{ 'file-list-fill': fill, 'file-list-compact': compact }"
    data-file-list
  >
    <li
      v-for="(f, i) in files"
      :key="f.key"
      class="file-row flex items-start gap-1 border-surface pt-2 pb-1.5 ps-2.5 pe-1"
      :class="{ 'border-t': i > 0, 'cursor-pointer': opens(f) }"
      v-bind="rowAttrs?.(f)"
      @click="openRow(f, $event)"
    >
      <CEntityLabel
        class="flex-1"
        size="sm"
        tile="soft"
        :icon="lookOf(f).icon"
        :hue="lookOf(f).hue"
        v-bind="labelAttrs?.(f)"
      >
        <template v-if="f.thumbnail" #icon>
          <img :src="f.thumbnail" alt="" class="h-full w-full rounded-lg object-cover" />
        </template>
        <template #title>
          <button
            v-if="openable?.(f)"
            type="button"
            class="file-open text-start font-medium break-words"
            :aria-label="openLabel?.(f)"
            v-bind="nameAttrs?.(f)"
            @click="emit('open', f)"
          >
            {{ f.name }}
          </button>
          <a
            v-else-if="hrefOf?.(f)"
            :href="hrefOf(f)"
            target="_blank"
            rel="noopener noreferrer"
            class="file-open font-medium text-color break-words"
            v-bind="nameAttrs?.(f)"
          >
            {{ f.name }}
          </a>
          <span v-else class="font-medium break-words" v-bind="nameAttrs?.(f)">
            {{ f.name }}
          </span>
        </template>
        <template v-if="captionOf(f) || $slots.caption" #subtitle>
          <slot name="caption" :file="f" :text="captionOf(f)">{{ captionOf(f) }}</slot>
        </template>
      </CEntityLabel>
      <div v-if="$slots.actions" class="flex min-h-8 shrink-0 items-center gap-1" data-file-actions>
        <slot name="actions" :file="f" />
      </div>
    </li>
  </ul>
</template>

<script setup lang="ts" generic="T extends FileListItem">
import CEntityLabel from './CEntityLabel.vue'
import { fileLook, fileSize, fileType, type FileListItem } from '../../utils/files'

// Files as one bordered list, as wide as its longest name needs within
// 18–40 rem and its column (`fill`: the column's whole width; `compact`: a
// table cell's, never under 16 rem), a row each: the file's family as a soft tile
// (or its picture, given a thumbnail), its whole name, its type and size
// beneath, and whatever the place offers at the row's end (download, ✕, a
// status). A name `openable` says yes to is a button that emits `open`; one
// `hrefOf` gives an address is a link to it. A click anywhere else on such a
// row opens it the same way; the row's actions keep their own clicks.
defineOptions({ name: 'CFileList' })

const props = defineProps<{
  files: T[]
  openable?: (_file: T) => boolean
  openLabel?: (_file: T) => string
  // A name that opens its file in a tab of its own, as a link.
  hrefOf?: (_file: T) => string
  rowAttrs?: (_file: T) => Record<string, unknown>
  labelAttrs?: (_file: T) => Record<string, unknown>
  nameAttrs?: (_file: T) => Record<string, unknown>
  // The reader's locale for sizes, and their word for a file of no known type.
  locale?: string
  unknownType?: string
  fill?: boolean
  compact?: boolean
}>()

const emit = defineEmits<{ open: [file: T] }>()

defineSlots<{
  caption?: (_props: { file: T; text: string }) => any
  actions?: (_props: { file: T }) => any
}>()

const lookOf = (f: T) => fileLook(f.name, f.mimetype)

const opens = (f: T) => !!props.openable?.(f) || !!props.hrefOf?.(f)

// A click on the row outside its name and actions, and not the end of a
// text selection.
function openRow(f: T, e: MouseEvent) {
  const target = e.target as HTMLElement | null
  if (target?.closest('a, button, input, [data-file-actions]')) return
  if (window.getSelection()?.toString()) return
  if (props.openable?.(f)) emit('open', f)
  else if (props.hrefOf?.(f)) window.open(props.hrefOf(f), '_blank', 'noopener')
}

function captionOf(f: T) {
  const type = fileType(f.name, f.mimetype, props.unknownType || '')
  const size = Number(f.size) > 0 ? fileSize(Number(f.size), props.locale || undefined) : ''
  return [type, size].filter(Boolean).join(' · ')
}
</script>

<style scoped>
.file-list {
  width: fit-content;
  min-width: min(100%, 18rem);
  max-width: min(100%, var(--file-list-max, 40rem));
}
.file-list-fill {
  width: 100%;
  max-width: 100%;
}
.file-list-compact {
  min-width: 16rem;
}
.file-row:hover {
  background: color-mix(in srgb, var(--p-text-color) 6%, transparent);
}
.file-open:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 2px;
  border-radius: 2px;
}
@media (max-width: 480px) {
  .file-row {
    padding: 0.4375rem 0.125rem 0.3125rem 0.5rem;
  }
}
</style>
