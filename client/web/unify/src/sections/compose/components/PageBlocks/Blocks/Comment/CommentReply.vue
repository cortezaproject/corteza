<template>
  <div
    class="comment-reply flex flex-col gap-1 overflow-hidden bg-surface border rounded-lg p-2 cursor-pointer"
    @click="$emit('click')"
  >
    <div class="flex items-center gap-1">
      <CUserAvatar :userID="authorID" :name="authorName" tooltip="" size="lg" />

      <span
        :class="authorIsCurrentUser ? 'text-primary' : 'text-muted-color'"
        class="min-w-0 font-semibold text-sm whitespace-normal break-words"
      >
        {{ authorName }}
      </span>
    </div>

    <div class="min-w-0 text-sm text-muted-color whitespace-normal break-words">
      {{ contentPreview }}
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'

const { CUserAvatar } = components

const props = defineProps({
  reply: { type: Object, required: true },
  titleField: { type: Object, default: undefined },
  contentField: { type: Object, default: undefined },
})

defineEmits(['click'])

const authorName = computed(() => props.reply?.author?.name || '')
const authorID = computed(() => props.reply?.author?.userID || '')
const authorIsCurrentUser = computed(() => Boolean(props.reply?.author?.isCurrentUser))

const contentPreview = computed(() => {
  if (!props.contentField || !props.reply) return ''
  const val = props.reply.values?.[props.contentField.name] || ''
  // Strip HTML tags for preview
  return val.replace(/<[^>]*>/g, '').substring(0, 200)
})
</script>

<style scoped>
.comment-reply {
  max-height: 6.5rem;
  border-left-color: var(--p-primary-color) !important;
  border-left-width: 3px !important;
}

.comment-reply:hover {
  background: var(--p-content-hover-background);
}
</style>
