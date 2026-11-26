<template>
  <PageBlock :block="block" :record="record">
    <!-- rt-content carries the typography for authored HTML (headings, lists,
         quotes, tables); it is global, from lib/vue's rt-content.css. -->
    <div class="rt-content p-3" style="white-space: pre-wrap" v-html="contentBody" />
  </PageBlock>
</template>

<script setup>
import { computed, inject } from 'vue'
import { sanitizeHtml } from '@planetcrust/human-js'
import PageBlock from './PageBlock.vue'
import { evaluatePrefilter } from '../../../lib/record-filter'

const props = defineProps({
  block: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  record: {
    type: Object,
    default: undefined,
  },
})

const $Auth = inject('$Auth', {})

const contentBody = computed(() => {
  const { body = '' } = props.block.options || {}
  if (!body) return ''

  try {
    const record = props.record
    const user = $Auth?.user || {}

    return sanitizeHtml(
      evaluatePrefilter(body, {
        record,
        user,
        recordID: record?.recordID || '0',
        ownerID: record?.ownedBy || '0',
        userID: user?.userID || '0',
      }),
    )
  } catch {
    return sanitizeHtml(body)
  }
})
</script>
