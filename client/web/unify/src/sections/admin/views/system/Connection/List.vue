<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.connections.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div class="h-full w-full flex flex-col min-w-0 overflow-hidden gap-4">
      <Card
        :pt="{
          body: { class: 'p-3' },
          content: { class: 'flex flex-wrap items-center justify-between gap-3' },
        }"
        class="shrink-0"
      >
        <template #content>
          <div class="flex-1 min-w-0 flex items-center gap-2">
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
          <div class="flex-1 flex items-center justify-end gap-2">
            <ScopeSegment
              :model-value="viewMode"
              :options="viewModeOptions"
              test-id="connection-view"
              @update:model-value="viewMode = $event"
            />
            <Divider layout="vertical" class="!mx-1 !my-0 h-6" />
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
              class="flex-1 min-w-0 max-w-xl"
            ></CInputSearch>
          </div>
        </template>
      </Card>

      <CResourceList
        v-if="viewMode === 'list'"
        primary-key="connectionID"
        :fields="listFields"
        :items="listItems"
        :loading="loading"
        :action-items="rowActions"
        :translations="{ noItems: $t('system.connections.list.noConnectors') }"
        hide-search
        hide-pagination
        clickable
        class="flex-1 min-h-0"
        data-test-id="connection-table"
        @row-click="handleRowClick"
      >
        <template #body-name="{ data }">
          <div class="flex items-center gap-3">
            <ConnectorLogo v-if="isCatalog(data)" :icon="data.meta?.icon" :name="nameOf(data)" />
            <Avatar v-else icon="pi pi-link" class="!w-10 !h-10 shrink-0 text-muted-color" />
            <div class="flex flex-col min-w-0">
              <span class="text-sm whitespace-normal break-words">{{ nameOf(data) }}</span>
              <span
                v-if="isCatalog(data)"
                class="text-xs text-muted-color whitespace-normal break-words"
              >
                {{ providerOf(data) }}
              </span>
            </div>
          </div>
        </template>
        <template #body-description="{ data }">
          <div class="flex flex-col gap-2">
            <span class="text-sm text-muted-color whitespace-normal break-words">
              {{ data.meta?.description }}
            </span>
            <span
              v-if="isCatalog(data) && tagsOf(data).length"
              class="flex items-center gap-2 flex-wrap"
            >
              <CTypeChip v-for="tag in tagsOf(data)" :key="tag" :label="tagLabel(tag)" />
            </span>
          </div>
        </template>
        <template #body-state="{ data }">
          <CPill :tone="stateOf(data).tone" data-test-id="connection-row-state">
            {{ stateOf(data).label }}
          </CPill>
        </template>
        <template #body-changedAt="{ data }">
          {{ changedAtText(data) }}
        </template>
      </CResourceList>

      <div v-else class="flex-1 overflow-auto min-h-0 min-w-0">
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
              clickable
              :data-test-id="`connection-card-${c.connectionID}`"
              @click="goConfigure(c.connectionID)"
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
              <span class="flex flex-col gap-3">
                <span>
                  {{ c.meta?.description || $t('system.connections.list.noDescription') }}
                </span>
                <span v-if="tagsOf(c).length" class="flex items-center gap-2 flex-wrap">
                  <CTypeChip v-for="tag in tagsOf(c)" :key="tag" :label="tagLabel(tag)" />
                </span>
              </span>
              <template #meta>
                <span data-test-id="connection-meta">{{ metaOf(c) }}</span>
              </template>
              <template v-if="!isInstalled(c) || c.updateAvailable" #buttons>
                <Button
                  v-if="c.updateAvailable"
                  :label="$t('system.connections.list.update')"
                  icon="pi pi-refresh"
                  severity="warn"
                  size="small"
                  :loading="updating === c.connectionID"
                  data-test-id="connection-update"
                  @click="confirmUpdate(c)"
                />
                <Button
                  v-else
                  :label="$t('system.connections.list.install')"
                  icon="pi pi-download"
                  size="small"
                  :loading="installing === c.catalogID"
                  data-test-id="connection-install"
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
      </div>
    </div>
  </CViewContainer>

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

<script setup>
import {
  changedAt,
  changedAtField,
  changedAtText,
  components,
  useConfirmDelete,
  useResourceList,
  useRBACStore,
} from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import ConnectorLogo from './ConnectorLogo.vue'
import { connectorTagLabel } from './tags'
import { useConnectorUpdate } from './useConnectorUpdate'
import { connectorProvider, connectorTags } from '../../../../project/config/connections'
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../../../project/config/projects'
import { relativeTime } from '../../../../project/utils/time'
import ScopeSegment from '../../../../project/components/ScopeSegment.vue'
import CInputSearch from '@planetcrust/human-vue/src/components/input/CInputSearch.vue'

const {
  CCard,
  CCardGrid,
  CInputDelete,
  CPill,
  CResourceList,
  CRouterLinkButton,
  CTypeChip,
  CViewContainer,
} = components

const router = useRouter()
const { t, te, locale } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'connection.create'))

const { confirmDelete } = useConfirmDelete()

const search = ref('')
const installing = ref(null)

const viewMode = ref('cards')
const viewModeOptions = computed(() => [
  { key: 'cards', icon: 'pi pi-th-large', label: t('system.connections.list.viewMode.cards') },
  { key: 'list', icon: 'pi pi-list', label: t('system.connections.list.viewMode.list') },
])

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

// The card's footer line: what an installed connector can do and when it last
// changed, else where it comes from.
const metaOf = c => {
  if (!isInstalled(c)) return t('system.connections.list.meta.available')
  const n = (c.operations || []).length
  const at = relativeTime(changedAt(c), locale.value)
  return [
    t('system.connections.list.meta.operations', { count: n }, n),
    at && t('system.connections.list.meta.changed', { at }),
  ]
    .filter(Boolean)
    .join(' · ')
}

// List mode: the same connectors the cards show, catalogue first, as rows.
const listFields = [
  { key: 'name', header: t('system.connections.list.columns.name'), style: 'max-width: 24rem;' },
  {
    key: 'description',
    header: t('system.connections.list.columns.description'),
    style: 'max-width: 32rem;',
  },
  { key: 'state', header: t('system.connections.list.columns.status') },
  changedAtField(t('general.columns.changedAt'), { sortable: false }),
]

const listItems = computed(() => [...filteredCatalog.value, ...visibleCustom.value])

const isCatalog = c => c.source === 'catalog'

// The row's pill: install state for a catalogue connector, status for a custom one.
const stateOf = c => {
  if (!isCatalog(c)) {
    return {
      tone: c.status === 'active' ? 'green' : 'neutral',
      label: t(`system.connections.editor.statusValues.${c.status || 'draft'}`),
    }
  }
  if (!isInstalled(c)) {
    return { tone: 'neutral', label: t('system.connections.list.filter.states.notInstalled') }
  }
  return c.updateAvailable
    ? { tone: 'amber', label: t('system.connections.list.updateAvailable') }
    : { tone: 'green', label: t('system.connections.list.installed') }
}

// The row's menu carries what a card shows as buttons, plus where its click leads.
const rowActions = c => {
  if (isCatalog(c)) {
    const items = []
    if (!isInstalled(c)) {
      items.push({
        label: t('system.connections.list.install'),
        icon: 'pi pi-download',
        command: () => handleInstall(c),
      })
    } else if (c.updateAvailable) {
      items.push({
        label: t('system.connections.list.update'),
        icon: 'pi pi-refresh',
        command: () => confirmUpdate(c),
      })
    }
    items.push({
      label: t('system.connections.list.configure'),
      icon: 'pi pi-cog',
      command: () => goConfigure(c.connectionID),
    })
    return items
  }

  const items = []
  if (c.canUpdateConnection) {
    items.push({
      label: t('general.label.edit'),
      icon: 'pi pi-pencil',
      command: () => handleCustomClick(c),
    })
  }
  if (c.canDeleteConnection) {
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () =>
        confirmDelete({
          message: t('system.connections.list.deleteConfirm'),
          header: nameOf(c),
          onConfirm: () => handleDelete(c),
        }),
    })
  }
  return items
}

function handleRowClick({ data }) {
  if (isCatalog(data)) goConfigure(data.connectionID)
  else handleCustomClick(data)
}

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
