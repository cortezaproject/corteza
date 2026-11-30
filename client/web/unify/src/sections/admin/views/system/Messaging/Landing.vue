<template>
  <CLoadingState fill />
</template>

<script setup>
import { watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import { components, useRBACStore } from '@planetcrust/human-vue'
import { reachableTabs } from './tabs'

// Admin › Messaging's bare address opens the first part the viewer may open:
// the overview for whoever manages every room, the settings otherwise.
const { CLoadingState } = components
const router = useRouter()
const rbac = useRBACStore()

watchEffect(() => {
  if (rbac.loaded === false) return
  const [first] = reachableTabs((...a) => rbac.can(...a))
  router.replace({ name: first ? first.route : 'admin' })
})
</script>
