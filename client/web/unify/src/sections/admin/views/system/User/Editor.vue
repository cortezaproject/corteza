<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="user"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="headerTitle"
            :description="headerDescription"
            resource="system:user"
            :back-to="{ name: 'system.users' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && user.canGrant
                ? {
                    resource: `corteza::system:user/${user.userID}`,
                    title: user.name || user.handle || user.email || user.userID,
                    target: user.name || user.handle || user.email || user.userID,
                  }
                : null
            "
            :remove="
              isEdit && user.canDeleteUser && !user.deletedAt
                ? {
                    label: $t('system.users.editor.info.delete'),
                    message: $t('system.users.editor.info.deleteConfirm'),
                    header: user.name || user.handle || user.email || user.userID,
                  }
                : null
            "
            :scripts="isEdit ? { resourceType: 'system:user', uiPage: 'user/editor' } : null"
            @remove="handleDelete"
            @script="handleScriptButton"
          >
            <template v-if="isEdit" #tile>
              <CAvatar
                :name="user.name || user.email || user.handle || ''"
                :src="userAvatarSrc($SystemAPI.baseURL, user)"
                :color="userAvatarColors(user).color"
                :bg-color="userAvatarColors(user).bgColor"
                tooltip=""
                size="lg"
                :lift="false"
                class="shrink-0"
              />
            </template>
            <template v-if="isEdit" #status>
              <CPill v-if="userState" :tone="USER_STATE_TONE[userState]" data-testid="user-state">
                {{ $t(`general.resourceList.state.${userState}`) }}
              </CPill>
              <CPill v-if="!user.emailConfirmed" tone="amber" data-testid="user-email-unconfirmed">
                {{ $t('system.users.list.unconfirmed') }}
              </CPill>
            </template>
            <template v-if="isEdit">
              <Button
                v-if="canConfirmEmail"
                :label="$t('system.users.editor.info.confirmEmail')"
                icon="pi pi-check-circle"
                severity="secondary"
                size="small"
                outlined
                :loading="confirmingEmail"
                data-testid="user-confirm-email"
                @click="handleConfirmEmail"
              />
              <Button
                v-if="canSendInvite"
                :label="$t('system.users.editor.info.sendInvite')"
                icon="pi pi-send"
                severity="secondary"
                size="small"
                outlined
                :loading="sendingInvite"
                data-testid="user-send-invite"
                @click="handleSendInvite"
              />
              <Button
                v-if="canSetPassword"
                :label="$t('system.users.editor.password.set')"
                icon="pi pi-key"
                severity="secondary"
                size="small"
                outlined
                @click="passwordDialogVisible = true"
              />
              <Button
                v-if="canImpersonate"
                :label="$t('system.users.editor.info.impersonate')"
                icon="pi pi-user"
                severity="secondary"
                size="small"
                outlined
                data-testid="user-impersonate"
                @click="confirmImpersonate"
              />
            </template>
            <template v-if="isEdit" #end>
              <span
                v-if="user.canUpdateUser"
                v-tooltip.bottom="
                  isSelf ? $t('system.users.editor.info.revokeOwnSessionsDisabled') : null
                "
                class="inline-flex"
              >
                <Button
                  :label="$t('system.users.editor.info.revokeAllSession')"
                  icon="pi pi-sign-out"
                  severity="secondary"
                  size="small"
                  outlined
                  :disabled="revoking || isSelf"
                  @click="confirmRevokeSessions"
                />
              </span>
              <Button
                v-if="!user.suspendedAt && user.canSuspendUser"
                :label="$t('system.users.editor.info.suspend')"
                icon="pi pi-pause"
                severity="secondary"
                size="small"
                outlined
                :disabled="suspending"
                @click="confirmSuspend"
              />
              <Button
                v-else-if="user.suspendedAt && user.canUnsuspendUser"
                :label="$t('system.users.editor.info.unsuspend')"
                icon="pi pi-play"
                severity="secondary"
                size="small"
                outlined
                :disabled="suspending"
                @click="confirmUnsuspend"
              />
            </template>
            <template #save>
              <Button
                v-if="isEdit && user.canDeleteUser && user.deletedAt"
                :label="$t('general.label.restore')"
                icon="pi pi-replay"
                severity="warn"
                size="small"
                outlined
                :loading="restoring"
                :disabled="saving"
                data-test-id="editor-restore"
                @click="handleRestore"
              />
              <Button
                v-else-if="canEdit"
                type="submit"
                :label="$t('general.label.save')"
                icon="pi pi-check"
                size="small"
                :loading="saving"
                :disabled="!isDirty()"
                data-test-id="editor-save"
              />
            </template>
          </CEditorToolbar>
        </template>

        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('system.users.editor.info.title')"
          :description="$t('system.users.editor.info.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="email" :label="$t('system.users.editor.info.email')" required>
              <InputText
                id="email"
                name="email"
                v-model="user.email"
                type="email"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup name="name" :label="$t('system.users.editor.info.name')">
              <InputText id="name" name="name" v-model="user.name" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.users.editor.info.handle')">
              <InputText id="handle" name="handle" v-model="user.handle" :disabled="!canEdit" />
            </CFormGroup>

            <CFormGroup name="userGroupID" :label="$t('system.users.editor.info.userGroup.label')">
              <CInputUserGroup
                id="userGroupID"
                v-model="user.userGroupID"
                :clearable="false"
                class="w-full"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel v-model="user.labels" :disabled="!canEdit" />
            </CFormGroup>
          </CFormSection>

          <!-- Corredor scripts bound to this slot of the user editor -->
          <CManualScriptButtons
            v-if="isEdit"
            resource-type="system:user"
            ui-page="user/editor"
            ui-slot="infoFooter"
            container-class="flex flex-wrap justify-end gap-2 mt-4"
            @click="handleScriptButton"
          />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="security"
          icon="pi pi-shield"
          :title="$t('system.users.editor.security.title')"
          :description="$t('system.users.editor.security.description')"
        >
          <UserSecurity
            :user="user"
            @script="handleScriptButton"
            :disabled="!canEdit"
            @update:mfa="(key, val) => (user.meta.securityPolicy.mfa[key] = val)"
          />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="roles"
          resource="system:role"
          :title="$t('system.users.editor.roles.title')"
          :description="$t('system.users.editor.roles.description')"
        >
          <UserRoles
            :user="user"
            v-model:membershipIDs="membershipIDs"
            :initialMembershipIDs="initialMembershipIDs"
            :disabled="!canEdit"
          />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="avatar"
          icon="pi pi-image"
          :title="$t('system.users.editor.avatar.title')"
          :description="$t('system.users.editor.avatar.description')"
        >
          <UserAvatar :user="user" :disabled="!canEdit" @update:user="u => (user = u)" />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="externalAuth"
          icon="pi pi-link"
          :title="$t('system.users.editor.externalAuth.title')"
          :description="$t('system.users.editor.externalAuth.description')"
        >
          <UserExternalAuth
            ref="externalAuthRef"
            :userID="user.userID"
            :user-label="user.name || user.handle || user.email || user.userID"
          />
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.user')"
      :conflict="conflict.conflict.value"
      :busy="conflict.busy.value"
      @keep="conflict.keepEditing()"
      @overwrite="handleOverwrite"
      @reload="conflict.reload()"
    />
  </Form>

  <UserPasswordDialog
    v-if="canSetPassword"
    v-model:visible="passwordDialogVisible"
    :user="user"
    @saved="externalAuthRef?.loadCredentials()"
  />
</template>

<script setup>
import { useHandleFromName } from '@/utils/useHandleFromName'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system, NoID } from '@planetcrust/human-js'
import {
  components,
  resourceState,
  useDraftGuard,
  useUserStore,
  useAgentScreen,
  useSaveConflict,
  usePresence,
  userAvatarColors,
  userAvatarSrc,
} from '@planetcrust/human-vue'
import { useConfirm } from 'primevue/useconfirm'
import { authPolicy } from '../../../../project/config/authPolicy'

const {
  CAvatar,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputLabel,
  CInputUserGroup,
  CLoadingState,
  CManualScriptButtons,
  CNotice,
  CPill,
  CSaveConflictDialog,
  CViewContainer,
} = components

import UserSecurity from '@/sections/admin/components/User/UserSecurity.vue'
import UserPasswordDialog from '@/sections/admin/components/User/UserPasswordDialog.vue'
import UserRoles from '@/sections/admin/components/User/UserRoles.vue'
import UserAvatar from '@/sections/admin/components/User/UserAvatar.vue'
import UserExternalAuth from '@/sections/admin/components/User/UserExternalAuth.vue'
import { useImpersonate } from '@/utils/impersonate'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const confirm = useConfirm()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth')
const $ScriptBus = inject('$ScriptBus', null)
const userStore = useUserStore()
const impersonate = useImpersonate()

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const suspending = ref(false)
const revoking = ref(false)
const user = ref(null)

// What the Assistant sees of the user being edited.
useAgentScreen(() => {
  const u = user.value
  if (!u) return null
  return {
    kind: 'user',
    userID: u.userID && u.userID !== '0' ? u.userID : undefined,
    name: u.name || undefined,
    email: u.email || undefined,
    suspended: !!u.suspendedAt || undefined,
  }
})
const confirmingEmail = ref(false)
const sendingInvite = ref(false)
const { capture, adopt, markSaved, isDirty } = useDraftGuard({
  draft: user,
  busy: () => saving.value || deleting.value,
  extra: () => [...membershipIDs.value].sort(),
})
const externalAuthRef = ref(null)
const passwordDialogVisible = ref(false)
// When this screen last saved the user, for the header.
const savedAt = ref(null)

const initialMembershipIDs = ref(new Set())
const membershipIDs = ref(new Set())

// Computed
const isEdit = computed(() => !!route.params.userID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!user.value?.canUpdateUser)

// The server refuses a password for a system user.
const canSetPassword = computed(
  () => isEdit.value && !!user.value?.canUpdateUser && user.value?.kind !== 'sys',
)

// Whether password sign-in is on, from the current settings; one that cannot
// be read counts as on.
const passwordSignIn = ref(false)

// An invitation link sets a password, so the server sends none while password
// sign-in is off.
const canSendInvite = computed(() => canSetPassword.value && passwordSignIn.value)

const canConfirmEmail = computed(
  () => isEdit.value && !!user.value?.canUpdateUser && !user.value?.emailConfirmed,
)

// The same tag and colours the user list shows for a row in that state.
const USER_STATE_TONE = { deleted: 'negative', suspended: 'neutral' }
const userState = computed(() => resourceState(user.value))

const isSelf = computed(() => !!user.value && $Auth?.user?.userID === user.value.userID)

// The server refuses yourself, inactive and system users, and a session that
// is itself impersonating.
const canImpersonate = computed(
  () =>
    isEdit.value &&
    !!user.value?.canImpersonateUser &&
    !isSelf.value &&
    !userState.value &&
    user.value?.kind !== 'sys' &&
    impersonate.available(),
)

const pageTitle = computed(() => {
  return isEdit.value ? t('system.users.editor.title.edit') : t('system.users.editor.title.create')
})

const headerTitle = computed(() =>
  isEdit.value ? user.value?.name || user.value?.email || '' : pageTitle.value,
)

const headerDescription = computed(() => {
  if (!isEdit.value) return ''
  return user.value?.name ? user.value?.email || '' : user.value?.handle || ''
})

const initialValues = computed(() => {
  return {
    email: user.value?.email || '',
    name: user.value?.name || '',
    handle: user.value?.handle || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.email || values.email.trim().length === 0) {
    errors.email = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.users.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

// Methods
async function loadUser() {
  const userID = route.params.userID
  if (!userID) {
    // Create new
    user.value = new system.User({})
    initialMembershipIDs.value = new Set()
    membershipIDs.value = new Set()

    await ensureUserGroup()

    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.userRead({ userID })
    user.value = new system.User(raw)

    await ensureUserGroup()

    // Load initial roles if editing
    const memRes = await $SystemAPI.userMembershipList({ userID })
    const ids = Array.isArray(memRes) ? memRes : (memRes.set || []).map(m => m.roleID)
    initialMembershipIDs.value = new Set(ids)
    membershipIDs.value = new Set(ids)
    capture()
  } catch (e) {
    console.error('Failed to load user:', e)
    $toast.toastErrorHandler(t('notification.user.fetch.error'))(e)
    router.push({ name: 'system.users' })
  } finally {
    loading.value = false
  }
}

// ensureUserGroup keeps the user's group when it exists and is not deleted,
// and puts the default group in its place otherwise.
async function ensureUserGroup() {
  if (await isLiveUserGroup(user.value.userGroupID)) return
  await fetchDefaultUserGroup()
}

async function isLiveUserGroup(userGroupID) {
  if (!userGroupID || userGroupID === NoID) return false
  try {
    const group = await $SystemAPI.userGroupRead({ userGroupID })
    return !group.deletedAt
  } catch {
    return false
  }
}

async function fetchDefaultUserGroup() {
  try {
    const { set = [] } = await $SystemAPI.userGroupList({ limit: 100 })
    // The group the server places a new user in
    const defaultGroup = set.find(g => g.isDefault)

    if (defaultGroup) {
      user.value.userGroupID = defaultGroup.userGroupID
    }
  } catch (e) {
    console.warn('Silent fail fetching default user group', e)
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

  if (isEdit.value && !user.value?.canUpdateUser) return

  saving.value = true
  try {
    const payload = {
      email: user.value.email,
      name: user.value.name,
      handle: user.value.handle,
      userGroupID: user.value.userGroupID || '0',
      meta: user.value.meta, // To save MFA toggles!
      labels: user.value.labels,
    }

    if (isEdit.value) {
      payload.userID = user.value.userID
      pendingPayload = payload
      const raw = await conflict.run()
      if (!raw) return
      await applySavedUser(raw)
    } else {
      const created = await $SystemAPI.userCreate(payload)
      // Set the user instance to the newly created user to immediately populate the userID
      // preventing components like UserExternalAuth from fetching with an invalid ID
      // during the router transition.
      user.value = new system.User(created)
      userStore.storeUsers([user.value])
      toastCreated(created)
      markSaved()
      router.push({
        name: 'system.users.edit',
        params: { userID: created.userID },
      })
    }
  } catch (e) {
    console.error('Failed to save user:', e)
    $toast.toastErrorHandler(
      isEdit.value ? t('notification.user.update.error') : t('notification.user.create.error'),
    )(e)
  } finally {
    saving.value = false
  }
}

// A new user's toast says what became of the invitation email, when the
// creation sent one.
function toastCreated(created) {
  const title = t('notification.user.create.success')
  if (created.invite === 'sent') {
    $toast.toastSuccess(t('notification.user.invite.success', { email: created.email }), title)
  } else if (created.invite === 'failed') {
    $toast.toastWarning(t('notification.user.invite.createdNotSent'), title)
  } else {
    $toast.toastSuccess(title)
  }
}

// What follows a saved user: the stored version, the role sync, the baseline.
async function applySavedUser(raw) {
  user.value = new system.User(raw)
  userStore.storeUsers([user.value])

  const userID = user.value.userID
  const rolesToAdd = [...membershipIDs.value].filter(id => !initialMembershipIDs.value.has(id))
  const rolesToRemove = [...initialMembershipIDs.value].filter(id => !membershipIDs.value.has(id))

  for (const roleID of rolesToAdd) {
    await $SystemAPI.roleMemberAdd({ roleID, userID })
  }
  for (const roleID of rolesToRemove) {
    await $SystemAPI.roleMemberRemove({ roleID, userID })
  }
  initialMembershipIDs.value = new Set(membershipIDs.value)

  // After the role sync, so the baseline covers the saved memberships too.
  capture()
  savedAt.value = new Date()

  $toast.toastSuccess(t('notification.user.update.success'))
}

// Who else has this user open, for the topbar pill.
usePresence(
  () => (isEdit.value && user.value?.userID ? [`corteza::system:user/${user.value.userID}`] : []),
  { reload: loadUser },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the user was loaded with; another person's save
// in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => user.value?.updatedAt ?? user.value?.createdAt,
  save: updatedAt => $SystemAPI.userUpdate({ ...pendingPayload, updatedAt }),
  reload: loadUser,
  inspect: async () => {
    const u = await $SystemAPI.userRead({ userID: user.value.userID })
    return { updatedAt: u?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    await applySavedUser(await conflict.overwrite())
  } catch (e) {
    console.error('Failed to save user:', e)
    $toast.toastErrorHandler(t('notification.user.update.error'))(e)
  }
}

// A manual script is triggered by name; the bus knows whether it runs in the
// browser or inside Corredor.
async function handleScriptButton(button) {
  if (!$ScriptBus || !user.value) return

  try {
    await $ScriptBus.Dispatch(
      {
        ...system.UserEvent(user.value),
        resourceType: button.resourceType,
        args: { user: user.value },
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
    await $SystemAPI.userDelete({ userID: user.value.userID })
    userStore.removeUsers(user.value.userID)
    $toast.toastSuccess(t('notification.user.delete.success'))
    router.push({ name: 'system.users' })
  } catch (e) {
    console.error('Failed to delete user:', e)
    $toast.toastErrorHandler(t('notification.user.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.userUndelete({ userID: user.value.userID })
    await loadUser()
    userStore.storeUsers([user.value])
    $toast.toastSuccess(t('notification.user.restore.success'))
  } catch (e) {
    console.error('Failed to restore user:', e)
    $toast.toastErrorHandler(t('notification.user.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

async function handleSuspend() {
  suspending.value = true
  try {
    await $SystemAPI.userSuspend({ userID: user.value.userID })
    const raw = await $SystemAPI.userRead({ userID: user.value.userID })
    user.value = new system.User(raw)
    userStore.storeUsers([user.value])
    $toast.toastSuccess(t('notification.user.suspend.success'))
  } catch (e) {
    console.error('Failed to suspend user:', e)
    $toast.toastErrorHandler(t('notification.user.suspend.error'))(e)
  } finally {
    suspending.value = false
  }
}

function confirmSuspend(event) {
  confirm.require({
    target: event.currentTarget,
    message: t('system.users.editor.info.suspendConfirm'),
    header: t('system.users.editor.info.suspend'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('system.users.editor.info.suspend'),
      severity: 'danger',
      size: 'small',
    },
    accept: () => {
      handleSuspend()
    },
  })
}

async function handleUnsuspend() {
  suspending.value = true
  try {
    await $SystemAPI.userUnsuspend({ userID: user.value.userID })
    const raw = await $SystemAPI.userRead({ userID: user.value.userID })
    user.value = new system.User(raw)
    userStore.storeUsers([user.value])
    $toast.toastSuccess(t('notification.user.unsuspend.success'))
  } catch (e) {
    console.error('Failed to unsuspend user:', e)
    $toast.toastErrorHandler(t('notification.user.unsuspend.error'))(e)
  } finally {
    suspending.value = false
  }
}

function confirmUnsuspend(event) {
  confirm.require({
    target: event.currentTarget,
    message: t('system.users.editor.info.unsuspendConfirm'),
    header: t('system.users.editor.info.unsuspend'),
    icon: 'pi pi-info-circle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('system.users.editor.info.unsuspend'),
      severity: 'success',
      size: 'small',
    },
    accept: () => {
      handleUnsuspend()
    },
  })
}

// Stored at once, outside the form's Save; the new stamp keeps a later Save
// from reading as a conflict.
// Emails the user a link to set a password and sign in.
async function handleSendInvite() {
  sendingInvite.value = true
  try {
    await $SystemAPI.userSendInvite({ userID: user.value.userID })
    $toast.toastSuccess(t('notification.user.invite.success', { email: user.value.email }))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.user.invite.error'))(e)
  } finally {
    sendingInvite.value = false
  }
}

async function handleConfirmEmail() {
  confirmingEmail.value = true
  try {
    const saved = await $SystemAPI.userPartialUpdate(
      { userID: user.value.userID },
      { data: [{ op: 'replace', path: '/emailConfirmed', value: true }] },
    )
    adopt(u => {
      u.emailConfirmed = true
      if (saved?.updatedAt) u.updatedAt = saved.updatedAt
    })
    userStore.storeUsers([user.value])
    $toast.toastSuccess(t('notification.user.emailConfirm.success'))
  } catch (e) {
    console.error('Failed to confirm email:', e)
    $toast.toastErrorHandler(t('notification.user.emailConfirm.error'))(e)
  } finally {
    confirmingEmail.value = false
  }
}

async function handleRevokeSessions() {
  revoking.value = true
  try {
    await $SystemAPI.userSessionsRemove({ userID: user.value.userID })
    $toast.toastSuccess(t('notification.user.sessionsRevoke.success'))
  } catch (e) {
    console.error('Failed to revoke sessions:', e)
    $toast.toastErrorHandler(t('notification.user.sessionsRevoke.error'))(e)
  } finally {
    revoking.value = false
  }
}

function confirmRevokeSessions(event) {
  confirm.require({
    target: event.currentTarget,
    message: t('system.users.editor.info.revokeAllSession') + '?',
    header: t('system.users.editor.info.revokeAllSession'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('system.users.editor.info.revokeAllSession'),
      severity: 'warn',
      size: 'small',
    },
    accept: () => {
      handleRevokeSessions()
    },
  })
}

function confirmImpersonate(event) {
  impersonate.confirmStart(event, {
    userID: user.value.userID,
    label: user.value.name || user.value.email || user.value.handle,
  })
}

watch(
  () => route.params.userID,
  (newID, oldID) => {
    if (newID !== oldID) {
      loadUser()
    }
  },
)

onMounted(() => {
  loadUser()
  $SystemAPI
    .settingsCurrent()
    .then(c => (passwordSignIn.value = authPolicy(c).password))
    .catch(() => (passwordSignIn.value = true))
})

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => user.value, { creating: () => !isEdit.value })
</script>
