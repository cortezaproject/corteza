<template>
  <!-- Topbar title -->
  <Teleport to="#topbar-title" :defer="true">
    <span v-if="recordModule">
      {{ isEditMode ? $t('module.allRecords.edit.short') : $t('module.allRecords.view.short') }}
      — {{ recordModule.name }}
    </span>
  </Teleport>

  <!-- Topbar navigation -->
  <Teleport to="#topbar-tools" :defer="true">
    <ButtonGroup v-if="recordModule" class="gap-1">
      <CRouterLinkButton
        :to="{ name: 'admin.modules.edit', params: { moduleID: recordModule.moduleID } }"
        :label="$t('module.edit.edit')"
        icon="pi pi-pencil"
        size="small"
      />
      <CRouterLinkButton
        :to="{ name: 'admin.modules.record.list', params: { moduleID: recordModule.moduleID } }"
        v-tooltip.bottom="$t('module.allRecords.label')"
        :icon="resourceKind('compose:record').icon"
        size="small"
      />
    </ButtonGroup>
  </Teleport>

  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="$t('general.editor.conflict.subject.record')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />

  <!-- Loading -->
  <CLoadingState v-if="loading" size="sm" fill />

  <!-- Module not found -->
  <div v-else-if="!recordModule" class="flex items-center justify-center h-full">
    <CNotice tone="attention">
      {{ $t('general.resourceList.notFound') }}
    </CNotice>
  </div>

  <!-- Record view/edit — same layout as public RecordView -->
  <Form
    ref="formRef"
    v-else-if="record"
    :resolver="resolver"
    @submit="handleSave"
    class="flex flex-col h-full"
  >
    <!-- A soft-deleted record still opens and still reads like a live one. The
         banner is the only thing on the page that says otherwise, so it sits
         outside the scroller and stays put. -->
    <CNotice v-if="isDeleted" tone="attention" class="shrink-0 mx-3 mt-3 mb-0">
      {{ $t('block.record.recordDeleted') }}
    </CNotice>

    <div class="flex-1 overflow-auto">
      <Grid :blocks="blocks" :namespace="namespace" :page="syntheticPage" :record="record" />
    </div>

    <!-- Record toolbar — same as public RecordView -->
    <div data-bottom-toolbar class="shrink-0 border-t border-surface bg-surface">
      <div class="flex items-center justify-between p-3">
        <!-- Left: Back / Cancel -->
        <div class="flex gap-2">
          <Button
            v-if="!isEditMode"
            :label="$t('general.label.back')"
            icon="pi pi-arrow-left"
            severity="secondary"
            @click="
              goBack({
                name: 'admin.modules.record.list',
                params: { slug: route.params.slug, moduleID: route.params.moduleID },
              })
            "
          />
          <Button
            v-else
            :label="$t('general.label.cancel')"
            icon="pi pi-times"
            severity="secondary"
            :disabled="isSaving"
            @click="handleCancel"
          />
        </div>

        <!-- Right: Delete / Edit / Save -->
        <div class="flex gap-2">
          <CInputDelete
            v-if="record.canDeleteRecord && !isDeleted"
            :label="$t('general.label.delete')"
            :message="$t('page.public.record.toolbar.deleteConfirm')"
            :header="recordModule.name"
            :disabled="isSaving || deleting"
            @confirm="handleDelete"
          />

          <!-- Restore — takes the delete button's place on a deleted record.
               Unconfirmed: it undoes a delete and a delete undoes it. -->
          <Button
            v-if="isDeleted && record.canUndeleteRecord"
            :label="$t('general.label.restore')"
            icon="pi pi-replay"
            severity="warn"
            :loading="restoring"
            :disabled="isSaving"
            @click="handleRestore"
          />

          <Button
            v-if="!isEditMode && record.canUpdateRecord && !isDeleted"
            :label="$t('general.label.edit')"
            icon="pi pi-pencil"
            @click="goToEdit"
          />

          <Button
            v-if="isEditMode"
            type="submit"
            :label="$t('general.label.save')"
            icon="pi pi-check"
            :loading="isSaving"
          />
        </div>
      </div>
    </div>
  </Form>
</template>

<script setup>
import Grid from '@/sections/compose/components/PageBlocks/Grid.vue'
import { useModuleStore } from '@planetcrust/human-vue'
import { resourceKind } from '@planetcrust/human-vue'
import { useLeaveConfirm } from '@planetcrust/human-vue'
import { useRecordStore } from '@planetcrust/human-vue'
import { compose, validator } from '@planetcrust/human-js'
import { components, useHistoryBack, usePresence, useSaveConflict } from '@planetcrust/human-vue'
import { computed, inject, nextTick, provide, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import {
  mergeAttachmentIDs,
  uploadRecordAttachment,
} from '@/sections/compose/lib/record-attachments'
import { adminRecordBlocks } from '@/sections/compose/lib/record-blocks'
import { isScriptAbort, scriptConstraintMatcher } from '@/sections/compose/lib/script-events'
import {
  displayedFieldRegistry,
  fieldLabeller,
  partitionSaveErrors,
  saveWarnings,
} from '@/sections/compose/lib/record-errors'

const { CInputDelete, CLoadingState, CNotice, CRouterLinkButton, CSaveConflictDialog } = components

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
const $toast = inject('$toast')
const $ComposeAPI = inject('$ComposeAPI')
const $ScriptBus = inject('$ScriptBus', null)
const moduleStore = useModuleStore()
const recordStore = useRecordStore()

const formRef = ref(null)
const serverErrors = ref({})
const loading = ref(false)
const isSaving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const record = ref(null)
const pristineRecord = ref(null)
const navigatingAfterSave = ref(false)

const pendingByField = reactive(new Map())
provide('$fileUploadContext', {
  registerPending(fieldName, files) {
    if (files.length > 0) pendingByField.set(fieldName, files)
    else pendingByField.delete(fieldName)
  },
})

const moduleID = computed(() => route.params.moduleID)
const recordID = computed(() => route.params.recordID)
const recordModule = computed(() => (moduleID.value ? moduleStore.getByID(moduleID.value) : null))

const isMultiField = fieldName =>
  !!recordModule.value?.fields.find(f => f.name === fieldName)?.isMulti
// A soft-deleted record still reads and still opens. Nothing that changes it is
// offered until it is restored — the server would take the write, and the page
// would be saying one thing while doing another.
const isDeleted = computed(() => !!record.value?.deletedAt)
const isEditMode = computed(() => route.name === 'admin.modules.record.edit' && !isDeleted.value)
const mode = computed(() => (isEditMode.value ? 'edit' : 'view'))
const isNew = computed(() => false)

// Which fields are on screen, for placing a failed save's errors. Only the
// blocks drawing them know — field conditions can take one out of reach.
const displayedFields = displayedFieldRegistry()

// Provide recordViewContext so RecordBlock can inject it
provide('recordViewContext', {
  mode,
  record,
  isNew,
  isSaving,
  registerDisplayedFields: displayedFields.register,
})

// Synthetic blocks: the module's own fields, then the record's system fields
const blocks = computed(() =>
  adminRecordBlocks(recordModule.value, {
    idPrefix: '_admin_record_view',
    systemTitle: t('module.allRecords.systemFields'),
    revisionsTitle: t('module.allRecords.revisions'),
    withRevisions: true,
  }),
)

const syntheticPage = computed(() => ({
  pageID: '0',
  title: recordModule.value?.name || '',
  moduleID: moduleID.value,
  blocks: [],
}))

async function loadRecord() {
  if (!recordModule.value || !recordID.value) return

  loading.value = true
  record.value = null
  pristineRecord.value = null

  try {
    const loaded = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: moduleID.value,
      recordID: recordID.value,
      force: true,
    })
    pristineRecord.value = loaded
    record.value = isEditMode.value ? loaded.clone() : loaded
  } catch (e) {
    console.error('Failed to load record:', e)
    $toast.toastDanger(t('notification.record.loadFailed'))
  } finally {
    loading.value = false
  }
}

function resolver() {
  const errors = {}
  for (const [fieldName, message] of Object.entries(serverErrors.value)) {
    errors[fieldName] = [{ message }]
  }
  if (!record.value || !recordModule.value) return { errors }
  for (const field of recordModule.value.fields) {
    if (field.isRequired) {
      const val = record.value.values[field.name]
      if (validator.IsEmpty(val)) {
        errors[field.name] = [{ message: t('field.required-field') }]
      }
    }
  }
  return { errors }
}

/** Bring the first complaint into view — the failing field is often off it. */
function scrollToFirstError() {
  nextTick(() => {
    document
      .querySelector('.p-message-error')
      ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  })
}

// What a Corredor client script bound to the admin record page is handed. The
// record goes by reference: a script writing to `$record.values` writes to the
// record being saved.
function dispatchUiEvent(eventType, rec = record.value, args = {}) {
  if (!$ScriptBus || !rec) return Promise.resolve(null)

  try {
    return $ScriptBus.Dispatch(
      compose.RecordEvent(rec, {
        eventType,
        resourceType: 'ui:compose:admin-record-page',
        match: scriptConstraintMatcher({
          namespace: props.namespace,
          module: recordModule.value,
        }),
        args: {
          namespace: props.namespace,
          module: recordModule.value,
          page: syntheticPage.value,
          ...args,
        },
      }),
    )
  } catch (e) {
    return Promise.reject(e)
  }
}

function reportScriptRefusal(e) {
  if (isScriptAbort(e)) {
    $toast.toastWarning(t('notification.automation.scriptAborted'))
  } else {
    console.error('Automation script failed:', e)
    $toast.toastErrorHandler(t('notification.automation.scriptFailed'))(e)
  }
}

async function handleSave() {
  if (!record.value) return

  // Before anything is checked or uploaded: a script may still correct the
  // record, or refuse the save outright.
  try {
    await dispatchUiEvent('beforeFormSubmit')
  } catch (e) {
    reportScriptRefusal(e)
    return
  }

  // Validity is read off the record the scripts left behind, not the one the
  // form checked on submit.
  if (Object.keys(resolver().errors).length > 0) {
    $toast.toastWarning(t('general.notification.formErrors'))
    scrollToFirstError()
    return
  }

  isSaving.value = true

  try {
    for (const [fieldName, files] of pendingByField) {
      const ids = await Promise.all(
        files.map(file =>
          uploadRecordAttachment($ComposeAPI, {
            namespaceID: props.namespace.namespaceID,
            moduleID: moduleID.value,
            recordID: record.value.recordID,
            fieldName,
            file,
          }),
        ),
      )
      record.value.setValue(
        fieldName,
        mergeAttachmentIDs(record.value.values[fieldName], ids, isMultiField(fieldName)),
      )
    }

    const saved = await conflict.run()
    if (!saved) return

    $toast.toastSuccess(t('notification.record.updateSuccess'))

    // A duplicate-detection rule that is not strict lets the save through and
    // reports on it. The record is stored, so this warns rather than refuses.
    const warnings = saveWarnings(saved, { labelOf: fieldLabeller(recordModule.value) })
    if (warnings.length > 0) $toast.toastWarning(warnings.join('\n'))

    pristineRecord.value = saved

    await dispatchUiEvent('afterFormSubmit', saved).catch(reportScriptRefusal)

    navigatingAfterSave.value = true
    router.replace({
      name: 'admin.modules.record.view',
      params: { moduleID: moduleID.value, recordID: saved.recordID },
    })
  } catch (e) {
    console.error('Failed to save record:', e)
    await dispatchUiEvent('onFormSubmitError').catch(() => {})
    const shown = displayedFields.names()
    const { fieldErrors, general } = partitionSaveErrors(e, {
      canShow: name => shown.has(name),
      labelOf: fieldLabeller(recordModule.value),
    })

    if (Object.keys(fieldErrors).length > 0) {
      serverErrors.value = fieldErrors
      await nextTick()
      formRef.value?.validate()
      $toast.toastWarning(t('general.notification.formErrors'))
      scrollToFirstError()
    }

    // What no field on this form can carry — an issue naming no field, or one
    // naming a field the form does not show — is left to say itself.
    if (general.length > 0) {
      $toast.toastDanger(general.join('\n'))
    } else if (Object.keys(fieldErrors).length === 0) {
      $toast.toastErrorHandler(t('notification.record.updateFailed'))(e)
    }
  } finally {
    isSaving.value = false
  }
}

// A save carries the stamp the record was loaded with; another person's save
// in between opens the conflict dialog instead of failing. Overwrite runs the
// same save without the stamp.
let overwriting = false
const conflict = useSaveConflict({
  stamp: () => record.value?.updatedAt ?? record.value?.createdAt,
  save: updatedAt =>
    recordStore.update(record.value, { updatedAt: overwriting ? undefined : updatedAt }),
  reload: loadRecord,
  inspect: async () => {
    const r = await recordStore.findByID({
      namespaceID: props.namespace.namespaceID,
      moduleID: moduleID.value,
      recordID: recordID.value,
      force: true,
    })
    return { updatedAt: r?.updatedAt }
  },
})

async function handleOverwrite() {
  overwriting = true
  conflict.keepEditing()
  try {
    await handleSave()
  } finally {
    overwriting = false
  }
}

// Who else has this record open, for the topbar pill; the same call hands the
// shell this screen's loader for the live-change strip.
usePresence(
  () =>
    record.value?.recordID
      ? [
          `corteza::compose:record/${props.namespace.namespaceID}/${moduleID.value}/${record.value.recordID}`,
        ]
      : [],
  { reload: loadRecord, editing: true },
)

async function handleDelete() {
  if (!record.value) return

  deleting.value = true
  try {
    await dispatchUiEvent('beforeDelete')
    await recordStore.delete({
      namespaceID: props.namespace.namespaceID,
      moduleID: record.value.moduleID,
      recordID: record.value.recordID,
    })
    await dispatchUiEvent('afterDelete').catch(reportScriptRefusal)
    $toast.toastSuccess(t('notification.record.deleteSuccess'))
    router.replace({
      name: 'admin.modules.record.list',
      params: { moduleID: moduleID.value },
    })
  } catch (e) {
    console.error('Failed to delete record:', e)
    if (isScriptAbort(e)) $toast.toastWarning(t('notification.automation.scriptAborted'))
    else $toast.toastErrorHandler(t('notification.record.deleteFailed'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  if (!record.value) return

  restoring.value = true
  try {
    await dispatchUiEvent('beforeUndelete')
    await recordStore.undelete({
      namespaceID: props.namespace.namespaceID,
      moduleID: record.value.moduleID,
      recordID: record.value.recordID,
    })
    await dispatchUiEvent('afterUndelete').catch(reportScriptRefusal)
    $toast.toastSuccess(t('notification.record.restoreSuccess'))
    // Read back rather than clearing deletedAt here: the restore also changes
    // what the record may do, and the toolbar reads those flags.
    await loadRecord()
  } catch (e) {
    console.error('Failed to restore record:', e)
    if (isScriptAbort(e)) $toast.toastWarning(t('notification.automation.scriptAborted'))
    else $toast.toastErrorHandler(t('notification.record.restoreFailed'))(e)
  } finally {
    restoring.value = false
  }
}

function handleCancel() {
  navigatingAfterSave.value = true
  router.replace({
    name: 'admin.modules.record.view',
    params: { moduleID: moduleID.value, recordID: recordID.value },
  })
}

function goToEdit() {
  router.push({
    name: 'admin.modules.record.edit',
    params: { moduleID: moduleID.value, recordID: recordID.value },
  })
}

// Guard against navigating away with unsaved changes
const leaveConfirm = useLeaveConfirm('general.editor.unsavedChanges')
onBeforeRouteLeave(() => {
  if (navigatingAfterSave.value) {
    navigatingAfterSave.value = false
    return true
  }
  if (isEditMode.value && !isSaving.value) return leaveConfirm.ask()
})

// Handle view↔edit in-place without reloading
watch(
  () => mode.value,
  (newMode, oldMode) => {
    if (newMode === 'edit' && oldMode === 'view' && pristineRecord.value) {
      record.value = pristineRecord.value.clone()
    } else if (newMode === 'view' && oldMode === 'edit') {
      record.value = pristineRecord.value
    }
  },
)

// Clear server errors on edit
watch(
  () => record.value?.values,
  () => {
    if (Object.keys(serverErrors.value).length > 0) {
      serverErrors.value = {}
      nextTick(() => formRef.value?.validate())
    }
  },
  { deep: true },
)

// Only reload when the actual record/module changes
watch(
  () => [recordModule.value?.moduleID, recordID.value],
  () => {
    if (recordModule.value) loadRecord()
  },
  { immediate: true },
)
</script>
