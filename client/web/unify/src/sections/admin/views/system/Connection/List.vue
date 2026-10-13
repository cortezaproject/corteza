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
          <CCardGrid
            v-if="filteredCatalog.length"
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            data-test-id="connection-catalogue"
          >
            <CCard
              v-for="c in filteredCatalog"
              :key="c.connectionID"
              hue="teal"
              :data-test-id="`connection-card-${c.connectionID}`"
            >
              <template #icon>
                <ConnectorLogo :icon="c.meta?.icon" :name="nameOf(c)" />
              </template>
              <template #title>{{ nameOf(c) }}</template>
              <template #subtitle>{{ providerOf(c) }}</template>
              <template v-if="isInstalled(c)" #aside>
                <CPill
                  :tone="c.updateAvailable ? 'amber' : 'green'"
                  data-test-id="connection-state"
                >
                  {{
                    c.updateAvailable
                      ? $t('system.connections.list.updateAvailable')
                      : $t('system.connections.list.installed')
                  }}
                </CPill>
              </template>
              <span class="flex flex-col gap-1">
                <span>
                  {{ c.meta?.description || $t('system.connections.list.noDescription') }}
                </span>
                <span
                  v-if="isInstalled(c) && installedFor(c)"
                  data-test-id="connection-installed-for"
                >
                  {{ $t('system.connections.list.installedForProject') }}
                  <router-link
                    :to="{ name: 'project.open', params: { projectId: installedFor(c) } }"
                    class="text-primary hover:underline"
                  >
                    {{ projectNames[installedFor(c)] || installedFor(c) }}
                  </router-link>
                </span>
              </span>
              <template v-if="tagsOf(c).length" #chips>
                <CTypeChip v-for="tag in tagsOf(c)" :key="tag" :label="tagLabel(tag)" />
              </template>
              <template #buttons>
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
                  data-test-id="connection-open"
                  @click="handleInstall(c)"
                />
              </template>
            </CCard>
          </CCardGrid>

          <section v-if="customConnections.length" class="flex flex-col gap-3 mt-5">
            <h3 class="text-sm font-semibold text-color">
              {{ $t('system.connections.list.customTitle') }}
            </h3>
            <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
              <CCard
                v-for="c in customConnections"
                :key="c.connectionID"
                hue="gray"
                icon="pi pi-link"
                :clickable="!!(c.canUpdateConnection || c.canDeleteConnection)"
                :data-test-id="`connection-custom-${c.connectionID}`"
                @click="handleCustomClick(c)"
              >
                <template #title>{{ nameOf(c) }}</template>
                <template #aside>
                  <CPill :tone="c.status === 'active' ? 'green' : 'neutral'">
                    {{ $t(`system.connections.editor.statusValues.${c.status || 'draft'}`) }}
                  </CPill>
                </template>
                <template v-if="c.meta?.description">{{ c.meta.description }}</template>
                <template v-if="c.canDeleteConnection" #buttons>
                  <CInputDelete
                    :message="$t('system.connections.list.deleteConfirm')"
                    :header="nameOf(c)"
                    size="small"
                    @confirm="handleDelete(c)"
                  />
                </template>
              </CCard>
            </CCardGrid>
          </section>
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
import { connectorProvider, connectorTags } from '../../../../project/config/connections'
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../../../project/config/projects'
import CInputSearch from '@planetcrust/human-vue/src/components/input/CInputSearch.vue'

const { CCard, CCardGrid, CInputDelete, CPill, CRouterLinkButton, CTypeChip, CViewContainer } =
  components

const router = useRouter()
const { t, te } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'connection.create'))

const search = ref('')
const installing = ref(null)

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

// A connector as the project helpers read it: who provides it, and its other
// tags as type chips.
const nameOf = c => c.meta?.short || c.handle
const tagLabel = tag => connectorTagLabel(t, te, tag)
const providerOf = c => connectorProvider({ connection: c }, tagLabel)
const tagsOf = c => connectorTags({ connection: c })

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
