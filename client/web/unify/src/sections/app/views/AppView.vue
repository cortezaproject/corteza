<template>
  <Teleport v-if="!hidesTopbar" to="#topbar-title" defer>
    <TopbarTile v-if="application" v-bind="topbarTile" />
    <span>{{ appTitle || application?.name || $t('app.title') }}</span>
  </Teleport>

  <div class="h-full w-full overflow-auto">
    <CLoadingState v-if="loading" fill />

    <CNotice v-else-if="problem" tone="negative" class="m-4">
      {{ problem }}
    </CNotice>

    <PrivacyNoticeGate v-else :projectID="application?.projectID || ''">
      <CNotice
        v-if="application?.enabled === false"
        tone="info"
        class="m-4"
        data-test-id="custom-app-preview"
      >
        {{ $t('app.state.preview') }}
      </CNotice>

      <CustomAppFrame
        :source="source"
        :source-meta="sourceMeta"
        :name="application?.name || ''"
        :context="{ hash: route.hash }"
        @title="appTitle = $event"
        @navigated="problem = $t('app.state.navigated')"
      />
    </PrivacyNoticeGate>
  </div>
</template>

<script setup>
import { components, resolveAppLogoUrl, useApplicationsStore } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import PrivacyNoticeGate from '@/components/PrivacyNoticeGate.vue'
import CustomAppFrame from '../components/CustomAppFrame.vue'
import { appHidesTopbar } from '../fullscreen'
import TopbarTile from '@/components/TopbarTile.vue'
import { appIconMap } from '@/utils/appIcons'
import { itemTopbarTile } from '@/utils/itemNav'

const { CLoadingState, CNotice } = components

const { t } = useI18n()
const route = useRoute()

const $SystemAPI = inject('$SystemAPI')

const applicationsStore = useApplicationsStore()

// A full-screen application has no topbar to put its title in.
const hidesTopbar = computed(() => appHidesTopbar(route, applicationsStore.appForPath))

const loading = ref(true)
const problem = ref('')
const application = ref(null)

// The app's tile before its name: its own icon in its own colour, else its logo.
const topbarTile = computed(() => {
  const meta = application.value?.meta
  if (meta?.icon) return itemTopbarTile(meta)
  return {
    icon: '',
    hue: 'gray',
    image: resolveAppLogoUrl(application.value, $SystemAPI.baseURL, appIconMap),
  }
})
const source = ref('')
const sourceMeta = ref({})
// What the app says it shows, over the application's name.
const appTitle = ref('')

// One application per route, and the route changes without the view being
// remounted when the user goes from one custom app straight to another.
async function load(applicationID) {
  loading.value = true
  problem.value = ''
  application.value = null
  source.value = ''
  sourceMeta.value = {}
  appTitle.value = ''

  try {
    application.value = await applicationsStore.findByID(applicationID)
  } catch {
    application.value = null
  }

  // The route guard has already refused what this catches; a plain message is
  // for the case where the view is reached some other way.
  if (
    !application.value ||
    application.value.unify?.kind !== 'custom' ||
    !application.value.canAccessApplication
  ) {
    problem.value = t('app.state.refused')
    loading.value = false
    return
  }

  try {
    const read = await $SystemAPI.applicationSourceRead({ applicationID })

    if (!read.source) {
      problem.value = t('app.state.empty')
      return
    }

    sourceMeta.value = read.sourceMeta || {}
    source.value = read.source
  } catch (error) {
    problem.value = t('app.state.error', { reason: error?.message || String(error) })
  } finally {
    loading.value = false
  }
}

watch(
  () => String(route.params.applicationID || ''),
  applicationID => {
    if (applicationID) load(applicationID)
  },
  { immediate: true },
)
</script>
