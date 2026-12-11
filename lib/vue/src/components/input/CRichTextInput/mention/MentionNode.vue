<template>
  <NodeViewWrapper
    as="span"
    class="mention"
    data-type="mention"
    :data-id="id"
    :data-label="node.attrs.label"
    data-mention-suggestion-char="@"
  >
    <img v-if="avatar?.src" class="mention-avatar" :src="avatar.src" alt="" aria-hidden="true" />
    <span
      v-else-if="avatar"
      class="mention-avatar"
      aria-hidden="true"
      :style="{ color: avatar.color, backgroundColor: avatar.bgColor }"
    >
      {{ avatar.initials }}
    </span>
    <span>{{ avatar ? label : mentionText(label) }}</span>
  </NodeViewWrapper>
</template>

<script setup>
import { computed, inject, watch } from 'vue'
import { NodeViewWrapper, nodeViewProps } from '@tiptap/vue-3'
import { useUserStore } from '../../../../stores/useUserStore'
import { mentionAvatarOf, mentionText } from '../../../../utils/mentions'

// A mention chip while the comment is being written, drawn as the posted
// comment draws it: the person's avatar and name, or "@Name" until the person
// is known. Only the editor's view; what is stored stays the extension's own
// span.
const props = defineProps(nodeViewProps)

const $SystemAPI = inject('$SystemAPI', null)
const userStore = useUserStore()

const id = computed(() => String(props.node.attrs.id ?? ''))
const label = computed(() => String(props.node.attrs.label ?? props.node.attrs.id ?? ''))

watch(
  id,
  v => {
    if (v) userStore.resolveUsers([v]).catch(() => {})
  },
  { immediate: true },
)

const avatar = computed(() => {
  const user = userStore.findByID(id.value)
  return user ? mentionAvatarOf($SystemAPI?.baseURL || '', user) : null
})
</script>
