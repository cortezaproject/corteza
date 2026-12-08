<template>
  <Drawer
    v-model:visible="expanded"
    :position="direction === 'rtl' ? 'right' : 'left'"
    data-testid="app-sidebar"
    :modal="isMobile"
    :dismissable="isMobile"
    :pt="{
      root: 'border-e border-surface',
      header: { class: 'items-start p-2 gap-3' },
      content: 'p-0',
      pcCloseButton: {
        root: {
          tabindex: -1,
          class: '!shadow-none !outline-none focus:!shadow-none focus:!outline-none',
        },
      },
    }"
    :style="{ width: 'var(--sidebar-width)' }"
  >
    <template #header>
      <div class="px-2 pt-2 pb-1 h-14 grow flex items-center">
        <img :src="logo" class="max-h-full max-w-full object-contain" />
      </div>
    </template>

    <!-- Sidebar content area with named slots -->
    <div class="flex flex-col h-full gap-2">
      <slot name="header" />

      <div class="flex-1 overflow-auto">
        <slot name="body" />
      </div>

      <!-- Default slot for any extra content -->
      <slot />
    </div>
  </Drawer>
</template>

<script setup>
import { throttle } from 'lodash-es'
import Drawer from 'primevue/drawer'
import { onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { useBrandLogo } from '../../composables/useBrandLogo'
import { dockedNavWidth } from '../../composables/useRightSidebarResize'
import { usePageDirection } from '../../plugins/page-direction'

const expanded = defineModel()

const isMobile = ref(false)

const logo = useBrandLogo('main')

// The sidebar sits on the page's start side.
const direction = usePageDirection()

const checkIfMobile = throttle(() => {
  isMobile.value = window.innerWidth < 1024
}, 500)

onMounted(() => {
  checkIfMobile()
  window.addEventListener('resize', checkIfMobile)
})

// Docked open beside the page, the right sidebars stop at its edge.
function navWidth() {
  const probe = document.createElement('div')
  probe.style.cssText = 'position:absolute;visibility:hidden;width:var(--sidebar-width)'
  document.body.appendChild(probe)
  const width = probe.offsetWidth
  probe.remove()
  return width
}

onMounted(() => {
  watchEffect(() => {
    dockedNavWidth.value = expanded.value && !isMobile.value ? navWidth() : 0
  })
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', checkIfMobile)
  dockedNavWidth.value = 0
})
</script>

<style scoped>
:deep(.p-drawer-close-button) {
  box-shadow: none !important;
  outline: none !important;
}
</style>
