<template>
  <Teleport to="#topbar-title" defer>
    <TopbarTile v-bind="topbarTile" />
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="role"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? role.name || role.handle : pageTitle"
            :description="isEdit ? role.meta?.description : ''"
            resource="system:role"
            :icon="headerTile.icon"
            :hue="headerTile.hue"
            :back-to="{ name: 'system.roles' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :scripts="isEdit ? { resourceType: 'system:role', uiPage: 'role/editor' } : null"
            :exportable="isEdit && mayExport"
            :permissions="
              isEdit && role.canGrant
                ? {
                    resource: `corteza::system:role/${role.roleID}`,
                    title: role.name || role.handle || role.roleID,
                    target: role.name || role.handle || role.roleID,
                  }
                : null
            "
            :remove="
              !role.isClosed && isEdit && role.canDeleteRole && !role.deletedAt && !role.isSystem
                ? {
                    label: $t('system.roles.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: role.name || role.handle || role.roleID,
                  }
                : null
            "
            @script="handleScriptButton"
            @export="openExport('role', role, role.name || role.handle)"
            @remove="handleDelete"
          >
            <template v-if="isEdit && role.archivedAt" #status>
              <CPill tone="neutral" data-test-id="role-state">
                {{ $t('general.resourceList.state.archived') }}
              </CPill>
            </template>
            <template v-if="isEdit">
              <Button
                v-if="role.canGrant"
                :label="$t('system.roles.editor.clone.title')"
                icon="pi pi-copy"
                severity="secondary"
                size="small"
                outlined
                @click="showCloneDialog = true"
              />
            </template>
            <template v-if="isEdit" #end>
              <Button
                v-if="!role.archivedAt && role.canUpdateRole && !role.isSystem && !role.isClosed"
                :label="$t('system.roles.editor.info.archive')"
                icon="pi pi-box"
                severity="secondary"
                size="small"
                outlined
                :disabled="saving"
                @click="confirmArchive"
              />
              <Button
                v-if="role.archivedAt && role.canDeleteRole && !role.isSystem && !role.isClosed"
                :label="$t('system.roles.editor.info.unarchive')"
                icon="pi pi-box"
                severity="secondary"
                size="small"
                outlined
                :disabled="saving"
                @click="confirmUnarchive"
              />
            </template>
            <template #save>
              <Button
                v-if="
                  !role.isClosed && isEdit && role.canDeleteRole && role.deletedAt && !role.isSystem
                "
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
                v-else-if="!role.isClosed && canEdit"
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
          :title="$t('system.roles.editor.info.title')"
          :description="$t('system.roles.editor.info.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="name" :label="$t('system.roles.editor.info.name')" required>
              <InputText
                id="name"
                name="name"
                v-model="role.name"
                :disabled="!canEdit || role.isClosed"
              />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.roles.editor.info.handle')">
              <InputText
                id="handle"
                name="handle"
                v-model="role.handle"
                :disabled="!canEdit || role.isClosed"
              />
            </CFormGroup>

            <CFormGroup
              name="description"
              :label="$t('system.roles.editor.info.description')"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="role.meta.description"
                :rows="3"
                :disabled="!canEdit || role.isClosed"
              />
            </CFormGroup>
            <ItemTileInput
              :icon="role.meta.icon"
              :color="role.meta.color"
              :disabled="!canEdit || role.isClosed"
              @update:icon="role.meta.icon = $event || undefined"
              @update:color="role.meta.color = $event || undefined"
            />

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel v-model="role.labels" :disabled="!canEdit || role.isClosed" />
            </CFormGroup>

            <CInputToggleCard
              v-if="!role.isClosed"
              v-model="isContextual"
              :disabled="!canEdit"
              :label="$t('system.roles.editor.info.context.label')"
              :description="$t('system.roles.editor.info.context.description')"
              :hint="$t('system.roles.editor.info.context.hint')"
              class="self-start"
            />
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isContextual && !role.isClosed"
          id="context"
          icon="pi pi-code"
          :title="$t('system.roles.editor.info.context.title')"
          :description="$t('system.roles.editor.info.context.sectionDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              :label="$t('system.roles.editor.info.context.applies-to-label')"
              :description="$t('system.roles.editor.info.context.applies-to-description')"
              class="md:col-span-2"
            >
              <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-4 gap-2">
                <CCheckbox
                  v-for="rt in resourceTypes"
                  :key="rt.value"
                  v-model="role.meta.context.resourceTypes"
                  :value="rt.value"
                  :label="$t(`system.roles.editor.info.context.types.${rt.key}`)"
                  :input-id="rt.value"
                  :disabled="!canEdit"
                />
              </div>
            </CFormGroup>
            <CFormGroup
              :label="$t('system.roles.editor.info.context.expression-label')"
              class="md:col-span-2"
            >
              <CInputExpression
                ref="exprInput"
                v-model="role.meta.context.expr"
                dialect="expr"
                :scope="roleScope"
                :min-lines="2"
                :disabled="!canEdit"
                :placeholder="$t('system.roles.editor.info.context.expression-placeholder')"
              />
              <CExpressionHint
                v-if="canEdit"
                :scope="roleScope"
                :paths="ROLE_HINT_PATHS"
                :template="false"
                :footnote="$t('system.roles.editor.info.context.variables')"
                @insert="exprInput?.insert($event)"
              />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <CEditorSection
          v-if="isEdit && !isContextual && !role.isClosed"
          id="members"
          resource="system:user"
          :title="$t('system.roles.editor.members.title')"
          :description="$t('system.roles.editor.members.description')"
        >
          <RoleMembers
            :role="role"
            :initialMemberIDs="initialMemberIDs"
            v-model:memberIDs="memberIDs"
            :disabled="!canEdit"
          />
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.role')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />
  </Form>

  <ExportDialog
    v-if="isEdit"
    v-model:visible="exportOpen"
    kind="role"
    :select="exportSelect"
    :name="exportName"
  />

  <!-- Clone Permissions Dialog -->
  <RolePermissionClone
    v-if="isEdit && role"
    v-model:visible="showCloneDialog"
    :roleID="role.roleID"
  />
</template>

<script setup>
import { useHandleFromName } from '@/utils/useHandleFromName'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { mayExportRole } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import ItemTileInput from '@/components/ItemTileInput.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { editorTile, itemTopbarTile } from '@/utils/itemNav'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { system } from '@planetcrust/human-js'
import {
  components,
  useDraftGuard,
  useAgentScreen,
  useSaveConflict,
  usePresence,
  buildRoleScope,
} from '@planetcrust/human-vue'
import RoleMembers from '@/sections/admin/components/Role/RoleMembers.vue'
import RolePermissionClone from '@/sections/admin/components/Role/RolePermissionClone.vue'

const {
  CEditorSection,
  CPill,
  CEditorSections,
  CEditorToolbar,
  CInputExpression,
  CInputLabel,
  CInputToggleCard,
  CLoadingState,
  CNotice,
  CSaveConflictDialog,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $ScriptBus = inject('$ScriptBus', null)
const confirm = useConfirm()

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const role = ref(null)

// The role's tile in its header: its own icon and colour, else the kind's.
const headerTile = computed(() =>
  editorTile({ icon: role.value?.meta?.icon, color: role.value?.meta?.color, kind: 'system:role' }),
)

// The role's own tile before its name in the topbar; none until it picks an icon.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: role.value?.meta?.icon,
    color: role.value?.meta?.color,
  }),
)

// What the Assistant sees of the role being edited.
useAgentScreen(() => {
  const r = role.value
  if (!r) return null
  return {
    kind: 'role',
    roleID: r.roleID && r.roleID !== '0' ? r.roleID : undefined,
    handle: r.handle || undefined,
    name: r.name || undefined,
    contextual: !!r.meta?.context?.expr || undefined,
  }
})
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: role,
  busy: () => saving.value || deleting.value,
  extra: () => [...memberIDs.value].sort(),
})
// When this screen last saved, for the header.
const savedAt = ref(null)
const memberIDs = ref(new Set())
const initialMemberIDs = ref(new Set())
const showCloneDialog = ref(false)

// Computed
const isEdit = computed(() => !!route.params.roleID)

// The export of the role as stored; one of a project travels only in its
// project package, which the stored projectID tells, as the model drops it
const ownerProject = ref('')
const { exportOpen, exportSelect, exportName, openExport } = useTransfer()
const mayExport = computed(
  () => isEdit.value && mayExportRole({ ...role.value, projectID: ownerProject.value }),
)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!role.value?.canUpdateRole)

const isContextual = ref(false)

watch(isContextual, val => {
  if (val) {
    memberIDs.value = new Set()
  } else if (role.value?.meta?.context) {
    role.value.meta.context.expr = ''
    role.value.meta.context.resourceTypes = []
  }
})

const resourceTypes = [
  { value: 'corteza::compose:record', key: 'record' },
  { value: 'corteza::compose:module', key: 'module' },
  { value: 'corteza::compose:namespace', key: 'namespace' },
  { value: 'corteza::compose:page', key: 'page' },
  { value: 'corteza::automation:workflow', key: 'workflow' },
  { value: 'corteza::system:user', key: 'user' },
  { value: 'corteza::system:role', key: 'role' },
  { value: 'corteza::system:auth-client', key: 'authClient' },
]

// Offered as chips under the expression, where the role's scope has them
const ROLE_HINT_PATHS = [
  'user.email',
  'user.handle',
  'user.labels',
  'user.suspended',
  'userID',
  'memberOf',
  'resource.ownedBy',
  'resource.values',
]

const exprInput = ref(null)

const roleScope = computed(() => buildRoleScope(role.value?.meta?.context?.resourceTypes || []))

const pageTitle = computed(() => {
  return isEdit.value ? t('system.roles.editor.title.edit') : t('system.roles.editor.title.create')
})

const initialValues = computed(() => {
  return {
    name: role.value?.name || '',
    handle: role.value?.handle || '',
    description: role.value?.meta?.description || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.roles.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

// Methods
async function loadRole() {
  const roleID = route.params.roleID
  if (!roleID) {
    // Create new
    role.value = new system.Role({ meta: { context: { expr: '', resourceTypes: [] } } })
    memberIDs.value = new Set()
    initialMemberIDs.value = new Set()
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.roleRead({ roleID })
    role.value = new system.Role(raw)
    ownerProject.value = raw?.projectID || ''

    if (!role.value.meta.context) {
      role.value.meta.context = { expr: '', resourceTypes: [] }
    }

    isContextual.value = !!(
      role.value.meta.context.expr || role.value.meta.context.resourceTypes?.length
    )

    if (!isContextual.value && !role.value.isClosed) {
      // Load member IDs
      const membersResult = await $SystemAPI.roleMemberList({ roleID })
      const ids = new Set((membersResult?.set || membersResult || []).map(u => u.userID || u))
      memberIDs.value = ids
      initialMemberIDs.value = new Set(ids)
    } else {
      memberIDs.value = new Set()
      initialMemberIDs.value = new Set()
    }
    capture()
  } catch (e) {
    console.error('Failed to load role:', e)
    $toast.toastErrorHandler(t('notification.role.fetch.error'))(e)
    router.push({ name: 'system.roles' })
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

  if (isEdit.value && !role.value?.canUpdateRole) return

  saving.value = true
  try {
    const payload = {
      name: role.value.name,
      handle: role.value.handle,
      meta: role.value.meta,
      labels: role.value.labels,
    }

    if (isEdit.value) {
      payload.roleID = role.value.roleID
      pendingPayload = payload
      const raw = await conflict.run()
      if (!raw) return
      await applySavedRole(raw)
    } else {
      const created = await $SystemAPI.roleCreate(payload)
      $toast.toastSuccess(t('notification.role.create.success'))
      markSaved()
      router.push({
        name: 'system.roles.edit',
        params: { roleID: created.roleID },
      })
    }
  } catch (e) {
    console.error('Failed to save role:', e)
    $toast.toastErrorHandler(
      isEdit.value ? t('notification.role.update.error') : t('notification.role.create.error'),
    )(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved role: the stored version, the member sync, the baseline.
async function applySavedRole(raw) {
  role.value = new system.Role(raw)
  const roleID = role.value.roleID

  if (!isContextual.value) {
    const added = [...memberIDs.value].filter(id => !initialMemberIDs.value.has(id))
    const removed = [...initialMemberIDs.value].filter(id => !memberIDs.value.has(id))
    await Promise.all([
      ...added.map(userID => $SystemAPI.roleMemberAdd({ roleID, userID })),
      ...removed.map(userID => $SystemAPI.roleMemberRemove({ roleID, userID })),
    ])
    initialMemberIDs.value = new Set(memberIDs.value)
  } else if (initialMemberIDs.value.size > 0) {
    // A contextual role keeps no explicit members.
    const removed = [...initialMemberIDs.value]
    await Promise.all(removed.map(userID => $SystemAPI.roleMemberRemove({ roleID, userID })))
    initialMemberIDs.value = new Set()
  }

  // After the member sync, so the baseline covers the saved membership too.
  capture()

  $toast.toastSuccess(t('notification.role.update.success'))

  savedAt.value = new Date()
}

// Who else has this role open, for the topbar pill.
usePresence(
  () => (isEdit.value && role.value?.roleID ? [`corteza::system:role/${role.value.roleID}`] : []),
  { reload: loadRole },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the role was loaded with; another person's save
// in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => role.value?.updatedAt ?? role.value?.createdAt,
  save: updatedAt => $SystemAPI.roleUpdate({ ...pendingPayload, updatedAt }),
  reload: loadRole,
  inspect: async () => {
    const r = await $SystemAPI.roleRead({ roleID: role.value.roleID })
    return { updatedAt: r?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    await applySavedRole(await conflict.overwrite())
  } catch (e) {
    console.error('Failed to save role:', e)
    $toast.toastErrorHandler(t('notification.role.update.error'))(e)
  }
}

// A manual script is triggered by name; the bus knows whether it runs in the
// browser or inside Corredor.
async function handleScriptButton(button) {
  if (!$ScriptBus || !role.value) return

  try {
    await $ScriptBus.Dispatch(
      {
        ...system.RoleEvent(role.value),
        resourceType: button.resourceType,
        args: { role: role.value },
      },
      button.script,
    )
  } catch (e) {
    console.error('Automation script failed:', e)
    $toast.toastErrorHandler(t('notification.automation.scriptFailed'))(e)
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.roleDelete({ roleID: role.value.roleID })
    $toast.toastSuccess(t('notification.role.delete.success'))
    router.push({ name: 'system.roles' })
  } catch (e) {
    console.error('Failed to delete role:', e)
    $toast.toastErrorHandler(t('notification.role.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.roleUndelete({ roleID: role.value.roleID })
    await loadRole()
    $toast.toastSuccess(t('notification.role.restore.success'))
  } catch (e) {
    console.error('Failed to restore role:', e)
    $toast.toastErrorHandler(t('notification.role.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

function confirmArchive(event) {
  confirm.require({
    target: event.currentTarget,
    message: t('system.roles.editor.info.archiveConfirm'),
    header: t('system.roles.editor.info.archive'),
    icon: 'pi pi-box',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label: t('system.roles.editor.info.archive'), severity: 'warn', size: 'small' },
    accept: () => handleArchive(),
  })
}

function confirmUnarchive(event) {
  confirm.require({
    target: event.currentTarget,
    message: t('system.roles.editor.info.unarchiveConfirm'),
    header: t('system.roles.editor.info.unarchive'),
    icon: 'pi pi-box',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('system.roles.editor.info.unarchive'),
      severity: 'success',
      size: 'small',
    },
    accept: () => handleUnarchive(),
  })
}

async function handleArchive() {
  saving.value = true
  try {
    await $SystemAPI.roleArchive({ roleID: role.value.roleID })
    const raw = await $SystemAPI.roleRead({ roleID: role.value.roleID })
    role.value = new system.Role(raw)
    $toast.toastSuccess(t('notification.role.archive.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.role.archive.error'))(e)
  } finally {
    saving.value = false
  }
}

async function handleUnarchive() {
  saving.value = true
  try {
    await $SystemAPI.roleUnarchive({ roleID: role.value.roleID })
    const raw = await $SystemAPI.roleRead({ roleID: role.value.roleID })
    role.value = new system.Role(raw)
    $toast.toastSuccess(t('notification.role.unarchive.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.role.unarchive.error'))(e)
  } finally {
    saving.value = false
  }
}

watch(
  () => route.params.roleID,
  (newID, oldID) => {
    if (newID !== oldID) {
      loadRole()
    }
  },
)

onMounted(() => {
  loadRole()
})

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => role.value, { creating: () => !isEdit.value })
</script>
