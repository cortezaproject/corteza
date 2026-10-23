<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.code-snippets.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="console:code-snippets"
      :title="$t('system.code-snippets.list.title')"
      :description="$t('system.code-snippets.list.description')"
      primary-key="id"
      :fields="fields"
      :items="visible"
      :filter="filter"
      :sorting="{}"
      :pagination="{}"
      :loading="loading"
      :action-items="canCreate ? getActions : undefined"
      :reorderable-rows="canCreate && !filter.query"
      :translations="{
        searchPlaceholder: $t('system.code-snippets.list.search'),
        noItems: $t('system.code-snippets.list.empty'),
        resourceSingle: $t('general.label.code-snippet.single'),
        resourcePlural: $t('general.label.code-snippet.plural'),
      }"
      hide-pagination
      clickable
      class="h-full"
      data-test-id="code-snippets-list"
      @update:filter="Object.assign(filter, $event)"
      @row-click="({ data }) => openEditor(data)"
      @row-reorder="onReorder"
    >
      <template #header>
        <div class="flex flex-1 min-w-0 flex-wrap items-center gap-3">
          <Button
            v-if="canCreate"
            :label="$t('system.code-snippets.list.new')"
            icon="pi pi-plus"
            size="small"
            :to="{ name: 'system.codeSnippets.create' }"
            as="router-link"
          />
          <span v-if="canCreate && snippets.length > 1" class="text-sm text-muted-color">
            {{
              filter.query
                ? $t('system.code-snippets.list.orderWhileSearching')
                : $t('system.code-snippets.list.order')
            }}
          </span>
        </div>
      </template>

      <template #body-description="{ data }">
        <span class="text-sm text-muted-color whitespace-normal break-words">
          {{ data.description }}
        </span>
      </template>

      <template #body-enabled="{ data }">
        <CPill
          :tone="data.enabled ? 'green' : 'neutral'"
          variant="outline"
          :icon="data.enabled ? 'pi pi-check-circle' : 'pi pi-pause-circle'"
        >
          {{ data.enabled ? $t('general.enabled') : $t('general.disabled') }}
        </CPill>
      </template>

      <template #body-changedAt="{ data }">
        {{ changedAtText(data) }}
      </template>
    </CResourceList>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  changedAtField,
  changedAtText,
  components,
  useConfirmDelete,
  useRBACStore,
} from '@planetcrust/human-vue'
import { deleteSnippet, loadSnippets, reorderSnippets } from './snippets'

const { CPill, CResourceList, CViewContainer } = components
const { t } = useI18n()
const router = useRouter()
const { confirmDelete } = useConfirmDelete()
const rbac = useRBACStore()

// Snippets are one system setting: adding, changing, ordering and removing
// them all take the right to manage settings.
const canCreate = computed(() => rbac.can('system/', 'settings.manage'))

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const snippets = ref([])
const filter = reactive({ query: '' })

// The setting is read whole, so search narrows it here; rows keep load order.
const visible = computed(() => {
  const q = filter.query.trim().toLowerCase()
  if (!q) return snippets.value
  return snippets.value.filter(s => [s.name, s.description].some(v => v?.toLowerCase().includes(q)))
})

const fields = [
  { key: 'name', header: t('system.code-snippets.list.columns.name') },
  { key: 'description', header: t('general.description') },
  { key: 'enabled', header: t('system.code-snippets.list.columns.status') },
  changedAtField(t('general.columns.changedAt'), { sortable: false }),
]

function openEditor(snippet) {
  if (!snippet?.id) return
  router.push({ name: 'system.codeSnippets.edit', params: { snippetID: snippet.id } })
}

function getActions(snippet) {
  return [
    {
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () =>
        confirmDelete({
          message: t('general.confirm.delete'),
          header: snippet.name,
          onConfirm: () => remove(snippet),
        }),
    },
  ]
}

async function load() {
  loading.value = true
  try {
    snippets.value = await loadSnippets($SystemAPI)
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.code-snippet.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function remove(snippet) {
  try {
    snippets.value = await deleteSnippet($SystemAPI, snippet.id)
    $toast.toastSuccess(t('notification.settings.code-snippet.delete.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.code-snippet.delete.error'))(e)
  }
}

async function onReorder({ value }) {
  const previous = snippets.value
  snippets.value = value
  try {
    snippets.value = await reorderSnippets(
      $SystemAPI,
      value.map(s => s.id),
    )
    $toast.toastSuccess(t('notification.settings.code-snippet.update.success'))
  } catch (e) {
    snippets.value = previous
    $toast.toastErrorHandler(t('notification.settings.code-snippet.update.error'))(e)
  }
}

onMounted(load)
</script>
