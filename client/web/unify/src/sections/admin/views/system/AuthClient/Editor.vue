<template>
  <Teleport to="#topbar-title" defer>
    <TopbarTile v-bind="topbarTile" />
    <span>{{ pageTitle }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <Form
    v-else-if="authClient"
    :resolver="resolver"
    :initialValues="initialValues"
    @submit="handleSubmit"
    class="flex flex-col h-full"
  >
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="isEdit ? authClient.meta?.name || authClient.handle : pageTitle"
            :description="isEdit ? authClient.meta?.description : ''"
            resource="system:auth-client"
            :back-to="{ name: 'system.authClients' }"
            :saved-at="savedAt"
            :dirty="isDirty()"
            :permissions="
              isEdit && authClient.canGrant
                ? {
                    resource: `corteza::system:auth-client/${authClient.authClientID}`,
                    title: authClient.meta?.name || authClient.handle || authClient.authClientID,
                    target: authClient.meta?.name || authClient.handle || authClient.authClientID,
                  }
                : null
            "
            :remove="
              isEdit && authClient.canDeleteAuthClient && !authClient.deletedAt
                ? {
                    label: $t('system.authclients.editor.info.delete'),
                    message: $t('general.confirm.delete'),
                    header: authClient.meta?.name || authClient.handle,
                  }
                : null
            "
            @remove="handleDelete"
          >
            <template #save>
              <Button
                v-if="isEdit && authClient.canDeleteAuthClient && authClient.deletedAt"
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

        <!-- Info -->
        <CEditorSection
          id="info"
          icon="pi pi-info-circle"
          :title="$t('system.authclients.editor.info.title')"
          :description="$t('system.authclients.editor.info.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup name="name" :label="$t('system.authclients.editor.info.name')" required>
              <InputText
                id="name"
                name="name"
                autocomplete="off"
                v-model="authClient.meta.name"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup name="handle" :label="$t('system.authclients.editor.info.handle.label')">
              <InputText
                id="handle"
                name="handle"
                autocomplete="off"
                v-model="authClient.handle"
                :disabled="!canEdit"
              />
            </CFormGroup>
            <ItemTileInput
              :icon="authClient.meta.icon"
              :color="authClient.meta.color"
              :disabled="!canEdit"
              @update:icon="authClient.meta.icon = $event || undefined"
              @update:color="authClient.meta.color = $event || undefined"
            />

            <CFormGroup
              :label="$t('system.authclients.editor.info.redirectURI')"
              class="md:col-span-2"
            >
              <template #actions>
                <Button
                  :label="$t('general.label.add')"
                  icon="pi pi-plus"
                  severity="secondary"
                  size="small"
                  :disabled="!canEdit"
                  @click="addURI"
                />
              </template>
              <CFormList
                v-model="redirectURIs"
                :empty-message="$t('system.authclients.editor.info.redirectURIEmpty')"
                :columns="[{ label: $t('system.authclients.editor.info.uri'), width: '1fr' }]"
                @change="syncRedirectURIs"
                :disabled="!canEdit"
              >
                <template #row="{ index }">
                  <InputText
                    v-model="redirectURIs[index]"
                    size="small"
                    class="w-full"
                    :placeholder="$t('system.authclients.editor.info.redirectURIPlaceholder')"
                    @update:modelValue="syncRedirectURIs"
                    :disabled="!canEdit"
                  />
                </template>
              </CFormList>
            </CFormGroup>

            <CFormGroup v-if="isEdit" :label="$t('system.authclients.editor.info.clientID')">
              <InputGroup>
                <InputText
                  :value="authClient.authClientID"
                  readonly
                  autocomplete="off"
                  :class="READONLY_FIELD"
                  data-test-id="auth-client-id"
                />
                <Button
                  icon="pi pi-copy"
                  severity="secondary"
                  outlined
                  v-tooltip.bottom="$t('system.authclients.editor.info.tooltip.copy-client-id')"
                  :aria-label="$t('system.authclients.editor.info.tooltip.copy-client-id')"
                  data-test-id="auth-client-id-copy"
                  @click="copyClientID"
                />
              </InputGroup>
            </CFormGroup>

            <CFormGroup v-if="isEdit" :label="$t('system.authclients.editor.info.secret')">
              <div class="flex items-center gap-2">
                <InputGroup class="flex-1">
                  <InputText
                    :value="secretVisible ? secret : '••••••••••••••••'"
                    readonly
                    :class="READONLY_FIELD"
                    :type="secretVisible ? 'text' : 'password'"
                    autocomplete="new-password"
                    :disabled="!canEdit"
                    data-test-id="auth-client-secret"
                  />
                  <Button
                    :icon="secretVisible ? 'pi pi-eye-slash' : 'pi pi-eye'"
                    severity="secondary"
                    outlined
                    v-tooltip.bottom="$t(secretToggleLabel)"
                    :aria-label="$t(secretToggleLabel)"
                    data-test-id="auth-client-secret-toggle"
                    @click="secretVisible ? hideSecret() : showSecret()"
                  />
                  <Button
                    icon="pi pi-copy"
                    severity="secondary"
                    outlined
                    v-tooltip.bottom="
                      $t('system.authclients.editor.info.tooltip.copy-client-secret')
                    "
                    :aria-label="$t('system.authclients.editor.info.tooltip.copy-client-secret')"
                    data-test-id="auth-client-secret-copy"
                    @click="copySecret"
                  />
                </InputGroup>
                <Button
                  icon="pi pi-refresh"
                  severity="warn"
                  outlined
                  v-tooltip.bottom="$t('system.authclients.editor.info.tooltip.regenerate-secret')"
                  :aria-label="$t('system.authclients.editor.info.tooltip.regenerate-secret')"
                  data-test-id="auth-client-secret-regenerate"
                  @click="confirmRegenerateSecret"
                />
              </div>
            </CFormGroup>

            <CInputChoices
              v-model="authClient.validGrant"
              :label="$t('system.authclients.editor.info.validGrant')"
              :options="grantOptions"
              :disabled="!canEdit"
              input-id="grant"
            />

            <CFormGroup :label="$t('system.authclients.editor.info.scope')">
              <div class="flex flex-col gap-2">
                <CCheckbox
                  v-model="scopeProfile"
                  input-id="scope-profile"
                  :label="$t('system.authclients.editor.info.profile')"
                  :disabled="!canEdit"
                />
                <CCheckbox
                  v-model="scopeApi"
                  input-id="scope-api"
                  :label="$t('system.authclients.editor.info.api')"
                  :disabled="!canEdit"
                />
                <CCheckbox
                  v-model="scopeOpenid"
                  input-id="scope-openid"
                  :label="$t('system.authclients.editor.info.openid')"
                  :disabled="!canEdit"
                />
                <CCheckbox
                  v-model="scopeDiscovery"
                  input-id="scope-discovery"
                  :label="$t('system.authclients.editor.info.discovery')"
                  :disabled="!canEdit"
                />
              </div>
            </CFormGroup>

            <CFormGroup
              :label="$t('system.authclients.editor.info.validFrom')"
              :description="$t('system.authclients.editor.info.validFromDescription')"
            >
              <CInputDateTime
                v-model="authClient.validFrom"
                value-type="date"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.authclients.editor.info.expiresAt')"
              :description="$t('system.authclients.editor.info.expiresAtDescription')"
            >
              <CInputDateTime
                v-model="authClient.expiresAt"
                value-type="date"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="authClient.enabled"
              :label="$t('system.authclients.editor.info.enabled.label')"
              :description="$t('system.authclients.editor.info.enabled.description')"
              :disabled="!canEdit"
            />

            <CInputToggleCard
              v-model="authClient.trusted"
              :label="$t('system.authclients.editor.info.trusted.label')"
              :description="$t('system.authclients.editor.info.trusted.description')"
              :disabled="!canEdit"
            />
          </CFormSection>
        </CEditorSection>

        <!-- Security -->
        <CEditorSection
          id="security"
          icon="pi pi-shield"
          :title="$t('system.authclients.editor.tabs.security')"
          :description="$t('system.authclients.editor.tabs.securityDescription')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              :label="$t('system.authclients.editor.info.security.permittedRoles.label')"
              :description="
                $t('system.authclients.editor.info.security.permittedRoles.description')
              "
            >
              <CInputRole
                :placeholder="$t('system.authclients.editor.info.security.selectRole')"
                clear-on-select
                filter-context-roles
                @select="role => addRoleToList('permittedRoles', role)"
                :disabled="!canEdit"
              />
              <CFormItemList
                :items="permittedRoles"
                item-key="roleID"
                @remove="role => removeRoleFromList('permittedRoles', role)"
                :disabled="!canEdit"
              >
                <template #default="{ item }">
                  <span class="text-muted-color font-medium">
                    {{ item.name || item.handle || item.roleID }}
                  </span>
                </template>
              </CFormItemList>
            </CFormGroup>

            <CFormGroup
              :label="$t('system.authclients.editor.info.security.prohibitedRoles.label')"
              :description="
                $t('system.authclients.editor.info.security.prohibitedRoles.description')
              "
            >
              <CInputRole
                :placeholder="$t('system.authclients.editor.info.security.selectRole')"
                clear-on-select
                filter-context-roles
                @select="role => addRoleToList('prohibitedRoles', role)"
                :disabled="!canEdit"
              />
              <CFormItemList
                :items="prohibitedRoles"
                item-key="roleID"
                @remove="role => removeRoleFromList('prohibitedRoles', role)"
                :disabled="!canEdit"
              >
                <template #default="{ item }">
                  <span class="text-muted-color font-medium">
                    {{ item.name || item.handle || item.roleID }}
                  </span>
                </template>
              </CFormItemList>
            </CFormGroup>

            <CFormGroup
              :label="$t('system.authclients.editor.info.security.forcedRoles.label')"
              :description="$t('system.authclients.editor.info.security.forcedRoles.description')"
            >
              <CInputRole
                :placeholder="$t('system.authclients.editor.info.security.selectRole')"
                clear-on-select
                filter-context-roles
                @select="role => addRoleToList('forcedRoles', role)"
                :disabled="!canEdit"
              />
              <CFormItemList
                :items="forcedRoles"
                item-key="roleID"
                @remove="role => removeRoleFromList('forcedRoles', role)"
                :disabled="!canEdit"
              >
                <template #default="{ item }">
                  <span class="text-muted-color font-medium">
                    {{ item.name || item.handle || item.roleID }}
                  </span>
                </template>
              </CFormItemList>
            </CFormGroup>

            <CFormGroup
              v-if="authClient.validGrant === 'client_credentials'"
              :label="$t('system.authclients.editor.info.security.impersonateUser.label')"
              :description="
                $t('system.authclients.editor.info.security.impersonateUser.description')
              "
            >
              <CInputUser
                v-model="authClient.security.impersonateUser"
                :placeholder="
                  $t('system.authclients.editor.info.security.impersonateUser.placeholder')
                "
                class="w-full"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.authclients.editor.info.security.defaultUserGroup.label')"
            >
              <CInputUserGroup
                v-model="authClient.security.userGroup"
                :placeholder="
                  $t('system.authclients.editor.info.security.defaultUserGroup.placeholder')
                "
                class="w-full"
                :disabled="!canEdit"
              />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- Developer (only meaningful for client_credentials) -->
        <CEditorSection
          v-if="isEdit && authClient.validGrant === 'client_credentials'"
          id="developer"
          icon="pi pi-code"
          :title="$t('system.authclients.editor.tabs.developer')"
          :description="$t('system.authclients.editor.tabs.developerDescription')"
        >
          <div class="flex flex-col gap-6">
            <CFormGroup :label="$t('system.authclients.editor.info.curl')">
              <template #actions>
                <Button
                  icon="pi pi-copy"
                  text
                  size="small"
                  severity="secondary"
                  @click="copyToClipboard(curlExample)"
                />
              </template>
              <Textarea
                :value="curlExample"
                readonly
                rows="3"
                class="font-mono text-sm"
                :disabled="!canEdit"
              />
            </CFormGroup>

            <div class="flex flex-col gap-2">
              <CFormGroup
                v-if="tokenRequest.token"
                :label="$t('system.authclients.editor.info.accessToken')"
              >
                <template #actions>
                  <Button
                    icon="pi pi-copy"
                    text
                    size="small"
                    severity="secondary"
                    @click="copyToClipboard(tokenRequest.token)"
                  />
                </template>
                <Textarea
                  :value="tokenRequest.token"
                  readonly
                  rows="4"
                  class="font-mono text-sm"
                  :disabled="!canEdit"
                />
              </CFormGroup>
              <div>
                <Button
                  :label="$t('system.authclients.editor.info.generateAccessToken')"
                  severity="secondary"
                  :loading="tokenRequest.loading"
                  @click="generateToken"
                />
                <p v-if="tokenRequest.error" class="text-red-500 text-sm mt-2">
                  {{ tokenRequest.error }}
                </p>
              </div>
            </div>
          </div>
        </CEditorSection>
        <CNotice v-if="!canEdit" tone="attention">
          {{ $t('general.editor.readOnly') }}
        </CNotice>
      </CEditorSections>
    </CViewContainer>

    <CSaveConflictDialog
      :visible="conflict.open.value"
      :subject="$t('general.editor.conflict.subject.authClient')"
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
import ItemTileInput from '@/components/ItemTileInput.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import { itemTopbarTile } from '@/utils/itemNav'
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { system, NoID } from '@planetcrust/human-js'
import { components, useDraftGuard, useSaveConflict, usePresence } from '@planetcrust/human-vue'
import axios from 'axios'
import { readRoles } from '../../../components/readByIDs'

// A value shown for reading and copying, styled apart from the editable fields.
const READONLY_FIELD = '!bg-emphasis font-mono text-sm cursor-default'

const {
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CInputDateTime,
  CInputRole,
  CInputToggleCard,
  CInputUser,
  CInputUserGroup,
  CLoadingState,
  CNotice,
  CSaveConflictDialog,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const confirm = useConfirm()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth')

const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const restoring = ref(false)
const authClient = ref(null)

// The authClient's own tile before its name in the topbar; none until it picks an icon.
const topbarTile = computed(() =>
  itemTopbarTile({
    icon: authClient.value?.meta?.icon,
    color: authClient.value?.meta?.color,
  }),
)
const { capture, markSaved, isDirty } = useDraftGuard({
  draft: authClient,
  busy: () => saving.value || deleting.value,
})
// When this screen last saved, for the header.
const savedAt = ref(null)

// Local role lists with full role objects for display
const permittedRoles = ref([])
const prohibitedRoles = ref([])
const forcedRoles = ref([])

// Secret management
const secret = ref('')
const secretVisible = ref(false)

// Redirect URIs list
const redirectURIs = ref([])

// Token request state
const tokenRequest = ref({ token: '', error: '', loading: false })

const isEdit = computed(() => !!route.params.authClientID)

// Read-only is one condition, used by the fields, the banner and Save alike —
// a form the user cannot save must not invite them to fill it in.
const canEdit = computed(() => !isEdit.value || !!authClient.value?.canUpdateAuthClient)

const pageTitle = computed(() =>
  isEdit.value
    ? t('system.authclients.editor.title.edit')
    : t('system.authclients.editor.title.create'),
)

const grantOptions = computed(() => [
  {
    label: t('system.authclients.editor.info.grant.authorization_code'),
    value: 'authorization_code',
  },
  {
    label: t('system.authclients.editor.info.grant.client_credentials'),
    value: 'client_credentials',
  },
])

const initialValues = computed(() => ({
  name: authClient.value?.meta?.name || '',
  handle: authClient.value?.handle || '',
}))

const resolver = ref(({ values }) => {
  const errors = {}

  if (!values.name || values.name.trim().length === 0) {
    errors.name = [{ message: t('general.label.required') }]
  }

  if (values.handle && !/^[A-Za-z][0-9A-Za-z_\-.]*[A-Za-z0-9]$|^[A-Za-z]$/.test(values.handle)) {
    errors.handle = [
      { message: t('system.authclients.editor.info.handle.invalid-handle-characters') },
    ]
  }

  return { errors }
})

// Scope computed properties
function hasScope(s) {
  return (authClient.value?.scope || '').split(' ').includes(s)
}

function toggleScope(s, val) {
  let parts = (authClient.value?.scope || '').split(' ').filter(Boolean)
  if (val) {
    if (!parts.includes(s)) parts.push(s)
  } else {
    parts = parts.filter(p => p !== s)
  }
  authClient.value.scope = parts.join(' ')
}

const scopeProfile = computed({
  get: () => hasScope('profile'),
  set: v => toggleScope('profile', v),
})
const scopeApi = computed({ get: () => hasScope('api'), set: v => toggleScope('api', v) })
const scopeOpenid = computed({ get: () => hasScope('openid'), set: v => toggleScope('openid', v) })
const scopeDiscovery = computed({
  get: () => hasScope('discovery'),
  set: v => toggleScope('discovery', v),
})

// Redirect URIs management
function syncRedirectURIs() {
  authClient.value.redirectURI = redirectURIs.value.filter(Boolean).join(' ')
}

function addURI() {
  redirectURIs.value.push('')
}

// Secret management
// The secret is fetched on first need and kept only in memory.
async function loadSecret() {
  if (secret.value) return true
  try {
    secret.value = await $SystemAPI.authClientExposeSecret({
      clientID: authClient.value.authClientID,
    })
    return true
  } catch (e) {
    $toast.toastErrorHandler('Failed to get secret')(e)
    return false
  }
}

async function showSecret() {
  await loadSecret()
  secretVisible.value = true
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text)
    $toast.toastSuccess(t('general.label.copied'))
  } catch {
    // Clipboard may be blocked; the field is selectable as a fallback.
  }
}

function copyClientID() {
  return copyText(String(authClient.value.authClientID))
}

async function copySecret() {
  if (await loadSecret()) await copyText(secret.value)
}

const secretToggleLabel = computed(() =>
  secretVisible.value
    ? 'system.authclients.editor.info.tooltip.hide-client-secret'
    : 'system.authclients.editor.info.tooltip.show-client-secret',
)

function hideSecret() {
  secretVisible.value = false
}

function confirmRegenerateSecret() {
  const label = t('system.authclients.editor.info.tooltip.regenerate-secret')
  confirm.require({
    header: label,
    message: t('system.authclients.editor.info.regenerateConfirm'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: { label, severity: 'warn', size: 'small' },
    accept: regenerateSecret,
  })
}

async function regenerateSecret() {
  try {
    const result = await $SystemAPI.authClientRegenerateSecret({
      clientID: authClient.value.authClientID,
    })
    secret.value = result
    secretVisible.value = true
    $toast.toastSuccess('Secret regenerated')
  } catch (e) {
    $toast.toastErrorHandler('Failed to regenerate secret')(e)
  }
}

// Developer tab — cURL and token generation
const tokenURL = computed(() => `${$Auth?.authURL || ''}/oauth2/token`)

const curlExample = computed(() => {
  if (!authClient.value) return ''
  return `curl -X POST ${tokenURL.value} -d grant_type=${authClient.value.validGrant} -d scope='${authClient.value.scope || ''}' -u ${authClient.value.authClientID}:${secret.value || 'YOUR-CLIENT-SECRET'}`
})

async function generateToken() {
  tokenRequest.value.loading = true
  tokenRequest.value.error = ''
  try {
    if (!secret.value) await showSecret()
    const params = new URLSearchParams()
    params.append('grant_type', authClient.value.validGrant)
    params.append('scope', authClient.value.scope || '')
    const resp = await axios.post(tokenURL.value, params, {
      auth: { username: authClient.value.authClientID, password: secret.value },
    })
    tokenRequest.value.token = resp.data?.access_token || ''
  } catch (e) {
    tokenRequest.value.error = e?.response?.data?.error || e.message
  } finally {
    tokenRequest.value.loading = false
  }
}

function copyToClipboard(text) {
  navigator.clipboard.writeText(text).catch(() => {})
}

function addRoleToList(listName, role) {
  if (!role) return
  const list = { permittedRoles, prohibitedRoles, forcedRoles }[listName]
  if (!list.value.find(r => r.roleID === role.roleID)) {
    list.value.push(role)
    authClient.value.security[listName] = list.value.map(r => r.roleID)
  }
}

function removeRoleFromList(listName, role) {
  const list = { permittedRoles, prohibitedRoles, forcedRoles }[listName]
  const idx = list.value.findIndex(r => r.roleID === role.roleID)
  if (idx !== -1) {
    list.value.splice(idx, 1)
    authClient.value.security[listName] = list.value.map(r => r.roleID)
  }
}

async function loadRolesForList(ids, targetRef) {
  if (!ids || ids.length === 0) return
  targetRef.value = (await readRoles($SystemAPI, ids)).map(r => new system.Role(r))
}

async function fetchDefaultUserGroup() {
  try {
    const result = await $SystemAPI.userGroupList({ limit: 100 })
    if (result?.set?.length > 0) {
      const defaultGroup =
        result.set.find(
          g =>
            g.handle === 'default-root' ||
            g.handle === 'users' ||
            g.meta?.short?.includes('Default'),
        ) || result.set[0]
      if (defaultGroup && authClient.value) {
        authClient.value.security.userGroup = defaultGroup.userGroupID
      }
    }
  } catch (e) {
    console.warn('Silent fail fetching default user group', e)
  }
}

async function loadAuthClient() {
  const authClientID = route.params.authClientID
  if (!authClientID) {
    authClient.value = new system.AuthClient({ enabled: true })
    redirectURIs.value = []
    await fetchDefaultUserGroup()
    capture()
    return
  }

  loading.value = true
  try {
    const raw = await $SystemAPI.authClientRead({ clientID: authClientID })
    authClient.value = new system.AuthClient(raw)

    // Initialize redirect URIs list
    redirectURIs.value = (authClient.value.redirectURI || '').split(' ').filter(Boolean)

    // Load role objects for security lists
    await Promise.all([
      loadRolesForList(authClient.value.security.permittedRoles, permittedRoles),
      loadRolesForList(authClient.value.security.prohibitedRoles, prohibitedRoles),
      loadRolesForList(authClient.value.security.forcedRoles, forcedRoles),
    ])
    capture()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.authclient.fetch.error'))(e)
    router.push({ name: 'system.authClients' })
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

  saving.value = true
  try {
    // Force impersonateUser to NoID unless client_credentials with a real user picked
    const isCC = authClient.value.validGrant === 'client_credentials'
    if (!isCC || !authClient.value.security.impersonateUser) {
      authClient.value.security.impersonateUser = NoID
    }

    const payload = {
      handle: authClient.value.handle,
      meta: authClient.value.meta,
      scope: authClient.value.scope,
      redirectURI: redirectURIs.value.filter(Boolean).join(' '),
      validGrant: authClient.value.validGrant,
      validFrom: authClient.value.validFrom,
      expiresAt: authClient.value.expiresAt,
      enabled: authClient.value.enabled,
      trusted: authClient.value.trusted,
      security: authClient.value.security,
    }

    if (isEdit.value) {
      payload.clientID = authClient.value.authClientID
      pendingPayload = payload
      const raw = await conflict.run()
      if (!raw) return
      applySavedAuthClient(raw)
    } else {
      const created = await $SystemAPI.authClientCreate(payload)
      $toast.toastSuccess(t('notification.authclient.create.success'))
      markSaved()
      router.push({
        name: 'system.authClients.edit',
        params: { authClientID: created.authClientID },
      })
    }
  } catch (e) {
    $toast.toastErrorHandler(
      t(
        `notification.authclient.${isEdit.value ? 'update' : 'create'}.error`,
        'Failed to save auth client',
      ),
    )(e)
  } finally {
    saving.value = false
  }
}

// What follows a saved auth client: the stored version, the baseline, the toast.
function applySavedAuthClient(raw) {
  authClient.value = new system.AuthClient(raw)
  capture()
  $toast.toastSuccess(t('notification.authclient.update.success'))
  savedAt.value = new Date()
}

// Who else has this auth client open, for the topbar pill.
usePresence(
  () =>
    isEdit.value && authClient.value?.authClientID
      ? [`corteza::system:auth-client/${authClient.value.authClientID}`]
      : [],
  { reload: loadAuthClient },
)

// The payload handleSubmit built, kept for the conflict's overwrite.
let pendingPayload = null

// A save carries the stamp the auth client was loaded with; another person's
// save in between opens the conflict dialog instead of failing.
const conflict = useSaveConflict({
  stamp: () => authClient.value?.updatedAt ?? authClient.value?.createdAt,
  save: updatedAt => $SystemAPI.authClientUpdate({ ...pendingPayload, updatedAt }),
  reload: loadAuthClient,
  inspect: async () => {
    const c = await $SystemAPI.authClientRead({ clientID: authClient.value.authClientID })
    return { updatedAt: c?.updatedAt }
  },
})

async function handleOverwrite() {
  try {
    applySavedAuthClient(await conflict.overwrite())
  } catch (e) {
    $toast.toastErrorHandler(
      t('notification.authclient.update.error', 'Failed to save auth client'),
    )(e)
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    await $SystemAPI.authClientDelete({ clientID: authClient.value.authClientID })
    $toast.toastSuccess(t('notification.authclient.delete.success'))
    router.push({ name: 'system.authClients' })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.authclient.delete.error'))(e)
  } finally {
    deleting.value = false
  }
}

async function handleRestore() {
  restoring.value = true
  try {
    await $SystemAPI.authClientUndelete({ clientID: authClient.value.authClientID })
    await loadAuthClient()
    $toast.toastSuccess(t('notification.authclient.restore.success'))
  } catch (e) {
    console.error('Failed to restore auth client:', e)
    $toast.toastErrorHandler(t('notification.authclient.restore.error'))(e)
  } finally {
    restoring.value = false
  }
}

onMounted(() => loadAuthClient())
watch(
  () => route.params.authClientID,
  () => loadAuthClient(),
)

// Auto-default impersonateUser when switching to client_credentials
watch(
  () => authClient.value?.validGrant,
  grant => {
    if (!authClient.value) return
    if (
      grant === 'client_credentials' &&
      (!authClient.value.security.impersonateUser ||
        authClient.value.security.impersonateUser === NoID)
    ) {
      authClient.value.security.impersonateUser = $Auth?.user?.userID || NoID
    }
  },
)

// A new one's handle follows its name until the handle is typed by hand.
useHandleFromName(() => authClient.value, { name: 'meta.name', creating: () => !isEdit.value })
</script>
