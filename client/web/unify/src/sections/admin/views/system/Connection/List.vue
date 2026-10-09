<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.connections.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <Card
      :pt="{
        root: { class: 'overflow-hidden h-full flex flex-col min-w-0' },
        header: {
          class: 'p-3 w-full border-b shrink-0',
        },
        body: {
          class: 'p-0 flex flex-col flex-1 min-h-0 min-w-0',
        },
        content: {
          class: 'flex-1 overflow-auto min-h-0 min-w-0 p-3',
        },
      }"
    >
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex gap-2">
            <CRouterLinkButton
              :to="{ name: 'system.connections.oauthApps' }"
              :label="$t('system.oauthApps.title')"
              severity="secondary"
              icon="pi pi-key"
              size="small"
            />
            <CRouterLinkButton
              v-if="canCreate"
              :to="{ name: 'system.connections.create' }"
              :label="$t('system.connections.list.createCustom')"
              severity="secondary"
              icon="pi pi-plus"
              size="small"
            />
            <CPermissionsButton
              v-if="canGrant"
              resource="corteza::system:connection/*"
              v-tooltip.bottom="$t('general.label.permissions')"
            />
          </div>
          <div class="flex-1 min-w-0 max-w-xl">
            <CInputSearch
              v-model="search"
              :placeholder="$t('system.connections.list.searchConnectors')"
              size="small"
            ></CInputSearch>
          </div>
        </div>
      </template>
      <template #content>
        <div v-if="loading" class="flex justify-center p-10">
          <ProgressSpinner style="width: 2rem; height: 2rem" />
        </div>

        <div
          v-else-if="!filteredCatalog.length && !customConnections.length"
          class="text-sm text-muted-color italic p-6 text-center"
        >
          {{ $t('system.connections.list.noConnectors') }}
        </div>

        <template v-else>
          <div
            v-if="filteredCatalog.length"
            class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3"
          >
            <div
              v-for="c in filteredCatalog"
              :key="c.connectionID"
              class="flex flex-col gap-3 rounded-lg border border-surface-200 dark:border-surface-700 p-4 hover:border-primary transition-colors"
            >
              <div class="flex items-center gap-3">
                <ConnectorLogo :icon="c.meta?.icon" :name="c.meta?.short || c.handle" size="lg" />
                <div class="min-w-0 flex-1">
                  <div class="font-medium truncate">{{ c.meta?.short || c.handle }}</div>
                  <div v-if="c.meta?.tags?.length" class="flex gap-1 flex-wrap mt-1">
                    <span
                      v-for="tag in c.meta.tags.slice(0, 3)"
                      :key="tag"
                      class="text-[10px] uppercase tracking-wide text-muted-color bg-surface-100 dark:bg-surface-800 rounded px-1.5 py-0.5"
                    >
                      {{ connectorTagLabel(t, te, tag) }}
                    </span>
                  </div>
                </div>
              </div>

              <p class="text-sm text-muted-color line-clamp-2 flex-1 min-h-[2.5rem]">
                {{ c.meta?.description || '' }}
              </p>

              <p
                v-if="isInstalled(c) && installedFor(c)"
                class="text-xs text-muted-color whitespace-normal break-words"
                data-test-id="connection-installed-for"
              >
                {{ $t('system.connections.list.installedForProject') }}
                <router-link
                  :to="{ name: 'project.open', params: { projectId: installedFor(c) } }"
                  class="text-primary hover:underline"
                >
                  {{ projectNames[installedFor(c)] || installedFor(c) }}
                </router-link>
              </p>

              <div class="flex flex-wrap items-center justify-between gap-2">
                <span
                  v-if="isInstalled(c) && c.updateAvailable"
                  class="inline-flex items-center gap-1 text-xs text-amber-600"
                >
                  <i class="pi pi-exclamation-circle" />
                  {{ $t('system.connections.list.updateAvailable') }}
                </span>
                <span
                  v-else-if="isInstalled(c)"
                  class="inline-flex items-center gap-1 text-xs text-green-600"
                >
                  <i class="pi pi-check-circle" />
                  {{ $t('system.connections.list.installed') }}
                </span>
                <span v-else />
                <div class="flex flex-wrap items-center justify-end gap-1">
                  <Button
                    v-if="isInstalled(c) && c.updateAvailable"
                    :label="$t('system.connections.list.update')"
                    icon="pi pi-refresh"
                    severity="warn"
                    size="small"
                    :loading="updating === c.connectionID"
                    @click="handleUpdate(c)"
                  />
                  <CInputDelete
                    v-if="isInstalled(c) && c.canDeleteConnection"
                    :label="$t('system.connections.list.uninstall')"
                    :message="$t('system.connections.list.uninstallConfirm')"
                    :header="c.meta?.short || c.handle"
                    icon="pi pi-trash"
                    severity="secondary"
                    outlined
                    size="small"
                    @confirm="handleDelete(c)"
                  />
                  <Button
                    :label="
                      isInstalled(c)
                        ? $t('system.connections.list.setUp')
                        : $t('system.connections.list.install')
                    "
                    :icon="isInstalled(c) ? 'pi pi-cog' : 'pi pi-download'"
                    :outlined="isInstalled(c)"
                    size="small"
                    :loading="installing === c.catalogID"
                    @click="handleInstall(c)"
                  />
                </div>
              </div>
            </div>
          </div>

          <div v-if="customConnections.length" class="flex flex-col gap-2">
            <span class="font-medium">{{ $t('system.connections.list.customTitle') }}</span>
            <div class="flex flex-col gap-2">
              <div
                v-for="c in customConnections"
                :key="c.connectionID"
                class="flex items-center gap-3 rounded-md border border-surface-200 dark:border-surface-700 p-3 cursor-pointer hover:border-primary transition-colors"
                @click="handleCustomClick(c)"
              >
                <div class="flex flex-col min-w-0 flex-1">
                  <span class="font-medium truncate">{{ c.meta?.short || c.handle }}</span>
                  <span v-if="c.meta?.description" class="text-xs text-muted-color truncate">
                    {{ c.meta.description }}
                  </span>
                </div>
                <Tag
                  :value="$t(`system.connections.editor.statusValues.${c.status || 'draft'}`)"
                  :severity="c.status === 'active' ? 'success' : 'secondary'"
                />
                <CInputDelete
                  v-if="c.canDeleteConnection"
                  :message="$t('system.connections.list.deleteConfirm')"
                  :header="c.meta?.short || c.handle"
                  size="small"
                  @click.stop
                  @confirm="handleDelete(c)"
                />
              </div>
            </div>
          </div>
        </template>
      </template>
    </Card>
  </CViewContainer>
</template>

<script setup>
import { components, useResourceList, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import ConnectorLogo from './ConnectorLogo.vue'
import { connectorTagLabel } from './tags'
import CInputSearch from '@planetcrust/human-vue/src/components/input/CInputSearch.vue'

const { CInputDelete, CRouterLinkButton, CViewContainer } = components

const router = useRouter()
const { t, te } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'connection.create'))

const search = ref('')
const installing = ref(null)
const updating = ref(null)

const {
  items: connectionList,
  loading,
  filterList,
} = useResourceList(params => $SystemAPI.connectionListCancellable(params), {
  filter: { query: '', deleted: '0' },
  sorting: { sortBy: 'status', sortDesc: false },
  pagination: { limit: 200 },
})

const catalogConnectors = computed(() =>
  (connectionList.value || []).filter(c => c.source === 'catalog'),
)
const customConnections = computed(() =>
  (connectionList.value || []).filter(c => c.source !== 'catalog'),
)

const filteredCatalog = computed(() => {
  const q = search.value.trim().toLowerCase()
  const list = catalogConnectors.value
  if (!q) return list
  return list.filter(c => {
    const m = c.meta || {}
    return (
      (m.short || '').toLowerCase().includes(q) ||
      (m.description || '').toLowerCase().includes(q) ||
      (m.tags || []).some(tag => String(tag).toLowerCase().includes(q))
    )
  })
})

// The project an app-store connector was installed for, when a project
// installed it, and that project's name once loaded.
const installedFor = c => c.labels?.installedByProject || ''
const projectNames = ref({})

watch(catalogConnectors, async list => {
  const ids = [...new Set(list.map(installedFor).filter(Boolean))].filter(
    id => !(id in projectNames.value),
  )
  for (const projectID of ids) {
    projectNames.value = { ...projectNames.value, [projectID]: '' }
    try {
      const p = await $SystemAPI.projectRead({ projectID })
      projectNames.value = { ...projectNames.value, [projectID]: p?.meta?.short || p?.handle || '' }
    } catch {
      // Unreadable projects are shown by ID.
    }
  }
})

// A catalog connector is installed once it is imported and active in the store.
function isInstalled(c) {
  return c.status === 'active'
}

function goConfigure(connectionID) {
  router.push({ name: 'system.connections.configure', params: { connectionID } })
}

async function handleInstall(c) {
  if (isInstalled(c)) {
    goConfigure(c.connectionID)
    return
  }
  installing.value = c.catalogID
  try {
    const imported = await $SystemAPI.connectionImport({ catalogID: c.catalogID })
    goConfigure(imported?.connectionID || c.connectionID)
  } catch (e) {
    $toast.toastErrorHandler(t('notification.connection.fetch.error'))(e)
  } finally {
    installing.value = null
  }
}

// Apply a catalog update the user was notified about (server flags it via
// updateAvailable; nothing is applied until this runs).
async function handleUpdate(c) {
  updating.value = c.connectionID
  try {
    await $SystemAPI.api().post(`/connections/${c.connectionID}/resync`)
    $toast.toastSuccess(t('notification.connection.update.success'))
    filterList()
  } catch (e) {
    const detail = e?.response?.data?.error?.message || e?.message
    const prefix = t('notification.connection.update.error')
    $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
  } finally {
    updating.value = null
  }
}

function handleCustomClick(c) {
  if (!c.canUpdateConnection && !c.canDeleteConnection) return
  router.push({ name: 'system.connections.edit', params: { connectionID: c.connectionID } })
}

async function handleDelete(c) {
  try {
    await $SystemAPI.connectionDelete({ connectionID: c.connectionID })
    $toast.toastSuccess(t('notification.connection.delete.success'))
    filterList()
  } catch (e) {
    const detail = e?.response?.data?.error?.message || e?.message
    const prefix = t('notification.connection.delete.error')
    $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
  }
}
</script>
