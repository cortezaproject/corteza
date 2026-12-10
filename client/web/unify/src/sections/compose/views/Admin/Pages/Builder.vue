<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="page">{{ $t('page.edit.pageBuilder') }}: {{ page.title }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <div v-if="page" class="flex items-center gap-2">
      <CInputSelect
        v-if="layouts.length > 1"
        :key="layoutSelectKey"
        :model-value="pageLayout?.pageLayoutID"
        :options="layoutOptions"
        option-label="label"
        option-value="value"
        size="small"
        style="min-width: 200px"
        @update:model-value="onLayoutSelect"
      />
      <ButtonGroup class="gap-1">
        <Button
          v-if="page.isRecordPage"
          :label="$t('page.moduleEdit')"
          :icon="resourceKind('compose:module').icon"
          size="small"
          @click="goToModuleEdit"
        />
        <Button
          :label="$t('page.edit.viewPage')"
          icon="pi pi-eye"
          size="small"
          @click="goToViewPage"
        />
        <Button
          v-tooltip.bottom="$t('navigation.editPage')"
          icon="pi pi-cog"
          size="small"
          @click="goToEditPage"
        />
        <PageTranslator
          v-if="page.pageID && page.pageID !== '0' && namespace"
          :page="page"
          :namespace="namespace"
          :layouts="layouts.filter(l => l.pageLayoutID !== '0')"
          @update:page="onPageTranslated"
          @update:layouts="layouts = $event"
        />
      </ButtonGroup>
    </div>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <div v-else-if="page" class="flex flex-col h-full">
    <!-- No layout: the builder can't render a page without one. Offer to add it. -->
    <div
      v-if="!pageLayout"
      class="flex-1 flex flex-col items-center justify-center gap-4 p-6 text-center"
    >
      <i :class="resourceKind('compose:page-layout').icon" class="text-4xl text-muted-color" />
      <p class="text-muted-color">{{ $t('page.build.noLayout') }}</p>
      <Button
        :label="$t('page.build.addLayout')"
        icon="pi pi-plus"
        :loading="saving"
        @click="handleCreateLayout"
      />
    </div>

    <!-- Builder Grid -->
    <div v-else class="flex-1 overflow-auto">
      <Grid ref="gridRef" :blocks="blocks" :namespace="namespace" :page="page" editable>
        <template #item-overlay="{ item, block }">
          <div
            v-tooltip.top="$t('page.tooltip.drag.block')"
            class="block-drag-handle block-drag-tab bg-emphasis"
          >
            <i class="pi pi-bars text-base" />
          </div>
          <div class="block-toolbox bg-emphasis flex items-center">
            <i
              v-if="issuesFor(item.i).length"
              v-tooltip.top="issueSummary(issuesFor(item.i))"
              class="pi pi-exclamation-triangle text-orange-500 text-sm px-2"
            />
            <ButtonGroup>
              <Button
                :title="$t('page.tooltip.edit.block')"
                icon="pi pi-pencil"
                text
                size="small"
                severity="secondary"
                @click="editBlock(item.i)"
              />
              <Button
                :title="$t('page.tooltip.clone.block')"
                icon="pi pi-copy"
                text
                size="small"
                severity="secondary"
                @click="cloneBlock(item.i)"
              />
              <Button
                v-if="showTranslatorButton && block?.blockID && block?.blockID !== '0'"
                v-tooltip.top="$t('translator.button.tooltip')"
                icon="pi pi-language"
                text
                size="small"
                severity="secondary"
                @click.stop="openBlockTranslation(block)"
              />
              <Button
                :title="$t('page.tooltip.removeFromLayout')"
                icon="pi pi-times"
                text
                size="small"
                severity="secondary"
                @click="confirmRemoveBlock(item.i)"
              />
            </ButtonGroup>
          </div>
        </template>
      </Grid>
    </div>

    <CEditorActions
      :back-to="true"
      @back="goBack({ name: 'admin.pages', params: { slug: route.params.slug } })"
    >
      <template #center>
        <Button
          v-if="pageLayout"
          :label="$t('page.build.addBlock')"
          icon="pi pi-plus"
          severity="secondary"
          @click="showAddBlock = true"
        />
      </template>
      <Button
        v-if="pageLayout"
        :label="$t('general.label.delete')"
        icon="pi pi-trash"
        severity="danger"
        :loading="saving"
        @click="showDeleteLayoutConfirm = true"
      />
      <Button
        v-if="pageLayout"
        :label="$t('page.build.saveAsCopy')"
        icon="pi pi-copy"
        severity="secondary"
        :loading="saving"
        @click="handleSaveAsCopy"
      />
      <Button
        v-if="pageLayout"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="handleSave"
      />
    </CEditorActions>
  </div>

  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="$t('general.editor.conflict.subject.page')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />

  <!-- Add Block Dialog -->
  <CDialog v-model:visible="showAddBlock" :title="$t('page.build.selectBlockTitle')" size="md">
    <div class="flex flex-col gap-5">
      <!-- New block -->
      <div>
        <h4 v-if="orphanBlocks.length" class="text-sm font-semibold text-muted-color mb-2">
          {{ $t('page.build.newBlock') }}
        </h4>
        <div class="grid grid-cols-3 md:grid-cols-4 gap-3">
          <template v-for="bt in addableBlockTypes" :key="bt.kind">
            <Divider v-if="bt.kind === 'divider'" class="col-span-3 md:col-span-4 my-0" />
            <div
              v-else
              class="flex flex-col items-center justify-center gap-1.5 px-2 py-5 border border-surface rounded cursor-pointer hover:bg-highlight transition-colors"
              @click="addBlock(bt.kind)"
            >
              <i :class="bt.icon" class="text-xl text-primary" />
              <span class="text-xs font-medium text-center">{{ bt.label }}</span>
            </div>
          </template>
        </div>
      </div>

      <!-- Existing page blocks not yet placed in this layout (as a list) -->
      <div v-if="orphanBlocks.length">
        <h4 class="text-sm font-semibold text-muted-color mb-2">
          {{ $t('page.build.existingBlocks') }}
        </h4>
        <div class="flex flex-col gap-1">
          <div
            v-for="ob in orphanBlocks"
            :key="ob.blockID"
            class="group flex items-center gap-2 pe-1 border border-surface rounded hover:bg-highlight transition-colors"
          >
            <button
              type="button"
              class="flex items-center gap-3 flex-1 min-w-0 p-2 text-start cursor-pointer"
              @click="addExistingBlock(ob)"
            >
              <i
                :class="blockTypeMeta[ob.kind]?.icon || 'pi pi-box'"
                class="text-lg text-primary shrink-0"
              />
              <span class="min-w-0 text-sm font-medium whitespace-normal break-words">
                {{ ob.title || blockTypeMeta[ob.kind]?.label || ob.kind }}
              </span>
            </button>
            <Button
              icon="pi pi-trash"
              text
              rounded
              size="small"
              severity="danger"
              class="shrink-0 opacity-0 group-hover:opacity-100 focus:opacity-100 transition-opacity"
              :title="$t('general.label.delete')"
              @click="confirmDeletePageBlock(ob)"
            />
          </div>
        </div>
      </div>
    </div>
  </CDialog>

  <!-- Delete Layout Confirmation Dialog -->
  <CDialog
    v-model:visible="showDeleteLayoutConfirm"
    :title="$t('page.build.layout.delete')"
    size="sm"
  >
    <p>{{ $t('page.build.layout.deleteConfirm') }}</p>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          size="small"
          text
          @click="showDeleteLayoutConfirm = false"
        />
        <Button
          :label="$t('general.label.delete')"
          severity="danger"
          size="small"
          :loading="saving"
          @click="handleDeleteLayout"
        />
      </div>
    </template>
  </CDialog>

  <!-- Block Configurator Dialog -->
  <CDialog
    v-model:visible="showConfigurator"
    :title="configuratorHeader"
    size="lg"
    position="top"
    :style="previewBeside && !previewHidden ? { width: PREVIEW_SHARED_WIDTH } : undefined"
    :pt="{
      root: { class: 'block-configurator' },
      mask: { class: 'block-configurator-mask' },
      content: { class: 'p-0 flex flex-col !overflow-hidden' },
    }"
    @show="onConfiguratorShow"
    @hide="configuratorMask = null"
  >
    <template #header>
      <div class="flex flex-1 min-w-0 items-center justify-between gap-2">
        <span class="p-dialog-title whitespace-normal break-words">{{ configuratorHeader }}</span>
        <Button
          v-if="previewBeside && previewHidden"
          :label="$t('page.build.preview.show')"
          icon="pi pi-eye"
          severity="secondary"
          outlined
          size="small"
          data-test-id="block-preview-show"
          @click="setPreviewHidden(false)"
        />
      </div>
    </template>
    <Tabs v-if="editingBlock" v-model:value="configuratorTab" class="flex flex-col flex-1 min-h-0">
      <TabList class="shrink-0 z-10">
        <Tab value="general">{{ $t('block.general.label.general') }}</Tab>
        <Tab value="block">{{ editingBlockTypeLabel }}</Tab>
        <Tab v-if="hasAutomationTab" value="automation">{{ $t('block.automation.label') }}</Tab>
      </TabList>

      <TabPanels class="flex-1 overflow-y-auto">
        <!-- General Tab -->
        <TabPanel value="general">
          <div class="flex flex-col gap-3">
            <CFormSection :title="$t('block.general.sections.basics')">
              <!-- Title -->
              <CFormGroup :label="$t('block.general.titleLabel')">
                <CInputExpression
                  ref="titleInput"
                  v-model="editingBlock.title"
                  dialect="interpolation"
                  :scope="scope"
                  :min-lines="1"
                  :placeholder="$t('block.general.titlePlaceholder')"
                />
                <CExpressionHint :scope="scope" @insert="titleInput?.insert($event)" />
              </CFormGroup>

              <!-- Description -->
              <CFormGroup :label="$t('block.general.descriptionLabel')">
                <CInputExpression
                  ref="descriptionInput"
                  v-model="editingBlock.description"
                  dialect="interpolation"
                  :scope="scope"
                  :placeholder="$t('block.general.descriptionPlaceholder')"
                />
                <CExpressionHint :scope="scope" @insert="descriptionInput?.insert($event)" />
              </CFormGroup>

              <!-- The header's icon tile -->
              <ItemTileInput
                :icon="editingBlock.meta.icon"
                :color="editingBlock.meta.color"
                color-needs-icon
                test-id="block"
                @update:icon="editingBlock.meta.icon = $event || undefined"
                @update:color="editingBlock.meta.color = $event || undefined"
              />

              <CFormSection :columns="2">
                <!-- Custom ID -->
                <CFormGroup :label="$t('block.general.customID.label')">
                  <InputText
                    v-model="editingBlock.meta.customID"
                    :placeholder="$t('block.general.customID.placeholder')"
                    :invalid="customIDInvalid"
                    class="w-full"
                  />
                  <small v-if="customIDInvalid" class="text-red-500">
                    {{ $t('block.general.customID.invalid-state') }}
                  </small>
                  <small v-else class="text-muted-color">
                    {{ $t('block.general.customID.description') }}
                  </small>
                </CFormGroup>

                <!-- Custom CSS Class -->
                <CFormGroup :label="$t('block.general.customCSSClass.label')">
                  <InputText
                    v-model="editingBlock.meta.customCSSClass"
                    :placeholder="$t('block.general.customCSSClass.placeholder')"
                    :invalid="customCSSClassInvalid"
                    class="w-full"
                  />
                  <small v-if="customCSSClassInvalid" class="text-red-500">
                    {{ $t('block.general.customCSSClass.invalid-state') }}
                  </small>
                  <small v-else class="text-muted-color">
                    {{ $t('block.general.customCSSClass.description') }}
                  </small>
                </CFormGroup>
              </CFormSection>
            </CFormSection>

            <CFormSection :title="$t('block.general.sections.appearance')">
              <CFormGroup
                :label="$t('block.general.appearance.label')"
                :description="$t('block.general.appearance.description')"
              >
                <CSegmented
                  v-model="appearance"
                  :options="appearanceOptions"
                  fluid
                  test-id="block-appearance"
                />
              </CFormGroup>
              <CFormSection :columns="2">
                <!-- Header style -->
                <CFormGroup :label="$t('block.general.headerStyle')">
                  <CInputSelect
                    v-model="editingBlock.style.variants.headerText"
                    :options="headerTextVariantOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                  />
                </CFormGroup>

                <!-- Magnify option -->
                <CFormGroup :label="$t('block.general.magnifyLabel')">
                  <CInputSelect
                    v-model="magnifyOption"
                    :options="magnifyOptions"
                    option-label="label"
                    option-value="value"
                    class="w-full"
                  />
                </CFormGroup>
                <!-- Collapsing -->
                <CInputToggleCard
                  v-model="editingBlock.meta.collapsible"
                  :label="$t('block.general.collapsible.label')"
                  :description="$t('block.general.collapsible.description')"
                />
                <CInputToggleCard
                  v-model="editingBlock.meta.startCollapsed"
                  :label="$t('block.general.collapsible.startCollapsed')"
                  :description="$t('block.general.collapsible.startCollapsedDescription')"
                  :disabled="!editingBlock.meta.collapsible"
                  :dim="!editingBlock.meta.collapsible"
                />
              </CFormSection>
            </CFormSection>

            <!-- Refresh rate -->
            <CFormSection
              v-if="editingBlock.options?.showRefresh !== undefined"
              :title="$t('block.general.sections.refresh')"
            >
              <CFormSection :columns="2">
                <CFormGroup
                  :label="$t('block.general.refresh.auto')"
                  :description="$t('block.general.refresh.description')"
                >
                  <InputNumber
                    v-model="editingBlock.options.refreshRate"
                    :min="0"
                    suffix=" s"
                    class="w-full"
                    @blur="clampRefreshRate"
                  />
                </CFormGroup>
                <CInputToggleCard
                  v-model="editingBlock.options.showRefresh"
                  :label="$t('block.general.refresh.show')"
                  :description="$t('block.general.refresh.showDescription')"
                />
              </CFormSection>
            </CFormSection>

            <CFormSection>
              <template #title>
                <span class="flex items-center gap-1">
                  {{ $t('block.general.visibility.label') }}
                  <i
                    class="pi pi-exclamation-triangle text-orange-500 text-xs"
                    v-tooltip="$t('block.general.visibility.tooltip.performance.condition')"
                  />
                </span>
              </template>
              <div class="flex flex-col gap-3">
                <CFormGroup
                  :label="$t('block.general.visibility.condition.label')"
                  :description="visibilityConditionDescription"
                >
                  <CInputExpression
                    ref="visibilityInput"
                    v-model="editingBlock.meta.visibility.expression"
                    dialect="expr"
                    :scope="exprScope"
                    :placeholder="$t('block.general.visibility.condition.placeholder')"
                  />
                </CFormGroup>

                <CFormGroup :label="$t('block.general.visibility.roles.label')">
                  <CInputRole
                    v-model="editingBlock.meta.visibility.roles"
                    filter-context-roles
                    multiple
                    :placeholder="$t('block.general.visibility.roles.placeholder')"
                    class="w-full"
                  />
                </CFormGroup>
              </div>
            </CFormSection>
          </div>
        </TabPanel>

        <!-- Block-specific Tab -->
        <TabPanel value="block">
          <component
            :is="blockConfigurator"
            v-if="blockConfigurator"
            :namespace="namespace"
            :page="page"
            :blocks="blocks"
            @edit-tab-block="onEditTabBlock"
            @create-tab-block="onCreateTabBlock"
          />

          <!-- Fallback when no configurator exists -->
          <CEmptyState v-else bare>
            {{ editingBlock.kind }} {{ $t('block.general.label.noHandle') }}
          </CEmptyState>
        </TabPanel>

        <!-- Automation Tab -->
        <TabPanel v-if="hasAutomationTab" value="automation">
          <AutomationButtonsEditor
            :buttons="editingBlock.options.selectionButtons || []"
            :scope="scope"
            :namespace="namespace"
            :page="page"
            :module="editingBlockModule"
            :can-supply-record="false"
            @update:buttons="onSelectionButtonsUpdate"
          />
        </TabPanel>
      </TabPanels>
    </Tabs>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          size="small"
          text
          @click="showConfigurator = false"
        />
        <Button :label="$t('general.label.save')" size="small" @click="saveBlockConfig" />
      </div>
    </template>
  </CDialog>

  <!-- The block being configured, as its own card beside the dialog; it opens
       and closes as a drawer while the dialog makes room -->
  <Teleport
    v-if="showConfigurator && editingBlock && previewBeside && configuratorMask"
    :to="configuratorMask"
  >
    <Transition name="preview-drawer">
      <div v-if="!previewHidden" class="block-preview-slot">
        <BlockPreview
          :key="previewKey"
          :block="editingBlock"
          :is-new="isNewBlock"
          :namespace="namespace"
          :page="page"
          :blocks="blocks"
          class="block-preview-beside"
          @hide="setPreviewHidden(true)"
        />
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import {
  ref,
  computed,
  watch,
  inject,
  provide,
  markRaw,
  toRaw,
  nextTick,
  onBeforeUnmount,
} from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { compose } from '@planetcrust/human-js'
import { usePageStore } from '@planetcrust/human-vue'
import { pageBlock, resourceKind } from '@planetcrust/human-vue'
import { usePageLayoutStore } from '@planetcrust/human-vue'
import { useModuleStore } from '@planetcrust/human-vue'
import { useHistoryBack } from '@planetcrust/human-vue'
import { components, useDraftGuard, useSaveConflict, usePresence } from '@planetcrust/human-vue'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import Grid from '@/sections/compose/components/PageBlocks/Grid.vue'
import BlockPreview from './BlockPreview.vue'
import ItemTileInput from '@/components/ItemTileInput.vue'

// Block configurators — lazy imported
import ChartConfigurator from '@/sections/compose/components/PageBlocks/Configurators/ChartConfigurator.vue'
import ContentConfigurator from '@/sections/compose/components/PageBlocks/Configurators/ContentConfigurator.vue'
import RecordListConfigurator from '@/sections/compose/components/PageBlocks/Configurators/RecordListConfigurator.vue'
import RecordConfigurator from '@/sections/compose/components/PageBlocks/Configurators/RecordConfigurator.vue'
import MetricConfigurator from '@/sections/compose/components/PageBlocks/Configurators/MetricConfigurator.vue'
import IFrameConfigurator from '@/sections/compose/components/PageBlocks/Configurators/IFrameConfigurator.vue'
import CustomConfigurator from '@/sections/compose/components/PageBlocks/Configurators/CustomConfigurator.vue'
import FileConfigurator from '@/sections/compose/components/PageBlocks/Configurators/FileConfigurator.vue'
import CalendarConfigurator from '@/sections/compose/components/PageBlocks/Configurators/CalendarConfigurator.vue'
import CommentConfigurator from '@/sections/compose/components/PageBlocks/Configurators/CommentConfigurator.vue'
import AutomationConfigurator from '@/sections/compose/components/PageBlocks/Configurators/AutomationConfigurator.vue'
import NavigationConfigurator from '@/sections/compose/components/PageBlocks/Configurators/NavigationConfigurator.vue'
import TabsConfigurator from '@/sections/compose/components/PageBlocks/Configurators/TabsConfigurator.vue'
import ProgressConfigurator from '@/sections/compose/components/PageBlocks/Configurators/ProgressConfigurator.vue'
import RecordOrganizerConfigurator from '@/sections/compose/components/PageBlocks/Configurators/RecordOrganizerConfigurator.vue'
import RecordRevisionsConfigurator from '@/sections/compose/components/PageBlocks/Configurators/RecordRevisionsConfigurator.vue'
import GeometryConfigurator from '@/sections/compose/components/PageBlocks/Configurators/GeometryConfigurator.vue'
import ChatbotInboxConfigurator from '@/sections/compose/components/PageBlocks/Configurators/ChatbotInboxConfigurator.vue'
import AgentChatConfigurator from '@/sections/compose/components/PageBlocks/Configurators/AgentChatConfigurator.vue'
import AutomationButtonsEditor from '@/sections/compose/components/PageBlocks/Shared/AutomationButtonsEditor.vue'
import PageTranslator from '@/sections/compose/components/Admin/Page/PageTranslator.vue'
import { useResourceTranslations } from '@/sections/compose/composables/useResourceTranslations'
import { useTranslatorStore } from '@/sections/compose/stores/translator'
import { applyPageTranslations, pageKeyLabel } from '@/sections/compose/lib/resource-translations'

const {
  CEmptyState,
  CInputExpression,
  CInputSelect,
  CLoadingState,
  CSaveConflictDialog,
  CSegmented,
} = components

const { t } = useI18n()
const confirm = useConfirm()
const route = useRoute()
const router = useRouter()
const goBack = useHistoryBack()
const $toast = inject('$toast')
const $ComposeAPI = inject('$ComposeAPI')
const pageStore = usePageStore()
const pageLayoutStore = usePageLayoutStore()
const moduleStore = useModuleStore()
const { showTranslatorButton, currentLanguage } = useResourceTranslations()
const translatorStore = useTranslatorStore()

const props = defineProps({
  namespace: {
    type: Object,
    required: true,
  },
})

// State
const loading = ref(false)
const saving = ref(false)
const page = ref(null)
const layouts = ref([])
const pageLayout = ref(null)
const showDeleteLayoutConfirm = ref(false)
const blocks = ref([])
const showAddBlock = ref(false)
const showConfigurator = ref(false)
const editingBlock = ref(null)
const editingBlockIndex = ref(-1)

provide('blockDraft', editingBlock)
provide('$pageBuilder', {
  editTabbedBlock: blockID => editBlock(blockID),
  removeTabEntry: (tabsBlockID, tabIndex) => removeTabEntry(tabsBlockID, tabIndex),
  cloneTabbedBlock: (tabsBlockID, tabIndex) => cloneTabbedBlock(tabsBlockID, tabIndex),
})
const isNewBlock = ref(false)
const gridRef = ref(null)

// The preview card stands beside the configurator where both fit, the two as
// equal halves of the window up to 72rem each; where a half would be narrower
// than 36rem there is no preview.
const PREVIEW_BESIDE_QUERY = '(min-width: 1180px)'
const PREVIEW_SHARED_WIDTH = 'min(72rem, calc((100vw - 3rem) / 2))'
const previewMedia =
  typeof window !== 'undefined' ? window.matchMedia?.(PREVIEW_BESIDE_QUERY) : null
const previewBeside = ref(!!previewMedia?.matches)
const onPreviewMedia = e => (previewBeside.value = e.matches)
previewMedia?.addEventListener?.('change', onPreviewMedia)
onBeforeUnmount(() => previewMedia?.removeEventListener?.('change', onPreviewMedia))

// Hidden until shown, then as last chosen, kept in this browser for every
// block and page. Storage can be missing or refuse (private windows); the
// preview then starts hidden.
const PREVIEW_HIDDEN_KEY = 'compose.builder.blockPreview.hidden'
function readPreviewHidden() {
  try {
    return window.localStorage.getItem(PREVIEW_HIDDEN_KEY) !== '0'
  } catch {
    return true
  }
}
const previewHidden = ref(readPreviewHidden())
function setPreviewHidden(hidden) {
  previewHidden.value = hidden
  try {
    window.localStorage.setItem(PREVIEW_HIDDEN_KEY, hidden ? '1' : '0')
  } catch {
    // the choice lasts only as long as the page
  }
}

const configuratorMask = ref(null)

// While a block's settings are open nothing leaves the builder, not even the
// record view a click in the preview asks for (a change of query).
const keepWhileConfiguring = () => !showConfigurator.value
onBeforeRouteLeave(keepWhileConfiguring)
onBeforeRouteUpdate(keepWhileConfiguring)
function onConfiguratorShow() {
  configuratorMask.value = document.querySelector('.block-configurator-mask')
}

// A new card for each block the configurator opens.
const previewKey = ref(0)
watch(editingBlock, (next, prev) => {
  if (next && next !== prev) previewKey.value++
})
const configuratorTab = ref('block')
const pendingTabBlockIndex = ref(null)

// Orphan-block deletions are staged like every other edit and applied on Save;
// leaving without saving discards them.
const stagedBlockDeletes = ref(new Set())

// Everything the builder does is staged until Save: block config, adds, removes,
// orphan deletes and drag/resize positions all live in memory until then.
const { isDirty, capture: captureBlocksBaseline } = useDraftGuard({
  draft: blocks,
  busy: saving,
  extra: () => [...stagedBlockDeletes.value],
})

const headerTextVariantOptions = computed(() => [
  { value: 'dark', label: t('block.general.style.default') },
  { value: 'primary', label: t('block.general.style.primary') },
  { value: 'secondary', label: t('block.general.style.secondary') },
  { value: 'success', label: t('block.general.style.success') },
  { value: 'warning', label: t('block.general.style.warning') },
  { value: 'danger', label: t('block.general.style.danger') },
])

const magnifyOptions = computed(() => [
  { value: 'disabled', label: t('block.general.magnifyOptions.disabled') },
  { value: 'modal', label: t('block.general.magnifyOptions.modal') },
  { value: 'fullscreen', label: t('block.general.magnifyOptions.fullscreen') },
])

// How the block's card is drawn (`style.wrap.kind`); a value it does not know
// reads as a card, without being written back.
const appearanceOptions = computed(() =>
  ['card', 'borderless', 'outline', 'plain'].map(value => ({
    value,
    label: t(`block.general.appearance.${value}`),
  })),
)

const appearance = computed({
  get: () => {
    const kind = editingBlock.value?.style?.wrap?.kind
    return appearanceOptions.value.some(o => o.value === kind) ? kind : 'card'
  },
  set: kind => {
    editingBlock.value.style.wrap.kind = kind
  },
})

const isRecordPage = computed(() => !!page.value?.isRecordPage)

// Magnification off is stored as '', the way Corteza stores it; the select
// spells it 'disabled'.
const magnifyOption = computed({
  get: () => editingBlock.value?.options?.magnifyOption || 'disabled',
  set: v => {
    editingBlock.value.options.magnifyOption = v === 'disabled' ? '' : v
  },
})

const titleInput = ref(null)
const descriptionInput = ref(null)
const visibilityInput = ref(null)
const { scope, exprScope } = useExpressionScope({
  page: computed(() => page.value),
  hasRecord: isRecordPage,
})

const visibilityConditionDescription = computed(() =>
  isRecordPage.value
    ? t('block.general.visibility.condition.description.record-page', [
        'record.values.fieldName',
        'user.(userID/email...)',
        'screen.(width/height)',
        'isView/isCreate/isEdit',
        'user.userID == record.createdBy',
        'screen.width < 1024',
      ])
    : t('block.general.visibility.condition.description.non-record-page', [
        'user.(userID/email...)',
        'screen.(width/height)',
        'user.email == "test@mail.com"',
        'screen.width < 1024',
      ]),
)

const layoutOptions = computed(() =>
  layouts.value.map(l => ({
    value: l.pageLayoutID,
    label: l.meta?.title || l.handle || l.pageLayoutID,
  })),
)

// Custom ID validation: must be at least 2 chars, alphanumeric/underscore/dash, end with letter/number
const customIDInvalid = computed(() => {
  const v = editingBlock.value?.meta?.customID
  if (!v) return false
  return !/^[a-zA-Z0-9_-]{2,}$/.test(v) || !/[a-zA-Z0-9]$/.test(v)
})

// CSS class validation: each class alphanumeric/underscore/dash, must end with letter/number
const customCSSClassInvalid = computed(() => {
  const v = editingBlock.value?.meta?.customCSSClass
  if (!v) return false
  const classes = v.trim().split(/\s+/)
  return classes.some(c => !/^[a-zA-Z0-9_-]+$/.test(c) || !/[a-zA-Z0-9]$/.test(c))
})

// Clamp refresh rate: if between 1-4, force to 5. InputNumber writes the typed
// value only after its blur listeners return, so the clamp waits a tick.
async function clampRefreshRate() {
  await nextTick()
  const val = editingBlock.value?.options?.refreshRate
  if (val > 0 && val < 5) {
    editingBlock.value.options.refreshRate = 5
  }
}

// Ensure nested objects exist when editingBlock is set
watch(
  editingBlock,
  block => {
    if (!block) return
    if (!block.meta) block.meta = {}
    if (!block.meta.visibility) block.meta.visibility = { expression: '', roles: [] }
    if (block.meta.visibility.expression === undefined) block.meta.visibility.expression = ''
    if (!block.meta.visibility.roles) block.meta.visibility.roles = []
    if (!block.style) block.style = {}
    if (!block.style.variants) block.style.variants = { headerText: '' }
    if (!block.style.wrap) block.style.wrap = { kind: 'card' }
    if (!block.options) block.options = {}
  },
  { immediate: true },
)

watch(showAddBlock, visible => {
  if (!visible) {
    pendingTabBlockIndex.value = null
  }
})

watch(showConfigurator, visible => {
  // Closing the configurator on a staged new block (never saved) discards it —
  // it was never added to the page, so there's nothing to remove.
  if (!visible && isNewBlock.value) {
    isNewBlock.value = false
  }
})

// Label for the block-specific tab
const editingBlockTypeLabel = computed(() => {
  if (!editingBlock.value) return ''
  const bt = availableBlockTypes.value.find(b => b.kind === editingBlock.value.kind)
  return bt?.label || editingBlock.value.kind
})

// The same dialog stages a new block and edits a placed one, so the header
// names which of the two is happening and to what.
const configuratorHeader = computed(() =>
  t(isNewBlock.value ? 'page.build.blockDialog.add' : 'page.build.blockDialog.edit', {
    block: editingBlockTypeLabel.value,
  }),
)

const hasAutomationTab = computed(() => editingBlock.value?.kind === 'RecordList')

// The module a record list block lists — what its selection buttons run against.
const editingBlockModule = computed(() => {
  const moduleID = editingBlock.value?.options?.moduleID
  if (!moduleID || moduleID === '0') return null
  return moduleStore.getByID(moduleID) || null
})

function onSelectionButtonsUpdate(next) {
  if (!editingBlock.value) return
  if (!editingBlock.value.options) editingBlock.value.options = {}
  editingBlock.value.options.selectionButtons = next
}

// Available block types for the "add block" dialog
const availableBlockTypes = computed(() => {
  const isRecordPage = page.value?.isRecordPage

  const recordBlocks = [
    { kind: 'RecordList', label: t('block.recordList.label'), icon: pageBlock('RecordList').icon },
    {
      kind: 'RecordOrganizer',
      label: t('block.recordOrganizer.label'),
      icon: pageBlock('RecordOrganizer').icon,
    },
    ...(isRecordPage
      ? [
          { kind: 'Record', label: t('block.record.label'), icon: pageBlock('Record').icon },
          {
            kind: 'RecordRevisions',
            label: t('block.recordRevisions.label'),
            icon: pageBlock('RecordRevisions').icon,
          },
        ]
      : []),
  ].sort((a, b) => a.label.localeCompare(b.label))

  const otherBlocks = [
    { kind: 'Automation', label: t('block.automation.label'), icon: pageBlock('Automation').icon },
    { kind: 'Calendar', label: t('block.calendar.label'), icon: pageBlock('Calendar').icon },
    { kind: 'Chart', label: t('block.chart.label'), icon: pageBlock('Chart').icon },
    { kind: 'Comment', label: t('block.comment.label'), icon: pageBlock('Comment').icon },
    { kind: 'Content', label: t('block.content.label'), icon: pageBlock('Content').icon },
    { kind: 'File', label: t('block.file.label'), icon: pageBlock('File').icon },
    { kind: 'Geometry', label: t('block.geometry.label'), icon: pageBlock('Geometry').icon },
    { kind: 'IFrame', label: t('block.iframe.label'), icon: pageBlock('IFrame').icon },
    { kind: 'Custom', label: t('block.custom.label'), icon: pageBlock('Custom').icon },
    { kind: 'Metric', label: t('block.metric.label'), icon: pageBlock('Metric').icon },
    { kind: 'Navigation', label: t('block.navigation.label'), icon: pageBlock('Navigation').icon },
    { kind: 'Progress', label: t('block.progress.label'), icon: pageBlock('Progress').icon },
    { kind: 'Tabs', label: t('block.tabs.label'), icon: pageBlock('Tabs').icon },
    {
      kind: 'ChatbotInbox',
      label: t('block.chatbotInbox.label'),
      icon: pageBlock('ChatbotInbox').icon,
    },
    { kind: 'AgentChat', label: t('block.agentChat.label'), icon: pageBlock('AgentChat').icon },
  ].sort((a, b) => a.label.localeCompare(b.label))

  return [...recordBlocks, { kind: 'divider' }, ...otherBlocks]
})

const addableBlockTypes = computed(() =>
  pendingTabBlockIndex.value !== null
    ? availableBlockTypes.value.filter(({ kind }) => kind !== 'Tabs' && kind !== 'divider')
    : availableBlockTypes.value,
)

// Configurator registry
const configurators = {
  Chart: markRaw(ChartConfigurator),
  Content: markRaw(ContentConfigurator),
  RecordList: markRaw(RecordListConfigurator),
  Record: markRaw(RecordConfigurator),
  Metric: markRaw(MetricConfigurator),
  IFrame: markRaw(IFrameConfigurator),
  Custom: markRaw(CustomConfigurator),
  File: markRaw(FileConfigurator),
  Calendar: markRaw(CalendarConfigurator),
  Comment: markRaw(CommentConfigurator),
  Automation: markRaw(AutomationConfigurator),
  Navigation: markRaw(NavigationConfigurator),
  Tabs: markRaw(TabsConfigurator),
  Progress: markRaw(ProgressConfigurator),
  RecordOrganizer: markRaw(RecordOrganizerConfigurator),
  RecordRevisions: markRaw(RecordRevisionsConfigurator),
  Geometry: markRaw(GeometryConfigurator),
  ChatbotInbox: markRaw(ChatbotInboxConfigurator),
  AgentChat: markRaw(AgentChatConfigurator),
}

const blockConfigurator = computed(() => {
  if (!editingBlock.value) return null
  return configurators[editingBlock.value.kind] || null
})

// Unique ID for each block — blockID '0' is NoID (unsaved), so fall back to tempID
function getBlockId(block) {
  const bid = block.blockID
  if (bid && bid !== '0') return bid
  return block.meta?.tempID || ''
}

function syncTabbedBlockVisibility() {
  const tabbedBlockIds = new Set()

  for (const block of blocks.value) {
    if (block.kind !== 'Tabs') continue

    for (const tab of block.options?.tabs || []) {
      if (tab.blockID) {
        tabbedBlockIds.add(String(tab.blockID))
      }
    }
  }

  for (const block of blocks.value) {
    if (block.kind === 'Tabs') continue

    const blockID = String(getBlockId(block))
    if (!blockID) continue

    block.meta = {
      ...(block.meta || {}),
      hidden: tabbedBlockIds.has(blockID),
    }
  }
}

// First save of a staged new block — add it to the page/layout now.
function addEditingAsNewBlock() {
  if (!editingBlock.value) return
  const block = compose.PageBlockMaker(JSON.parse(JSON.stringify(toRaw(editingBlock.value))))
  blocks.value.push(block)
  syncTabbedBlockVisibility()
  gridRef.value?.rebuildLayout()
}

function commitEditingBlock() {
  if (editingBlockIndex.value < 0 || !editingBlock.value) return null

  const original = blocks.value[editingBlockIndex.value]
  if (!original) return null

  const updated = compose.PageBlockMaker({
    ...editingBlock.value,
    xywh: original.xywh,
  })

  blocks.value.splice(editingBlockIndex.value, 1, updated)
  syncTabbedBlockVisibility()
  gridRef.value?.rebuildLayout()
  editingBlock.value = compose.PageBlockMaker(JSON.parse(JSON.stringify(updated)))

  return updated
}

// Place an existing page block (orphan) into the current layout. It already
// lives on the page, so this only adds it to the working/layout set.
function addExistingBlock(pageBlock) {
  const maxY = blocks.value.reduce((max, b) => {
    const [, y, , h] = b.xywh || [0, 0, 24, 18]
    return Math.max(max, y + h)
  }, 0)
  const block = compose.PageBlockMaker({
    ...JSON.parse(JSON.stringify(toRaw(pageBlock))),
    // Same default footprint as a newly added block.
    xywh: [0, maxY, 24, 18],
  })
  blocks.value.push(block)
  syncTabbedBlockVisibility()
  gridRef.value?.rebuildLayout()
  showAddBlock.value = false
}

function addBlock(kind) {
  try {
    const block = compose.PageBlockMaker({ kind })
    const maxY = blocks.value.reduce((max, b) => {
      const [, y, , h] = b.xywh || [0, 0, 24, 18]
      return Math.max(max, y + h)
    }, 0)
    block.xywh = [0, maxY, 24, 18]

    if (pendingTabBlockIndex.value !== null && editingBlock.value?.kind === 'Tabs') {
      block.meta = { ...(block.meta || {}), hidden: true }
      blocks.value.push(block)
      const newBlockId = getBlockId(block)

      const items = [...(editingBlock.value.options?.tabs || [])]
      if (items[pendingTabBlockIndex.value]) {
        items[pendingTabBlockIndex.value] = {
          lazy: true,
          title: '',
          ...items[pendingTabBlockIndex.value],
          blockID: newBlockId,
        }

        editingBlock.value = {
          ...editingBlock.value,
          options: { ...editingBlock.value.options, tabs: items },
        }

        commitEditingBlock()
      }

      pendingTabBlockIndex.value = null
      showAddBlock.value = false
      editBlock(newBlockId)
      return
    }

    showAddBlock.value = false

    // Stage the new block in the editor; it's added to the page only on the
    // first save of its config. Cancelling discards it (nothing was added).
    editingBlock.value = compose.PageBlockMaker(JSON.parse(JSON.stringify(block)))
    editingBlockIndex.value = -1
    configuratorTab.value = 'block'
    isNewBlock.value = true
    showConfigurator.value = true
  } catch (e) {
    console.error('Failed to create block:', e)
  }
}

function cloneBlock(blockId) {
  const block = blocks.value.find(b => String(getBlockId(b)) === blockId)
  if (!block) return

  try {
    const clonedRaw = JSON.parse(JSON.stringify(block))
    clonedRaw.blockID = '0'
    if (clonedRaw.title) {
      clonedRaw.title = t('page.copyOf', { title: clonedRaw.title })
    }

    // Reset tempID
    if (clonedRaw.meta) {
      clonedRaw.meta.tempID = ''
    }

    const cloned = compose.PageBlockMaker(clonedRaw)
    // Offset the clone slightly
    const [, y, w, h] = cloned.xywh || [0, 0, 24, 18]
    cloned.xywh = [0, y + h, w, h]
    blocks.value.push(cloned)
    gridRef.value?.rebuildLayout()
  } catch (e) {
    console.error('Failed to clone block:', e)
  }
}

function editBlock(blockId) {
  const block = blocks.value.find(b => String(getBlockId(b)) === blockId)
  if (!block) return

  const index = blocks.value.findIndex(b => String(getBlockId(b)) === blockId)

  // Deep clone the block for editing, preserving the class instance so prototype methods (e.g. fetch) survive
  editingBlock.value = compose.PageBlockMaker(JSON.parse(JSON.stringify(block)))
  editingBlockIndex.value = index
  configuratorTab.value = 'block'
  isNewBlock.value = false
  showConfigurator.value = true
}

function onCreateTabBlock(index) {
  pendingTabBlockIndex.value = index
  showAddBlock.value = true
}

function onEditTabBlock(blockId) {
  commitEditingBlock()
  editBlock(blockId)
}

function replaceBlockOptions(blockIdx, optionsPatch) {
  const original = blocks.value[blockIdx]
  if (!original) return null
  const draft = JSON.parse(JSON.stringify(original))
  draft.options = { ...(draft.options || {}), ...optionsPatch }
  const updated = compose.PageBlockMaker(draft)
  blocks.value.splice(blockIdx, 1, updated)
  return updated
}

function removeTabEntry(tabsBlockID, tabIndex) {
  const idx = blocks.value.findIndex(b => String(getBlockId(b)) === String(tabsBlockID))
  if (idx < 0 || blocks.value[idx].kind !== 'Tabs') return

  const tabs = [...(blocks.value[idx].options?.tabs || [])]
  if (tabIndex < 0 || tabIndex >= tabs.length) return
  tabs.splice(tabIndex, 1)

  replaceBlockOptions(idx, { tabs })
  syncTabbedBlockVisibility()
  gridRef.value?.rebuildLayout()
}

function cloneTabbedBlock(tabsBlockID, tabIndex) {
  const idx = blocks.value.findIndex(b => String(getBlockId(b)) === String(tabsBlockID))
  if (idx < 0 || blocks.value[idx].kind !== 'Tabs') return

  const tabs = [...(blocks.value[idx].options?.tabs || [])]
  const tab = tabs[tabIndex]
  if (!tab?.blockID) return

  const source = blocks.value.find(b => String(getBlockId(b)) === String(tab.blockID))
  if (!source) return

  try {
    const clonedRaw = JSON.parse(JSON.stringify(source))
    clonedRaw.blockID = '0'
    if (clonedRaw.meta) clonedRaw.meta.tempID = ''
    if (clonedRaw.title) clonedRaw.title = t('page.copyOf', { title: clonedRaw.title })
    clonedRaw.meta = { ...(clonedRaw.meta || {}), hidden: true }

    const cloned = compose.PageBlockMaker(clonedRaw)
    blocks.value.push(cloned)
    const clonedID = getBlockId(cloned)

    tabs.splice(tabIndex + 1, 0, {
      lazy: tab.lazy !== false,
      title: tab.title ? t('page.copyOf', { title: tab.title }) : '',
      blockID: clonedID,
    })

    replaceBlockOptions(idx, { tabs })
    syncTabbedBlockVisibility()
    gridRef.value?.rebuildLayout()
  } catch (e) {
    console.error('Failed to clone tabbed block:', e)
  }
}

function deleteBlock(blockId) {
  const index = blocks.value.findIndex(b => String(getBlockId(b)) === blockId)
  if (index > -1) {
    blocks.value.splice(index, 1)
    syncTabbedBlockVisibility()
    gridRef.value?.rebuildLayout()
  }
}

// Remove from the current layout (the block stays on the page as an orphan).
function confirmRemoveBlock(blockId) {
  confirm.require({
    header: t('page.build.removeBlock.header'),
    message: t('page.build.removeBlock.message'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label: t('page.tooltip.removeFromLayout'), size: 'small' },
    accept: () => deleteBlock(blockId),
  })
}

function confirmDeletePageBlock(pageBlock) {
  confirm.require({
    header: t('page.build.deleteBlock.header'),
    message: t('page.build.deleteBlock.message'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label: t('general.label.delete'), severity: 'danger', size: 'small' },
    accept: () => {
      stagedBlockDeletes.value = new Set([...stagedBlockDeletes.value, String(pageBlock.blockID)])
    },
  })
}

function syncBlockTranslations(updatedPageBlocks) {
  for (const updatedBlock of updatedPageBlocks || []) {
    const block = blocks.value.find(b => String(getBlockId(b)) === String(updatedBlock.blockID))
    if (block) {
      block.title = updatedBlock.title
      block.description = updatedBlock.description
    }
  }
}

function onPageTranslated(updatedPage) {
  page.value = updatedPage
  syncBlockTranslations(updatedPage.blocks)
}

function openBlockTranslation(block) {
  const { namespaceID, pageID } = page.value
  const blockID = block.blockID
  const res = `compose:page/${namespaceID}/${pageID}`
  translatorStore.open({
    resource: res,
    titles: {
      [res]: t('translator.resources.page.block.title', { title: block.title || blockID }),
    },
    keyPrettifier: key => pageKeyLabel(key, t, page.value?.blocks || []),
    fetcher: () =>
      $ComposeAPI
        .pageListTranslations({ namespaceID, pageID })
        .then(set => set.filter(tr => tr.key.startsWith(`pageBlock.${blockID}.`))),
    updater: async changes => {
      await $ComposeAPI.pageUpdateTranslations({ namespaceID, pageID, translations: changes })
      const fresh = await $ComposeAPI.pageListTranslations({ namespaceID, pageID })
      const updatedPage = JSON.parse(JSON.stringify(page.value))
      const updatedLayouts = JSON.parse(JSON.stringify(layouts.value))
      applyPageTranslations(updatedPage, updatedLayouts, fresh, currentLanguage.value)
      page.value = updatedPage
      layouts.value = updatedLayouts
      syncBlockTranslations(updatedPage.blocks)
    },
  })
}

function saveBlockConfig() {
  // The general tab already marks these red; committing them anyway would
  // persist an ID or class the page cannot use.
  if (customIDInvalid.value || customCSSClassInvalid.value) {
    configuratorTab.value = 'general'
    $toast.toastDanger(t('notification.page.blockSaveFailedInvalid'))
    return
  }

  if (isNewBlock.value) {
    addEditingAsNewBlock()
  } else {
    commitEditingBlock()
  }
  isNewBlock.value = false
  showConfigurator.value = false
  editingBlock.value = null
  editingBlockIndex.value = -1
  pendingTabBlockIndex.value = null
}

// The builder edits one layout at a time. A block is defined on the page; the
// layout positions a subset of those blocks. buildLayoutBlocks resolves the
// current layout's block list (with positions) against the page's definitions —
// mirroring the view, so the builder shows exactly what the view renders.
function buildLayoutBlocks(pg, layout) {
  if (!pg?.blocks?.length || !layout?.blocks?.length) return []
  const seen = new Set()
  return (
    layout.blocks
      // Skip duplicate references, they would share a grid id
      .filter(lb => !seen.has(String(lb.blockID)) && seen.add(String(lb.blockID)))
      .map(lb => {
        const pb = pg.blocks.find(b => String(b.blockID) === String(lb.blockID))
        return pb
          ? compose.PageBlockMaker({ ...pb, xywh: lb.xywh || pb.xywh || [0, 0, 48, 15] })
          : null
      })
      .filter(Boolean)
  )
}

// Page blocks not placed in the current layout — offered in the Add block dialog
// so the user can re-add an existing (orphaned) block instead of creating one.
const orphanBlocks = computed(() => {
  if (!page.value?.blocks?.length) return []
  const placed = new Set(blocks.value.map(b => String(getBlockId(b))))
  return page.value.blocks.filter(
    b =>
      b.blockID &&
      !placed.has(String(b.blockID)) &&
      !stagedBlockDeletes.value.has(String(b.blockID)),
  )
})

// kind -> { icon, label }, for rendering orphan tiles in the Add block dialog.
const blockTypeMeta = computed(() => {
  const map = {}
  for (const bt of availableBlockTypes.value) {
    if (bt.kind !== 'divider') map[bt.kind] = bt
  }
  return map
})

function setLayout(layoutID) {
  const layout = layouts.value.find(l => l.pageLayoutID === layoutID)
  if (!layout) return

  pageLayout.value = layout
  // Each layout positions its own subset of the page's blocks.
  blocks.value = buildLayoutBlocks(page.value, layout)
  stagedBlockDeletes.value = new Set()
  captureBlocksBaseline()
  gridRef.value?.rebuildLayout()
}

// Select keeps its own copy of the selection, so a switch the user backs out of
// leaves it displaying a layout the builder is not editing. Remounting it puts
// the label back on whatever pageLayout actually holds.
const layoutSelectKey = ref(0)

// The working set is rebuilt from the saved page, so switching layout discards
// the same staged edits that leaving the builder would.
function onLayoutSelect(layoutID) {
  if (!isDirty()) {
    setLayout(layoutID)
    return
  }

  confirm.require({
    // Both paths out of the dialog: the reject button, and dismissing it.
    reject: () => layoutSelectKey.value++,
    onHide: () => layoutSelectKey.value++,
    header: t('page.build.switchLayout.header'),
    message: t('page.build.switchLayout.message'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label: t('page.build.switchLayout.confirm'), size: 'small' },
    accept: () => setLayout(layoutID),
  })
}

async function handleCreateLayout() {
  if (!page.value) return

  saving.value = true
  try {
    // Empty 'primary' layout. PageLayout type carries the default config (record
    // toolbar buttons enabled); a plain object would persist them disabled.
    const created = await pageLayoutStore.create(
      new compose.PageLayout({
        namespaceID: page.value.namespaceID || props.namespace?.namespaceID,
        pageID: page.value.pageID,
        handle: 'primary',
        meta: { title: page.value.title },
        blocks: [],
      }),
    )
    layouts.value = pageLayoutStore.getByPageID(page.value.pageID)
    setLayout(created.pageLayoutID)
    $toast.toastSuccess(t('notification.page.page-layout.create.success'))
  } catch (e) {
    console.error('Failed to create layout:', e)
    $toast.toastDanger(t('notification.page.page-layout.create.failed'))
  } finally {
    saving.value = false
  }
}

async function handleDeleteLayout() {
  if (!pageLayout.value) return

  showDeleteLayoutConfirm.value = false
  saving.value = true

  try {
    await pageLayoutStore.delete(toRaw(pageLayout.value))
    layouts.value = pageLayoutStore.getByPageID(page.value.pageID)

    if (layouts.value.length > 0) {
      pageLayout.value = layouts.value[0]
      setLayout(layouts.value[0].pageLayoutID)
    } else {
      // No layouts left — the builder shows its "Add layout" empty state.
      pageLayout.value = null
    }

    $toast.toastSuccess(t('notification.page.page-layout.delete.success'))
  } catch (e) {
    console.error('Failed to delete layout:', e)
    $toast.toastDanger(t('notification.page.page-layout.delete.failed'))
  } finally {
    saving.value = false
  }
}

async function handleSaveAsCopy() {
  if (!pageLayout.value || !page.value) return

  saving.value = true

  try {
    const currentTitle = pageLayout.value.meta?.title || ''
    const layoutBlocks = blocks.value.map(b => ({
      blockID: getBlockId(b),
      xywh: b.xywh,
    }))

    const copy = {
      ...toRaw(pageLayout.value),
      pageLayoutID: '0',
      namespaceID: page.value.namespaceID || props.namespace?.namespaceID,
      pageID: page.value.pageID,
      handle: '',
      meta: {
        ...pageLayout.value.meta,
        title: currentTitle ? t('page.copyOf', { title: currentTitle }) : '',
      },
      blocks: layoutBlocks,
    }

    const created = await pageLayoutStore.create(copy)
    layouts.value = pageLayoutStore.getByPageID(page.value.pageID)
    setLayout(created.pageLayoutID)

    $toast.toastSuccess(t('notification.page.page-layout.saveAsCopy.success'))
  } catch (e) {
    console.error('Failed to save layout as copy:', e)
    $toast.toastDanger(t('notification.page.page-layout.saveAsCopy.failed'))
  } finally {
    saving.value = false
  }
}

// What each block still needs, keyed by block id. The block classes own the
// rule; this is the one read of it, so the grid badge, the configurator and
// the save refusal cannot disagree.
const blockIssues = computed(() => {
  const byBlock = new Map()
  const ctx = { recordPage: isRecordPage.value }
  for (const block of blocks.value) {
    const issues = block.validate?.(ctx) || []
    if (issues.length) byBlock.set(String(getBlockId(block)), issues)
  }
  return byBlock
})

function issueSummary(issues) {
  return issues.map(i => t(i.labelKey)).join(', ')
}

function issuesFor(blockId) {
  return blockIssues.value.get(String(blockId)) || []
}

function blockLabel(block) {
  return (
    block.title || availableBlockTypes.value.find(b => b.kind === block.kind)?.label || block.kind
  )
}

function validateRequiredFields() {
  if (!page.value?.isRecordPage) return true

  const mod = moduleStore.getByID(page.value.moduleID)
  if (!mod?.fields?.length) return true

  const required = new Set(mod.fields.filter(f => f.isRequired).map(f => f.name))
  if (required.size === 0) return true

  for (const block of blocks.value) {
    if (block.kind !== 'Record') continue
    const fields = block.options?.fields || []
    // No field filter means all fields are shown
    if (!fields.length) return true
    // A configured field is a name or a {name} object
    for (const f of fields) {
      required.delete(f.name ?? f)
    }
  }

  return required.size === 0
}

async function loadPage() {
  const pageID = route.params.pageID
  if (!pageID) return

  loading.value = true

  try {
    // Fetched, never taken from the namespace's cached set: a page authored
    // elsewhere since the namespace loaded would otherwise be edited and saved
    // in its stale shape.
    const fetched = await pageStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      pageID,
      force: true,
    })
    page.value = new compose.Page({ ...fetched })

    // Fetched with the page, for the same reason: the builder renders the
    // layout, so one made after the namespace loaded — by another session, or
    // by the server alongside a page the module editor just created — leaves it
    // on its "no layout yet" empty state.
    layouts.value = await pageLayoutStore.findByPageID({
      namespaceID: props.namespace?.namespaceID,
      pageID,
      force: true,
    })
    // Deep link (?layoutID) wins, then the current layout if still in the
    // list, otherwise the first
    const requestedID = route.query.layoutID
    const requested = requestedID && layouts.value.find(l => l.pageLayoutID === requestedID)
    const currentID = pageLayout.value?.pageLayoutID
    const keepLayout = currentID && layouts.value.find(l => l.pageLayoutID === currentID)
    pageLayout.value = requested || keepLayout || layouts.value[0] || null

    // Show only the current layout's blocks (the view does the same); page
    // blocks not in the layout are orphans, addable via the Add block dialog.
    blocks.value = buildLayoutBlocks(page.value, pageLayout.value)
    captureBlocksBaseline()
  } catch (e) {
    console.error('Failed to load page:', e)
    $toast.toastDanger(t('notification.page.loadFailed'))
    router.push({ name: 'admin.pages' })
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (!page.value) return

  // A record page whose required module fields are not covered by any Record
  // block would render a form users can't complete — refuse to save it.
  if (!validateRequiredFields()) {
    $toast.toastDanger(t('notification.page.saveFailedRequired'))
    return
  }

  // A block missing what it cannot render without would ship to the live page
  // as empty chrome. Name the blocks rather than just refusing.
  if (blockIssues.value.size) {
    const named = blocks.value
      .filter(b => issuesFor(getBlockId(b)).length)
      .map(
        b =>
          `${blockLabel(b)} — ${issuesFor(getBlockId(b))
            .map(i => t(i.labelKey))
            .join(', ')}`,
      )
      .join('; ')
    $toast.toastDanger(t('notification.page.saveFailedBlockConfig', { blocks: named }))
    return
  }

  saving.value = true

  try {
    // Working set = the blocks placed in the current layout (edited/new/added).
    const working = blocks.value.map(b => toRaw(b))
    const workingIds = new Set(working.map(b => String(getBlockId(b))))

    // Preserve page blocks not in this layout (orphans + blocks owned by other
    // layouts) so saving a layout never deletes them from the page. They go
    // first; the working set is the tail, aligned by index with the response.
    // Staged orphan deletions are applied here: dropped from the page payload.
    const preserved = (page.value.blocks || [])
      .map(b => toRaw(b))
      .filter(
        b => !workingIds.has(String(b.blockID)) && !stagedBlockDeletes.value.has(String(b.blockID)),
      )

    pendingPayload = { ...toRaw(page.value), blocks: [...preserved, ...working] }
    pendingBlocks = { working, preserved }
    const updatedPage = await conflict.run()
    if (!updatedPage) return
    await finishPageSave(updatedPage)
  } catch (e) {
    console.error('Failed to save page:', e)
    $toast.toastErrorHandler(t('notification.page.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

// Staged orphan deletes are part of the draft a reload discards.
async function reloadPage() {
  stagedBlockDeletes.value = new Set()
  await loadPage()
}

// Who else has this page open, for the topbar pill.
usePresence(
  () =>
    page.value?.pageID
      ? [`corteza::compose:page/${page.value.namespaceID}/${page.value.pageID}`]
      : [],
  { reload: reloadPage },
)

// The page payload handleSave built and the block sets it was built from,
// kept for the conflict's overwrite and for what follows the save.
let pendingPayload = null
let pendingBlocks = null

// A save carries the stamp the page was loaded with; another person's save in
// between opens the conflict dialog instead of failing. Layout saves follow
// the page save and are not stamped.
const conflict = useSaveConflict({
  stamp: () => page.value?.updatedAt ?? page.value?.createdAt,
  save: updatedAt => pageStore.update({ ...pendingPayload, updatedAt }),
  reload: reloadPage,
  inspect: async () => {
    const p = await pageStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      pageID: page.value.pageID,
      force: true,
    })
    return { updatedAt: p?.updatedAt }
  },
})

async function handleOverwrite() {
  saving.value = true
  try {
    const updatedPage = await conflict.overwrite()
    await finishPageSave(updatedPage)
  } catch (e) {
    console.error('Failed to save page:', e)
    $toast.toastErrorHandler(t('notification.page.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved page: Tabs blocks re-pointed at the ids the server gave
// new blocks, the layouts, then a reload for the fresh block ids.
async function finishPageSave(saved) {
  const { working, preserved } = pendingBlocks
  const pageBlocks = pendingPayload.blocks
  let updatedPage = saved

  let savedBlocks = updatedPage?.blocks || []
  const blockIdMap = new Map(
    pageBlocks.map((block, index) => [
      String(getBlockId(block)),
      String(savedBlocks[index]?.blockID || getBlockId(block)),
    ]),
  )

  const remappedBlocks = savedBlocks.map(block => {
    if (block.kind !== 'Tabs') return block

    let changed = false
    const tabs = (block.options?.tabs || []).map(tab => {
      const mappedBlockID = blockIdMap.get(String(tab.blockID))
      if (mappedBlockID && mappedBlockID !== String(tab.blockID)) {
        changed = true
        return { ...tab, blockID: mappedBlockID }
      }

      return tab
    })

    return changed ? { ...toRaw(block), options: { ...block.options, tabs } } : block
  })

  if (remappedBlocks.some((block, index) => block !== savedBlocks[index])) {
    updatedPage = await pageStore.update({
      ...toRaw(updatedPage),
      blocks: remappedBlocks,
    })
    savedBlocks = updatedPage?.blocks || savedBlocks
  }

  // The current layout references only its working blocks (by index against the
  // saved tail, so multiple new blocks get their right ids) with positions.
  if (pageLayout.value) {
    const layoutBlocks = working.map((b, i) => ({
      blockID: savedBlocks[preserved.length + i]?.blockID || String(getBlockId(b)),
      xywh: b.xywh,
    }))

    await pageLayoutStore.update({
      ...toRaw(pageLayout.value),
      blocks: layoutBlocks,
    })
  }

  // Staged block deletions: drop references from every other layout too
  if (stagedBlockDeletes.value.size) {
    for (const layout of layouts.value) {
      if (layout.pageLayoutID === pageLayout.value?.pageLayoutID) continue
      if ((layout.blocks || []).some(lb => stagedBlockDeletes.value.has(String(lb.blockID)))) {
        await pageLayoutStore.update({
          ...toRaw(layout),
          blocks: (layout.blocks || []).filter(
            lb => !stagedBlockDeletes.value.has(String(lb.blockID)),
          ),
        })
      }
    }
    stagedBlockDeletes.value = new Set()
  }

  $toast.toastSuccess(t('notification.page.saved'))

  // Reload to get updated blockIDs for new blocks
  await loadPage()
}

function goToViewPage() {
  if (page.value) {
    if (page.value.isRecordPage) {
      // Record page — open create record view
      router.push({
        name: 'page.record',
        params: {
          slug: route.params.slug,
          pageID: page.value.pageID,
          recordID: '0',
        },
      })
    } else {
      router.push({
        name: 'page',
        params: { pageID: page.value.pageID },
      })
    }
  }
}

function goToEditPage() {
  if (page.value) {
    router.push({
      name: 'admin.pages.edit',
      params: { pageID: page.value.pageID },
    })
  }
}

function goToModuleEdit() {
  if (page.value?.isRecordPage) {
    router.push({
      name: 'admin.modules.edit',
      params: { moduleID: page.value.moduleID },
    })
  }
}

// Load on mount
watch(
  () => route.params.pageID,
  () => loadPage(),
  { immediate: true },
)
</script>

<style scoped>
/* Positions are relative to .grid-stack-item (the outer gridstack-positioned div).
 * .grid-stack-item-content is inset 6px on every side by gridstack's margin and
 * carries the dashed border. Anchoring the overlay at 6px (= the border-box outer
 * edge of .grid-stack-item-content) makes it land exactly on top of the border. */
.block-toolbox {
  position: absolute;
  bottom: 5px;
  inset-inline-start: 5px;
  z-index: 10;
  display: flex;
  justify-content: center;
  padding: 4px;
  border-start-end-radius: var(--p-card-border-radius);
  border-end-start-radius: var(--p-card-border-radius);
}

.block-drag-tab {
  position: absolute;
  top: 6px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10;
  padding: 6px 44px;
  cursor: move;
  color: var(--p-text-muted-color);
  background-clip: padding-box;
  border: 1px solid var(--p-content-border-color);
  border-top: none;
  border-end-start-radius: var(--p-card-border-radius);
  border-end-end-radius: var(--p-card-border-radius);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0.8;
  transition:
    opacity 0.15s ease,
    color 0.15s ease;
}

.block-drag-tab:hover {
  opacity: 1;
  color: var(--p-primary-color);
}

/* Beside the configurator in the dialog's mask, which lays them out in a row;
 * the two share the window's width (PREVIEW_SHARED_WIDTH). The slot opens
 * from nothing while the card inside keeps its width, as the messaging
 * drawer slides, and the dialog narrows alongside it. */
.block-preview-slot {
  flex: none;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  width: min(72rem, calc((100vw - 3rem) / 2));
  max-height: 90%;
  margin-block: 1rem;
  margin-inline-end: 1rem;
}

.block-preview-beside {
  flex: 0 1 auto;
  width: min(72rem, calc((100vw - 3rem) / 2));
  min-height: 0;
}

.preview-drawer-enter-active,
.preview-drawer-leave-active {
  overflow: hidden;
  transition:
    width 300ms ease-in-out,
    margin-inline-end 300ms ease-in-out,
    opacity 300ms ease-in-out;
}

.preview-drawer-enter-from,
.preview-drawer-leave-to {
  width: 0;
  margin-inline-end: 0;
  opacity: 0;
}

:global(.block-configurator) {
  transition: width 300ms ease-in-out;
}

@media (prefers-reduced-motion: reduce) {
  .preview-drawer-enter-active,
  .preview-drawer-leave-active,
  :global(.block-configurator) {
    transition: none;
  }
}
</style>
