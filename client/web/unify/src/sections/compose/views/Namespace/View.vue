<template>
  <!-- Loading state -->
  <div v-if="loading" class="flex flex-col items-center justify-center h-full gap-4">
    <h1 class="text-2xl text-muted-color">
      {{ namespace?.name || namespace?.slug || '...' }}
    </h1>
    <CLoadingState size="sm" :label="$t('general.label.loading')" />
  </div>

  <PrivacyNoticeGate v-else-if="namespace" :projectID="namespace.projectID">
    <div class="flex h-full">
      <!-- Main content area -->
      <div class="flex-1 overflow-auto">
        <RouterView :namespace="namespace" />
      </div>

      <!-- Global Modals -->
      <RecordModal :namespace="namespace" />
    </div>
  </PrivacyNoticeGate>

  <!-- Error state -->
  <div v-else class="flex items-center justify-center h-full">
    <CNotice tone="negative">
      {{ $t('notification.namespace.loadFailed') }}
    </CNotice>
  </div>
</template>

<script setup>
import { useChartStore } from '@planetcrust/human-vue'
import { useModuleStore } from '@planetcrust/human-vue'
import { useNamespaceStore } from '@planetcrust/human-vue'
import { usePageStore } from '@planetcrust/human-vue'
import { usePageLayoutStore } from '@planetcrust/human-vue'
import { useRecordStore } from '@planetcrust/human-vue'
import { compose, NoID } from '@planetcrust/human-js'
import { components, useMinDuration } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import RecordModal from '@/sections/compose/components/Record/RecordModal.vue'
import PrivacyNoticeGate from '@/components/PrivacyNoticeGate.vue'

const { CLoadingState, CNotice } = components

const props = defineProps({
  slug: {
    type: String,
    required: true,
  },
})

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const $toast = inject('$toast')

// Stores
const namespaceStore = useNamespaceStore()
const moduleStore = useModuleStore()
const recordStore = useRecordStore()
const pageStore = usePageStore()
const chartStore = useChartStore()
const pageLayoutStore = usePageLayoutStore()

// State with minimum loading duration to prevent spinner flash
const { loading, run } = useMinDuration(1000)
const namespace = ref(null)

// Provide namespace so deeply nested components (e.g. CFieldRecordEditor) can access it
provide('$namespace', namespace)

// Provide page store for record field viewer navigation
provide('$pageStore', pageStore)

// The `admin.*` routes are the namespace's admin panel.
const isAdminRoute = computed(() => !!route.name?.toString().startsWith('admin.'))

// Methods
async function loadNamespace() {
  await run(async () => {
    try {
      // First try to find in store
      let ns = namespaceStore.getByUrlPart(props.slug)

      if (!ns) {
        // Load all namespaces if not found
        await namespaceStore.load()
        ns = namespaceStore.getByUrlPart(props.slug)
      }

      // These bounces replace rather than push: the URL they leave is one this
      // view refuses to render, so keeping it in history makes Back land on it
      // and bounce again.
      if (!ns) {
        $toast.toastDanger(t('notification.namespace.loadFailed'))
        router.replace({ name: 'namespace.list' })
        return
      }

      if (!ns.enabled) {
        if (ns.canUpdateNamespace && isAdminRoute.value) {
          // allow through — admin configuring a disabled namespace
        } else if (ns.canUpdateNamespace) {
          $toast.toastWarning(t('notification.namespace.disabled'))
          router.replace({ name: 'namespace.edit', params: { slug: props.slug } })
          return
        } else {
          $toast.toastWarning(t('notification.namespace.disabled'))
          router.replace({ name: 'namespace.list' })
          return
        }
      }

      namespace.value = new compose.Namespace({ ...ns })

      // Prepare namespace context - clear and preload all stores
      await prepareNamespace()

      // Redirect to first page on initial namespace load
      // Now guaranteed to have pages loaded because we awaited prepareNamespace!
      redirectToFirstPage()
    } catch (error) {
      console.error('Failed to load namespace:', error)
      $toast.toastDanger(t('notification.namespace.loadFailed'))
    }
  })
}

/**
 * Prepare namespace context by clearing and preloading all namespace-scoped stores.
 */
async function prepareNamespace() {
  if (!namespace.value) return

  const nsID = namespace.value.namespaceID

  // Clear all namespace-scoped stores for fresh load
  moduleStore.clearSet()
  pageStore.clearSet()
  chartStore.clearSet()
  pageLayoutStore.clearSet()

  try {
    // Preload all namespace data in parallel
    await Promise.all([
      moduleStore.load({ namespaceID: nsID }),
      pageStore.load({ namespaceID: nsID }),
      chartStore.load({ namespaceID: nsID }),
      pageLayoutStore.load({ namespaceID: nsID }),
    ])
  } catch (error) {
    console.error('Failed to prepare namespace context:', error)
    // Continue anyway - individual stores will handle their errors
  }
}

/**
 * Redirect to the first visible root-level page when landing on the default namespace route.
 */
function redirectToFirstPage() {
  // Only redirect if on the default 'pages' route or the parent 'namespace.view'
  if (route.name !== 'pages' && route.name !== 'namespace.view') return

  const pages = pageStore.set

  // Find first visible, root-level, non-record page (sorted by weight)
  const firstPage = [...pages]
    .filter(p => p.visible && p.selfID === NoID && p.moduleID === NoID)
    .sort((a, b) => a.weight - b.weight)[0]

  if (firstPage) {
    router.replace({
      name: 'page',
      params: { slug: props.slug, pageID: firstPage.pageID },
      query: route.query,
    })
  }
}

// Lifecycle
onMounted(() => {
  loadNamespace()
})

// Watch for slug changes (namespace switch)
watch(
  () => props.slug,
  () => {
    recordStore.clearAll()
    loadNamespace()
  },
)

// The records cached in a namespace are emptied on leaving it.
onBeforeUnmount(() => recordStore.clearAll())

// The server's `manage` op is what opens the admin panel; a user without it is
// put back on the namespace's pages however they arrived — a bookmark, a stale
// link, a namespace switch that kept the screen. Replace, not push, so Back does
// not land on it and bounce again.
watch(
  [isAdminRoute, namespace],
  ([admin, ns]) => {
    if (!admin || !ns || ns.canManageNamespace) return
    router.replace({ name: 'pages', params: { slug: props.slug } })
  },
  { immediate: true },
)
</script>
