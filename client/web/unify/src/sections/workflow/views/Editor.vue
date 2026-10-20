<template>
  <Teleport to="#topbar-tools" defer>
    <CPresencePill :people="othersHere" />
  </Teleport>

  <WorkflowEditor
    v-if="!processing"
    id="workflow-editor"
    :workflow-object="workflow"
    :workflow-triggers="triggers"
    :change-detected="changeDetected"
    :can-create="canCreate && !readOnly"
    :read-only="readOnly"
    :processing-save="processingSave"
    :processing-delete="processingDelete"
    class="overflow-hidden"
    @save="saveWorkflow"
    @change-detected="onChangeDetected"
    @delete="deleteWorkflow"
    @undelete="undeleteWorkflow"
  />

  <CSaveConflictDialog
    :visible="conflict.open.value"
    :subject="t('general.editor.conflict.subject.workflow')"
    :conflict="conflict.conflict.value"
    :busy="conflict.busy.value"
    @keep="conflict.keepEditing()"
    @overwrite="handleOverwrite"
    @reload="conflict.reload()"
  />
</template>

<script setup>
import WorkflowEditor from '../components/WorkflowEditor.vue'
import { loadProjectStatus, lockWorkflow, projectLocked, routeProjectID } from '../lib/project'
import { automation } from '@planetcrust/human-js'
import { isEqual, pick, throttle } from 'lodash-es'

let loadSeq = 0
import {
  components,
  useRBACStore,
  useUnsavedGuard,
  useAgentScreen,
  useSaveConflict,
  usePresence,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useToast } from 'primevue/usetoast'
import { useWorkflowStore } from '@planetcrust/human-vue'

const { CSaveConflictDialog, CPresencePill } = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const toast = useToast()
const workflowStore = useWorkflowStore()

const $AutomationAPI = inject('$AutomationAPI')
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth')

// State
const processing = ref(true)
const processingSave = ref(false)
const processingDelete = ref(false)
const workflow = ref({})

// What the Assistant sees of this workflow while it is open.
useAgentScreen(() => {
  const wf = workflow.value
  if (!wf) return null
  return {
    kind: 'workflow',
    workflowID: wf.workflowID && wf.workflowID !== '0' ? wf.workflowID : undefined,
    handle: wf.handle || undefined,
    name: wf.meta?.name || undefined,
    enabled: wf.enabled,
    steps: Array.isArray(wf.steps) ? wf.steps.length : undefined,
  }
})
const triggers = ref([])
// Plain copies of the triggers as fetched; rendering attaches graph cells to them
const storedTriggers = ref({})
const changeDetected = ref(false)
// Status of the project version the workflow belongs to; '' for none.
const projectStatus = ref('')
const readOnly = computed(() => projectLocked(projectStatus.value))

// Computed
const rbacStore = useRBACStore()
const canCreate = rbacStore.can('automation/', 'workflow.create')

const workflowID = computed(() => {
  return (
    route.params.workflowID ||
    (workflow.value.workflowID !== '0' ? workflow.value.workflowID : undefined)
  )
})

const userID = computed(() => {
  return $Auth?.user?.userID
})

useUnsavedGuard({
  isDirty: () => changeDetected.value && !workflow.value.deletedAt,
  messageKey: 'general.editor.unsavedChanges',
})

// Lifecycle
onMounted(load)

// Re-fetch when navigating between workflows — Vue Router reuses this
// component instance for route-param changes, so onMounted doesn't fire again.
watch(
  () => [route.params.workflowID, route.query.projectID],
  ([next, nextProject], [prev, prevProject]) => {
    if (next === prev && nextProject === prevProject) return
    load()
  },
)

async function load() {
  const seq = ++loadSeq
  processing.value = true
  changeDetected.value = false
  if (workflowID.value) {
    await fetchTriggers()
    if (loadSeq !== seq) return
    await fetchWorkflow()
    if (loadSeq !== seq) return
  } else {
    workflow.value = new automation.Workflow({
      projectID: routeProjectID(route.query) || '0',
      ownedBy: userID.value,
      runAs: '0',
      enabled: true,
      handle: '',
    })
    triggers.value = []
  }

  const status = await loadProjectStatus($SystemAPI, workflow.value.projectID)
  if (loadSeq !== seq) return
  projectStatus.value = status
  if (readOnly.value) lockWorkflow(workflow.value)

  processing.value = false
}

// Methods
async function fetchWorkflow() {
  try {
    const wf = await $AutomationAPI.workflowRead({ workflowID: workflowID.value })
    workflow.value = new automation.Workflow(wf)
  } catch {
    toast.add({ severity: 'error', summary: t('notification.failed-fetch-workflow'), life: 5000 })
  }
}

async function fetchTriggers(wfID = workflowID.value) {
  try {
    const { set = [] } = await $AutomationAPI.triggerList({ workflowID: wfID, disabled: 1 })
    storedTriggers.value = Object.fromEntries(set.map(t => [t.triggerID, triggerFields(t)]))
    triggers.value = set
  } catch {
    toast.add({ severity: 'error', summary: t('notification.failed-fetch-triggers'), life: 5000 })
  }
}

// Plain copy of the trigger fields the server stores
function triggerFields(t) {
  const fields = ['stepID', 'enabled', 'resourceType', 'eventType', 'constraints', 'input']
  return JSON.parse(
    JSON.stringify({
      ...pick(t, fields),
      meta: pick(t.meta || {}, ['description', 'visual']),
    }),
  )
}

// Only new and modified triggers are sent, so saving step changes does not
// require permission to manage the workflow's triggers
function triggerChanged(t) {
  const stored = storedTriggers.value[t.triggerID]
  return !t.triggerID || !stored || !isEqual(triggerFields(t), stored)
}

// Change detection
function onChangeDetected() {
  changeDetected.value = true
}

// Expose for WorkflowEditor to use
defineExpose({ onChangeDetected })

const saveWorkflow = throttle(
  async function (wf) {
    if (readOnly.value) return

    try {
      processingSave.value = true

      const isNew = wf.workflowID === '0'
      const { triggers: wfTriggers = [] } = wf

      // For new workflows, create the workflow first to get a real workflowID
      // before creating triggers — otherwise triggers are created with workflowID='0'
      if (isNew) {
        wf = await $AutomationAPI.workflowCreate(wf)
        workflowStore.updateInList(wf)
      }

      // Handle trigger updates - delete removed triggers, then create/update remaining
      await Promise.all(
        triggers.value
          .filter(({ triggerID }) => {
            return !wfTriggers.find(t => triggerID === t.triggerID)
          })
          .map(({ triggerID }) => {
            return $AutomationAPI.triggerDelete({ triggerID })
          }),
      ).then(async () => {
        await Promise.all(
          wfTriggers.filter(triggerChanged).map(t => {
            if (t.triggerID) {
              return $AutomationAPI.triggerUpdate({
                ...t,
                workflowStepID: t.stepID,
              })
            } else {
              return $AutomationAPI.triggerCreate({
                ...t,
                workflowID: wf.workflowID,
                workflowStepID: t.stepID,
                ownedBy: userID.value,
              })
            }
          }),
        ).catch(({ message }) => {
          throw new Error(`${t('notification.configure-triggers')}: ${message}`)
        })
      })

      // For existing workflows, update after triggers are saved
      if (!isNew) {
        pendingPayload = wf
        const saved = await conflict.run()
        if (!saved) return
        wf = saved
      }

      await applySaved(wf)

      if (isNew) {
        router.push({ name: 'workflow.edit', params: { workflowID: workflow.value.workflowID } })
      }
    } catch (e) {
      toast.add({
        severity: 'error',
        summary: t('notification.failed-save'),
        detail: e.message,
        life: 5000,
      })
    } finally {
      processingSave.value = false
    }
  },
  500,
  { leading: true, trailing: false },
)

// Takes the server's answer to a save as the loaded workflow: list entry,
// fresh triggers, clean change state.
async function applySaved(wf) {
  workflowStore.updateInList(wf)
  await fetchTriggers(wf.workflowID)
  changeDetected.value = false
  workflow.value = new automation.Workflow(wf)
  toast.add({ severity: 'success', summary: t('notification.update.success'), life: 3000 })
}

// Who else has this workflow open, for the topbar pill.
const { others: othersHere } = usePresence(
  () =>
    workflow.value?.workflowID && workflow.value.workflowID !== '0'
      ? [`corteza::automation:workflow/${workflow.value.workflowID}`]
      : [],
  { reload: load },
)

// The workflow saveWorkflow was sending, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the workflow was loaded with; another person's save
// in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => workflow.value?.updatedAt ?? workflow.value?.createdAt,
  save: updatedAt => $AutomationAPI.workflowUpdate({ ...pendingPayload, updatedAt }),
  reload: load,
  inspect: async () => {
    const wf = await $AutomationAPI.workflowRead({ workflowID: workflow.value.workflowID })
    return { updatedAt: wf?.updatedAt }
  },
})

async function handleOverwrite() {
  processingSave.value = true
  try {
    await applySaved(await conflict.overwrite())
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: t('notification.failed-save'),
      detail: e.message,
      life: 5000,
    })
  } finally {
    processingSave.value = false
  }
}

function deleteWorkflow() {
  if (workflow.value.workflowID) {
    processingDelete.value = true

    $AutomationAPI
      .workflowDelete(workflow.value)
      .then(() => {
        workflowStore.removeFromList(workflow.value.workflowID)
        workflow.value = {}
        workflow.value.deletedAt = new Date()
        router.push({ name: 'workflow.list' })
        toast.add({ severity: 'success', summary: t('notification.delete.success'), life: 3000 })
      })
      .catch(() => {
        toast.add({ severity: 'error', summary: t('notification.delete.failed'), life: 5000 })
      })
      .finally(() => {
        processingDelete.value = false
      })
  }
}

function undeleteWorkflow() {
  if (workflow.value.workflowID) {
    processingDelete.value = true

    $AutomationAPI
      .workflowUndelete(workflow.value)
      .then(() => {
        workflow.value.deletedAt = undefined
        workflow.value.deletedBy = undefined
        workflowStore.updateInList(workflow.value)
        toast.add({
          severity: 'success',
          summary: t('notification.workflow.restore.success'),
          life: 3000,
        })
      })
      .catch(() => {
        toast.add({
          severity: 'error',
          summary: t('notification.workflow.restore.error'),
          life: 5000,
        })
      })
      .finally(() => {
        processingDelete.value = false
      })
  }
}
</script>

<style scoped>
#workflow-editor :deep(tr.p-datatable-row-expansion > td) {
  padding-top: 0;
}
</style>
