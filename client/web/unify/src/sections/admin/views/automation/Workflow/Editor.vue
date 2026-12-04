<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="workflow"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? workflow.meta?.name || workflow.handle : pageTitle"
            :description="isEdit ? workflow.meta?.description : ''"
            resource="automation:workflow"
            :back-to="{ name: 'automation.workflows' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && workflow.canGrant
                ? {
                    resource: `corteza::automation:workflow/${workflow.workflowID}`,
                    title: workflow.meta?.name || workflow.handle || workflow.workflowID,
                    target: workflow.meta?.name || workflow.handle || workflow.workflowID,
                  }
                : null
            "
            :remove="
              isEdit && workflow.canDeleteWorkflow && !workflow.deletedAt
                ? {
                    label: $t('automation.workflows.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: workflow.meta?.name || workflow.handle || workflow.workflowID,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && workflow.canUndeleteWorkflow && workflow.deletedAt"
                outlined
                data-test-id="editor-restore"
                size="small"
                :label="$t('general.label.restore')"
                icon="pi pi-replay"
                severity="warn"
                :loading="restoring"
                :disabled="saving"
                @click="handleRestore"
              />
              <Button
                v-else-if="!isEdit || workflow.canUpdateWorkflow"
                data-test-id="editor-save"
                :disabled="!isDirty()"
                size="small"
                type="submit"
                :label="$t('general.label.save')"
                icon="pi pi-check"
                :loading="saving"
              />
            </template>
          </CEditorToolbar>
        </template>
        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('automation.workflows.editor.info.title')"
          :description="$t('automation.workflows.editor.info.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="name" :label="$t('automation.workflows.editor.info.name')" required>
              <InputText id="name" name="name" v-model="workflow.meta.name" />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('automation.workflows.editor.info.handle')">
              <InputText id="handle" name="handle" v-model="workflow.handle" />
            </CFormGroup>

            <CFormGroup
              name="description"
              :label="$t('automation.workflows.editor.info.description')"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="workflow.meta.description"
                :rows="3"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel
                v-model="workflow.labels"
                :projectID="workflow.projectID !== '0' ? workflow.projectID : null"
                :disabled="isEdit && !workflow.canUpdateWorkflow"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="workflow.enabled"
              :label="$t('automation.workflows.editor.info.enabled')"
              :description="$t('automation.workflows.editor.info.enabledDescription')"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="triggers"
          resource="automation:trigger"
          :title="$t('automation.workflows.editor.triggers.title')"
          :description="$t('automation.workflows.editor.triggers.description')"
        >
          <WorkflowTriggers :triggers="triggers" />
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.workflow')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />
  </Form>
</template>

<script setup>
import { useHandleFromName } from '@/utils/useHandleFromName'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import WorkflowTriggers from '@/sections/admin/components/Workflow/WorkflowTriggers.vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { automation } from '@planetcrust/human-js'
import { components, useDraftGuard, useSaveConflict, usePresence } from '@planetcrust/human-vue'
import { useWorkflowStore } from '@planetcrust/human-vue'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputLabel,
  CLoadingState,
  CSaveConflictDialog,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const workflowStore = useWorkflowStore()

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const workflow = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: workflow,
  busy: () => saving.value || deleting.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)
const triggers = ref([])

const isEdit = computed(() => !!route.params.workflowID)

const pageTitle = computed(() => {
  return isEdit.value
    ? t('automation.workflows.editor.title.edit')
    : t('automation.workflows.editor.title.create')
})

const initialValues = computed(() => ({
  name: workflow.value?.meta?.name || '',
  handle: workflow.value?.handle || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('automation.workflows.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

async function loadWorkflow() {
  const workflowID = route.params.workflowID
  if (!workflowID) {
    workflow.value = new automation.Workflow({ enabled: true, meta: {} })
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $AutomationAPI.workflowRead({ workflowID })
    workflow.value = new automation.Workflow(raw)
    capture()

    // Load triggers for the workflow
    const triggersResult = await $AutomationAPI.triggerList({ workflowID })
    triggers.value = triggersResult?.set || []
  } catch (e) {
    $toast.toastErrorHandler(t('notification.workflow.fetch.error'))(e)
    router.push({ name: 'automation.workflows' })
  } finally {
    loading.value = false
  }
}

async function handleSubmit({ valid }) {
  if (!valid) {
    $toast.toastWarning(t('general.notification.formErrors'))
    nextTick(() => {
      document
        .querySelector('.p-message-error')
        ?.scrollIntoView({ behavior: 'smooth', block: 'center' })
    })
    return
  }
  if (isEdit.value && !workflow.value?.canUpdateWorkflow) return

  saving.value = true
  try {
    const payload = {
      handle: workflow.value.handle,
      enabled: workflow.value.enabled,
      meta: workflow.value.meta,
      labels: workflow.value.labels,
      runAs: workflow.value.runAs,
      ownedBy: workflow.value.ownedBy,
      keepSessions: workflow.value.keepSessions,
    }

    if (isEdit.value) {
      payload.workflowID = workflow.value.workflowID
      pendingPayload = payload
      const raw = await conflict.run()
      if (!raw) return
      applySavedWorkflow(raw)
    } else {
      const created = await $AutomationAPI.workflowCreate(payload)
      workflowStore.updateInList(created)
      $toast.toastSuccess(t('notification.workflow.create.success'))
      markSaved()
      router.push({ name: 'automation.workflows.edit', params: { workflowID: created.workflowID } })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      isEdit.value
        ? t('notification.workflow.update.error')
        : t('notification.workflow.create.error'),
    )(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved workflow: the stored version, the baseline, the list, the toast.
function applySavedWorkflow(raw) {
  workflow.value = new automation.Workflow(raw)
  capture()
  workflowStore.updateInList(workflow.value)
  $toast.toastSuccess(t('notification.workflow.update.success'))
  savedAt.value = new Date()
}

// Who else has this workflow open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && workflow.value?.workflowID
      ? [`corteza::automation:workflow/${workflow.value.workflowID}`]
      : [],
  { reload: loadWorkflow },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the workflow was loaded with; another person's save
// in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => workflow.value?.updatedAt ?? workflow.value?.createdAt,
  save: updatedAt => $AutomationAPI.workflowUpdate({ ...pendingPayload, updatedAt }),
  reload: loadWorkflow,
  inspect: async () => {
    const w = await $AutomationAPI.workflowRead({ workflowID: workflow.value.workflowID })
    return { updatedAt: w?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    applySavedWorkflow(await conflict.overwrite())
  } catch (e) {
    $toast.toastErrorHandler(t('notification.workflow.update.error'))(e)
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $AutomationAPI.workflowDelete({ workflowID: workflow.value.workflowID })
    workflowStore.removeFromList(workflow.value.workflowID)
    $toast.toastSuccess(t('notification.workflow.delete.success'))
    router.push({ name: 'automation.workflows' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.workflow.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $AutomationAPI.workflowUndelete({ workflowID: workflow.value.workflowID })
    await loadWorkflow()
    workflowStore.updateInList(workflow.value)
    $toast.toastSuccess(t('notification.workflow.restore.success'))
  } catch (e) {
    console.error('Failed to restore workflow:', e)
    $toast.toastErrorHandler(t('notification.workflow.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

watch(
  () => route.params.workflowID,
  (newID, oldID) => {
    if (newID !== oldID) loadWorkflow()
  },
)

onMounted(() => {
  loadWorkflow()
})

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => workflow.value, { name: 'meta.name', creating: () => !isEdit.value })
</script>
