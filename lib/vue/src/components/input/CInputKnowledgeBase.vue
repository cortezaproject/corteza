<template>
  <div class="flex flex-col gap-3">
    <!-- Select + Create button -->
    <div class="flex gap-2">
      <Select
        v-model="pickerSelection"
        :options="availableOptions"
        :option-label="getOptionLabel"
        :placeholder="placeholder"
        :disabled="disabled"
        :loading="loading"
        class="flex-1"
        filter
        fluid
        @update:model-value="onPickerSelect"
        @show="onShow"
        :pt="{ overlay: { class: 'max-w-lg' } }"
      >
        <template #option="{ option }">
          <div class="flex flex-col w-full min-w-0 whitespace-normal break-words">
            <span>{{ option.title || option.handle || option.knowledgeBaseID }}</span>
            <small v-if="option.description" class="text-muted-color">
              <CMarkdownLine :source="option.description" />
            </small>
          </div>
        </template>
      </Select>
      <Button
        icon="pi pi-plus"
        :aria-label="createLabel"
        v-tooltip.top="createLabel"
        @click="openCreateDialog"
        :disabled="disabled"
      />
    </div>

    <!-- Selected KBs as rows -->
    <div v-if="selectedEntries.length" class="flex flex-col gap-2">
      <div
        v-for="entry in selectedEntries"
        :key="entry.kb.knowledgeBaseID"
        class="flex items-center gap-3 p-3 border border-surface rounded-lg"
      >
        <div class="flex flex-col gap-0.5 flex-1 min-w-0">
          <span class="font-medium text-color text-sm break-words">
            {{ entry.kb.title || entry.kb.handle || entry.kb.knowledgeBaseID }}
          </span>
          <small v-if="entry.kb.description" class="text-muted-color text-xs break-words">
            <CMarkdownLine :source="entry.kb.description" />
          </small>
        </div>

        <div class="flex items-center gap-1 shrink-0">
          <CPermissionsButton
            v-if="entry.kb.canGrant"
            :resource="`corteza::system:knowledge-base/${entry.kb.knowledgeBaseID}`"
            :title="entry.kb.title || entry.kb.handle"
            :target="entry.kb.title || entry.kb.handle"
            :outlined="false"
            text-style
            :aria-label="t('general.label.permissions')"
            :data-test-id="`kb-permissions-${entry.kb.knowledgeBaseID}`"
          />
          <Button
            icon="pi pi-pencil"
            severity="secondary"
            text
            size="small"
            @click="openEditDialog(entry.kb)"
          />
          <Button
            icon="pi pi-trash"
            severity="danger"
            text
            size="small"
            @click="removeEntry(entry)"
          />
        </div>
      </div>
    </div>

    <!-- Create/Edit KB Dialog -->
    <CDialog
      v-model:visible="dialogVisible"
      :title="editingKB ? editLabel : createDialogLabel"
      :closable="!saving"
      size="lg"
    >
      <div class="flex flex-col gap-4">
        <!-- Title -->
        <CFormGroup :label="titleLabel" input-id="kb-title">
          <InputText id="kb-title" v-model="dialogForm.title" />
        </CFormGroup>

        <!-- Description -->
        <CFormGroup :label="descriptionLabel" input-id="kb-description">
          <CMarkdownEditor id="kb-description" v-model="dialogForm.description" :rows="4" />
          <small class="text-muted-color">
            {{ descriptionHelp }}
          </small>
        </CFormGroup>

        <CInputToggleCard
          v-model="dialogForm.autoRetrieve"
          :label="t('agent.editor.knowledgeBases.autoRetrieve.label')"
          :description="t('agent.editor.knowledgeBases.autoRetrieve.help')"
          data-test-id="knowledge-auto-retrieve"
        />

        <CFormGroup :label="t('agent.editor.knowledgeBases.sources.label')">
          <CKnowledgeSources
            v-if="editingKB"
            :knowledgeBaseID="editingKB.knowledgeBaseID"
            :scan-reader="scanReader"
          />
          <small v-else class="text-description">
            {{ t('agent.editor.knowledgeBases.sources.saveFirst') }}
          </small>
        </CFormGroup>

        <!-- The modules whose records are searched, and in which fields -->
        <CFormGroup :label="composeContextLabel">
          <template #actions>
            <Button
              :label="addNamespaceLabel"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              @click="addNamespaceContext"
            />
          </template>

          <CFormList
            v-model="dialogForm.context.namespaces"
            :columns="[{ width: '1fr' }]"
            :empty-message="composeContextEmpty"
            fit-width
          >
            <template #row="{ item: nsCtx }">
              <div class="flex flex-col gap-2 min-w-0">
                <CInputNamespace
                  :model-value="nsCtx.namespaceID"
                  @update:model-value="onNamespaceChange(nsCtx, $event)"
                  :placeholder="namespacePlaceholder"
                />
                <MultiSelect
                  v-if="nsCtx.namespaceID"
                  :model-value="getModuleObjects(nsCtx)"
                  @update:model-value="onModuleSelect(nsCtx, $event)"
                  :options="nsCtx._moduleOptions || []"
                  option-label="name"
                  :placeholder="modulesPlaceholder"
                  display="chip"
                  filter
                  fluid
                  :loading="nsCtx._loadingModules"
                  @show="fetchModulesForNamespace(nsCtx)"
                />
                <div
                  v-for="mod in getModuleObjects(nsCtx)"
                  :key="mod.moduleID"
                  class="flex flex-col gap-1"
                  data-test-id="knowledge-module-fields"
                >
                  <span class="text-caption">
                    {{
                      t('agent.editor.knowledgeBases.fields.label', {
                        module: mod.name || mod.handle,
                      })
                    }}
                  </span>
                  <CInputSelect
                    :model-value="fieldsOf(nsCtx, mod.moduleID)"
                    multiple
                    :options="textFields(mod)"
                    option-label="label"
                    option-value="name"
                    :placeholder="t('agent.editor.knowledgeBases.fields.placeholder')"
                    @update:model-value="setFields(nsCtx, mod.moduleID, $event)"
                  />
                  <small v-if="!fieldsOf(nsCtx, mod.moduleID).length" class="text-description">
                    {{ t('agent.editor.knowledgeBases.fields.none') }}
                  </small>
                </div>
              </div>
            </template>
          </CFormList>
        </CFormGroup>
      </div>

      <template #footer>
        <div class="flex items-center justify-between w-full">
          <CInputDelete
            v-if="editingKB && editingKB.canDeleteKnowledgeBase !== false"
            :label="deleteLabel"
            :message="deleteMessage"
            :header="editingKB?.title || editingKB?.handle || deleteLabel"
            :disabled="saving"
            size="small"
            @confirm="deleteKnowledgeBase"
          />
          <span v-else />
          <div class="flex gap-2">
            <Button
              :label="cancelLabel"
              severity="secondary"
              text
              size="small"
              @click="dialogVisible = false"
              :disabled="saving"
            />
            <Button
              :label="saveLabel"
              severity="primary"
              size="small"
              @click="saveKnowledgeBase"
              :loading="saving"
            />
          </div>
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import {
  computed,
  defineAsyncComponent,
  inject,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue'
import CInputNamespace from './CInputNamespace.vue'
import CInputDelete from './CInputDelete.vue'
import CPermissionsButton from '../permissions/CPermissionsButton.vue'
import CFormList from './CFormList.vue'
import CMarkdownLine from '../CMarkdownLine.vue'
import CInputSelect from './CInputSelect.vue'
import CInputToggleCard from './CInputToggleCard.vue'
import CKnowledgeSources from '../agent/CKnowledgeSources.vue'
import { useI18n } from 'vue-i18n'

const CMarkdownEditor = defineAsyncComponent(() => import('./CMarkdownEditor.vue'))

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => [],
  },
  placeholder: {
    type: String,
    default: 'Select knowledge base to add...',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  // Labels (i18n injected from parent)
  createLabel: { type: String, default: 'Create new' },
  createDialogLabel: { type: String, default: 'Create Knowledge Base' },
  editLabel: { type: String, default: 'Edit Knowledge Base' },
  titleLabel: { type: String, default: 'Title' },
  descriptionLabel: { type: String, default: 'Description' },
  descriptionHelp: {
    type: String,
    default:
      'Free-text knowledge the agent should know about. Supports any text — policies, domain context, instructions, etc.',
  },
  composeContextLabel: { type: String, default: 'Compose Context' },
  namespacePlaceholder: { type: String, default: 'Select namespace...' },
  modulesPlaceholder: { type: String, default: 'Select modules...' },
  addNamespaceLabel: { type: String, default: 'Add' },
  composeContextEmpty: { type: String, default: 'No namespaces yet. Add one to get started.' },
  // Whose AI provider reads the scans added to a topic; see CKnowledgeSources.
  scanReader: { type: Object, default: null },
  saveLabel: { type: String, default: 'Save' },
  cancelLabel: { type: String, default: 'Cancel' },
  deleteLabel: { type: String, default: 'Delete' },
  deleteMessage: {
    type: String,
    default: 'Are you sure you want to permanently delete this knowledge base?',
  },
})

const emit = defineEmits(['update:modelValue'])

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')

const allKnowledgeBases = ref([])
const loading = ref(false)
const pickerSelection = ref(null)

// Each entry: { kb: <full KB object> }
const selectedEntries = ref([])

// Dialog state
const dialogVisible = ref(false)
const editingKB = ref(null)
const saving = ref(false)
const dialogForm = ref(emptyForm())

let cancelCurrentRequest = null

function emptyForm() {
  return {
    title: '',
    description: '',
    autoRetrieve: false,
    context: { namespaces: [] },
  }
}

function getOptionLabel(kb) {
  if (!kb) return ''
  return kb.title || kb.handle || kb.knowledgeBaseID
}

// Options not yet selected
const availableOptions = computed(() => {
  const selectedIds = new Set(selectedEntries.value.map(e => e.kb.knowledgeBaseID))
  return allKnowledgeBases.value.filter(kb => !selectedIds.has(kb.knowledgeBaseID))
})

// --- Fetching KBs ---

async function fetchKnowledgeBases() {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
    cancelCurrentRequest = null
  }

  loading.value = true
  try {
    const { response, cancel } = $SystemAPI.knowledgeBaseListCancellable({ limit: 100 })
    cancelCurrentRequest = cancel

    // Sorted here: the server does not sort knowledge bases by title.
    const result = await response()
    const set = Array.isArray(result) ? result : result.set || []
    allKnowledgeBases.value = [...set].sort((a, b) =>
      getOptionLabel(a).localeCompare(getOptionLabel(b)),
    )
  } catch (e) {
    if (e?.message !== 'canceled') {
      allKnowledgeBases.value = []
    }
  } finally {
    loading.value = false
    cancelCurrentRequest = null
  }
}

function onShow() {
  if (allKnowledgeBases.value.length === 0) {
    fetchKnowledgeBases()
  }
}

// --- Selection handling ---

function onPickerSelect(kb) {
  if (!kb) return
  if (!selectedEntries.value.find(e => e.kb.knowledgeBaseID === kb.knowledgeBaseID)) {
    selectedEntries.value.push({ kb })
    emitValue()
  }
  // Clear the picker
  pickerSelection.value = null
}

function removeEntry(entry) {
  selectedEntries.value = selectedEntries.value.filter(
    e => e.kb.knowledgeBaseID !== entry.kb.knowledgeBaseID,
  )
  emitValue()
  nextTick(() => {
    pickerSelection.value = null
  })
}

function emitValue() {
  emit(
    'update:modelValue',
    selectedEntries.value.map(e => e.kb.knowledgeBaseID),
  )
}

// Sync from modelValue (e.g. on load)
function syncFromModelValue() {
  const ids = props.modelValue || []
  if (ids.length === 0) {
    selectedEntries.value = []
    return
  }

  // Build entries from known KBs
  const newEntries = []
  for (const id of ids) {
    // Already in entries?
    const existing = selectedEntries.value.find(
      e => e.kb.knowledgeBaseID === id || e.kb.knowledgeBaseID === String(id),
    )
    if (existing) {
      newEntries.push(existing)
      continue
    }

    // Find in loaded KBs
    const kb = allKnowledgeBases.value.find(
      k => k.knowledgeBaseID === id || k.knowledgeBaseID === String(id),
    )
    if (kb) {
      newEntries.push({ kb })
    } else {
      // Need to load individually
      loadKnowledgeBaseById(id)
    }
  }

  selectedEntries.value = newEntries
}

async function loadKnowledgeBaseById(kbID) {
  if (!kbID || kbID === '0' || !$SystemAPI) return
  try {
    const kb = await $SystemAPI.knowledgeBaseRead({ knowledgeBaseID: kbID })
    if (kb) {
      if (!allKnowledgeBases.value.find(o => o.knowledgeBaseID === kb.knowledgeBaseID)) {
        allKnowledgeBases.value = [...allKnowledgeBases.value, kb]
      }
      if (!selectedEntries.value.find(e => e.kb.knowledgeBaseID === kb.knowledgeBaseID)) {
        selectedEntries.value.push({ kb })
      }
    }
  } catch {
    // KB not found
  }
}

// --- Dialog ---

function openCreateDialog() {
  editingKB.value = null
  dialogForm.value = emptyForm()
  dialogVisible.value = true
}

function openEditDialog(kb) {
  editingKB.value = kb
  dialogForm.value = {
    title: kb.title || '',
    description: kb.description || '',
    autoRetrieve: !!kb.autoRetrieve,
    context: kb.context ? JSON.parse(JSON.stringify(kb.context)) : { namespaces: [] },
  }
  // Pre-fetch modules for each namespace context
  dialogForm.value.context.namespaces.forEach(nsCtx => {
    nsCtx._moduleOptions = []
    nsCtx._loadingModules = false
    if (nsCtx.namespaceID) {
      fetchModulesForNamespace(nsCtx)
    }
  })
  dialogVisible.value = true
}

async function saveKnowledgeBase() {
  saving.value = true
  try {
    const context = {
      namespaces: dialogForm.value.context.namespaces
        .filter(ns => ns.namespaceID)
        .map(ns => {
          const moduleIDs = ns.moduleIDs || []
          const fields = (ns.fields || []).filter(
            f => f.fields?.length && moduleIDs.some(id => String(id) === String(f.moduleID)),
          )
          return { namespaceID: ns.namespaceID, moduleIDs, ...(fields.length ? { fields } : {}) }
        }),
    }

    let kb
    if (editingKB.value) {
      kb = await $SystemAPI.knowledgeBaseUpdate({
        knowledgeBaseID: editingKB.value.knowledgeBaseID,
        title: dialogForm.value.title,
        description: dialogForm.value.description,
        autoRetrieve: dialogForm.value.autoRetrieve,
        context: context.namespaces.length > 0 ? context : undefined,
        updatedAt: editingKB.value.updatedAt,
      })

      // Update in allKnowledgeBases
      const idx = allKnowledgeBases.value.findIndex(o => o.knowledgeBaseID === kb.knowledgeBaseID)
      if (idx >= 0) allKnowledgeBases.value[idx] = kb

      // Update in selected entries
      const entry = selectedEntries.value.find(e => e.kb.knowledgeBaseID === kb.knowledgeBaseID)
      if (entry) entry.kb = kb
    } else {
      kb = await $SystemAPI.knowledgeBaseCreate({
        title: dialogForm.value.title,
        description: dialogForm.value.description,
        autoRetrieve: dialogForm.value.autoRetrieve,
        context: context.namespaces.length > 0 ? context : undefined,
      })

      // Add to list and auto-select
      allKnowledgeBases.value = [...allKnowledgeBases.value, kb]
      selectedEntries.value.push({ kb })
      emitValue()

      // A new topic stays open, so its files and pages can be added
      editingKB.value = kb
      return
    }

    dialogVisible.value = false
  } catch {
    // silent
  } finally {
    saving.value = false
  }
}

async function deleteKnowledgeBase() {
  if (!editingKB.value) return
  saving.value = true
  try {
    await $SystemAPI.knowledgeBaseDelete({
      knowledgeBaseID: editingKB.value.knowledgeBaseID,
    })

    // Remove from options and selection
    const id = editingKB.value.knowledgeBaseID
    allKnowledgeBases.value = allKnowledgeBases.value.filter(o => o.knowledgeBaseID !== id)
    selectedEntries.value = selectedEntries.value.filter(e => e.kb.knowledgeBaseID !== id)
    emitValue()

    dialogVisible.value = false
  } catch {
    // silent
  } finally {
    saving.value = false
  }
}

// --- Compose Context helpers ---

function addNamespaceContext() {
  dialogForm.value.context.namespaces.push({
    namespaceID: null,
    moduleIDs: [],
    _moduleOptions: [],
    _loadingModules: false,
  })
}

async function fetchModulesForNamespace(nsCtx) {
  if (!nsCtx.namespaceID || !$ComposeAPI) return

  nsCtx._loadingModules = true
  try {
    const result = await $ComposeAPI.moduleList({
      namespaceID: nsCtx.namespaceID,
      limit: 100,
      sort: 'name ASC',
    })
    nsCtx._moduleOptions = result.set || []
  } catch {
    nsCtx._moduleOptions = []
  } finally {
    nsCtx._loadingModules = false
  }
}

function getModuleObjects(nsCtx) {
  if (!nsCtx.moduleIDs?.length || !nsCtx._moduleOptions?.length) return []
  return nsCtx._moduleOptions.filter(
    m => nsCtx.moduleIDs.includes(m.moduleID) || nsCtx.moduleIDs.includes(String(m.moduleID)),
  )
}

function onNamespaceChange(nsCtx, namespaceID) {
  nsCtx.namespaceID = namespaceID
  nsCtx.moduleIDs = []
  nsCtx.fields = []
}

// The fields of a module whose values a search matches as text.
const TEXT_KINDS = ['String', 'Email', 'Url', 'Select']

function textFields(mod) {
  return (mod.fields || [])
    .filter(f => TEXT_KINDS.includes(f.kind))
    .map(f => ({ name: f.name, label: f.label || f.name }))
}

function fieldsOf(nsCtx, moduleID) {
  const entry = (nsCtx.fields || []).find(f => String(f.moduleID) === String(moduleID))
  return entry?.fields || []
}

function setFields(nsCtx, moduleID, names) {
  const rest = (nsCtx.fields || []).filter(f => String(f.moduleID) !== String(moduleID))
  nsCtx.fields = names?.length ? [...rest, { moduleID, fields: names }] : rest
}

function onModuleSelect(nsCtx, modules) {
  nsCtx.moduleIDs = modules.map(m => m.moduleID)
}

// --- Watchers ---

watch(
  () => props.modelValue,
  () => syncFromModelValue(),
  { deep: true, immediate: true },
)

watch(
  () => allKnowledgeBases.value.length,
  () => {
    if (props.modelValue?.length && allKnowledgeBases.value.length) {
      syncFromModelValue()
    }
  },
)

onMounted(() => {
  fetchKnowledgeBases()
})

onBeforeUnmount(() => {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
  }
})
</script>
