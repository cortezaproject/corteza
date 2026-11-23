<template>
  <div ref="el" :data-editor-section="id">
    <slot :current="current" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useEditorSection } from './context'

// A block of any shape listed in the rail of the enclosing CEditorSections,
// for content that is not a CEditorSection card (a group of rows in a grid).
// The slot gets `current`, true while the rail marks the block current.
// `group` names the rail heading the block sits under.
const props = defineProps({
  id: { type: String, required: true },
  title: { type: String, default: '' },
  icon: { type: String, default: '' },
  group: { type: String, default: '' },
})

const el = ref<HTMLElement | null>(null)

const current = useEditorSection(props, el)
</script>
