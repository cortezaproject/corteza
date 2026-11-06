<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.llmProviders.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:llm-provider"
      :title="$t('system.llmProviders.list.title')"
      :description="$t('system.llmProviders.list.description')"
      ref="resourceListRef"
      primary-key="llmProviderID"
      :fields="fields"
      :items="items"
      hide-pagination
      :loading="loading"
      hide-search
      :action-items="getActionsMenuItems"
      :translations="{
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        resourceSingle: $t('general.label.llm-provider.single'),
        resourcePlural: $t('general.label.llm-provider.plural'),
      }"
      clickable
      class="h-full"
      @row-click="
        ({ data }) =>
          $router.push({
            name: 'system.llmProviders.edit',
            params: { llmProviderID: data.llmProviderID },
          })
      "
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.llmProviders.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.llmProviders.create' })"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::system:llm-provider/*"
          />
        </div>
      </template>

      <template #body-short="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile :icon="data.meta?.icon" :color="data.meta?.color" kind="system:llm-provider" />
          <div class="flex flex-col">
            <span>{{ data.meta?.short || data.handle || '-' }}</span>
            <span
              v-if="data.meta?.description"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] mr-10"
            >
              <CMarkdownLine :source="data.meta.description" />
            </span>
          </div>
        </div>
      </template>

      <template #body-provider="{ data }">
        <CTypeChip
          v-if="data.provider"
          resource="corteza::system:llm-provider"
          :label="
            providerLabels[data.provider] || $t('system.llmProviders.editor.info.providerOther')
          "
        />
        <span v-else class="text-muted-color">-</span>
      </template>

      <template #body-model="{ data }">
        <span v-if="data.config?.model" class="whitespace-normal break-all">
          {{ data.config.model }}
        </span>
        <span v-else class="text-muted-color">
          {{ $t('system.llmProviders.list.modelDefault') }}
        </span>
      </template>

      <template #body-status="{ data }">
        <CPill
          v-if="statusLook[data.status]"
          :tone="statusLook[data.status].tone"
          variant="outline"
          :icon="statusLook[data.status].icon"
        >
          {{ $t(`system.llmProviders.editor.info.statusOptions.${data.status}`) }}
        </CPill>
        <span v-else class="text-muted-color">-</span>
        <CPill v-if="data.config?.default" tone="blue" variant="outline" class="ml-2">
          {{ $t('system.llmProviders.list.default') }}
        </CPill>
      </template>

      <template #body-tokens="{ data }">
        <span class="tabular-nums" data-testid="provider-tokens">{{ providerTokens(data) }}</span>
      </template>

      <template #body-changedAt="{ data }">
        {{ changedAtText(data) }}
      </template>
    </CResourceList>
  </CViewContainer>
</template>

<script setup>
import ItemTile from '@/components/ItemTile.vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
} from '@planetcrust/human-vue'

const { CMarkdownLine, CPill, CResourceList, CTypeChip, CViewContainer } = components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'llm-provider.create'))

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const resourceListRef = ref()
const loading = ref(false)
const items = ref([])

const baseFields = [
  {
    key: 'short',
    sortable: false,
    header: t('system.llmProviders.list.columns.meta.short'),
  },
  {
    key: 'provider',
    sortable: false,
    header: t('system.llmProviders.list.columns.provider'),
  },
  {
    key: 'model',
    sortable: false,
    header: t('system.llmProviders.list.columns.model'),
  },
  {
    key: 'status',
    sortable: false,
    header: t('system.llmProviders.list.columns.status'),
  },
  // This list is a single full fetch with no `useResourceList` behind it, so a
  // sortable header would have nothing to emit to — the endpoint takes a sort,
  // the view does not send one.
  changedAtField(t('general.columns.changedAt'), { sortable: false }),
]

// Tokens each provider's calls used over the last 30 days, for the providers
// the reader can edit; the column shows only when there is one.
const tokenTotals = ref(null)
const fields = computed(() => {
  if (!tokenTotals.value || !items.value.some(p => p.canUpdateLlmProvider)) return baseFields
  const tokens = { key: 'tokens', sortable: false, header: t('agent.tokenUsage.listColumn') }
  return [...baseFields.slice(0, -1), tokens, baseFields[baseFields.length - 1]]
})

const compactFormat = new Intl.NumberFormat(undefined, {
  notation: 'compact',
  maximumFractionDigits: 1,
})

function providerTokens(p) {
  if (!p.canUpdateLlmProvider) return ''
  const row = (tokenTotals.value || []).find(r => r.llmProviderID === p.llmProviderID)
  const n = row
    ? row.inputTokens + row.cacheReadTokens + row.cacheWriteTokens + row.outputTokens
    : 0
  return compactFormat.format(n)
}

async function fetchTokenTotals() {
  const from = new Date()
  from.setDate(from.getDate() - 30)
  from.setHours(0, 0, 0, 0)
  try {
    const res = await $SystemAPI.llmProviderTokenUsageTotals({ from: from.toISOString() })
    tokenTotals.value = res?.providers || []
  } catch {
    // the list stands without the column
    tokenTotals.value = null
  }
}

const providerLabels = { mistral: 'Mistral', anthropic: 'Anthropic', openai: 'OpenAI' }

const statusLook = {
  active: { tone: 'green', icon: 'pi pi-check-circle' },
  inactive: { tone: 'amber', icon: 'pi pi-pause-circle' },
  unauthorized: { tone: 'red', icon: 'pi pi-times-circle' },
  unreachable: { tone: 'amber', icon: 'pi pi-exclamation-triangle' },
}

async function fetchList() {
  loading.value = true
  try {
    const result = await $SystemAPI.llmProviderList({})
    items.value = result?.set || result || []
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.fetch.error'))(e)
    items.value = []
  } finally {
    loading.value = false
  }
}

function getActionsMenuItems(item) {
  const menuItems = []

  if (item.canGrant) {
    menuItems.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:llm-provider/${item.llmProviderID}`,
          title: item.meta?.short || item.handle || item.llmProviderID,
          target: item.meta?.short || item.handle || item.llmProviderID,
        })
      },
    })
  }

  if (item.canDeleteLlmProvider) {
    menuItems.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => onConfirmDelete(item),
    })
  }

  return menuItems
}

function onConfirmDelete(item) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: item.meta?.short || item.handle || item.llmProviderID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.llmProviderDelete({ llmProviderID: item.llmProviderID })
    $toast.toastSuccess(t('notification.llmProvider.delete.success'))
    fetchList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.llmProvider.delete.error'))(e)
  }
}

onMounted(() => {
  fetchList()
  fetchTokenTotals()
})
</script>
