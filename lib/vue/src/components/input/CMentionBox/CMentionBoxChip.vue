<template>
  <NodeViewWrapper
    as="span"
    class="mention"
    data-type="mention"
    :data-id="id"
    :data-label="label"
    contenteditable="false"
  >
    <img
      v-if="face?.src"
      class="mention-avatar"
      :class="{ 'is-square': face.square }"
      :src="face.src"
      alt=""
      aria-hidden="true"
    />
    <span
      v-else-if="face"
      class="mention-avatar"
      :class="[face.square ? 'is-square' : '', face.tone || '']"
      :style="{ color: face.color, backgroundColor: face.bgColor }"
      aria-hidden="true"
    >
      <i v-if="face.icon" :class="face.icon" />
      <template v-else>{{ face.initials }}</template>
    </span>
    <span>{{ face ? label : mentionText(label) }}</span>
  </NodeViewWrapper>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { NodeViewWrapper, nodeViewProps } from '@tiptap/vue-3'
import { mentionText, type MentionAvatar } from '../../../utils/mentions'

// A mention chip in the message box, drawn as the sent message draws it: its
// face and the name, or "@Name" while there is no face for it.
const props = defineProps(nodeViewProps)

const id = computed(() => String(props.node.attrs.id ?? ''))
const label = computed(() => String(props.node.attrs.label ?? props.node.attrs.id ?? ''))
const face = computed<MentionAvatar | null>(
  () => (props.extension.options as any).faceOf?.(id.value) ?? null,
)
</script>
