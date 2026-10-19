<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.code-snippets.list.title') }}</span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <CViewContainer v-else scroll>
    <CEditorSection
      id="snippets"
      icon="pi pi-code"
      :title="$t('system.code-snippets.list.title')"
      :description="$t('system.code-snippets.list.description')"
    >
      <CResourceTable
        :items="snippets"
        :fields="fields"
        :action-items="canCreate ? getActions : undefined"
        primary-key="id"
        :reorderable-rows="canCreate"
        :row-class="() => 'cursor-pointer'"
        data-test-id="code-snippets-list"
        @row-click="({ data }) => openEditor(data)"
        @row-reorder="onReorder"
      >
        <template #header>
          <div class="flex flex-wrap items-center gap-3">
            <Button
              v-if="canCreate"
              :label="$t('system.code-snippets.list.new')"
              icon="pi pi-plus"
              size="small"
              :to="{ name: 'system.codeSnippets.create' }"
              as="router-link"
            />
            <span v-if="canCreate && snippets.length > 1" class="text-sm text-muted-color">
              {{ $t('system.code-snippets.list.order') }}
            </span>
          </div>
        </template>
        <template #body-enabled="{ data }">
          <i
            :class="data.enabled ? 'pi pi-check text-green-500' : 'pi pi-times text-muted-color'"
          />
        </template>
      </CResourceTable>
    </CEditorSection>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { components, useConfirmDelete, useRBACStore } from '@planetcrust/human-vue'
import { deleteSnippet, loadSnippets, reorderSnippets } from './snippets'

const { CEditorSection, CResourceTable, CViewContainer } = components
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

const fields = [
  { key: 'name', header: t('system.code-snippets.list.columns.name') },
  {
    key: 'enabled',
    header: t('system.code-snippets.list.columns.enabled'),
    headerStyle: 'width: 6rem',
    headerClass: 'text-center',
    bodyClass: 'text-center',
  },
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
