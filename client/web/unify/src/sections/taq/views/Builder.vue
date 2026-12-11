<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="editor.loadError.value">{{ $t('builder.loadFailed.title') }}</span>
    <div
      v-else
      class="flex items-center gap-2 group/title hover:bg-emphasis px-2 py-1 rounded-border cursor-pointer -ms-2 transition-colors"
      @click="showConfigDialog = true"
    >
      <TopbarTile v-if="editor.isSaved.value" v-bind="topbarTile" />
      {{ editor.name.value }}
      <Button
        icon="pi pi-pencil"
        text
        rounded
        size="small"
        class="!w-5 !h-5 !p-0 shrink-0"
        :aria-label="$t('builder.canvas.editSettings')"
        data-title-exclude
      />
    </div>
  </Teleport>

  <!-- Loading state -->
  <CLoadingState v-if="editor.loading.value" fill />

  <div
    v-else-if="editor.loadError.value"
    class="h-full flex items-center justify-center p-4"
    data-test-id="taq-load-error"
  >
    <CEmptyState class="max-w-lg w-full">
      <div class="flex flex-col items-center gap-3">
        <i class="pi pi-exclamation-triangle text-2xl text-red-500" />
        <span class="text-color whitespace-normal break-words">{{ editor.loadError.value }}</span>
        <Button
          :label="$t('builder.loadFailed.back')"
          icon="pi pi-arrow-left"
          severity="secondary"
          @click="goBack"
        />
      </div>
    </CEmptyState>
  </div>

  <div v-else ref="layoutRef" class="builder-layout h-full flex flex-col relative overflow-hidden">
    <!-- Top-left overlay actions -->
    <div
      ref="overlayRef"
      class="absolute top-3 start-3 bottom-20 z-20 flex flex-col gap-2 max-w-screen-lg pointer-events-none [&>*]:pointer-events-auto"
    >
      <RouterLink
        v-if="projectLink"
        :to="projectLink"
        class="w-fit inline-flex items-center gap-2 px-3 py-1.5 rounded-lg border border-surface bg-surface shadow-sm text-sm font-medium text-color hover:bg-emphasis"
        data-test-id="taq-project-back"
      >
        <i class="pi pi-arrow-left text-xs" />
        {{ $t('project.console.automations.backToProject', { project: editor.projectName.value }) }}
      </RouterLink>

      <CNotice
        v-if="editor.readOnly.value"
        :tone="editor.locked.value ? 'attention' : 'neutral'"
        icon="pi pi-lock"
        data-test-id="taq-read-only"
        class="w-fit max-w-lg"
      >
        {{ $t(readOnlyNotice) }}
      </CNotice>

      <!-- Optional Description -->
      <MarkdownText
        v-if="editor.automation.value.meta?.description"
        :source="editor.automation.value.meta.description"
        :html="false"
        class="text-sm text-muted-color px-1"
      />

      <div class="flex items-center gap-2">
        <!-- Main toggle/run card -->
        <div
          class="flex items-center gap-3 bg-surface rounded-lg border border-surface px-3 py-2 shadow-sm"
        >
          <div class="flex items-center gap-2">
            <ToggleSwitch
              :model-value="editor.enabled.value"
              :disabled="editor.readOnly.value"
              @update:model-value="toggleEnabled"
              input-id="taq-enabled"
            />
            <label for="taq-enabled" class="text-sm">{{ $t('builder.enabled') }}</label>
          </div>
          <template v-if="editor.isSaved.value && !editor.isEmpty.value && editor.mayRun.value">
            <Divider layout="vertical" class="!m-0" />
            <Button
              :label="$t('builder.run')"
              icon="pi pi-play"
              severity="success"
              outlined
              size="small"
              :loading="editor.running.value"
              :disabled="editor.running.value"
              data-test-id="taq-run"
              @click="onRunClick"
            />
          </template>
          <template v-if="mayExport">
            <Divider layout="vertical" class="!m-0" />
            <Button
              :label="$t('general.export')"
              icon="pi pi-download"
              severity="secondary"
              outlined
              size="small"
              data-test-id="taq-export"
              @click="openExport('taq', stored, editor.name.value)"
            />
          </template>
          <template v-if="issues.all.length">
            <Divider layout="vertical" class="!m-0" />
            <Button
              :label="$t('builder.issues.count', issues.all.length)"
              icon="pi pi-exclamation-triangle"
              severity="danger"
              outlined
              rounded
              size="small"
              aria-haspopup="true"
              data-test-id="taq-issues"
              @click="issuesPopover.toggle($event)"
            />
          </template>
          <Divider layout="vertical" class="!m-0" />
          <Button
            v-tooltip.bottom="
              showAllPreviews
                ? $t('builder.preview.hideConfigurations')
                : $t('builder.preview.showConfigurations')
            "
            :icon="showAllPreviews ? 'pi pi-eye' : 'pi pi-eye-slash'"
            :severity="showAllPreviews ? 'primary' : 'secondary'"
            :outlined="!showAllPreviews"
            :aria-label="
              showAllPreviews
                ? $t('builder.preview.hideConfigurations')
                : $t('builder.preview.showConfigurations')
            "
            :aria-pressed="showAllPreviews"
            size="small"
            @click="togglePreviews"
          />
        </div>

        <!-- Standalone permissions button -->
        <CPermissionsButton
          v-if="editor.isSaved.value && canGrant"
          v-tooltip.bottom="$t('general.label.permissions')"
          :resource="`corteza::automation:ng-automation/${editor.automationId.value}`"
          :title="editor.name.value"
          :target="editor.name.value"
          severity="secondary"
          class="bg-surface shadow-sm !border-surface"
        />
      </div>

      <Popover ref="issuesPopover">
        <div class="flex flex-col gap-2 w-96 max-w-full" data-test-id="taq-issues-list">
          <div>
            <div class="font-medium text-color">{{ $t('builder.issues.title') }}</div>
            <div class="text-xs text-muted-color">{{ $t('builder.issues.caption') }}</div>
          </div>
          <ul class="flex flex-col gap-1">
            <li v-for="(placed, i) in issues.all" :key="i">
              <button
                type="button"
                class="w-full text-start flex flex-col gap-0.5 px-2 py-1.5 rounded-border hover:bg-emphasis disabled:hover:bg-transparent disabled:cursor-default"
                :disabled="!placed.nodeId"
                @click="focusIssue(placed)"
              >
                <span class="text-caption font-medium">
                  {{ issueNodeLabel(placed) }}
                </span>
                <span class="text-body">
                  {{ placed.issue.message }}
                </span>
              </button>
            </li>
          </ul>
        </div>
      </Popover>

      <!-- Run As card -->
      <div class="bg-surface rounded-lg border border-surface p-4 px-3 pb-3 shadow-sm w-fit">
        <div class="relative w-80">
          <label
            id="taq-run-as-label"
            for="taq-run-as"
            class="absolute -top-2 start-2 px-1 text-xs font-medium text-primary bg-surface z-10 leading-none"
          >
            {{ $t('builder.canvas.runAs') }}
          </label>
          <CInputUser
            input-id="taq-run-as"
            aria-labelledby="taq-run-as-label"
            :disabled="editor.readOnly.value"
            :model-value="runAsModel"
            @update:model-value="updateRunAs"
            :placeholder="$t('builder.generalConfig.runAsPlaceholder')"
            size="small"
          />
        </div>
      </div>

      <!-- Execution result card (below the toolbar card) -->
      <Transition
        enter-active-class="transition-all duration-200 ease-out"
        enter-from-class="-translate-y-2 opacity-0"
        enter-to-class="translate-y-0 opacity-100"
        leave-active-class="transition-all duration-150 ease-in"
        leave-from-class="translate-y-0 opacity-100"
        leave-to-class="-translate-y-2 opacity-0"
      >
        <div
          v-if="isTraceActive"
          class="bg-surface rounded-lg border border-surface px-3 py-2 shadow-sm flex items-center gap-2 w-fit"
          data-test-id="taq-trace-status"
        >
          <CPill :tone="runBadge.tone" :icon="runBadge.icon">{{ $t(runBadge.label) }}</CPill>
          <span v-if="runStartedBy" class="text-caption" data-test-id="taq-trace-started-by">
            {{ $t('builder.trace.startedBy', { trigger: runStartedBy }) }}
          </span>
          <span
            v-if="editor.traceExecution.value?.duration"
            class="text-xs text-muted-color flex items-center gap-1"
          >
            <i class="pi pi-clock text-xs" />
            {{ editor.traceExecution.value.duration }}
          </span>
          <Divider v-if="!editor.running.value" layout="vertical" class="!m-0 !mx-1" />
          <Button
            v-if="!editor.running.value"
            :label="$t('builder.trace.clear')"
            icon="pi pi-times"
            severity="secondary"
            text
            size="small"
            @click="editor.clearTrace"
          />
        </div>
      </Transition>

      <!-- Trace Step Panel (shows I/O for the selected node, underneath execution banner) -->
      <Transition
        enter-active-class="transition-all duration-200 ease-out"
        enter-from-class="-translate-y-2 opacity-0"
        enter-to-class="translate-y-0 opacity-100"
        leave-active-class="transition-all duration-150 ease-in"
        leave-from-class="translate-y-0 opacity-100"
        leave-to-class="-translate-y-2 opacity-0"
      >
        <div
          v-if="isTraceActive && selectedNode && selectedTraceFrame && showTracePanel"
          class="bg-surface border border-surface rounded-lg shadow-sm flex flex-col overflow-hidden pointer-events-auto flex-1 min-h-0"
          :style="{ width: '300px' }"
        >
          <TracePanel
            :frame="selectedTraceFrame"
            :step-name="selectedNode?.data?.label || $t('builder.configSidebar.node')"
            @close="showTracePanel = false"
          />
        </div>
      </Transition>
    </div>

    <!-- VueFlow Canvas -->
    <div ref="canvasRef" class="flex-1 min-h-0" @auxclick="onMiddleMouseClick">
      <VueFlow
        dir="ltr"
        v-model:nodes="editor.nodes.value"
        v-model:edges="editor.edges.value"
        :default-viewport="{ zoom: 1.5 }"
        :min-zoom="FIT_MIN_ZOOM"
        :max-zoom="2"
        :nodes-draggable="false"
        :nodes-connectable="false"
        :edges-updatable="false"
        :pan-on-drag="[0, 1, 2]"
        :pan-on-scroll="true"
        :zoom-on-scroll="false"
        :zoom-on-double-click="false"
        :selection-key-code="null"
        :delete-key-code="null"
        @node-click="onNodeClick"
        @pane-click="onPaneClick"
      >
        <!-- Background with dots pattern. The gap is half NODE_DIMENSIONS.HEIGHT,
             so the grid keeps step with the layout: two rows per node and per
             rank gap, four per branch separation. `size` is a diameter VueFlow
             scales by zoom and halves into a radius, so anything below 2 is a
             sub-pixel circle that antialiasing washes out. -->
        <Background :gap="50" :size="2" />

        <!-- Custom node types -->
        <template #node-trigger="props">
          <TriggerNode
            v-bind="props"
            :triggers="store.triggers"
            :nodes="editor.nodes.value"
            :always-show-preview="showAllPreviews"
            :trace-active="isTraceActive"
            :trace-ran="nodeRan(props)"
            @delete="confirmDeleteNode"
            @replace="startReplace"
            @add-trigger="openNodePicker({ trigger: true })"
          />
        </template>
        <template #node-step="props">
          <StepNode
            v-bind="props"
            :functions="store.functions"
            :nodes="editor.nodes.value"
            :always-show-preview="showAllPreviews"
            :trace-frame="getTraceFrame(props)"
            :trace-active="isTraceActive"
            @delete="confirmDeleteNode"
            @replace="startReplace"
          />
        </template>
        <template #node-branch="props">
          <BranchNode
            v-bind="props"
            :functions="store.functions"
            :nodes="editor.nodes.value"
            :edges="editor.edges.value"
            :always-show-preview="showAllPreviews"
            :trace-frame="getTraceFrame(props)"
            :trace-active="isTraceActive"
            @delete="confirmDeleteNode"
            @replace="startReplace"
          />
        </template>
        <template #node-iterator="props">
          <IteratorNode
            v-bind="props"
            :functions="store.functions"
            :nodes="editor.nodes.value"
            :edges="editor.edges.value"
            :always-show-preview="showAllPreviews"
            :trace-frame="getTraceFrame(props)"
            :trace-active="isTraceActive"
            @delete="confirmDeleteNode"
            @replace="startReplace"
          />
        </template>
        <template #node-end="props">
          <EndNode v-bind="props" />
        </template>
        <template #node-loop="props">
          <LoopNode v-bind="props" />
        </template>

        <!-- Custom edge with + button -->
        <template #edge-addable="props">
          <AddableEdge
            v-bind="props"
            :trace-active="isTraceActive"
            :trace-traversed="isEdgeTraversed(props)"
            @add="onEdgeAdd"
          />
        </template>
      </VueFlow>
    </div>

    <!-- Bottom Toolbar -->
    <div class="shrink-0 z-10 body-bg">
      <CToolbar>
        <template #start>
          <Button
            :label="$t('general.label.back')"
            icon="pi pi-arrow-left"
            severity="secondary"
            @click="goBack"
          />
        </template>
        <template #center>
          <!-- Zoom -->
          <div v-if="!editor.isEmpty.value" class="flex items-center gap-1">
            <Button
              icon="pi pi-minus"
              severity="secondary"
              :aria-label="$t('builder.canvas.zoomOut')"
              @click="zoomOut"
            />
            <Button
              icon="pi pi-expand"
              severity="secondary"
              :aria-label="$t('builder.canvas.fitView')"
              @click="fitToScreen"
            />
            <Button
              icon="pi pi-plus"
              severity="secondary"
              :aria-label="$t('builder.canvas.zoomIn')"
              @click="zoomIn"
            />
          </div>
        </template>
        <template #end>
          <div class="flex items-center gap-3">
            <!-- Undo/Redo -->
            <div v-if="!editor.readOnly.value" class="flex gap-1">
              <Button
                icon="pi pi-undo"
                severity="secondary"
                :disabled="!editor.canUndo.value"
                :aria-label="$t('builder.canvas.undo')"
                data-test-id="taq-undo"
                @click="editor.undo"
              />
              <Button
                icon="pi pi-refresh"
                severity="secondary"
                :disabled="!editor.canRedo.value"
                :aria-label="$t('builder.canvas.redo')"
                @click="editor.redo"
              />
            </div>
            <Divider layout="vertical" class="!m-0" />
            <Button
              :label="$t('builder.save')"
              icon="pi pi-save"
              :loading="editor.saving.value"
              :disabled="editor.saving.value || editor.readOnly.value"
              data-test-id="taq-save"
              @click="editor.save"
            />
          </div>
        </template>
      </CToolbar>
    </div>

    <!-- Node Picker Dialog -->
    <CDialog
      v-model:visible="showNodePicker"
      @hide="closeNodePicker"
      :title="
        replaceNodeId
          ? nodePickerCategory === 'trigger'
            ? $t('builder.replaceTrigger')
            : $t('builder.replaceStep')
          : insertionPoint?.trigger
            ? $t('builder.addAnotherTrigger')
            : nodePickerCategory === 'trigger'
              ? $t('builder.selectTrigger')
              : $t('builder.addStep')
      "
      :pt="{ content: { class: 'p-0' } }"
      size="xl"
    >
      <NodePicker
        :filter-category="nodePickerCategory"
        @select="handleNodeSelect"
        @close="closeNodePicker"
      />
    </CDialog>

    <!-- Reference Panel (opens on input click, closes via button or sidebar close) -->
    <Transition
      enter-active-class="transition-transform duration-200 ease-out"
      enter-from-class="translate-x-[300px] rtl:-translate-x-[300px]"
      enter-to-class="translate-x-0"
    >
      <!-- It slides out from under the config sidebar; on a phone, where both
           fill the screen, it sits over it. -->
      <div
        v-if="selectedNode && showReferencePanel"
        class="right-sidebar max-sm:!z-[51]"
        :style="{ insetInlineEnd: `calc(${drawerWidth}px + 1.75rem)`, width: '300px' }"
      >
        <ReferencePanel
          :upstream-results="upstreamResults"
          :active-argument="activeReferenceArgument"
          :current-reference="currentReference"
          @select="handleReferenceSelect"
          @close="closeReferencePanel"
        />
      </div>
    </Transition>

    <!-- Config Sidebar (resizable drawer) -->
    <Transition
      enter-active-class="transition-transform duration-300 ease-in-out"
      enter-from-class="translate-x-full rtl:-translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition-transform duration-300 ease-in-out"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full rtl:-translate-x-full"
    >
      <div v-if="selectedNode" class="right-sidebar flex" :style="{ width: `${drawerWidth}px` }">
        <!-- Resize handle -->
        <div
          class="resize-handle w-1 h-full cursor-ew-resize hover:bg-primary/20 transition-colors"
          @mousedown="startDrawerResize"
        />
        <!-- Drawer content -->
        <ConfigSidebar
          ref="configSidebarRef"
          :node="selectedNode"
          :edges="editor.edges.value"
          :nodes="editor.nodes.value"
          :functions="store.functions"
          :triggers="store.triggers"
          :upstream-results="upstreamResults"
          :read-only="editor.readOnly.value"
          @close="clearSelection"
          @delete="handleDeleteSelected"
          @add-branch="handleAddBranch"
          @reorder-branches="handleReorderBranches"
          @update-arguments="handleUpdateArguments"
          @update-constraints="handleUpdateConstraints"
          @update-input-schema="handleUpdateInputSchema"
          @toggle-reference="handleToggleReference"
          @update-gateway-type="handleUpdateGatewayType"
          @update-branch-expr="handleUpdateBranchExpr"
          @update-metadata="handleUpdateMetadata"
        />
      </div>
    </Transition>

    <!-- Empty state: Add first trigger -->
    <div v-if="editor.isEmpty.value" class="absolute inset-0 flex items-center justify-center">
      <div class="bg-surface rounded-lg border border-surface shadow-sm px-8 py-6 text-center">
        <div class="text-muted-color text-lg mb-4">{{ $t('builder.emptyState') }}</div>
        <Button
          v-if="!editor.readOnly.value"
          :label="$t('builder.addTrigger')"
          icon="pi pi-plus"
          @click="openNodePicker({ first: true })"
        />
      </div>
    </div>

    <!-- Unsaved Changes Dialog -->
    <CDialog v-model:visible="showUnsavedDialog" :title="$t('builder.unsavedChanges.header')">
      <div class="mb-4 text-color whitespace-pre-line">
        {{ $t('builder.unsavedChanges.description') }}
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="showUnsavedDialog = false"
          />
          <Button
            :label="$t('builder.saveAndRun')"
            severity="success"
            size="small"
            @click="proceedRun(true)"
          />
        </div>
      </template>
    </CDialog>

    <!-- Run Modal -->
    <RunModal
      v-model:visible="showRunModal"
      v-model:entryPoint="runEntryPoint"
      :properties="runProperties"
      :triggers="editor.triggerChoices.value"
      :run-trigger="runTrigger"
      @run="onRunConfirm"
    />

    <!-- General Config Modal -->
    <ExportDialog
      v-model:visible="exportOpen"
      kind="taq"
      :select="exportSelect"
      :name="exportName"
      :unsaved="editor.isDirty.value"
    />

    <TaqConfigModal
      v-model:visible="showConfigDialog"
      mode="edit"
      :initial-name="editor.name.value"
      :initial-description="editor.automation.value.meta?.description"
      :initial-labels="editor.automation.value.labels"
      :initial-run-as="editor.automation.value.runAs"
      :initial-icon="editor.automation.value.meta?.icon"
      :initial-color="editor.automation.value.meta?.color"
      :project-i-d="editor.automation.value.projectID"
      :read-only="editor.readOnly.value"
      @saved="handleConfigSave"
    />

    <CSaveConflictDialog
      :visible="editor.conflict.open.value"
      :subject="$t('general.editor.conflict.subject.taq')"
      :conflict="editor.conflict.conflict.value"
      :busy="editor.conflict.busy.value"
      @keep="editor.conflict.keepEditing()"
      @overwrite="editor.handleOverwrite"
      @reload="editor.conflict.reload()"
    />
  </div>
</template>

<script setup>
import { Background } from '@vue-flow/background'
import { VueFlow, getRectOfNodes, useVueFlow } from '@vue-flow/core'
import { FIT_MIN_ZOOM, fitViewport, withAddTrigger } from '@/sections/taq/utils/fit-viewport'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'

import { useFlowEditor } from '@/sections/taq/composables/useFlowEditor'
import {
  isEdgeTraversed as edgeTraversed,
  nodeHasTrace,
  traceFrameFor,
} from '@/sections/taq/utils/trace-path'
import { placeIssues } from '@/sections/taq/utils/taq-issues'
import TopbarTile from '@/components/TopbarTile.vue'
import { itemTopbarTile } from '@/utils/itemNav'
import {
  useAutomationStore,
  useRBACStore,
  useAgentScreen,
  usePresence,
} from '@planetcrust/human-vue'
import { components } from '@planetcrust/human-vue'

const { CNotice, CToolbar, CInputUser, CSaveConflictDialog, CEmptyState, CPill, CLoadingState } =
  components

import {
  useConfirmDelete,
  useRightSidebarResize,
  useRightSidebarStore,
  useUnsavedGuard,
} from '@planetcrust/human-vue'
import { computed, inject, nextTick, onMounted, onUnmounted, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import MarkdownText from '@/components/MarkdownText.vue'
import ConfigSidebar from '@/sections/taq/components/builder/ConfigSidebar.vue'
import NodePicker from '@/sections/taq/components/builder/NodePicker.vue'
import ReferencePanel from '@/sections/taq/components/builder/ReferencePanel.vue'
import TracePanel from '@/sections/taq/components/builder/TracePanel.vue'
import AddableEdge from '@/sections/taq/components/flow/AddableEdge.vue'
import BranchNode from '@/sections/taq/components/flow/BranchNode.vue'
import EndNode from '@/sections/taq/components/flow/EndNode.vue'
import LoopNode from '@/sections/taq/components/flow/LoopNode.vue'
import IteratorNode from '@/sections/taq/components/flow/IteratorNode.vue'
import StepNode from '@/sections/taq/components/flow/StepNode.vue'
import TriggerNode from '@/sections/taq/components/flow/TriggerNode.vue'
import RunModal from '@/sections/taq/components/builder/RunModal.vue'
import TaqConfigModal from '@/sections/taq/components/common/TaqConfigModal.vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { mayExportTAQ } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'

const route = useRoute()

// Back to the project console's automations, for a TAQ of a project.
const projectLink = computed(() => {
  const projectId = String(editor.automation.value?.projectID || route.query.projectID || '')
  if (!projectId || projectId === '0' || !editor.projectName.value) return null
  return {
    name: 'project.stage',
    params: { projectId, stage: 'build', section: 'automations' },
    query: { sub: 'taq' },
  }
})
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('automation/', 'grant'))
const router = useRouter()
const store = useAutomationStore()
const $AutomationAPI = inject('$AutomationAPI')
const editor = useFlowEditor()

// The export of the TAQ as last saved: its handle, project and export right as
// they stood when the builder last held no unsaved change
const stored = ref({})
watch(
  () => {
    const { automationID, handle, projectID, canExportNgAutomation } = editor.automation.value
    return [editor.isDirty.value, automationID, handle, projectID, canExportNgAutomation]
  },
  ([dirty, automationID, handle, projectID, canExportNgAutomation]) => {
    if (!dirty) stored.value = { automationID, handle, projectID, canExportNgAutomation }
  },
  { immediate: true },
)
const { exportOpen, exportSelect, exportName, openExport } = useTransfer()
const mayExport = computed(() => editor.isSaved.value && mayExportTAQ(stored.value))

// Why the builder is read-only: the version is no longer a draft, else the
// person's access.
const readOnlyNotice = computed(() =>
  editor.locked.value
    ? 'builder.readOnly.notice'
    : editor.mayRun.value
      ? 'builder.readOnly.access'
      : 'builder.readOnly.accessNoRun',
)

// Who else has this TAQ open, for the topbar pill.
usePresence(
  () =>
    editor.isSaved.value ? [`corteza::automation:ng-automation/${editor.automationId.value}`] : [],
  { reload: () => editor.load(editor.automationId.value) },
)

// What the Assistant sees of this TAQ while it is open.
useAgentScreen(() => ({
  kind: 'taq',
  taqID: editor.isSaved.value ? editor.automationId.value : undefined,
  handle: editor.automation.value?.handle || undefined,
  name: editor.name.value || undefined,
  enabled: editor.enabled.value,
  project: editor.projectName.value || undefined,
  readOnly: editor.readOnly.value || undefined,
  unsavedChanges: editor.isDirty.value || undefined,
  steps: editor.nodes.value.slice(0, 40).map(n => n.data?.label || n.type),
  selectedStep: selectedNode.value?.data?.label || undefined,
}))
const { confirmDelete } = useConfirmDelete()
const rightSidebarStore = useRightSidebarStore()
const { t } = useI18n()

useUnsavedGuard({
  isDirty: editor.isDirty,
  messageKey: 'general.editor.unsavedChanges',
})

const runAsModel = computed(() => {
  const v = editor.automation.value?.runAs
  return !v || v === '0' || v === 0 ? null : v
})

function updateRunAs(val) {
  editor.updateSettings({ runAs: val || '0' })
}

// VueFlow instance for viewport control and selection
const {
  getViewport,
  setViewport,
  setCenter,
  zoomIn: vfZoomIn,
  zoomOut: vfZoomOut,
  getSelectedNodes,
  removeSelectedNodes,
  addSelectedNodes,
  onNodesInitialized,
  getNodes,
} = useVueFlow()

// The rendered height of each node; the layout spaces ranks by them, so a
// name that wraps onto more lines never crowds the node below
function renderedHeights() {
  return Object.fromEntries(
    getNodes.value.filter(n => n.dimensions?.height).map(n => [n.id, n.dimensions.height]),
  )
}

watch(
  () => getNodes.value.map(n => `${n.id}:${Math.round(n.dimensions?.height || 0)}`).join('|'),
  () => editor.setNodeHeights(renderedHeights()),
)

// Fit view only once when nodes are initially loaded, after they are laid out
// by their rendered heights
let hasInitiallyFit = false
onNodesInitialized(() => {
  editor.setNodeHeights(renderedHeights())
  if (!hasInitiallyFit) {
    hasInitiallyFit = true
    nextTick(fitToScreen)
  }
})

// The reference panel, 300px and a 1rem gap, sits against the config sidebar.
const { drawerWidth, startDrawerResize } = useRightSidebarResize(440, {
  beside: () => (selectedNode.value && showReferencePanel.value ? 316 : 0),
})

// Node picker state
const showAllPreviews = ref(false)
const showNodePicker = ref(false)
const nodePickerCategory = ref(null)
const insertionPoint = ref(null)
const replaceNodeId = ref(null)

// Reference panel state
const showReferencePanel = ref(false)
const activeReferenceArgument = ref(null)
const configSidebarRef = ref(null)
const showTracePanel = ref(true)

// Run Modal State
const showRunModal = ref(false)
const runEntryPoint = ref('')
const runProperties = computed(() =>
  showRunModal.value ? editor.getTriggerProperties(runEntryPoint.value || undefined) : [],
)
const runTrigger = computed(() =>
  showRunModal.value ? editor.getRunTrigger(runEntryPoint.value || undefined) : null,
)
const showUnsavedDialog = ref(false)

// Config Modal State
const showConfigDialog = ref(false)

// The TAQ's own icon before its name in the topbar, as its drawer row draws
// it; a TAQ without one shows none.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: editor.automation.value.meta?.icon,
    color: editor.automation.value.meta?.color,
  }),
)

function handleConfigSave({ name, description, labels, runAs, icon, color }) {
  const meta = { ...editor.automation.value.meta, short: name, description }
  meta.color = color || undefined
  // A preset picked is stored by its class; none clears the icon.
  if (icon !== undefined) meta.icon = icon ? { type: 'name', value: icon } : undefined
  editor.saveSettings({
    meta,
    labels: labels || {},
    runAs: runAs || '0',
  })
}

// The issues of the TAQ as last saved, each on the node it is about
const issues = computed(() => placeIssues(editor.automation.value?.issues, editor.nodes.value))
const issuesPopover = ref(null)
provide(
  'taq-issues-by-node',
  computed(() => issues.value.byNode),
)

function issueNodeLabel({ nodeId }) {
  if (!nodeId) return t('builder.issues.wholeTaq')
  return editor.nodes.value.find(n => n.id === nodeId)?.data?.label || nodeId
}

function focusIssue({ nodeId }) {
  if (!nodeId) return
  issuesPopover.value?.hide()
  onNodeClick({ node: { id: nodeId } })
}

// Provide active reference argument to descendant components (DynamicInput, CInputFieldValueMap)
provide('activeReferenceArgument', activeReferenceArgument)
provide('taq-read-only', editor.readOnly)
// The TAQ's project and its namespace, both '' outside a project
provide(
  'taq-project',
  computed(() => {
    const id = String(editor.automation.value?.projectID || '')
    return {
      projectID: id === '0' ? '' : id,
      namespaceID: editor.projectNamespaceID.value,
    }
  }),
)

// Trace helpers
const isTraceActive = computed(() => editor.traceStatus.value !== 'idle')

// What the run banner says: running until the run settles, then how it ended.
const runBadge = computed(() => {
  switch (editor.traceStatus.value) {
    case 'running':
      return { tone: 'info', icon: 'pi pi-spin pi-spinner', label: 'builder.trace.running' }
    case 'failed':
      return { tone: 'negative', icon: 'pi pi-times-circle', label: 'builder.trace.failed' }
    default:
      return { tone: 'positive', icon: 'pi pi-check-circle', label: 'builder.trace.completed' }
  }
})

// The trigger the traced run started from, named only when there was a choice
const runStartedBy = computed(() => {
  const triggers = editor.triggerChoices.value
  const handle = editor.traceExecution.value?.entryPoint
  if (triggers.length < 2 || !handle) return ''
  const trigger = triggers.find(t => t.handle === handle)
  return trigger?.label || handle
})

// The canvas reads the run through utils/trace-path; this only supplies the
// reactive state and the idle guard.
const trace = computed(() => ({
  frames: editor.traceFrames.value,
  byHandle: editor.traceByHandle.value,
}))

function getTraceFrame(nodeProps) {
  if (!isTraceActive.value) return null
  return traceFrameFor(nodeProps, trace.value)
}

function nodeRan(nodeProps) {
  if (!isTraceActive.value) return false
  return nodeHasTrace(nodeProps, trace.value)
}
provide('taq-node-ran', nodeId => nodeRan(editor.nodes.value.find(n => n.id === nodeId)))

function isEdgeTraversed(edgeProps) {
  if (!isTraceActive.value) return false
  return edgeTraversed(edgeProps, editor.nodes.value, trace.value)
}

// Get the trace frame for the currently selected node
const selectedTraceFrame = computed(() => {
  if (!selectedNode.value || !isTraceActive.value) return null
  return getTraceFrame(selectedNode.value) || null
})

// Get selected node - look up from nodes array to get latest version after updates
const selectedNode = computed(() => {
  const selected = getSelectedNodes.value
  if (!selected || selected.length === 0) return null
  // VueFlow's selection state may hold stale reference, look up fresh node by ID
  const node = editor.nodes.value.find(n => n.id === selected[0].id)
  return node || null
})

// Compute upstream results for the selected node
const upstreamResults = computed(() => {
  if (!selectedNode.value) return []
  return editor.getUpstreamResults(selectedNode.value.id)
})

// Close reference panel when selected node changes (not on data updates)
watch(
  () => selectedNode.value?.id,
  () => {
    showReferencePanel.value = false
    activeReferenceArgument.value = null
    showTracePanel.value = true
  },
)

// Sync with right sidebar store: open when node selected, close when another panel takes over
watch(selectedNode, node => {
  if (node) rightSidebarStore.open('taq-config')
  else rightSidebarStore.close('taq-config')
})

watch(
  () => rightSidebarStore.isOpen('taq-config'),
  isOpen => {
    if (!isOpen && selectedNode.value) clearSelection()
  },
)

// Update edge highlighting when selection changes
watch(
  () => getSelectedNodes.value,
  selected => {
    const targetNode = selected?.[0]

    // First, clear all highlights
    editor.edges.value.forEach(edge => {
      edge.data = { ...edge.data, highlighted: false }
    })

    if (!targetNode) return

    // Walk backwards from selected node to find all ancestor edges
    const visited = new Set()
    function walkBackwards(nodeId) {
      if (visited.has(nodeId)) return
      visited.add(nodeId)

      const incomingEdges = editor.edges.value.filter(e => e.target === nodeId)
      incomingEdges.forEach(edge => {
        edge.data = { ...edge.data, highlighted: true }
        walkBackwards(edge.source)
      })
    }

    walkBackwards(targetNode.id)
  },
  { immediate: true, deep: true },
)

// Trigger VueFlow resize when sidebar opens/closes (watch ID only,
// not the full object reference which changes on every data update)
watch(
  () => selectedNode.value?.id,
  () => {
    nextTick(() => {
      // Dispatch resize event to trigger VueFlow's internal ResizeObserver
      window.dispatchEvent(new Event('resize'))
    })
  },
)

// Zoom controls
function zoomIn() {
  vfZoomIn()
}

function zoomOut() {
  vfZoomOut()
}

// Fitting fits the flow into the part of the canvas left uncovered: below the
// top-left cards and left of the open side panels.
const layoutRef = ref(null)
const overlayRef = ref(null)
const canvasRef = ref(null)

function fitToScreen() {
  const box = canvasRef.value?.getBoundingClientRect()
  const nodes = getNodes.value
  if (!box?.width || !box?.height || !nodes.length) return
  const triggers = nodes.filter(n => n.type === 'trigger')
  const last = triggers.reduce(
    (a, b) => ((b.position?.x ?? 0) > (a.position?.x ?? 0) ? b : a),
    triggers[0],
  )
  const bounds = withAddTrigger(
    getRectOfNodes(nodes),
    !editor.readOnly.value && last
      ? { x: last.computedPosition?.x ?? last.position.x, width: last.dimensions?.width || 0 }
      : undefined,
  )
  if (!bounds.width || !bounds.height) return

  const cards = [...(overlayRef.value?.children || [])]
    .map(c => c.getBoundingClientRect())
    .filter(r => r.height > 0)
  const panels = [...(layoutRef.value?.querySelectorAll('.right-sidebar') || [])]
    .map(p => p.getBoundingClientRect().left)
    .filter(left => left > box.left)

  setViewport(
    fitViewport(bounds, {
      width: box.width,
      height: box.height,
      top: Math.max(0, ...cards.map(r => r.bottom - box.top)),
      right: Math.max(0, ...panels.map(left => box.right - left)),
    }),
    { duration: 150 },
  )
}

function toggleEnabled(val) {
  editor.updateSettings({ enabled: val })
}

function togglePreviews() {
  showAllPreviews.value = !showAllPreviews.value
}

function goBack() {
  router.push('/taq')
}

function closeNodePicker() {
  showNodePicker.value = false
  replaceNodeId.value = null
}

function onRunClick() {
  if (editor.isDirty.value) {
    showUnsavedDialog.value = true
  } else {
    proceedRun(false)
  }
}

async function proceedRun(saveFirst) {
  showUnsavedDialog.value = false
  if (saveFirst) {
    // A save that opened the conflict dialog did not land; nothing to run yet.
    const saved = await editor.save()
    if (!saved) return
  }

  // With more than one trigger the run starts from a picked one, the first by
  // default; the modal opens to pick it even when no trigger takes input
  const triggers = editor.triggerChoices.value
  runEntryPoint.value = triggers.length > 1 ? triggers[0].handle : ''
  if (triggers.length > 1 || editor.getTriggerProperties().length > 0) {
    showRunModal.value = true
  } else {
    editor.exec()
  }
}

function onRunConfirm(scope) {
  editor.exec(scope, runEntryPoint.value || undefined)
}

// Center viewport on a node (preserving current zoom)
import { getNodeCenterOffset } from '@/sections/taq/utils/flow-constants'

function centerOnNode(node) {
  if (!node) return
  const { zoom } = getViewport()
  const offset = getNodeCenterOffset(node.type)
  setCenter(node.position.x + offset.x, node.position.y + offset.y, { zoom, duration: 300 })
}

// Event handlers
function onNodeClick({ node = {} } = {}) {
  const foundNode = editor.nodes.value.find(n => n.id === node.id)
  if (foundNode) {
    removeSelectedNodes(getSelectedNodes.value)
    addSelectedNodes([foundNode])
    centerOnNode(foundNode)
  }
}

function onPaneClick() {
  clearSelection()
}

function clearSelection() {
  removeSelectedNodes(getSelectedNodes.value)
  showReferencePanel.value = false
  activeReferenceArgument.value = null
}

// Track middle mouse click timing for double-click detection
let lastMiddleClickTime = 0

function onMiddleMouseClick(event) {
  if (event.button !== 1) return
  event.preventDefault()

  const now = Date.now()
  if (now - lastMiddleClickTime < 300) {
    fitToScreen()
    lastMiddleClickTime = 0
  } else {
    lastMiddleClickTime = now
  }
}

function onEdgeAdd(payload) {
  insertionPoint.value = payload.join
    ? { join: payload.join }
    : { edgeId: payload.edgeId, source: payload.source, target: payload.target }
  nodePickerCategory.value = null
  showNodePicker.value = true
}

// Open node picker
function openNodePicker(payload) {
  replaceNodeId.value = null
  insertionPoint.value = payload
  nodePickerCategory.value = payload.first || payload.trigger ? 'trigger' : null
  showNodePicker.value = true
}

// Handle node selection from picker
function handleNodeSelect(nodeType) {
  if (replaceNodeId.value) {
    // Replace mode
    editor.replaceNode(replaceNodeId.value, nodeType)
    replaceNodeId.value = null
    showNodePicker.value = false
    return
  }

  const newNode = editor.addNode(nodeType, insertionPoint.value)

  // Center and select the new node
  nextTick(() => {
    if (newNode) {
      addSelectedNodes([newNode])
      centerOnNode(newNode)
    }
  })

  showNodePicker.value = false
}

// Handle replace from node context menu
function startReplace(nodeId) {
  const node = editor.nodes.value.find(n => n.id === nodeId)
  if (!node) return

  replaceNodeId.value = nodeId
  nodePickerCategory.value = node.type === 'trigger' ? 'trigger' : null
  showNodePicker.value = true
}

// Handle delete from node context menu (with confirmation)
function confirmDeleteNode(nodeId) {
  const node = editor.nodes.value.find(n => n.id === nodeId)
  if (!node) return

  confirmDelete({
    message: t('builder.confirmDelete.message'),
    header: t('builder.confirmDelete.header'),
    icon: 'pi pi-trash',
    onConfirm: () => {
      editor.deleteNode(node)
      clearSelection()
    },
  })
}

// Handle delete from sidebar or keyboard
function handleDeleteSelected() {
  const selectedNodes = getSelectedNodes.value
  if (selectedNodes.length === 0) return

  selectedNodes.forEach(node => {
    // End steps cannot be deleted directly
    if (node.type !== 'end') {
      editor.deleteNode(node)
    }
  })

  clearSelection()
}

// Handle adding a new branch output (Else If)
function handleAddBranch() {
  const selected = getSelectedNodes.value?.[0]
  if (selected && selected.type === 'branch') {
    editor.addBranchOutput(selected)
  }
}

// Handle reordering branch edges
function handleReorderBranches(edgeIds) {
  const selected = getSelectedNodes.value?.[0]
  if (selected && selected.type === 'branch') {
    editor.reorderBranchEdges(selected.id, edgeIds)
  }
}

// Handle argument updates from ConfigSidebar
function handleUpdateArguments(args) {
  const selected = getSelectedNodes.value?.[0]
  if (!selected) return

  const node = editor.nodes.value.find(n => n.id === selected.id)
  if (node) {
    editor.updateNodeData(node.id, { arguments: args })
  }
}

// Handle constraint updates from ConfigSidebar (trigger nodes)
function handleUpdateConstraints(constraints) {
  const selected = getSelectedNodes.value?.[0]
  if (!selected) return

  const node = editor.nodes.value.find(n => n.id === selected.id)
  if (node) {
    editor.updateNodeData(node.id, { constraints })
  }
}

// Handle inputSchema updates from ConfigSidebar (agent trigger only)
function handleUpdateInputSchema(inputSchema) {
  const selected = getSelectedNodes.value?.[0]
  if (!selected) return

  const node = editor.nodes.value.find(n => n.id === selected.id)
  if (node) {
    editor.updateNodeData(node.id, { inputSchema })
  }
}

// Handle gateway type change (exclusive/inclusive) from ConfigSidebar
function handleUpdateGatewayType(gatewayRef) {
  const selected = getSelectedNodes.value?.[0]
  if (!selected) return
  editor.updateGatewayType(selected.id, gatewayRef)
}

// Handle branch condition change from ConfigSidebar
function handleUpdateBranchExpr({ edgeId, condition }) {
  editor.updateEdgeCondition(edgeId, condition)
}

// Handle node metadata updates (label, description) from ConfigSidebar
function handleUpdateMetadata(meta) {
  const selected = getSelectedNodes.value?.[0]
  if (!selected) return

  const node = editor.nodes.value.find(n => n.id === selected.id)
  if (node) {
    editor.updateNodeData(node.id, meta)
  }
}

// Compute current reference (scope + source) for the active argument
const currentReference = computed(() => {
  if (!activeReferenceArgument.value) return null

  if (activeReferenceArgument.value.isCondition) {
    const { edgeId, side, rowIndex } = activeReferenceArgument.value
    const edge = editor.edges.value.find(e => e.id === edgeId)
    if (!edge?.data?.condition) return null

    const condition = edge.data.condition
    let refNode = null

    if (condition.ref === 'and' || condition.ref === 'or') {
      const row = condition.args?.[rowIndex]
      if (!row) return null
      refNode = side === 'variable' ? row.args[0] : row.args[1]
    } else {
      refNode = side === 'variable' ? condition.args[0] : condition.args[1]
    }

    if (refNode?.meta?.scope && refNode.symbol) {
      return { scope: refNode.meta.scope, source: refNode.symbol }
    }
    return null
  }

  if (!selectedNode.value) return null
  const args = selectedNode.value.data?.arguments || []
  const { name, target } = activeReferenceArgument.value

  const match = target
    ? args.find(a => a.argumentName === name && a.target === target)
    : args.find(a => a.argumentName === name)

  if (match?.scope && (match?.source || match?.expr)) {
    return { scope: match.scope, source: match.source || match.expr }
  }
  return null
})

// Reference panel handlers
function handleToggleReference(argumentInfo) {
  // Condition references come as "condition:edgeId:side:rowIndex"
  if (typeof argumentInfo === 'string' && argumentInfo.startsWith('condition:')) {
    const [, edgeId, side, rowIndex] = argumentInfo.split(':')
    activeReferenceArgument.value = {
      isCondition: true,
      edgeId,
      side,
      rowIndex: parseInt(rowIndex, 10),
    }
  } else {
    // Normal function argument reference
    activeReferenceArgument.value = argumentInfo
  }
  showReferencePanel.value = true
}

function handleReferenceSelect({ scope, source, types }) {
  if (!activeReferenceArgument.value) return

  if (activeReferenceArgument.value.isCondition) {
    // Apply reference to condition AST node
    const { edgeId, side, rowIndex } = activeReferenceArgument.value
    const edge = editor.edges.value.find(e => e.id === edgeId)
    if (!edge?.data?.condition) return

    const condition = JSON.parse(JSON.stringify(edge.data.condition))
    const refNode = { symbol: source, meta: { scope } }

    // If it's a group (and/or), update the specific child row
    if (condition.ref === 'and' || condition.ref === 'or') {
      const row = condition.args?.[rowIndex]
      if (!row) return
      if (side === 'variable') {
        row.args[0] = refNode
      } else {
        row.args[1] = refNode
      }
    } else {
      // Single condition (bare comparison node)
      if (side === 'variable') {
        condition.args[0] = refNode
      } else {
        condition.args[1] = refNode
      }
    }

    editor.updateEdgeCondition(edgeId, condition)
  } else {
    // Normal function argument reference
    const { name, target } = activeReferenceArgument.value
    configSidebarRef.value?.applyReference(name, { scope, source, types }, target)
  }
}

function closeReferencePanel() {
  showReferencePanel.value = false
  activeReferenceArgument.value = null
}

// Handle keyboard shortcuts
// Delete/Backspace removes the selected steps only while the canvas has the
// focus, never from a field, a menu or a dialog.
function onKeyDown(event) {
  if (event.key === 'Delete' || event.key === 'Backspace') {
    const target = event.target
    if (target === document.body || target?.closest?.('.vue-flow')) {
      handleDeleteSelected()
    }
  }

  if (event.key === 's' && (event.metaKey || event.ctrlKey)) {
    event.preventDefault()
    editor.save()
  }
}

onMounted(() => {
  // The builder reads its own catalog, the one of the TAQ's project, afresh
  // on every visit: connector registrations change server-side.
  store.clearCatalogs()
  window.addEventListener('keydown', onKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeyDown)
})

// Watch route for changes; the catalog of the TAQ's project loads first.
watch(
  [() => route.params.id, () => route.query.projectID],
  async ([id, projectID], oldVals) => {
    const oldId = oldVals?.[0]
    if (id !== oldId) {
      hasInitiallyFit = false
    }

    if (id && id !== 'new') {
      await editor.load(id)

      // Ensure we fit view when navigating to an already mounted component
      nextTick(() => {
        setTimeout(() => {
          if (!hasInitiallyFit) {
            fitToScreen()
            hasInitiallyFit = true
          }
        }, 100)
      })
    } else {
      await store.ensureCatalog(projectID)
      editor.reset({ projectID: projectID ? String(projectID) : undefined })
    }
  },
  { immediate: true },
)
</script>

<style>
.builder-layout {
  height: calc(100vh - var(--topbar-height));
}

/* Override VueFlow styles to match our theme. The canvas takes the body
   background, not the content surface, so the surface-coloured nodes,
   overlay panels and bottom toolbar read as raised against it. */
.vue-flow {
  background-color: var(--body-bg);
}

.vue-flow__background {
  background-color: transparent;
}

.vue-flow__background pattern circle {
  fill: color-mix(in srgb, var(--p-text-muted-color) 60%, transparent);
}

/* Edge styling */
.vue-flow__edge-path {
  stroke: var(--p-text-muted-color);
  stroke-width: 2;
}

.vue-flow__edge.selected .vue-flow__edge-path,
.vue-flow__edge:hover .vue-flow__edge-path {
  stroke: var(--p-primary-color);
  stroke-width: 2;
}

/* Hide node handles - edges connect invisibly */
.vue-flow__handle {
  opacity: 0;
  pointer-events: none;
}
</style>
