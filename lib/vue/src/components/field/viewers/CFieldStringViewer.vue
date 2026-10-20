<template>
  <div>
    <!-- Only a rich-text field holds markup; anything else is text, and
         rendering it as HTML lets a stored value bring its own tags. -->
    <p v-if="formatted && isRichText" :class="viewerClasses" v-html="markup" />
    <p v-else-if="formatted" :class="viewerClasses">{{ formatted }}</p>
  </div>
</template>

<script setup>
import { sanitizeHtml } from '@planetcrust/human-js'
import { computed } from 'vue'
import { useDecoratedMentions } from '../../../composables/useDecoratedMentions'
import { shownValues } from './shown'

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  record: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  valueOnly: {
    type: Boolean,
    default: false,
  },
  extraOptions: {
    type: Object,
    default: () => ({}),
  },
  disableClick: {
    type: Boolean,
    default: false,
  },
})

const value = computed(() => {
  if (props.field.isSystem) {
    return props.record[props.field.name]
  }
  return props.record?.values?.[props.field.name]
})

const formatted = computed(() => {
  if (!props.field.isSystem && props.record?.formatted?.[props.field.name]) {
    const delimiter = props.field.options?.multiDelimiter || ', '
    return shownValues(props.record, props.field)
      .map(v => v.text)
      .join(delimiter)
  }

  const v = value.value
  if (v === undefined || v === null) return ''

  const delimiter = props.field.options?.multiDelimiter || ', '

  if (props.field.isMulti && Array.isArray(v)) {
    return v.join(delimiter)
  }

  return String(v)
})

const isRichText = computed(() => !!props.field.options?.useRichTextEditor)

// The server sanitises rich text on write and read; this is the second layer.
// Mentions get their users' avatars after it.
const markup = useDecoratedMentions(() => (isRichText.value ? sanitizeHtml(formatted.value) : ''))

const viewerClasses = computed(() => {
  const classes = []
  const { fieldID } = props.field
  const { textStyles = {} } = props.extraOptions

  if (props.field.options?.useRichTextEditor) {
    classes.push('rt-content')
  }

  if (props.field.isMulti || props.field.options?.multiLine) {
    classes.push('multiline')
  } else if (textStyles.wrappedFields && !textStyles.wrappedFields.includes(fieldID)) {
    classes.push('text-nowrap')
  }

  return classes
})
</script>

<style scoped>
.multiline {
  white-space: pre-line;
}
</style>
