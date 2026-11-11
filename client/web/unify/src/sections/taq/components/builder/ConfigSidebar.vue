<template>
  <div class="flex flex-col h-full flex-1 overflow-auto">
    <!-- Header: laid out as the console's header card -->
    <div class="flex items-start gap-3 px-4 py-3 group/header" data-test-id="taq-step-header">
      <TaqTile
        :icon="node.data?.icon"
        :fallback="node.type === 'trigger' ? DEFAULT_ICONS.TRIGGER : DEFAULT_ICONS.ACTION"
        :hue="tile.hue"
        :connector="tile.connector"
        solid
      />
      <div class="flex-1 min-w-0 min-h-10 flex flex-col justify-center">
        <div v-if="isEditingLabel" class="flex items-center gap-2">
          <InputText
            ref="labelInputRef"
            v-model="editLabelValue"
            @keyup.enter="saveLabel"
            @blur="saveLabel"
            size="small"
            class="w-full"
          />
        </div>
        <h3
          v-else
          class="text-lg font-semibold leading-tight text-color min-w-0 flex items-start gap-2"
        >
          <span class="min-w-0 whitespace-normal break-words">
            {{ node.data?.label || $t('builder.configSidebar.node') }}
          </span>
          <Button
            v-if="!readOnly && node.type !== 'end'"
            icon="pi pi-pencil"
            text
            rounded
            size="small"
            :aria-label="$t('builder.configSidebar.editName')"
            class="opacity-0 group-hover/header:opacity-100 transition-opacity !w-6 !h-6 !p-0 shrink-0 -my-0.5"
            @click="startEditLabel"
          />
        </h3>

        <!-- Description -->
        <div class="mt-0.5 group/desc">
          <Textarea
            v-if="isEditingDescription"
            ref="descriptionInputRef"
            v-model="editDescriptionValue"
            autoResize
            rows="2"
            class="w-full text-sm"
            @blur="saveDescription"
          />
          <div v-else class="flex items-start gap-2">
            <div
              class="text-description whitespace-pre-wrap"
              :class="{ 'italic opacity-75': !node.data?.description }"
            >
              {{ node.data?.description || $t('builder.configSidebar.noDescription') }}
            </div>
            <Button
              v-if="!readOnly"
              icon="pi pi-pencil"
              text
              rounded
              size="small"
              :aria-label="$t('builder.configSidebar.editDescription')"
              class="opacity-0 group-hover/desc:opacity-100 transition-opacity !w-6 !h-6 !p-0 shrink-0 -my-1"
              @click="startEditDescription"
            />
          </div>
        </div>
      </div>
      <div class="flex items-center gap-1 shrink-0 -my-1">
        <Button
          v-if="hasConfiguration"
          icon="pi pi-refresh"
          text
          rounded
          size="small"
          :loading="refreshingOptions"
          v-tooltip.bottom="$t('builder.configSidebar.refreshOptions', 'Refresh available options')"
          :aria-label="$t('builder.configSidebar.refreshOptions')"
          @click="handleRefreshOptions"
        />
        <Button
          icon="pi pi-times"
          text
          rounded
          size="small"
          :aria-label="$t('builder.configSidebar.close')"
          @click="emit('close')"
        />
      </div>
    </div>

    <!-- A read-only TAQ shows its settings but takes no input in them. -->
    <div
      class="flex-1 overflow-auto px-4 pt-2 pb-4"
      :inert="readOnly || undefined"
      data-test-id="taq-step-settings"
    >
      <!-- Function form for step/iterator configuration -->
      <FunctionForm
        v-if="
          (node.type === 'iterator' || (node.type !== 'trigger' && node.type !== 'branch')) &&
          functionDefinition?.segments?.length
        "
        ref="functionFormRef"
        :function-def="functionDefinition"
        :arguments="node.data?.arguments || []"
        :upstream-results="upstreamResults"
        :nodes="nodes"
        @update:arguments="onArgumentsUpdate"
        @toggle-reference="onToggleReference"
        class="mb-4"
      />

      <!-- What the run returns when it ends here -->
      <EndReturnsForm
        v-if="node.type === 'end'"
        ref="returnsFormRef"
        :arguments="node.data?.arguments || []"
        class="mb-4"
        @update:arguments="onArgumentsUpdate"
        @toggle-reference="onToggleReference"
      />

      <!-- Input schema editor for the agent trigger (params the agent must pass) -->
      <InputSchemaEditor
        v-if="node.type === 'trigger' && node.data?.nodeType === 'onAgentic'"
        :model-value="node.data?.inputSchema || []"
        class="mb-4"
        @update:model-value="onInputSchemaUpdate"
      />

      <!-- Trigger form for trigger configuration -->
      <TriggerForm
        v-if="node.type === 'trigger' && triggerDefinition?.segments?.length"
        :trigger-def="triggerDefinition"
        :constraints="node.data?.constraints || []"
        @update:constraints="onConstraintsUpdate"
        class="mb-4"
      />

      <!-- Branch configuration (only for branch nodes) -->
      <div v-if="node.type === 'branch' && !readOnly" class="mb-4">
        <!-- Gateway type -->
        <CFormGroup :label="$t('builder.branch.gatewayType')" class="mb-4">
          <CInputSelect
            :model-value="gatewayType"
            :options="gatewayOptions"
            option-label="label"
            option-value="value"
            class="w-full"
            @update:model-value="onGatewayTypeChange"
          >
            <template #value="{ value }">
              <span>{{ gatewayOptions.find(o => o.value === value)?.label }}</span>
            </template>
            <template #option="{ option }">
              <div class="flex flex-col gap-1">
                <span class="font-medium">{{ option.label }}</span>
                <span class="text-xs text-muted-color">{{ option.description }}</span>
              </div>
            </template>
          </CInputSelect>
        </CFormGroup>

        <!-- Branch outputs -->
        <div class="text-sm font-medium text-color mb-2">
          {{ $t('builder.configSidebar.branches') }}
        </div>
        <div class="flex flex-col gap-2">
          <Panel
            toggleable
            v-for="(data, index) in branchOutputs"
            :key="data.edgeId"
            :header="
              index === 0
                ? $t('builder.branch.if')
                : index === branchOutputs.length - 1
                  ? $t('builder.branch.else')
                  : $t('builder.branch.elseIf')
            "
            class="transition-opacity"
            :pt="{
              root: { style: 'overflow: hidden; min-width: 0' },
              toggleableContent: { style: 'overflow: hidden' },
              content: { style: 'padding: 0.5rem !important; overflow: hidden; min-width: 0' },
            }"
            :class="{
              'cursor-grab': index < branchOutputs.length - 1,
              'opacity-50': dragIndex === index,
            }"
            :draggable="index < branchOutputs.length - 1"
            @dragstart="onDragStart(index, $event)"
            @dragover.prevent="onDragOver(index)"
            @dragleave="onDragLeave"
            @drop.prevent="onDrop(index)"
            @dragend="onDragEnd"
          >
            <!-- Condition builder (not for the last/Else branch) -->
            <ConditionBuilder
              v-if="index < branchOutputs.length - 1"
              :model-value="data.condition"
              :edge-id="data.edgeId"
              @update:model-value="onBranchConditionChange(data.edgeId, $event)"
              @toggle-reference="onConditionToggleReference"
            />
            <span v-else class="text-sm text-muted-color">
              {{ $t('builder.branch.defaultPath') }}
            </span>
          </Panel>
        </div>
      </div>

      <!-- Spacer -->
      <div class="flex-1" />

      <!-- Branch-specific actions -->
      <div v-if="node.type === 'branch'" class="mb-4">
        <Button
          :label="$t('builder.configSidebar.addElseIf')"
          icon="pi pi-plus"
          severity="secondary"
          outlined
          class="w-full"
          @click="emit('addBranch')"
        />
      </div>
    </div>

    <!-- Delete action at bottom -->
    <div v-if="!readOnly && node.type !== 'end'" class="px-4 pb-4 flex flex-col">
      <CInputDelete
        :label="$t('builder.configSidebar.deleteNode')"
        :message="$t('builder.confirmDelete.message')"
        :header="node.data?.label || $t('builder.configSidebar.node')"
        outlined
        size="small"
        @confirm="emit('delete')"
      />
    </div>
  </div>
</template>

<script setup>
import { components, useAutomationStore } from '@planetcrust/human-vue'
import { DEFAULT_ICONS } from '@planetcrust/human-js/src/automation/types/icon'
import { computed, inject, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { conditionToShort, opLabels } from '@/sections/taq/utils/taq-parser'
import TaqTile from '../common/TaqTile.vue'
import { hueOfHeading, stepTile, triggerTile } from '../../config/categories'
import ConditionBuilder from './condition/ConditionBuilder.vue'
import EndReturnsForm from './form/EndReturnsForm.vue'
import FunctionForm from './form/FunctionForm.vue'
import InputSchemaEditor from './form/InputSchemaEditor.vue'
import TriggerForm from './form/TriggerForm.vue'

const { CInputDelete, CInputSelect } = components

const { t } = useI18n()

const props = defineProps({
  node: { type: Object, required: true },
  edges: { type: Array, default: () => [] },
  nodes: { type: Array, default: () => [] },
  functions: { type: Array, default: () => [] },
  triggers: { type: Array, default: () => [] },
  upstreamResults: { type: Array, default: () => [] },
  readOnly: { type: Boolean, default: false },
})

// The selected node's tile, solid as it is on the canvas, in its category's hue.
const tile = computed(() => {
  const data = props.node.data || {}
  if (props.node.type === 'trigger')
    return triggerTile(data.nodeType, data.resourceType, props.triggers)
  if (props.node.type === 'branch') return { hue: hueOfHeading('automation') }
  return stepTile(data.nodeType, props.functions)
})

import { provide, toRef } from 'vue'
provide('taq-nodes', toRef(props, 'nodes'))
provide('taq-upstream-results', toRef(props, 'upstreamResults'))

// Bumped when the user hits refresh, so specialized inputs re-fetch their data.
const refreshNonce = ref(0)
provide('taq-refresh-nonce', refreshNonce)

const functionFormRef = ref(null)
const returnsFormRef = ref(null)

const emit = defineEmits([
  'close',
  'delete',
  'addBranch',
  'reorderBranches',
  'updateArguments',
  'updateConstraints',
  'updateInputSchema',
  'toggleReference',
  'updateGatewayType',
  'updateBranchExpr',
  'updateMetadata',
])

const isEditingLabel = ref(false)
const editLabelValue = ref('')
const labelInputRef = ref(null)

const isEditingDescription = ref(false)
const editDescriptionValue = ref('')
const descriptionInputRef = ref(null)

function startEditLabel() {
  editLabelValue.value = props.node.data?.label || ''
  isEditingLabel.value = true
  nextTick(() => {
    labelInputRef.value?.$el?.focus()
  })
}

function saveLabel() {
  if (!isEditingLabel.value) return
  isEditingLabel.value = false
  if (editLabelValue.value !== props.node.data?.label) {
    emit('updateMetadata', { label: editLabelValue.value })
  }
}

function startEditDescription() {
  editDescriptionValue.value = props.node.data?.description || ''
  isEditingDescription.value = true
  nextTick(() => {
    descriptionInputRef.value?.$el?.focus()
  })
}

function saveDescription() {
  if (!isEditingDescription.value) return
  isEditingDescription.value = false
  if (editDescriptionValue.value !== props.node.data?.description) {
    emit('updateMetadata', { description: editDescriptionValue.value })
  }
}

// Look up function definition from store.functions by node.data.nodeType (which holds the function ref)
const functionDefinition = computed(() => {
  const nodeType = props.node.data?.nodeType
  if (!nodeType) return null
  return props.functions.find(f => f.ref === nodeType) || null
})

// Re-run discovery for the selected connection, then reload the construct
// library so refreshed options (e.g. spreadsheets) show in the pickers.
const store = useAutomationStore()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')
const refreshingOptions = ref(false)

// Connection functions always declare a configurationID param.
const hasConfiguration = computed(() =>
  (functionDefinition.value?.parameters || []).some(p => p.argumentName === 'configurationID'),
)

const selectedConfigurationID = computed(() => {
  const arg = (props.node.data?.arguments || []).find(a => a.argumentName === 'configurationID')
  return arg?.value || null
})

async function handleRefreshOptions() {
  const configID = selectedConfigurationID.value
  if (!configID) {
    $toast?.toastWarning(
      t('builder.configSidebar.selectConfigurationFirst', 'Select a configuration first'),
    )
    return
  }
  refreshingOptions.value = true
  try {
    await $SystemAPI.api().post(`/configured-connections/${configID}/refresh-discovery`)
    await store.loadFunctions()
    // Signal specialized inputs (e.g. the sheet-row column list) to re-fetch.
    refreshNonce.value++
    $toast?.toastSuccess(t('builder.configSidebar.optionsRefreshed', 'Refreshed available options'))
  } catch (e) {
    const detail = e?.response?.data?.error?.message || e?.message || ''
    const prefix = t('builder.configSidebar.optionsRefreshError', 'Could not refresh options')
    $toast?.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
  } finally {
    refreshingOptions.value = false
  }
}

// Look up trigger definition from store.triggers by eventType
const triggerDefinition = computed(() => {
  if (props.node.type !== 'trigger') return null
  const eventType = props.node.data?.nodeType
  const resourceType = props.node.data?.resourceType
  if (!eventType) return null
  return (
    props.triggers.find(
      t => t.eventType === eventType && (!resourceType || t.resourceType === resourceType),
    ) || null
  )
})

// Handle argument updates from FunctionForm
function onArgumentsUpdate(args) {
  emit('updateArguments', args)
}

// Handle constraint updates from TriggerForm
function onConstraintsUpdate(constraints) {
  emit('updateConstraints', constraints)
}

// Handle inputSchema updates from InputSchemaEditor (agent trigger only)
function onInputSchemaUpdate(inputSchema) {
  emit('updateInputSchema', inputSchema)
}

// Handle reference toggle from FunctionForm
function onToggleReference(argumentInfo) {
  emit('toggleReference', argumentInfo)
}

// Apply a reference selection from the ReferencePanel
function applyReference(argumentName, ref, target) {
  const form = props.node.type === 'end' ? returnsFormRef.value : functionFormRef.value
  form?.onReferenceSelect(argumentName, ref, target)
}

// Expose applyReference for parent (Builder.vue)
defineExpose({ applyReference })

// Get branch outputs from edges
const branchOutputs = ref([])

watch(
  () => [props.edges, props.node.id],
  () => {
    if (props.node.type !== 'branch') {
      branchOutputs.value = []
      return
    }

    // Find edges originating from this branch
    const outputs = props.edges
      .filter(e => e.source === props.node.id)
      .map(edge => {
        const targetNode = props.nodes.find(n => n.id === edge.target)
        const condition = edge.data?.condition || null
        return {
          edgeId: edge.id,
          targetId: edge.target,
          label: targetNode?.data?.label || t('builder.configSidebar.end'),
          condition,
          conditionSummary: condition ? conditionToShort(condition, opLabels(t)) : '',
        }
      })

    branchOutputs.value = outputs
  },
  { immediate: true, deep: true },
)

// Drag-and-drop state for branch reordering
const dragIndex = ref(null)
const dropTarget = ref(null)

function onDragStart(index, event) {
  dragIndex.value = index
  event.dataTransfer.effectAllowed = 'move'
}

function onDragOver(index) {
  const lastIndex = branchOutputs.value.length - 1
  if (dragIndex.value !== null && dragIndex.value !== index && index < lastIndex) {
    dropTarget.value = index
  }
}

function onDragLeave() {
  dropTarget.value = null
}

function onDrop(index) {
  const lastIndex = branchOutputs.value.length - 1
  if (dragIndex.value === null || dragIndex.value === index || index >= lastIndex) return

  const items = [...branchOutputs.value]
  const [moved] = items.splice(dragIndex.value, 1)
  items.splice(index, 0, moved)
  branchOutputs.value = items

  emit(
    'reorderBranches',
    items.map(b => b.edgeId),
  )
  dragIndex.value = null
  dropTarget.value = null
}

function onDragEnd() {
  dragIndex.value = null
  dropTarget.value = null
}

// Gateway type options and state
const gatewayOptions = [
  {
    label: t('builder.branch.exclusive'),
    value: 'gatewayExclusive',
    description: t('builder.branch.exclusiveHint'),
  },
  {
    label: t('builder.branch.inclusive'),
    value: 'gatewayInclusive',
    description: t('builder.branch.inclusiveHint'),
  },
]

const gatewayType = computed(() => {
  const raw = props.node.data?.nodeType
  return raw === 'gatewayExclusive' || raw === 'gatewayInclusive' ? raw : 'gatewayExclusive'
})

function onGatewayTypeChange(value) {
  emit('updateGatewayType', value)
}

function onBranchConditionChange(edgeId, condition) {
  emit('updateBranchExpr', { edgeId, condition })
}

// Forward condition reference toggle to Builder.vue (opens ReferencePanel)
function onConditionToggleReference(ctx) {
  emit('toggleReference', `condition:${ctx.edgeId}:${ctx.side}:${ctx.rowIndex}`)
}
</script>

<style scoped>
:deep(.p-datatable-tbody > tr) {
  background: transparent !important;
}

:deep(.p-datatable-header) {
  display: none;
}

:deep(.p-datatable .p-datatable-thead) {
  display: none;
}
</style>
