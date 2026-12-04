<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ pageTitle }}</span>
  </Teleport>

  <!-- Loading -->
  <CLoadingState v-if="loading" fill />

  <!-- Form -->
  <Form
    v-else-if="userGroup"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? userGroup.meta?.short || userGroup.handle : pageTitle"
            :description="isEdit ? userGroup.meta?.description : ''"
            resource="system:user-group"
            :back-to="{ name: 'system.userGroups' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && userGroup.canGrant
                ? {
                    resource: `corteza::system:user-group/${userGroup.userGroupID}`,
                    title: userGroup.meta?.short || userGroup.handle || userGroup.userGroupID,
                    target: userGroup.meta?.short || userGroup.handle || userGroup.userGroupID,
                  }
                : null
            "
            :remove="
              isEdit && userGroup.canDeleteUserGroup && !userGroup.deletedAt
                ? {
                    label: $t('system.user-groups.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: userGroup.meta.short || userGroup.handle || userGroup.userGroupID,
                  }
                : null
            "
            :before-remove="noBlockers"
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && userGroup.canDeleteUserGroup && userGroup.deletedAt"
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
          :title="$t('system.user-groups.editor.info.title')"
          :description="$t('system.user-groups.editor.info.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              name="name"
              :label="$t('system.user-groups.editor.info.meta.short')"
              required
            >
              <InputText
                id="name"
                name="name"
                v-model="userGroup.meta.short"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.user-groups.editor.info.handle')">
              <InputText
                id="handle"
                name="handle"
                v-model="userGroup.handle"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              name="description"
              :label="$t('system.user-groups.editor.info.meta.description')"
              class="md:col-span-2"
            >
              <MarkdownTextarea
                id="description"
                :html="false"
                v-model="userGroup.meta.description"
                :rows="3"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('general.resourceLabels.field.label')"
              :description="$t('general.resourceLabels.field.help')"
              class="md:col-span-2"
            >
              <CInputLabel v-model="userGroup.labels" :disabled="!canEdit" />
            </CFormGroup>

            <!-- Parent hierarchy (non-root groups) -->
            <CFormGroup
              v-if="!userGroup.isRoot"
              :label="$t('system.user-groups.editor.info.parents.title')"
              class="md:col-span-2"
            >
              <template #actions>
                <Button
                  icon="pi pi-plus"
                  :label="$t('general.label.add')"
                  severity="secondary"
                  size="small"
                  @click="addParent"
                />
              </template>
              <p class="text-sm text-muted-color">
                {{ $t('system.user-groups.editor.info.parents.description') }}
              </p>
              <CFormList
                v-if="userGroup.config?.path"
                v-model="userGroup.config.path"
                :min-items="1"
                :empty-message="$t('system.user-groups.editor.info.parents.empty')"
                :columns="[
                  {
                    label: $t('system.user-groups.editor.info.parents.parent.label'),
                    tooltip: $t('system.user-groups.editor.info.parents.parent.tooltip'),
                    width: '1fr',
                  },
                  {
                    label: $t('system.user-groups.editor.info.parents.name.label'),
                    tooltip: $t('system.user-groups.editor.info.parents.name.tooltip'),
                    width: '1fr',
                  },
                ]"
                :disabled="!canEdit"
              >
                <template #row="{ item }">
                  <CInputUserGroup
                    v-model="item.selfID"
                    class="w-full"
                    :placeholder="$t('system.user-groups.editor.info.parents.parent.placeholder')"
                    :disabled="!canEdit"
                  />
                  <InputText
                    v-model="item.name"
                    :placeholder="$t('system.user-groups.editor.info.parents.name.placeholder')"
                    class="w-full"
                    :disabled="!canEdit"
                  />
                </template>
              </CFormList>
            </CFormGroup>
          </CFormSection>

          <CManualScriptButtons
            v-if="isEdit"
            resource-type="system:user-group"
            ui-page="user-group/editor"
            ui-slot="infoFooter"
            container-class="flex flex-wrap justify-end gap-2 mt-4"
            @click="handleScriptButton"
          />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="members"
          resource="system:user"
          :title="$t('system.user-groups.editor.members.title')"
          :description="$t('system.user-groups.editor.members.description')"
        >
          <UserGroupMembers :userGroup="userGroup" />
        </CEditorSection>

        <CEditorSection
          v-if="isEdit"
          id="roles"
          resource="system:role"
          :title="$t('system.user-groups.editor.roles.title')"
          :description="$t('system.user-groups.editor.roles.description')"
        >
          <UserGroupRoles :userGroupID="userGroup.userGroupID" />
        </CEditorSection>

        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <UserGroupDeleteBlocked
      v-model:visible="blocked.visible"
      :name="userGroup.meta.short || userGroup.handle || userGroup.userGroupID"
      :members="blocked.members"
      :child-groups="blocked.childGroups"
    />
  </Form>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { computed, inject, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import { components, useDraftGuard } from '@planetcrust/human-vue'
import UserGroupMembers from '@/sections/admin/components/UserGroup/UserGroupMembers.vue'
import UserGroupRoles from '@/sections/admin/components/UserGroup/UserGroupRoles.vue'
import UserGroupDeleteBlocked from '@/sections/admin/components/UserGroup/UserGroupDeleteBlocked.vue'
import { userGroupDeleteBlockers } from '@/sections/admin/components/UserGroup/deleteBlockers'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputLabel,
  CInputUserGroup,
  CLoadingState,
  CManualScriptButtons,
  CNotice,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $ScriptBus = inject('$ScriptBus', null)

async function handleScriptButton(button) {
  if (!$ScriptBus || !userGroup.value) return

  try {
    await $ScriptBus.Dispatch(
      {
        ...system.SystemEvent(),
        resourceType: button.resourceType,
        args: { userGroup: userGroup.value },
      },
      button.script,
    )
  } catch (e) {
    console.error('Automation script failed:', e)
    $toast.toastErrorHandler(t('notification.automation.scriptFailed'))(e)
  }
}

// State
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const checkingDelete = ref(false)
const blocked = reactive({ visible: false, members: 0, childGroups: 0 })
const userGroup = ref(null)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: userGroup,
  busy: () => saving.value || deleting.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)

// Computed
const isEdit = computed(() => !!route.params.userGroupID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!userGroup.value?.canUpdateUserGroup)

const pageTitle = computed(() => {
  return isEdit.value
    ? t('system.user-groups.editor.title.edit')
    : t('system.user-groups.editor.title.create')
})

const initialValues = computed(() => {
  return {
    name: userGroup.value?.meta?.short || '',
    handle: userGroup.value?.handle || '',
  }
})

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [{ message: t('system.user-groups.editor.info.invalid-handle-characters') }]
  }

  return { errors }
})

// Parent hierarchy management
function addParent() {
  if (!userGroup.value.config) userGroup.value.config = { path: [] }
  if (!userGroup.value.config.path) userGroup.value.config.path = []
  userGroup.value.config.path.push({ selfID: '', name: '' })
}

// Methods
async function loadUserGroup() {
  const userGroupID = route.params.userGroupID
  if (!userGroupID) {
    userGroup.value = new system.UserGroup({})
    try {
      const result = await $SystemAPI.userGroupList({ limit: 100 })
      const groups = result?.set || []
      const defaultGroup = groups.find(g => g.handle === 'default-root' || g.isRoot) || groups[0]
      if (defaultGroup) {
        userGroup.value.config = { path: [{ selfID: defaultGroup.userGroupID, name: '' }] }
      }
    } catch {
      // silent — user can pick manually
    }
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.userGroupRead({ userGroupID })
    userGroup.value = new system.UserGroup(raw)
    capture()
  } catch (e) {
    console.error('Failed to load user group:', e)
    $toast.toastErrorHandler(t('notification.userGroup.fetch.error'))(e)
    router.push({ name: 'system.userGroups' })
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

  if (isEdit.value && !userGroup.value?.canUpdateUserGroup) return

  saving.value = true
  try {
    const payload = {
      handle: userGroup.value.handle,
      meta: userGroup.value.meta,
      config: userGroup.value.config,
      labels: userGroup.value.labels,
    }

    if (isEdit.value) {
      payload.userGroupID = userGroup.value.userGroupID
      const raw = await $SystemAPI.userGroupUpdate(payload)
      userGroup.value = new system.UserGroup(raw)
      capture()
      $toast.toastSuccess(t('notification.userGroup.update.success'))
      savedAt.value = new Date()
    } else {
      const created = await $SystemAPI.userGroupCreate(payload)
      $toast.toastSuccess(t('notification.userGroup.create.success'))
      markSaved()
      router.push({
        name: 'system.userGroups.edit',
        params: { userGroupID: created.userGroupID },
      })
    }
  } catch (e) {
    console.error('Failed to save user group:', e)
    $toast.toastErrorHandler(
      isEdit.value
        ? t('notification.userGroup.update.error')
        : t('notification.userGroup.create.error'),
    )(e)
  } finally {
    saving.value = false
  }
}

// Whether the group can be deleted: without members and child groups; else
// the blocked dialog says what holds it.
async function noBlockers() {
  checkingDelete.value = true
  try {
    const { members, childGroups } = await userGroupDeleteBlockers(
      $SystemAPI,
      userGroup.value.userGroupID,
    )
    if (members || childGroups) {
      Object.assign(blocked, { visible: true, members, childGroups })
      return false
    }
  } catch {
    // counting failed; the server still refuses a delete it cannot take
  } finally {
    checkingDelete.value = false
  }
  return true
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.userGroupDelete({ userGroupID: userGroup.value.userGroupID })
    $toast.toastSuccess(t('notification.userGroup.delete.success'))
    router.push({ name: 'system.userGroups' })
  } catch (e) {
    console.error('Failed to delete user group:', e)
    $toast.toastErrorHandler(t('notification.userGroup.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.userGroupUndelete({ userGroupID: userGroup.value.userGroupID })
    await loadUserGroup()
    $toast.toastSuccess(t('notification.userGroup.restore.success'))
  } catch (e) {
    console.error('Failed to restore user group:', e)
    $toast.toastErrorHandler(t('notification.userGroup.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

watch(
  () => route.params.userGroupID,
  (newID, oldID) => {
    if (newID !== oldID) {
      loadUserGroup()
    }
  },
)

onMounted(() => {
  loadUserGroup()
})
</script>
