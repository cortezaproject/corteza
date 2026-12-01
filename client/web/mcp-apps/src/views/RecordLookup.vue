<script setup lang="ts">
import type { App as McpApp } from '@modelcontextprotocol/ext-apps'
import CRecordLookupView from '@planetcrust/human-vue/src/components/chat-views/CRecordLookupView.vue'
import {
  type Page,
  appendPage,
  parseResult,
} from '@planetcrust/human-vue/src/components/chat-views/recordLookup'
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAppKey } from '../shared/mount'

// The records a compose_record_lookup returned, drawn as the chat draws them,
// with further pages fetched through the host.
const { t } = useI18n()
const bridge = inject<McpApp>(mcpAppKey)!

const page = ref<Page>()
const args = ref<Record<string, unknown>>({})
const loading = ref(false)
const loadError = ref('')

bridge.ontoolinput = p => {
  args.value = p.arguments ?? {}
}

bridge.ontoolresult = r => {
  page.value = parseResult(r)
}

function open(url: string) {
  bridge.openLink({ url })
}

async function loadMore() {
  if (!page.value?.cursor || loading.value) return

  loading.value = true
  loadError.value = ''
  try {
    const next = await bridge.callServerTool({
      name: 'compose_record_lookup',
      arguments: { ...args.value, recordID: undefined, pageCursor: page.value.cursor },
    })
    if (next.isError) {
      throw new Error(next.content?.map(c => ('text' in c ? c.text : '')).join(' ') || 'error')
    }
    page.value = appendPage(page.value, parseResult(next))
  } catch (e) {
    loadError.value = t('mcpApp.recordLookup.loadFailed', {
      error: e instanceof Error ? e.message : String(e),
    })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="p-1 text-sm">
    <div v-if="!page" id="status" class="text-muted-color p-2">
      {{ t('mcpApp.recordLookup.waiting') }}
    </div>
    <div v-else id="status">
      <CRecordLookupView
        :page="page"
        loadable
        :loading="loading"
        :load-error="loadError"
        @open="open"
        @load-more="loadMore"
      />
    </div>
  </div>
</template>
