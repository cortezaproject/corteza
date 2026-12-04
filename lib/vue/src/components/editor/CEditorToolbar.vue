<template>
  <CPageHeader
    :title="title"
    :description="description"
    :icon="icon"
    :hue="hue"
    :resource="resource"
    data-editor-toolbar
  >
    <template v-if="$slots.tile" #tile>
      <slot name="tile" />
    </template>
    <template v-if="$slots.description || description" #description>
      <slot name="description">
        <CMarkdownLine :source="description" />
      </slot>
    </template>
    <template v-if="filled($slots.status) || endInHead()" #actions>
      <slot name="status" />
      <div v-if="endInHead()" class="flex flex-wrap items-center gap-2" data-toolbar-part="end">
        <slot name="end" />
      </div>
    </template>
    <template v-if="filled($slots.default)" #toolbar>
      <div
        class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 w-full border-t border-surface"
        data-toolbar-part="band"
      >
        <div class="flex flex-wrap items-center gap-2" data-toolbar-part="start">
          <slot />
        </div>
        <div
          v-if="filled($slots.end)"
          class="ms-auto flex flex-wrap items-center gap-2"
          data-toolbar-part="end"
        >
          <slot name="end" />
        </div>
      </div>
    </template>
  </CPageHeader>
</template>

<script setup lang="ts">
import { Comment, Fragment, Text, useSlots, type Slot, type VNode } from 'vue'
import CPageHeader from '../page/CPageHeader.vue'
import CMarkdownLine from '../CMarkdownLine.vue'

// The card an editor opens with, above its sections: pass it in the `toolbar`
// slot of CEditorSections so it stays put while they scroll. It is a
// CPageHeader — the resource's tile (`#tile`, else the `resource` kind's icon,
// `icon` and `hue` overriding), its name as `title` and its `description` as
// one Markdown line under it — with the resource's status (`#status`, such as
// state pills) at its top right and its actions in a band beneath: the default
// slot on the left, `#end` on the right for what ends or guards it (suspend,
// archive, permissions). With nothing on the left there is no band and `#end`
// sits beside the status.
defineProps<{
  title?: string
  description?: string
  icon?: string
  hue?: string
  resource?: string
}>()

const slots = useSlots()

function rendered(nodes: VNode[]): boolean {
  return nodes.some(n => {
    if (n.type === Comment) return false
    if (n.type === Text) return String(n.children ?? '').trim() !== ''
    if (n.type === Fragment) return Array.isArray(n.children) && rendered(n.children as VNode[])
    return true
  })
}

function filled(slot?: Slot): boolean {
  return !!slot && rendered(slot())
}

function endInHead(): boolean {
  return !filled(slots.default) && filled(slots.end)
}
</script>
