<script setup lang="ts">
import type { App as McpApp } from '@modelcontextprotocol/ext-apps'
import CViewShowView from '@planetcrust/human-vue/src/components/chat-views/CViewShowView.vue'
import { type ShowSpec, specOf } from '@planetcrust/human-vue/src/components/chat-views/viewShow'
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { mcpAppKey } from '../shared/mount'

// The table, chart or metrics a system_view_show call described.
const { t } = useI18n()
const bridge = inject<McpApp>(mcpAppKey)!

const spec = ref<ShowSpec>()

bridge.ontoolresult = r => {
  spec.value = specOf(r)
}
</script>

<template>
  <div class="p-1 text-sm">
    <div v-if="!spec" id="status" class="text-muted-color p-2">
      {{ t('mcpApp.view.waiting') }}
    </div>
    <div v-else id="status">
      <CViewShowView :spec="spec" />
    </div>
  </div>
</template>
