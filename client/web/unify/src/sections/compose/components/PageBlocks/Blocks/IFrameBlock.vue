<template>
  <PageBlock :block="block" :record="record" @refreshBlock="refresh">
    <div
      v-if="src !== 'about:blank'"
      class="h-full"
      :class="{ 'pointer-events-none': inPreview }"
      data-test-id="iframe-block-frame"
    >
      <iframe
        :key="refreshKey"
        ref="iframeRef"
        :src="src"
        class="w-full h-full border-0"
        :title="frameTitle || $t('block.iframe.label')"
        sandbox="allow-scripts allow-same-origin allow-popups allow-forms"
      />
    </div>
    <CEmptyState v-else bare class="h-full justify-center">
      {{ $t('block.iframe.noInput') }}
    </CEmptyState>
  </PageBlock>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { components } from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'
import { useBlockPreview } from '../preview'
import { evaluatePrefilter, interpolateDisplayString } from '../../../lib/record-filter'

// In the builder's preview the embedded page is shown but not reached: what
// it does is outside this app.
const inPreview = useBlockPreview()

const { CEmptyState } = components

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $Auth = inject('$Auth', {})
const iframeRef = ref(null)
const refreshKey = ref(0)

// The accessible name of the frame, from the same author-typed title the card
// header shows.
const frameTitle = computed(() =>
  interpolateDisplayString(props.block.title, {
    record: props.record,
    user: $Auth?.user || {},
  }),
)

function refresh() {
  refreshKey.value++
}

// What the frame may load: http and https only. A URL without a scheme is
// read as a host, so "example.com" is a site, not a route of this app.
function frameURL(url) {
  const raw = String(url || '').trim()
  if (!raw) return ''

  const candidate = /^[a-z][a-z0-9+.-]*:\/\//i.test(raw) ? raw : `http://${raw}`
  try {
    const { protocol } = new URL(candidate)
    return protocol === 'http:' || protocol === 'https:' ? candidate : ''
  } catch {
    return ''
  }
}

const src = computed(() => {
  const opts = props.block.options || {}
  const { srcField } = opts
  const blank = 'about:blank'

  // Support both 'src' (current) and 'url' (legacy) keys
  let url = opts.src || opts.url || ''

  // On a record page the field's value, with the URL as the fallback
  if (srcField && props.record) {
    url = props.record.values?.[srcField] || url
  }

  if (!url) return blank

  // Interpolate variables like ${record.values.X}, ${userID}, etc.
  let interpolatedURL = url
  try {
    const record = props.record
    const user = $Auth?.user || {}

    interpolatedURL = evaluatePrefilter(url, {
      record,
      user,
      recordID: record?.recordID || '0',
      ownerID: record?.ownedBy || '0',
      userID: user?.userID || '0',
    })
  } catch (e) {
    console.error('Failed to interpolate IFrame URL:', e)
  }

  return frameURL(interpolatedURL) || blank
})
</script>
