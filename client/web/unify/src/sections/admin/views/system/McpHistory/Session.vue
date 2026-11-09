<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.mcpHistory.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <McpSessionPanel
      org
      :session-id="String($route.params.sessionID)"
      data-test-id="admin-mcp-session"
      @back="$router.push({ name: 'system.mcpHistory' })"
    />
  </CViewContainer>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import McpSessionPanel from '@/sections/project/components/mcpHistory/McpSessionPanel.vue'

// Admin › AI › MCP History › one session: every call it made, each naming
// the project it went into, beside the facts of its connection and what it
// changed.
const { CViewContainer } = components
</script>
