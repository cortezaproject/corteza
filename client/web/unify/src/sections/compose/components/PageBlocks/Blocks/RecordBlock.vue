<template>
  <PageBlock :block="block" :record="activeRecord">
    <!-- Withheld whenever the answers are unknown; the spinner is drawn only
         once the wait is long enough to be worth explaining. -->
    <div v-if="busy" class="h-full">
      <CLoadingState v-if="showCover" size="sm" fill />
    </div>

    <CEmptyState v-else-if="!fieldModule" bare>
      {{ $t('block.record.noModule') }}
    </CEmptyState>

    <template v-else>
      <!-- Inline edit save/cancel bar -->
      <div
        v-if="hasActiveInlineEdits"
        class="flex items-center gap-1 px-2 py-1 border-b border-surface shrink-0 justify-end"
      >
        <Button
          v-tooltip.bottom="$t('block.recordList.tooltip.saveChanges')"
          icon="pi pi-check"
          text
          size="small"
          severity="primary"
          :loading="localSaving"
          :disabled="localSaving"
          @click="saveInlineEdits"
        />
        <Button
          v-tooltip.bottom="$t('block.recordList.tooltip.discardChanges')"
          icon="pi pi-times"
          text
          size="small"
          severity="secondary"
          :disabled="localSaving"
          @click="cancelInlineEdits"
        />
      </div>

      <CEmptyState v-if="!displayedFields.length" bare class="h-full justify-center">
        {{ $t('block.record.noFields') }}
      </CEmptyState>

      <div v-else ref="fieldContainer" class="overflow-y-auto flex-1" :class="layoutClass">
        <div
          v-for="field in displayedFields"
          :key="field.fieldID || field.name"
          class="field-item"
          :class="fieldContainerClass"
        >
          <!-- Horizontal layout: the label in the first third, the value in the rest -->
          <template
            v-if="
              options.horizontalFieldLayoutEnabled && options.recordFieldLayoutOption !== 'noWrap'
            "
          >
            <div class="grid grid-cols-[33.333%_minmax(0,1fr)] gap-x-4 items-start">
              <div class="flex flex-col min-w-0">
                <div class="flex items-center gap-1.5" :class="labelLineClass(field)">
                  <label class="min-w-0 text-description font-medium uppercase tracking-wide">
                    {{ fieldLabel(field) }}
                  </label>
                  <span
                    v-if="field.isRequired && isAnyEditing(field)"
                    class="leading-5 text-red-500"
                  >
                    *
                  </span>
                  <!-- Inline edit button -->
                  <button
                    v-if="showInlineEditButton(field)"
                    class="text-muted-color hover:text-primary transition-colors p-0.5"
                    :title="$t('block.record.inlineEdit.button.title')"
                    @click="startFieldEdit(field)"
                  >
                    <i class="pi pi-pencil text-xs" />
                  </button>
                  <!-- Copy field value button -->
                  <button
                    v-if="showCopyFieldButton(field)"
                    class="text-muted-color hover:text-primary transition-colors p-0.5"
                    :title="$t('block.record.inlineCopy.button.title')"
                    @click="copyFieldValue(field)"
                  >
                    <i class="pi pi-copy text-xs" />
                  </button>
                </div>
                <!-- Field hint -->
                <small
                  v-if="fieldHint(field)"
                  class="text-muted-color"
                  v-tooltip.top="fieldHint(field)"
                >
                  <i class="pi pi-info-circle text-xs" />
                </small>
                <!-- Field description -->
                <small v-if="fieldDescription(field)" class="text-muted-color mt-0.5">
                  {{ fieldDescription(field) }}
                </small>
              </div>
              <div class="field-value text-color min-h-8 min-w-0">
                <template v-if="isFieldEditable(field)">
                  <FormField :name="field.name" v-slot="{ invalid, error }">
                    <CFieldEditor
                      :field="field"
                      :namespace="namespace"
                      :model-value="getFieldValue(field)"
                      rich-text-min-height="min(8rem, 25vh)"
                      :can-add-record="canAddRelatedRecord(field)"
                      @update:model-value="setFieldValue(field, $event)"
                      @add-record="addRelatedRecord(field)"
                    />
                    <CFieldMessage v-if="invalid">
                      {{ error?.message }}
                    </CFieldMessage>
                    <CFieldMessage v-else-if="inlineErrors[field.name]">
                      {{ inlineErrors[field.name] }}
                    </CFieldMessage>
                  </FormField>
                </template>

                <CFieldViewer
                  v-else-if="field.canReadRecordValue !== false"
                  :field="field"
                  :record="activeRecord"
                  :namespace="namespace"
                  :extra-options="recordLinkOptions"
                />

                <CValueUnset v-else class="text-sm">
                  {{ $t('block.field.noPermission') }}
                </CValueUnset>
              </div>
            </div>
          </template>

          <!-- Default vertical layout -->
          <template v-else>
            <div class="flex items-center gap-1.5 mb-1">
              <label
                v-if="field.kind !== 'Bool' || field.options?.switch || !isEditing"
                class="text-sm font-medium text-muted-color uppercase tracking-wide block"
              >
                {{ fieldLabel(field) }}
              </label>
              <span v-if="field.isRequired && isAnyEditing(field)" class="text-red-500">*</span>
              <!-- Inline edit button -->
              <button
                v-if="showInlineEditButton(field)"
                class="text-muted-color hover:text-primary transition-colors p-0.5"
                :title="$t('block.record.inlineEdit.button.title')"
                @click="startFieldEdit(field)"
              >
                <i class="pi pi-pencil text-xs" />
              </button>
              <!-- Copy field value button -->
              <button
                v-if="showCopyFieldButton(field)"
                class="text-muted-color hover:text-primary transition-colors p-0.5"
                :title="$t('block.record.inlineCopy.button.title')"
                @click="copyFieldValue(field)"
              >
                <i class="pi pi-copy text-xs" />
              </button>
              <!-- Field hint -->
              <span
                v-if="fieldHint(field)"
                v-tooltip.top="fieldHint(field)"
                class="text-muted-color cursor-help"
              >
                <i class="pi pi-info-circle text-xs" />
              </span>
            </div>
            <!-- Field description -->
            <small v-if="fieldDescription(field)" class="text-muted-color block mb-1">
              {{ fieldDescription(field) }}
            </small>

            <div class="field-value text-color min-h-8">
              <!-- Editor -->
              <template v-if="isFieldEditable(field)">
                <FormField :name="field.name" v-slot="{ invalid, error }">
                  <CFieldEditor
                    :field="field"
                    :namespace="namespace"
                    :model-value="getFieldValue(field)"
                    rich-text-min-height="min(8rem, 25vh)"
                    :can-add-record="canAddRelatedRecord(field)"
                    @update:model-value="setFieldValue(field, $event)"
                    @add-record="addRelatedRecord(field)"
                  />
                  <CFieldMessage v-if="invalid">
                    {{ error?.message }}
                  </CFieldMessage>
                  <CFieldMessage v-else-if="inlineErrors[field.name]">
                    {{ inlineErrors[field.name] }}
                  </CFieldMessage>
                </FormField>
              </template>

              <!-- Viewer -->
              <CFieldViewer
                v-else-if="field.canReadRecordValue !== false"
                :field="field"
                :record="activeRecord"
                :namespace="namespace"
                :extra-options="recordLinkOptions"
              />

              <CValueUnset v-else class="text-sm">
                {{ $t('block.field.noPermission') }}
              </CValueUnset>
            </div>
          </template>
        </div>
      </div>
    </template>
  </PageBlock>

  <!-- A record of its own, off a record page: the block declares it, so the
       topbar shows who else has it open. On a record page the page does. -->
  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="$t('general.editor.conflict.subject.record')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />
</template>

<script setup>
import { computed, inject, onBeforeUnmount, provide, reactive, ref, watch } from 'vue'
import {
  fieldLabeller,
  partitionSaveErrors,
  saveWarnings,
} from '@/sections/compose/lib/record-errors'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, usePresence, useSaveConflict, useUserResolver } from '@planetcrust/human-vue'
import { compose } from '@planetcrust/human-js'
const {
  CEmptyState,
  CFieldMessage,
  CFieldViewer,
  CFieldEditor,
  CLoadingState,
  CSaveConflictDialog,
  CValueUnset,
} = components
import { useDeferredBusy } from '@planetcrust/human-vue'
import { useModuleStore } from '@planetcrust/human-vue'
import { useRecordStore } from '@planetcrust/human-vue'
import { usePageStore } from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'

const props = defineProps({
  block: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  page: {
    type: Object,
    default: () => ({}),
  },
})

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const moduleStore = useModuleStore()
const recordStore = useRecordStore()
const pageStore = usePageStore()
const $recordRoutes = inject('$recordRoutes', null)
const { formatUser, findCached } = useUserResolver()
const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI', null)
const $Auth = inject('$Auth', {})
const $toast = inject('$toast', null)

// Inject edit context from RecordView (may be null on non-record pages)
const ctx = inject('recordViewContext', null)

const loading = ref(false)
const localRecord = ref(null)
const referenceRecord = ref(null)
const referenceModule = ref(null)
const fieldContainer = ref(null)

// Per-field inline edit state (only used when NOT on an edit page)
const activeEditFieldNames = ref([])
const localDirtyValues = reactive({})
const localSaving = ref(false)
// Server complaints about the fields being inline-edited, kept beside them.
// The page's form resolver does not reach this path — it saves one record on
// its own, outside any submit — so the messages are held here.
const inlineErrors = reactive({})
const hasActiveInlineEdits = computed(() => activeEditFieldNames.value.length > 0)

// Field condition tracking
const hiddenConditions = ref([]) // array of fieldIDs/names that should be hidden
// False until an evaluation has answered for the conditioned fields
const conditionsResolved = ref(false)

/**
 * Set while a record that replaced another waits for its own field conditions.
 *
 * The first record a block ever shows withholds only its conditioned fields —
 * there is nothing else on screen to protect. A replacement is different: the
 * fields already carry the previous record's answers, so the block covers
 * itself until it knows the new ones, and the whole form changes at once.
 */
const conditionsPending = ref(false)

// Nothing this block renders is trustworthy while either is true
const busy = computed(() => loading.value || conditionsPending.value)

/**
 * Whether to draw a spinner for that wait.
 *
 * A record view settles this block's conditions before it applies a record, so
 * the waits left here are the block's own — a reference record it has to fetch,
 * or a record that reached it by some other route than a staged transition.
 * Deferred all the same: most of them are over inside a couple of frames.
 */
const showCover = useDeferredBusy(busy)

// ResizeObserver state
const resizeObserver = ref(null)
const columnWrapClass = ref('')

const options = computed(() => props.block.options || {})

// How a related record opens when its value is clicked.
const recordLinkOptions = computed(() => ({
  recordSelectorDisplayOption: options.value.recordSelectorDisplayOption || 'sameTab',
  openRecordInEditMode: !!options.value.openRecordInEditMode,
}))

// The record page of a Record field's module; custom routes need none.
function relatedRecordPageID(field) {
  if ($recordRoutes) return 'admin'
  const moduleID = field.options?.moduleID
  if (!moduleID) return null
  return (pageStore.set || []).find(p => p.moduleID === moduleID)?.pageID || null
}

// A Record field offers to create a related record when the block asks for it
// and the user may create one where it would open.
function canAddRelatedRecord(field) {
  if (!options.value.recordSelectorShowAddRecordButton || field.kind !== 'Record') return false
  if (isBuilder.value) return false
  const moduleID = field.options?.moduleID
  return !!relatedRecordPageID(field) && !!moduleStore.getByID(moduleID)?.canCreateRecord
}

function addRelatedRecord(field) {
  const recordPageID = relatedRecordPageID(field)
  if (!recordPageID) return

  const displayMode = options.value.recordSelectorAddRecordDisplayOption || 'sameTab'

  if (displayMode === 'modal' && !$recordRoutes) {
    router.push({ query: { ...route.query, recordPageID, recordID: '0' } })
    return
  }

  const recordRoute = $recordRoutes
    ? $recordRoutes.create(field.options.moduleID)
    : { name: 'page.record', params: { pageID: recordPageID, recordID: '0' } }

  if (displayMode === 'newTab') {
    window.open(router.resolve(recordRoute).href)
  } else {
    router.push(recordRoute)
  }
}

// Builder mode detection
const isBuilder = computed(() => route.name === 'admin.pages.builder')

// The builder's preview card shows the block as viewed or as edited; on the
// canvas, where nothing provides it, the block always edits.
const builderPreviewMode = inject('blockPreviewMode', null)
const isBuilderEditing = computed(() => builderPreviewMode?.value !== 'view')

// Dummy record for builder preview
const builderRecord = ref(null)

// True when the page itself is in edit/create mode (record edit page)
const isOnEditPage = computed(() => !!ctx && ctx.mode.value !== 'view')

// Whether we're in page-level edit or create mode
const isEditing = computed(() => {
  if (isBuilder.value) return isBuilderEditing.value
  return isOnEditPage.value
})

// The page's module
const pageModule = computed(() => {
  const moduleID = props.page?.moduleID
  if (!moduleID) return null
  return moduleStore.getByID(moduleID) || null
})

// Resolve the module: use referenceModule if reference field is set, otherwise page's module
const fieldModule = computed(() => {
  if (options.value.referenceField && referenceModule.value) {
    return referenceModule.value
  }
  return pageModule.value
})

// An empty record of the block's module, shown by a reference block with no
// referenced record: the viewers read system fields straight off the record.
const blankRecord = computed(() => {
  const mod = fieldModule.value
  return mod?.fields?.length ? new compose.Record(mod, {}) : null
})

// A reference block showing the blank record; nothing is edited, copied or saved from it.
const showsBlankReference = computed(() => !!options.value.referenceField && !referenceRecord.value)

// The active record: use reference record (if reference field), context record (if ctx available), builder record, or local record
const activeRecord = computed(() => {
  // When a reference field is configured, only show the referenced record — never fall back
  // to the page's own record (which would show unrelated data when the selector is empty).
  if (options.value.referenceField) {
    return referenceRecord.value || blankRecord.value
  }
  if (isBuilder.value) {
    return builderRecord.value
  }
  // When a record view context is present (record page or modal), always use its record.
  // This covers both edit and view modes, including modal where route.params.recordID is absent.
  if (ctx) {
    return ctx.record.value
  }
  return localRecord.value
})

// The record field conditions are evaluated against: the page's record, the one
// the condition editor's scope describes, even on a reference block.
const conditionRecord = computed(() => {
  if (!options.value.referenceField) return activeRecord.value
  return ctx ? ctx.record.value : localRecord.value
})

// Provide the resolved record so nested field editors (e.g. a Record field's
// prefilter) can interpolate ${record...}/${recordID}/${ownerID} expressions
provide('$recordContext', activeRecord)

// Determine which fields to display (before condition filtering)
const visibleFields = computed(() => {
  if (!fieldModule.value) return []

  const configuredFields = options.value.fields || []

  if (configuredFields.length === 0) {
    // No fields configured — show all module fields (non-system)
    return fieldModule.value.fields || []
  }

  // Show only configured fields in order
  if (fieldModule.value.filterFields) {
    return fieldModule.value.filterFields(configuredFields)
  }
  // Fallback: filter module fields to only those listed in block options
  const names = configuredFields.map(f => f.name ?? f)
  return (fieldModule.value.fields || []).filter(f => names.includes(f.name))
})

// Apply field conditions filtering
const displayedFields = computed(() => {
  return visibleFields.value.filter(field => canDisplay(field))
})

/**
 * Tells the record view which fields it can put an error beside.
 *
 * A layout places a selection of blocks and each block a selection of fields,
 * with conditions narrowing that again — so the set is only knowable here.
 * Registered as a getter rather than a value: a save reads it at the moment it
 * fails, by which time a condition may have moved a field off screen.
 *
 * Only the ones with an editor count. A field shown through its viewer has no
 * FormField wrapping it and so no slot a message could render in — a value
 * expression's field is exactly that, and exactly the one the server complains
 * about most.
 */
const stopDisplayedFields = ctx?.registerDisplayedFields?.(() =>
  displayedFields.value.filter(f => isFieldEditable(f)).map(f => f.name),
)
onBeforeUnmount(() => stopDisplayedFields?.())

// Layout class based on block options
const layoutClass = computed(() => {
  const layout = options.value.recordFieldLayoutOption || 'default'
  const classes = {
    default: 'p-4 flex flex-col gap-5',
    noWrap: 'p-4 flex gap-6',
    // Every wrap column pads its own sides; the container adds the rest of p-4.
    wrap: 'px-1 py-4 flex flex-wrap content-start gap-y-5',
  }
  return classes[layout] || classes.default
})

const fieldContainerClass = computed(() => {
  const layout = options.value.recordFieldLayoutOption || 'default'
  if (layout === 'noWrap') return 'min-w-52'
  // One full-width column until the observer has measured the container.
  if (layout === 'wrap') return columnWrapClass.value || 'w-full px-3'
  return ''
})

/**
 * Puts a horizontal layout's label on the text line of what sits beside it.
 *
 * The label's line is shorter than a line of value text, so it is padded down
 * by half the difference. An editor's first line starts below the control's
 * own padding and border; a checkbox has neither, and is as tall as the label.
 */
function labelLineClass(field) {
  const centred = 'pt-[calc((1lh-1.25rem)/2)]'
  if (!isFieldEditable(field)) return centred
  if (field.kind === 'Bool') return ''
  return `${centred} mt-[calc(var(--p-form-field-padding-y)+1px)]`
}

// --- Field label ---
function fieldLabel(field) {
  if (field.isSystem) {
    return t(`field.system.${field.name}`, field.label || field.name)
  }
  return field.label || field.name
}

// --- Field hint ---
function fieldHint(field) {
  return field.options?.hint?.view || ''
}

// --- Field description ---
function fieldDescription(field) {
  return field.options?.description?.view || ''
}

// --- Field editability ---
function canFieldBeEdited(field) {
  if (!field) return false
  if (field.canReadRecordValue === false) return false
  if (field.canUpdateRecordValue === false) return false
  if (field.isSystem) {
    if (field.name !== 'ownedBy') return false
    const record = activeRecord.value
    const mod = fieldModule.value
    return record?.createdAt
      ? record.canManageOwnerOnRecord !== false
      : mod?.canCreateOwnedRecord !== false
  }
  return !field.expressions?.value
}

function isFieldEditable(field) {
  if (!field) return false

  // Reference record blocks are always read-only; only inline edit applies.
  if (options.value.referenceField) {
    return activeEditFieldNames.value.includes(field.name)
  }

  if (isBuilder.value) return isBuilderEditing.value

  if (isOnEditPage.value) {
    return canFieldBeEdited(field)
  }

  // Local per-field inline edit mode
  return activeEditFieldNames.value.includes(field.name)
}

// Whether required * or bool-label logic should treat field as "being edited"
function isAnyEditing(field) {
  return isEditing.value || activeEditFieldNames.value.includes(field.name)
}

// --- Inline edit ---
function showInlineEditButton(field) {
  if (!options.value.inlineRecordEditEnabled) return false
  if (isOnEditPage.value || isBuilder.value) return false
  if (showsBlankReference.value) return false
  if (activeEditFieldNames.value.includes(field.name)) return false
  if (activeRecord.value?.deletedAt) return false
  return canFieldBeEdited(field)
}

function startFieldEdit(field) {
  if (!activeEditFieldNames.value.includes(field.name)) {
    activeEditFieldNames.value = [...activeEditFieldNames.value, field.name]
  }
}

// --- Inline copy ---
function showCopyFieldButton(field) {
  if (!options.value.inlineRecordCopyEnabled) return false
  if (isBuilder.value) return false
  if (showsBlankReference.value) return false
  if (activeEditFieldNames.value.includes(field.name)) return false
  if (!activeRecord.value) return false
  if (field.canReadRecordValue === false) return false
  const val = rawFieldValue(activeRecord.value, field)
  if (val === undefined || val === null) return false
  if (Array.isArray(val) && val.length === 0) return false
  if (val === '') return false
  return true
}

function rawFieldValue(record, field) {
  return field.isSystem ? record[field.name] : record.values?.[field.name]
}

// A referenced record by the label its viewer shows, or its ID until it resolves.
function recordLabel(field, recordID) {
  const rec = recordStore.getByID(recordID)
  const mod = moduleStore.getByID(field.options?.moduleID)
  const labelField =
    mod?.fields?.find(f => f.name === field.options?.labelField) || mod?.fields?.[0]
  const label = labelField && rec?.values?.[labelField.name]
  if (Array.isArray(label)) return label.length ? label.join(', ') : String(recordID)
  return label ? String(label) : String(recordID)
}

// One value as the viewer displays it: users and records by name, not ID.
function clipboardText(field, value) {
  if (field.kind === 'User') return formatUser(findCached(value) || { userID: value })
  if (field.kind === 'Record') return recordLabel(field, value)
  if (value instanceof Date) return value.toISOString()
  return String(value)
}

function formatFieldValueForClipboard(field) {
  const r = activeRecord.value
  if (!r) return ''
  const val = rawFieldValue(r, field)
  if (val === undefined || val === null) return ''
  const values = Array.isArray(val) ? val : [val]
  return values.map(v => (v == null || v === '' ? '' : clipboardText(field, v))).join('\n')
}

async function copyFieldValue(field) {
  const text = formatFieldValueForClipboard(field)
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    $toast?.toastSuccess(t('block.record.inlineCopy.success'))
  } catch (e) {
    console.error('Failed to copy field value:', e)
    $toast?.toastErrorHandler(
      t('block.record.inlineCopy.error'),
      t('block.record.inlineCopy.errorSummary'),
    )(e)
  }
}

// The record an inline save sends: a copy of the shown one with the edited
// values in it. The shown record takes them only from a save that succeeded.
let inlineDraft = null

async function saveInlineEdits() {
  const record = activeRecord.value
  if (!record || showsBlankReference.value) return

  localSaving.value = true
  try {
    inlineDraft = record.clone()
    Object.entries(localDirtyValues).forEach(([fieldName, value]) => {
      const field = visibleFields.value.find(f => f.name === fieldName)
      if (field) writeField(inlineDraft, field, value)
    })
    const saved = await conflict.run()
    if (!saved) return
    // The response carries what the server computed (value expressions,
    // formatters); handing it to the record view keeps conditions and layout
    // reading the saved record rather than the one we sent. A referenced record
    // belongs to another module and replaces only this block's copy.
    if (options.value.referenceField) referenceRecord.value = saved
    else if (ctx?.adoptSaved) ctx.adoptSaved(saved)
    else if (!ctx) localRecord.value = saved
    activeEditFieldNames.value = []
    Object.keys(localDirtyValues).forEach(k => delete localDirtyValues[k])
    Object.keys(inlineErrors).forEach(k => delete inlineErrors[k])

    // A duplicate-detection rule that is not strict lets the save through and
    // reports on it. The record is stored, so this warns rather than refuses.
    const warnings = saveWarnings(saved, { labelOf: fieldLabeller(fieldModule.value) })
    if (warnings.length) $toast?.toastWarning(warnings.join('\n'))
  } catch (e) {
    console.error('Failed to save inline edits:', e)
    // Only the fields being edited have an editor to sit under; the rest of the
    // block is read-only, so their complaints are named in the toast instead.
    const { fieldErrors, general } = partitionSaveErrors(e, {
      canShow: name => activeEditFieldNames.value.includes(name),
      labelOf: fieldLabeller(fieldModule.value),
    })

    Object.keys(inlineErrors).forEach(k => delete inlineErrors[k])
    Object.assign(inlineErrors, fieldErrors)

    if (general.length) {
      $toast?.toastDanger(general.join('\n'), t('block.record.inlineEdit.saveErrorSummary'))
    } else if (!Object.keys(fieldErrors).length) {
      $toast?.toastErrorHandler(
        t('block.record.inlineEdit.saveError'),
        t('block.record.inlineEdit.saveErrorSummary'),
      )(e)
    }
  } finally {
    inlineDraft = null
    localSaving.value = false
  }
}

// An inline save carries the stamp the record was loaded with; another
// person's save in between opens the conflict dialog instead of failing.
// Overwrite runs the same save without the stamp.
let overwriting = false
const conflict = useSaveConflict({
  stamp: () => activeRecord.value?.updatedAt ?? activeRecord.value?.createdAt,
  save: updatedAt =>
    recordStore.update(inlineDraft, { updatedAt: overwriting ? undefined : updatedAt }),
  reload: () => {
    if (options.value.referenceField) return loadReferenceRecord({ force: true })
    return ctx?.reload ? ctx.reload() : loadRecord()
  },
  inspect: async () => {
    const rec = activeRecord.value
    const r = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: rec.moduleID,
      recordID: rec.recordID,
      force: true,
    })
    return { updatedAt: r?.updatedAt }
  },
})

async function handleOverwrite() {
  overwriting = true
  conflict.keepEditing()
  try {
    await saveInlineEdits()
  } finally {
    overwriting = false
  }
}

// Off a record page the block has a record of its own to declare, and its
// loader for the live-change strip; on a record page the page declares the
// record and reloads it, and the block declares it only while editing it inline.
usePresence(
  () => {
    if (isBuilder.value || (ctx && !hasActiveInlineEdits.value)) return []
    const rec = activeRecord.value
    return rec?.recordID && rec.recordID !== '0'
      ? [`corteza::compose:record/${props.namespace.namespaceID}/${rec.moduleID}/${rec.recordID}`]
      : []
  },
  { reload: () => (ctx ? undefined : loadRecord()), editing: hasActiveInlineEdits },
)

function cancelInlineEdits() {
  Object.keys(localDirtyValues).forEach(k => delete localDirtyValues[k])
  Object.keys(inlineErrors).forEach(k => delete inlineErrors[k])
  activeEditFieldNames.value = []
}

// --- Field value helpers ---

// A system field is a property of the record, not one of its values — the same
// split the viewers make. Reading it out of `values` finds nothing, and writing
// it there stores it under a name the save never looks at.
function readField(record, field) {
  const val = field.isSystem ? record[field.name] : record.values[field.name]
  return val === undefined || val === null ? (field.isMulti ? [] : '') : val
}

function writeField(record, field, value) {
  if (field.isSystem) record[field.name] = value
  else record.setValue(field.name, value)
}

function getFieldValue(field) {
  if (isOnEditPage.value || isBuilder.value) {
    const r = ctx?.record?.value || builderRecord.value
    if (!r) return field.isMulti ? [] : ''
    return readField(r, field)
  }
  // Local inline edit: serve dirty value if present, else record value
  if (field.name in localDirtyValues) {
    return localDirtyValues[field.name]
  }
  const r = activeRecord.value
  if (!r) return field.isMulti ? [] : ''
  return readField(r, field)
}

function setFieldValue(field, value) {
  delete inlineErrors[field.name]
  if (isOnEditPage.value || isBuilder.value) {
    const r = ctx?.record?.value || builderRecord.value
    if (!r) return
    writeField(r, field, value)
  } else {
    localDirtyValues[field.name] = value
  }
}

// --- Field conditions ---

// Fields a condition speaks for, by the id canDisplay matches on
const conditionedFieldIDs = computed(() =>
  (options.value.fieldConditions || []).map(({ field }) => field).filter(Boolean),
)

/**
 * A conditioned field is hidden until the first evaluation answers for it:
 * showing it and taking it away once the result lands reads as a glitch, and
 * briefly puts a value on screen the condition means to withhold.
 */
function canDisplay({ fieldID, name }) {
  const id = fieldID && fieldID !== '0' ? fieldID : name
  if (!conditionsResolved.value) return !conditionedFieldIDs.value.includes(id)
  if (hiddenConditions.value.length === 0) return true
  return !hiddenConditions.value.includes(id)
}

let _fieldConditionTimer = null
let _fieldConditionSeq = 0

// The record currently rendered, and the one a staged transition has already
// answered for — a settled record must not be re-evaluated when it arrives.
let renderedRecordID = null
let settledRecordID = null

/**
 * Field conditions follow the record as it is edited — they re-evaluate on
 * every value change, debounced so that typing does not fire a request per
 * keystroke. The first pass runs at once instead: it is what decides whether a
 * conditioned field appears at all, so the debounce would only delay the form.
 */
function evaluateExpressions({ immediate = false } = {}) {
  clearTimeout(_fieldConditionTimer)
  if (immediate) {
    runFieldConditions()
    return
  }
  _fieldConditionTimer = setTimeout(runFieldConditions, 300)
}

/**
 * Which conditioned fields a record and mode hide. Answers, and writes nothing.
 *
 * `null` means nothing here can answer — no conditions, no evaluator, or the
 * builder, where a condition is being authored rather than obeyed. The caller
 * releases the fields rather than leaving them hidden on a paint that will
 * never resolve.
 */
async function hiddenFieldsFor({ record, mode }) {
  const fieldConditions = options.value.fieldConditions || []
  if (!fieldConditions.length) return null
  if (route.name === 'admin.pages.builder' && !builderPreviewMode) return null
  if (!$SystemAPI) return null

  const expressions = {}
  fieldConditions.forEach(({ field, condition }) => {
    if (field && condition) expressions[field] = condition
  })
  if (Object.keys(expressions).length === 0) return null

  const isNew = mode === 'create'
  const isEditMode = mode !== 'view' && !isNew
  const variables = {
    user: $Auth?.user || {},
    record: record?.serialize ? record.serialize() : {},
    screen: {
      width: window.innerWidth,
      height: window.innerHeight,
      userAgent: navigator.userAgent,
      breakpoint: (() => {
        const w = window.innerWidth
        if (w >= 1200) return 'lg'
        if (w >= 996) return 'md'
        if (w >= 768) return 'sm'
        if (w >= 480) return 'xs'
        return 'xxs'
      })(),
    },
    isView: !isEditMode && !isNew,
    isCreate: isNew,
    isEdit: isEditMode,
  }

  const res = await $SystemAPI.expressionEvaluate({ variables, expressions })
  return Object.keys(res).filter(v => !res[v])
}

function applyHiddenFields(hidden) {
  const previousConditions = [...hiddenConditions.value]
  hiddenConditions.value = hidden || []
  resolveConditions()
  // Clear values for newly hidden fields
  clearValuesForHiddenFields(previousConditions)
}

function currentMode() {
  if (isBuilder.value && builderPreviewMode) return builderPreviewMode.value
  if (!ctx) return 'view'
  if (ctx.isNew?.value) return 'create'
  return ctx.mode.value
}

async function runFieldConditions() {
  const seq = ++_fieldConditionSeq
  try {
    const hidden = await hiddenFieldsFor({ record: conditionRecord.value, mode: currentMode() })
    // A slower earlier response must not overwrite a newer one, nor clear
    // values based on a stale view of the record
    if (seq !== _fieldConditionSeq) return
    applyHiddenFields(hidden)
  } catch (e) {
    console.error('Failed to evaluate field conditions:', e)
    // A failed evaluation must not leave the conditioned fields hidden for good
    resolveConditions()
  }
}

/**
 * Answers for a record the page has not shown yet, so the record view can apply
 * it in the same breath as the layout and the block conditions.
 *
 * Without this the fields are the one stage left over: a page whose layout and
 * block set do not change on a swap has nothing else moving, so the form
 * blanking for the length of one round-trip is the whole of what a viewer sees.
 */
const stopSettler = ctx?.registerSettler?.(async ({ record, mode }) => {
  const seq = ++_fieldConditionSeq
  let hidden = null
  try {
    hidden = await hiddenFieldsFor({ record, mode })
  } catch (e) {
    console.error('Failed to evaluate field conditions:', e)
  }
  return () => {
    if (seq !== _fieldConditionSeq) return
    settledRecordID = record?.recordID ?? null
    applyHiddenFields(hidden)
  }
})
onBeforeUnmount(() => stopSettler?.())

function resolveConditions() {
  conditionsResolved.value = true
  conditionsPending.value = false
}

/**
 * Clearing writes to the record every block on the page shares, so it is
 * confined to the modes that lead to a save. In view mode there is nothing to
 * submit and the write would only take the value off the screen — including
 * out of other blocks showing the same field.
 */
function clearValuesForHiddenFields(previousConditions) {
  if (!isOnEditPage.value) return

  const newlyHidden = hiddenConditions.value.filter(id => !previousConditions.includes(id))
  if (newlyHidden.length === 0) return

  const clearAllOnHide = options.value.clearConditionalFieldsOnHide || false
  const fieldConditions = options.value.fieldConditions || []
  const mod = fieldModule.value
  const rec = activeRecord.value

  fieldConditions.forEach(({ field, clearOnHide }) => {
    const shouldClear = clearAllOnHide || clearOnHide
    if (!shouldClear) return
    if (!newlyHidden.includes(field)) return

    const moduleField = mod?.fields?.find(f => f.fieldID === field || f.name === field)
    if (!moduleField || !rec?.values) return

    const fieldName = moduleField.name
    if (moduleField.isMulti) {
      rec.values[fieldName] = []
    } else {
      rec.values[fieldName] = undefined
    }
  })
}

// --- Reference field support ---
async function fetchReferenceModule(moduleID) {
  if (!moduleID) {
    referenceModule.value = null
    return
  }

  try {
    const mod = await moduleStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID,
    })
    referenceModule.value = mod

    if (options.value.referenceField) {
      await loadReferenceRecord()
    }
  } catch (e) {
    console.error('Failed to fetch reference module:', e)
    referenceModule.value = null
  }
}

async function loadReferenceRecord({ force = false } = {}) {
  const mod = referenceModule.value
  if (!mod) return

  const { referenceField } = options.value
  const currentRecord = ctx?.record?.value || localRecord.value
  if (!currentRecord || !pageModule.value) return

  const field = pageModule.value.fields.find(f => f.fieldID === referenceField)
  if (!field) {
    referenceRecord.value = null
    return
  }

  // Multi-value record selectors are not supported for reference
  if (field.isMulti) {
    referenceRecord.value = null
    return
  }

  const recordID = currentRecord.values[field.name]
  if (!recordID) {
    referenceRecord.value = null
    return
  }

  try {
    const rec = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: mod.moduleID,
      recordID,
      force,
    })
    referenceRecord.value = rec
  } catch (e) {
    console.error('Failed to load reference record:', e)
    referenceRecord.value = null
  }
}

// --- Record loading (view mode) ---
async function loadRecord() {
  // When a record view context is injected (record page or modal), the record is managed
  // by RecordView — no need to load it here.
  if (ctx) return
  if (!pageModule.value) return

  const recordID = route.params?.recordID
  if (!recordID || recordID === '0') return

  loading.value = true

  try {
    localRecord.value = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: pageModule.value.moduleID,
      recordID,
      force: true,
    })
  } catch (e) {
    console.error('Failed to load record for Record block:', e)
    localRecord.value = null
  } finally {
    loading.value = false
  }
}

// --- Responsive wrap layout (ResizeObserver) ---
function initializeResizeObserver(el) {
  if (!el) return
  if (resizeObserver.value) {
    resizeObserver.value.disconnect()
  }

  resizeObserver.value = new ResizeObserver(entries => {
    for (const entry of entries) {
      applyColumnClasses(entry.contentRect.width)
    }
  })

  resizeObserver.value.observe(el)
}

function applyColumnClasses(width) {
  const breakpoints = {
    xs: 576,
    md: 768,
    lg: 992,
    xl: 1200,
  }

  // Tailwind equivalents for Bootstrap column classes
  const columnClasses = {
    xs: 'w-full px-3', // col-12
    md: 'w-1/2 px-3', // col-6
    lg: 'w-1/3 px-3', // col-4
    xl: 'w-1/4 px-3', // col-3
  }

  let columnClass
  if (width <= breakpoints.xs) {
    columnClass = columnClasses.xs
  } else if (width <= breakpoints.md) {
    columnClass = columnClasses.md
  } else if (width <= breakpoints.lg) {
    columnClass = columnClasses.lg
  } else {
    columnClass = columnClasses.xl
  }

  columnWrapClass.value = columnClass
}

// --- Watchers ---

// Create dummy record for builder preview. A record needs a module WITH fields
// (compose.Record throws otherwise), so wait until the module's fields are
// loaded/present — guards both a freshly created fieldless module and the brief
// window before fields arrive in the store.
watch(
  () => [isBuilder.value, fieldModule.value],
  ([builder, mod]) => {
    builderRecord.value = builder && mod?.fields?.length ? new compose.Record(mod) : null
  },
  { immediate: true },
)

// Load record in view mode
watch(
  () => [pageModule.value?.moduleID, route.params?.recordID, isEditing.value],
  () => loadRecord(),
  { immediate: true },
)

// Load reference module when referenceModuleID option changes
watch(
  () => options.value.referenceModuleID,
  moduleID => {
    if (moduleID) {
      fetchReferenceModule(moduleID)
    } else {
      referenceModule.value = null
      referenceRecord.value = null
    }
  },
  { immediate: true },
)

// Reload reference record when parent record's reference field value changes
watch(
  () => {
    if (!options.value.referenceField || !pageModule.value) return null
    const rec = ctx?.record?.value || localRecord.value
    if (!rec) return null
    const field = pageModule.value.fields.find(f => f.fieldID === options.value.referenceField)
    return field ? rec.values[field.name] : null
  },
  (newVal, oldVal) => {
    if (newVal !== oldVal && referenceModule.value) {
      loadReferenceRecord()
    }
  },
)

// Evaluate field conditions when record loaded or changes. Arriving at a record
// is the first-paint case, so it skips the debounce; with no record to evaluate
// against there is nothing to wait for and the fields are released.
watch(
  () => conditionRecord.value,
  rec => {
    if (!rec) {
      renderedRecordID = null
      resolveConditions()
      return
    }
    // The record view settles a staged transition before it applies it, so this
    // record already has its answers and re-running them would only cost a
    // round-trip and a repaint.
    if (rec.recordID != null && rec.recordID === settledRecordID) {
      renderedRecordID = rec.recordID
      return
    }
    const swapped = renderedRecordID !== null && rec.recordID !== renderedRecordID
    if (swapped && conditionedFieldIDs.value.length) conditionsPending.value = true
    renderedRecordID = rec.recordID
    evaluateExpressions({ immediate: true })
  },
  { immediate: true },
)

// Re-evaluate when record values change (edit mode)
watch(
  () => conditionRecord.value?.values,
  () => {
    if (conditionRecord.value) {
      evaluateExpressions()
    }
  },
  { deep: true },
)

// The wrap layout observes whichever field container is rendered: a spinner or
// an empty state in between replaces the element.
watch(
  () => [fieldContainer.value, options.value.recordFieldLayoutOption],
  ([el, layout]) => {
    if (layout === 'wrap' && el) {
      initializeResizeObserver(el)
      return
    }
    resizeObserver.value?.disconnect()
    resizeObserver.value = null
    if (layout !== 'wrap') columnWrapClass.value = ''
  },
  { immediate: true, flush: 'post' },
)

onBeforeUnmount(() => {
  if (resizeObserver.value) {
    resizeObserver.value.disconnect()
  }
})
</script>
