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
          <div class="flex flex-1 min-w-0 max-w-xl items-center gap-2">
            <Button
              :label="
                activeFilters
                  ? $t('system.connections.list.filter.labelCount', { count: activeFilters })
                  : $t('general.filter.label')
              "
              icon="pi pi-filter"
              :severity="activeFilters ? 'primary' : 'secondary'"
              size="small"
              outlined
              class="shrink-0"
              data-test-id="connection-filter"
              @click="filterMenu.toggle($event)"
            />
            <CInputSearch
              v-model="search"
              :placeholder="$t('system.connections.list.searchConnectors')"
              size="small"
              class="flex-1 min-w-0"
            ></CInputSearch>
          </div>
        </div>
        <Popover ref="filterMenu">
          <div class="flex flex-col gap-4 p-2 w-72" data-test-id="connection-filter-menu">
            <div class="flex flex-col gap-1.5">
              <label class="text-sm font-medium" for="cf-state">
                {{ $t('system.connections.list.filter.state') }}
              </label>
              <Select
                v-model="stateFilter"
                input-id="cf-state"
                :options="stateOptions"
                option-label="label"
                option-value="value"
                size="small"
                class="w-full"
              />
            </div>
            <div class="flex flex-col gap-1.5">
              <label class="text-sm font-medium" for="cf-provider">
                {{ $t('system.connections.list.filter.provider') }}
              </label>
              <MultiSelect
                v-model="providerFilter"
                input-id="cf-provider"
                :options="providerOptions"
                :placeholder="$t('system.connections.list.filter.any')"
                display="chip"
                size="small"
                class="w-full"
              />
            </div>
            <div class="flex flex-col gap-1.5">
              <label class="text-sm font-medium" for="cf-category">
                {{ $t('system.connections.list.filter.category') }}
              </label>
              <MultiSelect
                v-model="categoryFilter"
                input-id="cf-category"
                :options="categoryOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t('system.connections.list.filter.any')"
                display="chip"
                size="small"
                class="w-full"
              />
            </div>
            <Button
              v-if="activeFilters"
              :label="$t('general.resourceList.filter.reset')"
              severity="secondary"
              text
              size="small"
              class="self-end"
              @click="resetFilters"
            />
          </div>
        </Popover>
      </template>
      <template #content>
        <div v-if="loading" class="flex justify-center p-10">
          <ProgressSpinner style="width: 2rem; height: 2rem" />
        </div>

        <div
          v-else-if="!filteredCatalog.length && !visibleCustom.length"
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
                  v-if="isInstalled(c) && c.updateAvailable"
                  :label="$t('system.connections.list.update')"
                  icon="pi pi-refresh"
                  severity="warn"
                  size="small"
                  :loading="updating === c.connectionID"
                  data-test-id="connection-update"
                  @click="confirmUpdate(c)"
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
                  data-test-id="connection-open"
                  @click="handleInstall(c)"
                />
              </template>
            </CCard>
          </CCardGrid>

          <section v-if="visibleCustom.length" class="flex flex-col gap-3 mt-5">
            <h3 class="text-sm font-semibold text-color">
              {{ $t('system.connections.list.customTitle') }}
            </h3>
            <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
              <CCard
                v-for="c in visibleCustom"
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
import { useConnectorUpdate } from './useConnectorUpdate'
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

const { updating, confirmUpdate } = useConnectorUpdate(() => filterList())

const catalogConnectors = computed(() =>
  (connectionList.value || []).filter(c => c.source === 'catalog'),
)
const customConnections = computed(() =>
  (connectionList.value || []).filter(c => c.source !== 'catalog'),
)

// Narrowing the cards: by install state (custom connections are a state of
// their own), by provider and by category. Custom connections carry neither,
// so a provider or category filter leaves them out.
const filterMenu = ref(null)
const stateFilter = ref('all')
const providerFilter = ref([])
const categoryFilter = ref([])

const STATES = ['all', 'installed', 'updateAvailable', 'notInstalled', 'custom']
const stateOptions = computed(() =>
  STATES.map(value => ({ value, label: t(`system.connections.list.filter.states.${value}`) })),
)
const providerOptions = computed(() =>
  [...new Set(catalogConnectors.value.map(providerOf))].sort((a, b) => a.localeCompare(b)),
)
const categoryOptions = computed(() =>
  [...new Set(catalogConnectors.value.flatMap(tagsOf))]
    .map(value => ({ value, label: tagLabel(value) }))
    .sort((a, b) => a.label.localeCompare(b.label)),
)

const activeFilters = computed(
  () =>
    (stateFilter.value !== 'all') + !!providerFilter.value.length + !!categoryFilter.value.length,
)

const resetFilters = () => {
  stateFilter.value = 'all'
  providerFilter.value = []
  categoryFilter.value = []
}

const STATE_MATCH = {
  all: () => true,
  installed: c => isInstalled(c),
  updateAvailable: c => isInstalled(c) && !!c.updateAvailable,
  notInstalled: c => !isInstalled(c),
  custom: () => false,
}

const matchesFilters = c =>
  STATE_MATCH[stateFilter.value](c) &&
  (!providerFilter.value.length || providerFilter.value.includes(providerOf(c))) &&
  (!categoryFilter.value.length || tagsOf(c).some(tag => categoryFilter.value.includes(tag)))

const visibleCustom = computed(() =>
  ['all', 'custom'].includes(stateFilter.value) &&
  !providerFilter.value.length &&
  !categoryFilter.value.length
    ? customConnections.value
    : [],
)

const filteredCatalog = computed(() => {
  const q = search.value.trim().toLowerCase()
  const list = catalogConnectors.value.filter(matchesFilters)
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
