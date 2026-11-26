<template>
  <CPanel
    :id="domId"
    ref="panel"
    :title="title"
    :description="description"
    :icon="entry.icon"
    :flush="flush"
    :current="current"
    :heading-id="`${domId}-title`"
    class="scroll-mt-4"
    :data-editor-section="id"
  >
    <template v-if="$slots.title" #title><slot name="title" /></template>
    <template v-if="$slots.description" #description><slot name="description" /></template>
    <template v-if="$slots.actions" #actions><slot name="actions" /></template>
    <div v-if="!flush"><slot /></div>
    <slot v-else />
  </CPanel>
</template>

<script setup lang="ts">
import { computed, reactive, ref, toRef } from 'vue'
import CPanel from '../card/CPanel.vue'
import { resourceKind } from '../../utils/resourceKinds'
import { useEditorSection } from './context'

// One titled card of an editor, drawn as a CPanel: icon, title, one-line
// description, then the body, kept as one block so its own spacing holds. Inside a CEditorSections it also lists itself in the section rail,
// and its icon and title take the rail's current colours while it is the
// section in view. A `resource` (RBAC type) gives the icon its kind's
// glyph; `icon` overrides it.
// `flush` drops the body padding, for a body that opens with tabs or a table
// running edge to edge. `group` names the rail heading the section sits under.
const props = defineProps({
  id: { type: String, required: true },
  title: { type: String, default: '' },
  description: { type: String, default: '' },
  icon: { type: String, default: '' },
  resource: { type: String, default: '' },
  flush: { type: Boolean, default: false },
  group: { type: String, default: '' },
  // Something in the section needs fixing; the rail marks its entry.
  attention: { type: Boolean, default: false },
})

const panel = ref<{ $el: HTMLElement } | null>(null)
const el = computed(() => panel.value?.$el ?? null)
const domId = computed(() => `section-${props.id}`)

const kind = computed(() => resourceKind(props.resource))
const entry = reactive({
  id: toRef(props, 'id'),
  title: toRef(props, 'title'),
  icon: computed(() => props.icon || kind.value?.icon || ''),
  group: toRef(props, 'group'),
  attention: toRef(props, 'attention'),
})

const current = useEditorSection(entry, el)
</script>
