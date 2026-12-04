<template>
  <Teleport to="#topbar-title" defer>
    <TopbarTile v-bind="topbarTile" />
    <span>{{ pageTitle }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <ButtonGroup v-if="isEdit" class="gap-1">
      <CRouterLinkButton
        :to="{ name: 'admin.modules.record.list', params: { moduleID: module?.moduleID } }"
        :label="$t('module.allRecords.label')"
        :icon="resourceKind('compose:record').icon"
        size="small"
      />
      <ModuleTranslator
        v-if="module"
        :module="module"
        :namespace="namespace"
        @update:module="module = $event"
      />
    </ButtonGroup>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="module"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <!-- The page itself does not scroll: the card takes the height that is left
         and the active tab scrolls inside it, so the tab strip and the action
         bar stay put however many fields a module has. -->
    <CViewContainer width="list" class="flex flex-col">
      <CEditorToolbar
        :title="isEdit ? module.name || module.handle : pageTitle"
        :description="isEdit ? module.meta?.description : ''"
        resource="compose:module"
        :icon="headerTile.icon"
        :hue="headerTile.hue"
        class="mb-4 shrink-0"
      >
        <template v-if="isEdit && namespace?.canManageNamespace">
          <!-- Discovery & Federation Buttons -->
          <Button
            v-if="discoveryEnabled"
            :label="$t('module.edit.discoverySettings.title')"
            icon="pi pi-globe"
            size="small"
            severity="secondary"
            outlined
            @click="discoveryModal = true"
          />
          <Button
            v-if="federationEnabled"
            :label="$t('module.edit.federationSettings.title')"
            icon="pi pi-share-alt"
            size="small"
            severity="secondary"
            outlined
            @click="federationModal = true"
          />

          <!-- Export Button -->
          <Button
            v-if="mayExportModule(namespace, module)"
            :label="$t('general.label.export')"
            icon="pi pi-download"
            size="small"
            severity="secondary"
            outlined
            data-test-id="module-export"
            @click="exportOpen = true"
          />

          <!-- Record Page Button -->
          <CRouterLinkButton
            v-if="recordPage"
            :to="{ name: 'admin.pages.builder', params: { pageID: recordPage.pageID } }"
            :label="$t('module.recordPage.edit')"
            icon="pi pi-file-edit"
            size="small"
            severity="secondary"
            outlined
          />
          <Button
            v-else
            :label="$t('module.recordPage.create')"
            icon="pi pi-file-plus"
            size="small"
            severity="secondary"
            outlined
            :loading="creatingRecordPage"
            @click="handleRecordPageCreation"
          />

          <!-- Record List Page Button -->
          <CRouterLinkButton
            v-if="recordListPage"
            :to="{ name: 'admin.pages.builder', params: { pageID: recordListPage.pageID } }"
            :label="$t('module.recordListPage.edit')"
            icon="pi pi-list"
            size="small"
            severity="secondary"
            outlined
          />
          <Button
            v-else
            :label="$t('module.recordListPage.create')"
            icon="pi pi-list"
            size="small"
            severity="secondary"
            outlined
            :loading="creatingRecordListPage"
            :disabled="!recordPage"
            @click="handleRecordListPageCreation"
          />
        </template>
        <template v-if="isEdit && namespace?.canManageNamespace" #end>
          <Button
            v-if="isEdit && module.canGrant"
            type="button"
            icon="pi pi-lock"
            v-tooltip.bottom="$t('general.label.permissions')"
            size="small"
            severity="secondary"
            @click="togglePermissionsMenu"
            aria-haspopup="true"
            aria-controls="permissions_menu"
            outlined
          />
          <Menu
            ref="permissionsMenu"
            id="permissions_menu"
            :model="permissionsMenuItems"
            :popup="true"
          />
        </template>
      </CEditorToolbar>

      <Card
        :pt="{
          body: { class: 'p-0 h-full flex flex-col min-h-0' },
          content: { class: 'p-0 h-full flex flex-col min-h-0' },
        }"
        class="flex-1 min-h-0 flex flex-col overflow-hidden"
      >
        <!-- overflow-hidden above: the tab body scrolls to the card's edge,
               and without clipping it paints square corners over the rounding. -->
        <template #content>
          <Tabs v-model:value="activeTab" class="flex flex-col h-full min-h-0">
            <TabList class="rounded-t-lg overflow-x-auto whitespace-nowrap shrink-0">
              <Tab value="fields">{{ $t('module.edit.fields.label') }}</Tab>
              <Tab value="dal">{{ $t('module.edit.config.dal.title') }}</Tab>
              <Tab value="unique">
                {{ $t('module.edit.config.uniqueValues.title') }}
              </Tab>
              <Tab value="revisions">
                {{ $t('module.edit.config.record-revisions.title') }}
              </Tab>
              <Tab v-if="hasIssues" value="issues" @click="onIssuesTabClick">
                <span class="text-red-500">
                  {{ $t('module.edit.issues.label', { count: module.issues.length }) }}
                </span>
              </Tab>
            </TabList>

            <TabPanels class="flex-1 min-h-0 overflow-hidden" :pt="{ root: { class: 'h-full' } }">
              <TabPanel value="fields" class="h-full flex flex-col min-h-0 overflow-y-auto">
                <div class="shrink-0">
                  <CFormSection :columns="2" class="mb-6">
                    <CFormGroup name="name" :label="$t('module.general.label.name')" required>
                      <!-- No :invalid — the resolver's required-only rule is the whole
                         rule, and the form drives the state from it. -->
                      <InputText id="name" name="name" v-model="module.name" />
                    </CFormGroup>

                    <CFormGroup name="handle" :label="$t('module.general.label.handle')">
                      <InputText
                        id="handle"
                        name="handle"
                        v-model="module.handle"
                        :invalid="!!module.handle && !isValidHandle(module.handle)"
                      />
                    </CFormGroup>

                    <CFormGroup
                      :label="$t('general.resourceLabels.field.label')"
                      :description="$t('general.resourceLabels.field.help')"
                    >
                      <CInputLabel
                        v-model="module.labels"
                        :projectID="namespace.projectID"
                        :disabled="isEdit && !module.canUpdateModule"
                      />
                    </CFormGroup>

                    <ItemTileInput
                      :icon="module.meta.icon"
                      :color="module.meta.color"
                      :disabled="isEdit && !module.canUpdateModule"
                      @update:icon="module.meta.icon = $event || undefined"
                      @update:color="module.meta.color = $event || undefined"
                    />
                  </CFormSection>

                  <Divider />
                </div>

                <!-- The list is the only part that scrolls, so the fields a
                     module has do not push its tabs or its Save bar away; on a
                     screen too short to show it, the tab scrolls instead. -->
                <CFormGroup :label="$t('module.edit.fields.label')" class="flex-1 min-h-[18rem]">
                  <template #actions>
                    <Button
                      :label="$t('general.label.add')"
                      icon="pi pi-plus"
                      severity="secondary"
                      size="small"
                      @click="addField"
                    />
                  </template>
                  <CFormList
                    v-model="module.fields"
                    class="flex-1 min-h-0"
                    sticky-header
                    fit-width
                    draggable
                    :empty-message="$t('module.edit.fields.empty')"
                    :columns="fieldFormListColumns"
                    :confirm-remove="fieldRemoveConfirm"
                  >
                    <template #row="{ item: field, index }">
                      <div class="flex flex-col gap-1" v-tooltip.top="fieldLockedReason(field)">
                        <InputText
                          v-model="field.name"
                          class="w-full"
                          size="small"
                          :disabled="!!fieldLockedReason(field)"
                          :invalid="validationTriggered && fieldNameError(field) !== ''"
                        />
                        <CFieldMessage v-if="validationTriggered && fieldNameError(field)">
                          {{ fieldNameError(field) }}
                        </CFieldMessage>
                      </div>

                      <div class="flex flex-col gap-1">
                        <InputGroup>
                          <InputText
                            v-model="field.label"
                            class="w-full"
                            size="small"
                            @update:model-value="label => nameFromLabel(field, label)"
                            :invalid="validationTriggered && (!field.label || !field.label.trim())"
                          />
                          <InputGroupAddon
                            v-if="
                              showTranslatorButton &&
                              isEdit &&
                              field.fieldID &&
                              field.fieldID !== '0'
                            "
                          >
                            <Button
                              icon="pi pi-language"
                              severity="secondary"
                              size="small"
                              class="w-full border-none"
                              v-tooltip.top="$t('field.translate.label')"
                              @click="openFieldTranslation(field)"
                            />
                          </InputGroupAddon>
                        </InputGroup>
                        <CFieldMessage
                          v-if="validationTriggered && (!field.label || !field.label.trim())"
                        >
                          {{ $t('general.label.required') }}
                        </CFieldMessage>
                      </div>

                      <InputGroup v-tooltip.top="fieldLockedReason(field)">
                        <CInputSelect
                          v-model="field.kind"
                          :options="fieldKinds"
                          option-label="label"
                          option-value="value"
                          size="small"
                          :disabled="!!fieldLockedReason(field)"
                        />
                        <InputGroupAddon v-if="field.expressions?.value">
                          <i
                            class="pi pi-calculator text-muted-color"
                            v-tooltip.top="$t('field.valueExpr.indicator')"
                          />
                        </InputGroupAddon>
                        <InputGroupAddon>
                          <Button
                            icon="pi pi-cog"
                            severity="secondary"
                            size="small"
                            class="w-full border-none"
                            @click="openFieldConfigurator(field, index)"
                          />
                        </InputGroupAddon>
                      </InputGroup>

                      <div class="flex justify-center" v-tooltip.top="requiredTooltip(field)">
                        <CCheckbox
                          v-model="field.isRequired"
                          :disabled="!!requiredDisabledReason(field)"
                          :aria-label="$t('module.edit.fields.columns.required.label')"
                        />
                      </div>

                      <div class="flex justify-center" v-tooltip.top="multiDisabledReason(field)">
                        <CCheckbox
                          v-model="field.isMulti"
                          :disabled="!!multiDisabledReason(field)"
                          :aria-label="$t('module.edit.fields.columns.multi.label')"
                        />
                      </div>

                      <div class="flex items-center justify-end gap-1">
                        <Button
                          v-if="canGrantField(field)"
                          icon="pi pi-lock"
                          outlined
                          severity="secondary"
                          size="small"
                          v-tooltip.top="$t('general.label.permissions')"
                          @click="openFieldPermissions(field)"
                        />
                      </div>
                    </template>

                    <template #footer="{ gridStyle }">
                      <div
                        v-for="f in systemFieldsForDisplay"
                        :key="f.name"
                        class="system-field-row border-t border-surface p-3"
                        v-tooltip.left="$t('module.edit.systemField')"
                      >
                        <div :style="gridStyle" class="grid gap-3 items-center">
                          <i class="pi pi-lock text-muted-color text-center" />
                          <InputText :model-value="f.name" class="w-full" size="small" disabled />
                          <InputText :model-value="f.label" class="w-full" size="small" disabled />
                          <InputText :model-value="f.kind" class="w-full" size="small" disabled />
                          <span />
                          <span />
                          <span />
                          <span />
                        </div>
                      </div>
                    </template>
                  </CFormList>
                </CFormGroup>
              </TabPanel>

              <TabPanel value="dal" class="h-full overflow-y-auto">
                <DalSettings />
              </TabPanel>

              <TabPanel value="unique" class="h-full overflow-y-auto">
                <UniqueValues />
              </TabPanel>

              <TabPanel value="revisions" class="h-full overflow-y-auto">
                <RecordRevisionsSettings />
              </TabPanel>

              <TabPanel value="issues" class="h-full overflow-y-auto">
                <ModuleIssues :module="module" />
              </TabPanel>
            </TabPanels>
          </Tabs>
        </template>
      </Card>
    </CViewContainer>

    <CConsequencesDialog
      v-bind="consequences.dialog"
      :link-of="useLink"
      @confirm="consequences.onConfirm"
      @discard="consequences.onDiscard"
    />

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.module')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />

    <ExportDialog
      v-if="isEdit"
      v-model:visible="exportOpen"
      kind="module"
      :select="[
        exportSelector(
          'module',
          module.handle || module.moduleID,
          namespace?.slug || namespace?.namespaceID,
        ),
      ]"
      :name="module.name || module.handle || module.moduleID"
    />

    <CEditorActions
      :back-to="true"
      @back="goBack({ name: 'admin.modules', params: { slug: route.params.slug } })"
    >
      <Button
        v-if="isEdit && module.canDeleteModule"
        :label="$t('general.label.delete')"
        icon="pi pi-trash"
        severity="danger"
        :loading="deleting"
        data-test-id="module-delete"
        @click="onDelete"
      />
      <Button
        v-if="isEdit"
        :label="$t('general.label.saveAsCopy')"
        icon="pi pi-copy"
        severity="secondary"
        :loading="cloning"
        :disabled="!canSave"
        @click="handleClone"
      />
      <Button
        type="submit"
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!canSave"
      />
    </CEditorActions>

    <!-- Field Configurator Modal -->
    <CFieldConfigurator
      v-model:visible="configuratorVisible"
      :field="activeConfiguratorField"
      :namespace="namespace"
      :module="module"
      @save="onFieldSave"
    />

    <!-- Config Modals -->
    <FederationSettings v-if="federationEnabled" v-model:modal="federationModal" :module="module" />
    <DiscoverySettings
      v-if="discoveryEnabled"
      v-model:modal="discoveryModal"
      :module="module"
      @save="onDiscoverySave"
    />
    <DalSchemaAlterations v-model:modal="schemaModal" :module="module" :batch="schemaBatch" />
  </Form>
</template>

<script setup>
import { useModuleStore } from '@planetcrust/human-vue'
import { resourceKind } from '@planetcrust/human-vue'
import { usePageStore } from '@planetcrust/human-vue'
import { compose, handleFrom, uniqueHandle } from '@planetcrust/human-js'
import {
  components,
  useConfirmDelete,
  useHistoryBack,
  usePermissions,
  useDraftGuard,
  useSaveConflict,
  usePresence,
  useModuleConsequences,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, provide, ref, watch, nextTick } from 'vue'
import CFieldConfigurator from '@/sections/compose/components/ModuleFields/Configurator/index.vue'
import DalSettings from '@/sections/compose/components/Admin/Module/DalSettings.vue'
import UniqueValues from '@/sections/compose/components/Admin/Module/UniqueValues.vue'
import RecordRevisionsSettings from '@/sections/compose/components/Admin/Module/RecordRevisionsSettings.vue'
import { isReservedFieldName } from '@/sections/project/config/dataLayer'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { exportSelector, mayExportModule } from '@/components/transfer/transferKinds'
import { consequenceUseLink } from '@/sections/project/config/consequenceLinks'
import FederationSettings from '@/sections/compose/components/Admin/Module/FederationSettings.vue'
import DiscoverySettings from '@/sections/compose/components/Admin/Module/DiscoverySettings.vue'
import DalSchemaAlterations from '@/sections/compose/components/Admin/Module/DalSchemaAlterations.vue'
import ModuleIssues from '@/sections/compose/components/Admin/Module/ModuleIssues.vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { cardTile, itemTopbarTile } from '@/utils/itemNav'
import ModuleTranslator from '@/sections/compose/components/Admin/Module/ModuleTranslator.vue'
import { useTranslatorStore } from '@/sections/compose/stores/translator'
import { useResourceTranslations } from '@/sections/compose/composables/useResourceTranslations'
import {
  applyFieldTranslations,
  applySelectTranslations,
  applyBoolTranslations,
  moduleFieldKeyLabel,
} from '@/sections/compose/lib/resource-translations'

const {
  CConsequencesDialog,
  CEditorToolbar,
  CFieldMessage,
  CInputLabel,
  CInputSelect,
  CLoadingState,
  CRouterLinkButton,
  CSaveConflictDialog,
  CViewContainer,
} = components
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

const props = defineProps({
  namespace: {
    type: Object,
    required: true,
  },
})

const route = useRoute()
const router = useRouter()
const goBack = useHistoryBack()
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const $toast = inject('$toast')
const moduleStore = useModuleStore()
const pageStore = usePageStore()

// State
const loading = ref(false)
const saving = ref(false)
const exportOpen = ref(false)
const deleting = ref(false)
const cloning = ref(false)
const module = ref(null)
const { capture, markSaved } = useDraftGuard({
  draft: module,
  busy: () => saving.value || deleting.value || cloning.value,
})

provide('moduleDraft', module)
const activeTab = ref('fields')

const creatingRecordPage = ref(false)
const creatingRecordListPage = ref(false)

// Configurator State
const configuratorVisible = ref(false)
const activeConfiguratorField = ref(null)
const activeConfiguratorFieldIndex = ref(-1)

// App State Defaults
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings')
const federationEnabled = computed(() => $Settings?.get('federation.enabled', false))
const discoveryEnabled = computed(() => $Settings?.get('discovery.enabled', false))
const federationModal = ref(false)
const discoveryModal = ref(false)
const schemaModal = ref(false)
const schemaBatch = ref(undefined)

// Permissions State
const permissionsMenu = ref(null)
const { open: openPermissions } = usePermissions()
const $ComposeAPI = inject('$ComposeAPI')
const translatorStore = useTranslatorStore()
const { showTranslatorButton, currentLanguage } = useResourceTranslations()

const togglePermissionsMenu = event => {
  permissionsMenu.value?.toggle(event)
}

const permissionsMenuItems = computed(() => {
  if (!module.value) return []
  return [
    {
      label: t('module.tooltip.permissions'),
      command: () => {
        openPermissions({
          resource: `corteza::compose:module/${module.value.namespaceID}/${module.value.moduleID}`,
          title: module.value.name || module.value.handle || module.value.moduleID,
          target: module.value.name || module.value.handle || module.value.moduleID,
        })
      },
    },
    {
      label: t('module.fieldPermissions'),
      command: () => {
        openPermissions({
          resource: `corteza::compose:module-field/${module.value.namespaceID}/${module.value.moduleID}/*`,
          title: module.value.name || module.value.handle || module.value.moduleID,
          target: module.value.name || module.value.handle || module.value.moduleID,
          allSpecific: true,
        })
      },
    },
    {
      label: t('module.recordPermissions'),
      command: () => {
        openPermissions({
          resource: `corteza::compose:record/${module.value.namespaceID}/${module.value.moduleID}/*`,
          title: module.value.name || module.value.handle || module.value.moduleID,
          target: module.value.name || module.value.handle || module.value.moduleID,
          allSpecific: true,
        })
      },
    },
  ]
})

function onDiscoverySave(mod) {
  module.value.config = mod.config
  discoveryModal.value = false
  // Flag to maybe save right after discovery save? It's fine to require top level form save.
}

// Field type options
const fieldKinds = [
  { label: t('general.fieldKinds.String.label'), value: 'String' },
  { label: t('general.fieldKinds.Number.label'), value: 'Number' },
  { label: t('general.fieldKinds.Bool.label'), value: 'Bool' },
  { label: t('general.fieldKinds.DateTime.label'), value: 'DateTime' },
  { label: t('general.fieldKinds.Select.label'), value: 'Select' },
  { label: t('general.fieldKinds.Email.label'), value: 'Email' },
  { label: t('general.fieldKinds.Url.label'), value: 'Url' },
  { label: t('general.fieldKinds.File.label'), value: 'File' },
  { label: t('general.fieldKinds.User.label'), value: 'User' },
  { label: t('general.fieldKinds.Record.label'), value: 'Record' },
  { label: t('general.fieldKinds.Geometry.label'), value: 'Geometry' },
]

// Field list column definitions (CFormList)
const fieldFormListColumns = computed(() => [
  {
    label: t('module.edit.fields.columns.name.label'),
    tooltip: t('module.edit.tooltip.name'),
    width: 'minmax(140px, 1fr)',
  },
  {
    label: t('module.edit.fields.columns.title.label'),
    tooltip: t('module.edit.tooltip.title'),
    width: 'minmax(140px, 1fr)',
  },
  {
    label: t('module.edit.fields.columns.type.label'),
    width: 'minmax(170px, 1.6fr)',
  },
  {
    label: t('module.edit.fields.columns.required.label'),
    width: '6rem',
    headerClass: 'text-center',
  },
  {
    label: t('module.edit.fields.columns.multi.label'),
    width: '6rem',
    headerClass: 'text-center',
  },
  // Field permissions — the row's only action button.
  { width: '3rem' },
])

const systemFieldsForDisplay = computed(() => {
  if (!module.value) return []
  const systemFieldEncoding = module.value.config?.dal?.systemFieldEncoding || {}
  return (module.value.systemFields() || []).map(sf => ({
    name: sf.name,
    label: sf.label || sf.name,
    kind: sf.kind,
    isRequired: !!sf.isRequired,
    isMulti: !!sf.isMulti,
    ...(systemFieldEncoding[sf.name] || {}),
  }))
})

// Computed
const isEdit = computed(() => !!route.params.moduleID)

const hasIssues = computed(() => {
  return (module.value?.issues || []).length > 0
})

// The saved module's own icon before the title in the topbar, as its drawer
// row draws it; a module without one shows none.
const topbarTile = computed(() => {
  const saved = isEdit.value ? moduleStore.getByID(route.params.moduleID) : null
  return itemTopbarTile({
    icon: saved?.meta?.icon,
    color: saved?.meta?.color,
  })
})

// The module's tile in its header: its own icon and colour, else the kind's.
const headerTile = computed(() =>
  cardTile({
    icon: module.value?.meta?.icon,
    color: module.value?.meta?.color,
    kind: 'compose:module',
  }),
)

const pageTitle = computed(() => {
  return isEdit.value ? t('module.edit.edit') : t('module.edit.create')
})

const initialValues = computed(() => {
  return {
    name: module.value?.name || '',
    handle: module.value?.handle || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('module.general.placeholder.invalid-handle-characters') }]
  }

  return { errors }
})

// Capabilities read from the kind currently selected in the row, not from the
// row's class instance — picking a new kind in the Select does not re-make it.
function capsOf(field) {
  return compose.ModuleFieldMaker({ kind: field.kind }).cap
}

// The same two guards the field configurator applies, so a row cannot set what
// the dialog forbids. Returns the reason, or '' when the box is usable.
function requiredDisabledReason(field) {
  if (!capsOf(field).required) return t('field.disabled.requiredUnsupported')
  return ''
}

// On an expression field, required still holds — it asks the formula to produce
// a value rather than the person filling the form to type one.
function requiredTooltip(field) {
  const disabled = requiredDisabledReason(field)
  if (disabled) return disabled
  return field.expressions?.value ? t('field.valueExpr.requiredMeaning') : ''
}

function multiDisabledReason(field) {
  return capsOf(field).multi ? '' : t('field.disabled.multiUnsupported')
}

// A field takes its name from its label while the name is empty or was filled
// that way; a name typed by hand, or a saved one, stays.
const autoNames = new WeakMap()

function nameFromLabel(field, label) {
  if (field.name && field.name !== autoNames.get(field)) return
  const others = module.value.fields.filter(f => f !== field).map(f => f.name)
  field.name = String(label || '').trim()
    ? uniqueHandle(handleFrom(label, 'field'), others, isReservedFieldName)
    : ''
  autoNames.set(field, field.name)
}

// Removing a saved field asks first; a field added in this draft goes at once.
function fieldRemoveConfirm(field) {
  return isSavedField(field) ? t('module.edit.fields.deleteConfirm') : ''
}

const isSavedField = field => !!field.fieldID && field.fieldID !== '0'

// A saved field's name and kind are fixed once the module has records; the
// server refuses the change too.
function fieldLockedReason(field) {
  if (!module.value?.hasRecords || !field.fieldID || field.fieldID === '0') return ''
  return t('field.disabled.lockedByRecords')
}

// Valid field name: starts with a letter, then letters/numbers/underscores.
// Field names are identifiers (the server runs handle.IsValid over them);
// module names are labels and are not checked against this.
function isValidFieldName(name) {
  return /^[A-Za-z][A-Za-z0-9_]*$/.test(name)
}

// Valid handle: starts with letter, letters/numbers/underscores/dashes/dots, ends with letter/number
function isValidHandle(handle) {
  return /^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(handle)
}

const duplicateFieldNames = computed(() => {
  const seen = new Set()
  const dups = new Set()
  for (const f of module.value?.fields || []) {
    if (!f.name) continue
    if (seen.has(f.name)) dups.add(f.name)
    seen.add(f.name)
  }
  return dups
})

function isFieldNameDuplicate(name) {
  return !!name && duplicateFieldNames.value.has(name)
}

function fieldNameError(field) {
  if (!field || field.isSystem) return ''
  if (!field.name) return t('general.label.required')
  if (!isValidFieldName(field.name)) return t('module.edit.tooltip.name')
  if (isFieldNameDuplicate(field.name)) return t('module.edit.fields.duplicateName')
  return ''
}

const fieldsValid = computed(() => {
  const fields = module.value?.fields || []
  return fields.every(f => {
    if (!f.name || !isValidFieldName(f.name)) return false
    if (isFieldNameDuplicate(f.name)) return false
    if (!f.label || !f.label.trim()) return false
    return true
  })
})

const canSave = computed(() => {
  if (isEdit.value && !module.value?.canUpdateModule) return false
  return true
})

const validationTriggered = ref(false)

// Related Pages - find existing pages for this module
const recordPage = computed(() => {
  if (!module.value?.moduleID) return null
  return pageStore.set.find(p => p.moduleID === module.value.moduleID)
})

const recordListPage = computed(() => {
  if (!module.value?.moduleID) return null
  return pageStore.set.find(p => {
    return p.blocks?.some(
      b => b.kind === 'RecordList' && b.options?.moduleID === module.value.moduleID,
    )
  })
})

// Methods
async function loadModule() {
  const moduleID = route.params.moduleID
  if (!moduleID) {
    // Create new
    module.value = new compose.Module({
      namespaceID: props.namespace?.namespaceID,
      fields: [],
      meta: {},
    })
    capture()
    return
  }

  loading.value = true
  try {
    // Fetched, never taken from the namespace's cached set: the editor is where
    // the module is authored, and one loaded from a set that went stale saves
    // over whatever changed since.
    const m = await moduleStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      moduleID,
      force: true,
    })
    module.value = new compose.Module({ ...m })
    capture()

    // Auto-trigger schema alterations check if module has issues (matching @Human behavior)
    if ((module.value.issues || []).length > 0) {
      checkSchemaAlterations()
    }
  } catch (e) {
    console.error('Failed to load module:', e)
    $toast.toastDanger(t('notification.module.loadFailed'))
    router.push({ name: 'admin.modules' })
  } finally {
    loading.value = false
  }
}

function addField() {
  if (!module.value.fields) {
    module.value.fields = []
  }
  module.value.fields.push(new compose.ModuleFieldString())
}

function removeField(index) {
  module.value.fields.splice(index, 1)
}

function onIssuesTabClick() {
  checkSchemaAlterations()
}

// One dialog per field, carrying every key that field has: label, descriptions,
// hints, validator messages, and — by kind — its select options or bool labels.
function openFieldTranslation(field) {
  const nsID = props.namespace.namespaceID
  const modID = module.value.moduleID
  const fieldRes = `compose:module-field/${nsID}/${modID}/${field.fieldID}`
  translatorStore.open({
    resource: fieldRes,
    titles: {
      [fieldRes]: t('translator.resources.module.field.title', { name: field.label || field.name }),
    },
    keyPrettifier: key => moduleFieldKeyLabel(key, t),
    fetcher: () =>
      $ComposeAPI
        .moduleListTranslations({ namespaceID: nsID, moduleID: modID })
        .then(set => set.filter(tr => tr.resource === fieldRes)),
    updater: async changes => {
      await $ComposeAPI.moduleUpdateTranslations({
        namespaceID: nsID,
        moduleID: modID,
        translations: changes,
      })
      const fresh = await $ComposeAPI.moduleListTranslations({ namespaceID: nsID, moduleID: modID })
      applyFieldTranslations(field, fresh, currentLanguage.value, fieldRes)
      if (field.kind === 'Select') {
        applySelectTranslations(field, fresh, currentLanguage.value, fieldRes)
      }
      if (field.kind === 'Bool') {
        applyBoolTranslations(field, fresh, currentLanguage.value, fieldRes)
      }
    },
  })
}

function canGrantField(field) {
  return !!(
    field &&
    !field.isSystem &&
    isEdit.value &&
    field.fieldID &&
    field.fieldID !== '0' &&
    module.value?.canGrant
  )
}

function openFieldPermissions(field) {
  openPermissions({
    resource: `corteza::compose:module-field/${module.value.namespaceID}/${module.value.moduleID}/${field.fieldID}`,
    title: field.label || field.name || field.fieldID,
  })
}

function openFieldConfigurator(field, index) {
  activeConfiguratorField.value = field
  activeConfiguratorFieldIndex.value = index
  configuratorVisible.value = true
}

function onFieldSave(updatedField) {
  if (activeConfiguratorFieldIndex.value > -1) {
    module.value.fields.splice(activeConfiguratorFieldIndex.value, 1, updatedField)
  }
}

async function handleSubmit({ valid }) {
  if (!valid || !fieldsValid.value) {
    validationTriggered.value = true
    activeTab.value = 'fields'
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error, .p-inputtext.p-invalid')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }
  if (!canSave.value) return
  validationTriggered.value = false

  saving.value = true
  try {
    const payload = {
      namespaceID: props.namespace.namespaceID,
      name: module.value.name,
      handle: module.value.handle,
      fields: module.value.fields,
      config: module.value.config,
      meta: module.value.meta,
      labels: module.value.labels,
    }

    if (isEdit.value) {
      payload.moduleID = module.value.moduleID
      const decision = await consequences.ask({
        ...payload,
        title: t('general.editor.consequences.title.save', { name: module.value.name }),
        keepable: true,
        action: 'save',
      })
      if (!decision.go) return
      await settle(decision)
      payload.fields = module.value.fields
      payload.confirmConsequences = decision.confirmed
      payload.fixUses = !!decision.fix
      pendingPayload = payload
      const updated = await conflict.run()
      if (!updated) return
      module.value = new compose.Module({ ...updated })
      capture()
      $toast.toastSuccess(t('notification.module.saved'))
    } else {
      const created = await moduleStore.create(payload)
      $toast.toastSuccess(t('notification.module.created'))
      markSaved()
      router.push({
        name: 'admin.modules.edit',
        params: { moduleID: created.moduleID },
      })
    }
  } catch (e) {
    console.error('Failed to save module:', e)
    $toast.toastErrorHandler(t('notification.module.saveFailed'))(e)
  } finally {
    saving.value = false
  }
}

// Who else has this module open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && module.value?.moduleID
      ? [`corteza::compose:module/${module.value.namespaceID}/${module.value.moduleID}`]
      : [],
  { reload: loadModule },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the module was loaded with; another person's save
// in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => module.value?.updatedAt ?? module.value?.createdAt,
  save: updatedAt => moduleStore.update({ ...pendingPayload, updatedAt }),
  reload: loadModule,
  inspect: async () => {
    const m = await moduleStore.findByID({
      namespaceID: props.namespace?.namespaceID,
      moduleID: module.value.moduleID,
      force: true,
    })
    return { updatedAt: m?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    const updated = await conflict.overwrite()
    module.value = new compose.Module({ ...updated })
    capture()
    $toast.toastSuccess(t('notification.module.saved'))
  } catch (e) {
    console.error('Failed to save module:', e)
    $toast.toastErrorHandler(t('notification.module.saveFailed'))(e)
  }
}

async function handleClone() {
  cloning.value = true
  try {
    const payload = {
      namespaceID: props.namespace.namespaceID,
      name: `${module.value.name} (${t('general.label.clone').toLowerCase()})`,
      handle: '',
      fields: module.value.fields,
      config: module.value.config,
      meta: module.value.meta,
    }

    const created = await moduleStore.create(payload)
    $toast.toastSuccess(t('notification.module.created'))
    router.push({
      name: 'admin.modules.edit',
      params: { moduleID: created.moduleID },
    })
  } catch (e) {
    console.error('Failed to clone module:', e)
    $toast.toastErrorHandler(t('notification.module.createFailed'))(e)
  } finally {
    cloning.value = false
  }
}

// What saving or deleting the module costs, asked before either.
const consequences = useModuleConsequences()

// Where each configuration the dialog names is edited.
const useLink = use =>
  consequenceUseLink(router, {
    projectID: props.namespace?.projectID,
    namespace: props.namespace?.slug || props.namespace?.namespaceID,
  })(use)

// Carries out the consequences dialog's choice on the draft: fields and
// options kept go back where the stored module has them, and each field
// records where its removed options' values go.
async function settle({ kept, keptOptions, moves }) {
  if (kept.length || Object.keys(keptOptions).length) {
    const stored = await moduleStore.findByID({
      namespaceID: module.value.namespaceID,
      moduleID: module.value.moduleID,
      force: true,
    })
    stored.fields.forEach((f, at) => {
      if (kept.includes(f.fieldID)) {
        module.value.fields.splice(Math.min(at, module.value.fields.length), 0, f)
      }
      const options = keptOptions[f.fieldID]
      const draft = module.value.fields.find(d => d.fieldID === f.fieldID)
      if (!options || !draft) return
      const value = o => (typeof o === 'string' ? o : o.value)
      const list = [...(draft.options.options || [])]
      f.options.options.forEach((o, i) => {
        if (options.includes(value(o))) list.splice(Math.min(i, list.length), 0, o)
      })
      draft.options = { ...draft.options, options: list }
    })
  }

  for (const [fieldID, moved] of Object.entries(moves)) {
    const draft = module.value.fields.find(d => d.fieldID === fieldID)
    if (!draft) continue
    draft.options = {
      ...draft.options,
      optionMoves: { ...(draft.options.optionMoves || {}), ...moved },
    }
  }
}

// Deleting asks what it costs: a module nothing uses and without records
// takes the plain confirm, any other the consequences dialog.
async function onDelete() {
  deleting.value = true
  let decision
  try {
    decision = await consequences.ask({
      namespaceID: module.value.namespaceID,
      moduleID: module.value.moduleID,
      deleting: true,
      title: t('general.editor.consequences.title.module', { name: module.value.name }),
    })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.module.deleteFailed'))(e)
    return
  } finally {
    deleting.value = false
  }

  if (decision.confirmed) return handleDelete(true)
  if (!decision.go) return
  confirmDelete({
    message: t('module.edit.deleteConfirm'),
    header: module.value.name,
    onConfirm: () => handleDelete(false),
  })
}

async function handleDelete(confirmConsequences) {
  deleting.value = true
  try {
    // namespaceID is required: the API client refuses the call before it
    // reaches the network without it, which is how deleting from this view
    // failed with "field namespaceID is empty" while the module list — which
    // passes both — worked fine.
    await moduleStore.delete({
      namespaceID: module.value.namespaceID,
      moduleID: module.value.moduleID,
      confirmConsequences,
    })
    capture()
    $toast.toastSuccess(t('notification.module.deleted'))
    router.push({ name: 'admin.modules' })
  } catch (e) {
    console.error('Failed to delete module:', e)
    $toast.toastErrorHandler(t('notification.module.deleteFailed'))(e)
  } finally {
    deleting.value = false
  }
}

async function checkSchemaAlterations() {
  try {
    const { namespaceID, moduleID } = module.value
    const { set } = await $SystemAPI.dalSchemaAlterationList({
      resource: [`corteza::compose:module/${namespaceID}/${moduleID}`],
    })
    schemaBatch.value = (set || []).filter(s => !!s.batchID).map(s => s.batchID)
    schemaModal.value = false
    setTimeout(() => {
      schemaModal.value = true
    }, 10)
  } catch (e) {
    if ($toast && $toast.toastErrorHandler)
      $toast.toastErrorHandler(t('module.edit.schemaAlterations.notification.load.error'))(e)
  }
}

async function handleRecordPageCreation() {
  creatingRecordPage.value = true
  try {
    const { name, moduleID } = module.value
    const { namespaceID } = props.namespace

    // Create a simple record page with a Record block
    const blocks = [new compose.PageBlockRecord({ xywh: [0, 0, 48, 36] })]
    const selfID = recordListPage.value?.pageID || '0'

    const page = new compose.Page({
      namespaceID,
      moduleID,
      selfID,
      title: t('module.forModule.recordPage', { name }),
      blocks,
    })

    await pageStore.create(page)
    $toast.toastSuccess(t('notification.page.created'))
  } catch (e) {
    console.error('Failed to create record page:', e)
    $toast.toastErrorHandler(t('notification.page.createFailed'))(e)
  } finally {
    creatingRecordPage.value = false
  }
}

async function handleRecordListPageCreation() {
  creatingRecordListPage.value = true
  try {
    const { name, moduleID } = module.value
    const { namespaceID } = props.namespace

    // Create a page with a RecordList block for this module
    const blocks = [
      new compose.PageBlockRecordList({
        xywh: [0, 0, 48, 36],
        options: {
          moduleID,
          fields: [],
        },
      }),
    ]

    const page = new compose.Page({
      title: name,
      namespaceID,
      blocks,
      visible: true,
    })

    const createdPage = await pageStore.create(page)

    // Update the record page to set this as its parent
    if (recordPage.value) {
      await pageStore.update({
        ...recordPage.value,
        selfID: createdPage.pageID,
      })
    }

    $toast.toastSuccess(t('notification.page.created'))
  } catch (e) {
    console.error('Failed to create record list page:', e)
    $toast.toastErrorHandler(t('notification.page.createFailed'))(e)
  } finally {
    creatingRecordListPage.value = false
  }
}

onMounted(() => {
  loadModule()
})

watch(
  () => route.params.moduleID,
  () => {
    loadModule()
  },
)
</script>
