<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="taq"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? taq.meta?.short || taq.handle : pageTitle"
            :description="isEdit ? taq.meta?.description : ''"
            resource="automation:ng-automation"
            :back-to="{ name: 'automation.taq' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && taq.canGrant
                ? {
                    resource: `corteza::automation:ng-automation/${taq.automationID}`,
                    title: taq.meta?.short || taq.handle || taq.automationID,
                    target: taq.meta?.short || taq.handle || taq.automationID,
                  }
                : null
            "
            :remove="
              isEdit && taq.canDeleteNgAutomation && !taq.deletedAt
                ? {
                    label: $t('automation.taq.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: taq.meta?.short || taq.handle || taq.automationID,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template v-if="isEdit">
              <Button
                :label="$t('automation.taq.editor.info.openBuilder')"
                icon="pi pi-external-link"
                severity="secondary"
                size="small"
                outlined
                @click="openInBuilder"
              />
            </template>
            <template #save>
              <Button
                v-if="isEdit && taq.canUndeleteNgAutomation && taq.deletedAt"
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
                v-else-if="canEdit"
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
          :title="$t('automation.taq.editor.info.title')"
          :description="$t('automation.taq.editor.info.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="name" :label="$t('automation.taq.editor.info.name')" required>
              <InputText id="name" name="name" v-model="taq.meta.short" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('automation.taq.editor.info.handle')">
              <InputText id="handle" name="handle" v-model="taq.handle" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup
              name="description"
              :label="$t('automation.taq.editor.info.description')"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="taq.meta.description"
                :rows="3"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="taq.enabled"
              :label="$t('automation.taq.editor.info.enabled')"
              :disabled="!canEdit"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="meta"
          icon="pi pi-info-circle"
          :title="$t('automation.taq.editor.meta.title')"
          :description="$t('automation.taq.editor.meta.description')"
        >
          <CFormSection :columns="2">
            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.taq.editor.meta.id') }}
              </span>
              <span class="font-mono text-sm">{{ taq.automationID }}</span>
            </div>

            <div class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.taq.editor.meta.createdAt') }}
              </span>
              <span>{{ locFullDateTime(taq.createdAt) }}</span>
            </div>

            <div v-if="taq.updatedAt" class="flex flex-col gap-1">
              <span class="text-xs text-muted-color">
                {{ $t('automation.taq.editor.meta.updatedAt') }}
              </span>
              <span>{{ locFullDateTime(taq.updatedAt) }}</span>
            </div>
          </CFormSection>
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.taq')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />
  </Form>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { automation } from '@planetcrust/human-js'
import {
  components,
  filters,
  useDraftGuard,
  useSaveConflict,
  usePresence,
} from '@planetcrust/human-vue'
import { useAutomationStore } from '@planetcrust/human-vue'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CNotice,
  CSaveConflictDialog,
  CViewContainer,
} = components
const { locFullDateTime } = filters

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const automationStore = useAutomationStore()

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const taq = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: taq,
  busy: () => saving.value || deleting.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)

const isEdit = computed(() => !!route.params.automationID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!taq.value?.canUpdateNgAutomation)

const pageTitle = computed(() => {
  return isEdit.value
    ? t('automation.taq.editor.title.edit')
    : t('automation.taq.editor.title.create')
})

const initialValues = computed(() => ({
  name: taq.value?.meta?.short || '',
  handle: taq.value?.handle || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('automation.taq.editor.info.invalidHandle') }]
  }

  return { errors }
})

function openInBuilder() {
  window.open(window.location.origin + '/taq/builder/' + taq.value.automationID, '_blank')
}

async function loadTaq() {
  const automationID = route.params.automationID
  if (!automationID) {
    taq.value = new automation.TAQ({ enabled: true, meta: { short: '' } })
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $AutomationAPI.ngAutomationRead({ automationID })
    taq.value = new automation.TAQ(raw)
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.taq.fetch.error'))(e)
    router.push({ name: 'automation.taq' })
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
  if (isEdit.value && !taq.value?.canUpdateNgAutomation) return

  saving.value = true
  try {
    const payload = {
      handle: taq.value.handle,
      enabled: taq.value.enabled,
      keepSessions: taq.value.keepSessions,
      runAs: taq.value.runAs,
      meta: taq.value.meta,
    }

    if (isEdit.value) {
      payload.automationID = taq.value.automationID
      pendingPayload = payload
      const raw = await conflict.run()
      if (!raw) return
      applySavedTaq(raw)
    } else {
      payload.triggers = []
      payload.steps = []
      payload.paths = []
      const created = await $AutomationAPI.ngAutomationCreate(payload)
      taq.value = new automation.TAQ(created)
      capture()
      automationStore.updateInList(taq.value)
      $toast.toastSuccess(t('notification.taq.create.success'))
      markSaved()
      router.push({ name: 'automation.taq.edit', params: { automationID: created.automationID } })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      isEdit.value ? t('notification.taq.update.error') : t('notification.taq.create.error'),
    )(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved TAQ: the stored version, the baseline, the list, the toast.
function applySavedTaq(raw) {
  taq.value = new automation.TAQ(raw)
  capture()
  automationStore.updateInList(taq.value)
  $toast.toastSuccess(t('notification.taq.update.success'))
  savedAt.value = new Date()
}

// Who else has this TAQ open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && taq.value?.automationID
      ? [`corteza::automation:ng-automation/${taq.value.automationID}`]
      : [],
  { reload: loadTaq },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the TAQ was loaded with; another person's save in
// between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => taq.value?.updatedAt ?? taq.value?.createdAt,
  save: updatedAt => $AutomationAPI.ngAutomationUpdate({ ...pendingPayload, updatedAt }),
  reload: loadTaq,
  inspect: async () => {
    const a = await $AutomationAPI.ngAutomationRead({ automationID: taq.value.automationID })
    return { updatedAt: a?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    applySavedTaq(await conflict.overwrite())
  } catch (e) {
    $toast.toastErrorHandler(t('notification.taq.update.error'))(e)
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $AutomationAPI.ngAutomationDelete({ automationID: taq.value.automationID })
    automationStore.removeFromList(taq.value.automationID)
    $toast.toastSuccess(t('notification.taq.delete.success'))
    router.push({ name: 'automation.taq' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.taq.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $AutomationAPI.ngAutomationUndelete({ automationID: taq.value.automationID })
    await loadTaq()
    automationStore.updateInList(taq.value)
    $toast.toastSuccess(t('notification.taq.restore.success'))
  } catch (e) {
    console.error('Failed to restore automation:', e)
    $toast.toastErrorHandler(t('notification.taq.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

watch(
  () => route.params.automationID,
  (newID, oldID) => {
    if (newID !== oldID) {
      loadTaq()
    }
  },
)

onMounted(() => {
  loadTaq()
})
</script>
