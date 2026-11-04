<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.apigw.profiler.title') }} — {{ decodedRoute }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="console:profiler"
      :title="`${$t('system.apigw.profiler.title')} — ${decodedRoute}`"
      :description="$t('system.apigw.profiler.routeIntro')"
      primary-key="hitID"
      :fields="hitFields"
      :items="items"
      :filter="filter"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading && items.length === 0"
      :action-items="getHitActions"
      :translations="{
        resourceSingle: $t('general.label.request.single'),
        resourcePlural: $t('general.label.request.plural'),
      }"
      hide-search
      hide-pagination
      clickable
      @row-click="handleRowClick"
    >
      <template #header>
        <div class="flex items-center gap-2">
          <Button
            icon="pi pi-arrow-left"
            :label="$t('general.label.back')"
            severity="secondary"
            size="small"
            outlined
            @click="$router.push({ name: 'system.apiGateway.profiler' })"
          />
          <Button
            v-if="routeIDs.length"
            :label="$t('system.apigw.profiler.purge.this')"
            icon="pi pi-trash"
            severity="danger"
            size="small"
            outlined
            :loading="purging"
            data-testid="profiler-purge-route"
            @click="confirmPurge"
          />
        </div>
      </template>

      <template #body-ts="{ data }">
        {{ data.ts ? new Date(data.ts).toLocaleString() : '' }}
      </template>

      <template v-if="items.length && hasMore" #footer>
        <div class="flex justify-center px-3 py-2">
          <Button
            :label="$t('general.label.loadOlder')"
            :loading="loading"
            severity="secondary"
            size="small"
            @click="loadOlder"
          />
        </div>
      </template>
    </CResourceList>
  </CViewContainer>
</template>

<script setup>
import { inject, ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { components } from '@planetcrust/human-vue'
import { normalizeHit } from './hit'

const { CResourceList, CViewContainer } = components
const route = useRoute()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')
const { t } = useI18n()
const confirm = useConfirm()

const PAGE_LIMIT = 50

const items = ref([])
const loading = ref(false)
const hasMore = ref(true)
const purging = ref(false)

// The gateway routes these hits were recorded on; a path profiled globally,
// outside any route, has none and cannot be purged on its own.
const routeIDs = computed(() => [
  ...new Set(items.value.map(h => h.route).filter(id => id && id !== '0')),
])

const filter = ref({})
const sorting = ref({ sortBy: 'ts', sortDesc: true })
const pagination = ref({ total: 0, limit: 0, page: 1 })

const decodedRoute = computed(() => {
  try {
    return atob(route.params.routeID)
  } catch {
    return route.params.routeID
  }
})

async function load(reset = false) {
  if (loading.value) return
  loading.value = true
  try {
    const before =
      reset || items.value.length === 0 ? undefined : items.value[items.value.length - 1].hitID
    const result = await $SystemAPI.apigwProfilerRoute({
      routeID: route.params.routeID,
      before,
      limit: PAGE_LIMIT,
    })
    const set = (result?.set || []).map(normalizeHit)
    items.value = reset ? set : [...items.value, ...set]
    hasMore.value = set.length >= PAGE_LIMIT
    pagination.value.total = items.value.length
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.profiler.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

function loadOlder() {
  load(false)
}

const hitFields = [
  { key: 'hitID', header: t('system.apigw.profiler.hit.columns.hitID') },
  { key: 'status', header: t('system.apigw.profiler.hit.columns.status'), sortable: true },
  { key: 'ts', header: t('system.apigw.profiler.hit.columns.time'), sortable: true },
]

function handleRowClick({ data }) {
  router.push({
    name: 'system.apiGateway.profiler.hit',
    params: { routeID: route.params.routeID, hitID: data.hitID },
  })
}

function getHitActions(data) {
  return [
    {
      label: t('general.label.details'),
      icon: 'pi pi-info-circle',
      command: () =>
        router.push({
          name: 'system.apiGateway.profiler.hit',
          params: { routeID: route.params.routeID, hitID: data.hitID },
        }),
    },
  ]
}

function confirmPurge() {
  confirm.require({
    message: t('system.apigw.profiler.purge.thisConfirm', { route: decodedRoute.value }),
    header: t('system.apigw.profiler.purge.this'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('system.apigw.profiler.purge.this'),
      severity: 'danger',
      size: 'small',
    },
    accept: purge,
  })
}

async function purge() {
  purging.value = true
  try {
    await Promise.all(routeIDs.value.map(routeID => $SystemAPI.apigwProfilerPurge({ routeID })))
    $toast.toastSuccess(t('notification.gateway.profiler.purge.success'))
    await load(true)
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.profiler.purge.error'))(e)
  } finally {
    purging.value = false
  }
}

onMounted(() => load(true))
</script>
