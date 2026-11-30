<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.settings.editor.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CViewContainer scroll width="sections">
      <CPageHeader
        resource="console:security"
        :title="$t('system.settings.editor.title')"
        :description="$t('system.settings.editor.description')"
        data-test-id="security-header"
      />

      <CEditorSections>
        <!-- Internal Authentication -->
        <CEditorSection
          id="internal"
          icon="pi pi-sign-in"
          :title="$t('system.settings.editor.auth.internal.title')"
          :description="$t('system.settings.editor.auth.internal.description')"
        >
          <CFormSection :columns="2">
            <CInputToggleCard
              v-model="settings['auth.internal.enabled']"
              :label="$t('system.settings.editor.auth.internal.enabled')"
              :description="$t('system.settings.editor.auth.internal.enabledDescription')"
            />

            <CInputToggleCard
              v-model="settings['auth.internal.profile-avatar.enabled']"
              :label="$t('system.settings.editor.auth.internal.profile-avatar.enabled')"
              :description="$t('system.settings.editor.auth.internal.profile-avatar.description')"
            />

            <template v-if="settings['auth.internal.enabled']">
              <CInputToggleCard
                v-model="settings['auth.internal.signup.enabled']"
                :label="$t('system.settings.editor.auth.internal.signup.enabled')"
                :description="$t('system.settings.editor.auth.internal.signup.enabledDescription')"
              />

              <CInputToggleCard
                v-model="settings['auth.internal.signup.email-confirmation-required']"
                :label="
                  $t('system.settings.editor.auth.internal.signup.email-confirmation-required')
                "
                :description="
                  $t('system.settings.editor.auth.internal.signup.emailConfirmationDescription')
                "
              />

              <CInputToggleCard
                v-model="settings['auth.internal.password-reset.enabled']"
                :label="$t('system.settings.editor.auth.internal.password-reset.enabled')"
                :description="$t('system.settings.editor.auth.internal.password-reset.description')"
              />

              <CInputToggleCard
                v-model="settings['auth.internal.split-credentials-check']"
                :label="
                  $t('system.settings.editor.auth.internal.signup.split-credentials-check.label')
                "
                :description="
                  $t(
                    'system.settings.editor.auth.internal.signup.split-credentials-check.description',
                  )
                "
                :hint="
                  $t('system.settings.editor.auth.internal.signup.split-credentials-check.hint')
                "
              />
            </template>
          </CFormSection>
        </CEditorSection>

        <!-- Password Constraints -->
        <CEditorSection
          v-if="settings['auth.internal.enabled']"
          id="passwordConstraints"
          icon="pi pi-key"
          :title="$t('system.settings.editor.auth.internal.password-constraints.title')"
          :description="$t('system.settings.editor.auth.internal.password-constraints.description')"
        >
          <CNotice v-if="!passwordSecurityEnabled" tone="attention" class="mb-4">
            {{ $t('system.settings.editor.auth.internal.password-constraints.ignored-security') }}
          </CNotice>

          <CFormSection :columns="2">
            <CFormGroup
              :label="$t('system.settings.editor.auth.internal.password-constraints.min-length')"
              :description="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-length-description',
                )
              "
            >
              <InputNumber
                v-model="settings['auth.internal.password-constraints.min-length']"
                :min="8"
                placeholder="8"
                class="w-full"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('system.settings.editor.auth.internal.password-constraints.min-num-count')"
              :description="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-num-count-description',
                )
              "
            >
              <InputNumber
                v-model="settings['auth.internal.password-constraints.min-num-count']"
                :min="0"
                placeholder="0"
                class="w-full"
              />
            </CFormGroup>

            <CFormGroup
              :label="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-upper-case-length',
                )
              "
              :description="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-upper-case-description',
                )
              "
            >
              <InputNumber
                v-model="settings['auth.internal.password-constraints.min-upper-case']"
                :min="0"
                placeholder="0"
                class="w-full"
              />
            </CFormGroup>

            <CFormGroup
              :label="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-lower-case-length',
                )
              "
              :description="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-lower-case-description',
                )
              "
            >
              <InputNumber
                v-model="settings['auth.internal.password-constraints.min-lower-case']"
                :min="0"
                placeholder="0"
                class="w-full"
              />
            </CFormGroup>

            <CFormGroup
              :label="
                $t('system.settings.editor.auth.internal.password-constraints.min-special-count')
              "
              :description="
                $t(
                  'system.settings.editor.auth.internal.password-constraints.min-special-count-description',
                )
              "
            >
              <InputNumber
                v-model="settings['auth.internal.password-constraints.min-special-count']"
                :min="0"
                placeholder="0"
                class="w-full"
              />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- Multi-factor authentication -->
        <CEditorSection
          id="mfa"
          icon="pi pi-shield"
          :title="$t('system.settings.editor.auth.mfa.title')"
          :description="$t('system.settings.editor.auth.mfa.description')"
        >
          <CFormSection :columns="2" class="mb-4">
            <CInputToggleCard
              v-model="settings['auth.multi-factor.email-otp.enabled']"
              :label="$t('system.settings.editor.auth.mfa.emailOTP.enabled')"
              :description="$t('system.settings.editor.auth.mfa.emailOTP.enabledDescription')"
              @update:modelValue="onEmailOtpToggle"
            />

            <CFormGroup
              v-if="settings['auth.multi-factor.email-otp.enabled']"
              :label="$t('system.settings.editor.auth.mfa.emailOTP.expires.label')"
              :description="$t('system.settings.editor.auth.mfa.emailOTP.expires.description')"
            >
              <InputGroup>
                <InputNumber
                  v-model="settings['auth.multi-factor.email-otp.expires']"
                  placeholder="60"
                />
                <InputGroupAddon>{{ $t('general.label.seconds') }}</InputGroupAddon>
              </InputGroup>
            </CFormGroup>

            <CInputToggleCard
              v-if="settings['auth.multi-factor.email-otp.enabled']"
              v-model="settings['auth.multi-factor.email-otp.enforced']"
              :label="$t('system.settings.editor.auth.mfa.emailOTP.enforced')"
              :description="$t('system.settings.editor.auth.mfa.emailOTP.enforcedDescription')"
            />
          </CFormSection>

          <Divider />

          <CFormSection :columns="2">
            <CInputToggleCard
              v-model="settings['auth.multi-factor.totp.enabled']"
              :label="$t('system.settings.editor.auth.mfa.TOTP.enabled')"
              :description="$t('system.settings.editor.auth.mfa.TOTP.enabledDescription')"
              @update:modelValue="onTotpToggle"
            />

            <CFormGroup
              v-if="settings['auth.multi-factor.totp.enabled']"
              :label="$t('system.settings.editor.auth.mfa.TOTP.issuer.label')"
              :description="$t('system.settings.editor.auth.mfa.TOTP.issuer.description')"
            >
              <InputText
                v-model="settings['auth.multi-factor.totp.issuer']"
                placeholder="@Human"
                class="w-full"
              />
            </CFormGroup>

            <CInputToggleCard
              v-if="settings['auth.multi-factor.totp.enabled']"
              v-model="settings['auth.multi-factor.totp.enforced']"
              :label="$t('system.settings.editor.auth.mfa.TOTP.enforced')"
              :description="$t('system.settings.editor.auth.mfa.TOTP.enforcedDescription')"
            />
          </CFormSection>
        </CEditorSection>

        <!-- Authentication email sender -->
        <CEditorSection
          id="mail"
          icon="pi pi-envelope"
          :title="$t('system.settings.editor.auth.mail.title')"
          :description="$t('system.settings.editor.auth.mail.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup :label="$t('system.settings.editor.auth.mail.from-address')">
              <InputText v-model="settings['auth.mail.from-address']" type="email" class="w-full" />
            </CFormGroup>

            <CFormGroup :label="$t('system.settings.editor.auth.mail.from-name')">
              <InputText v-model="settings['auth.mail.from-name']" class="w-full" />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- Invite email -->
        <CEditorSection
          id="inviteEmail"
          icon="pi pi-send"
          :title="$t('system.settings.editor.auth.internal.send-user-invite-email.title')"
          :description="
            $t('system.settings.editor.auth.internal.send-user-invite-email.sectionDescription')
          "
        >
          <CFormSection :columns="2">
            <CInputToggleCard
              v-model="settings['auth.internal.send-user-invite-email.enabled']"
              :label="$t('system.settings.editor.auth.internal.send-user-invite-email.enabled')"
              :description="
                $t('system.settings.editor.auth.internal.send-user-invite-email.description')
              "
            />

            <CFormGroup
              v-if="settings['auth.internal.send-user-invite-email.enabled']"
              :label="
                $t('system.settings.editor.auth.internal.send-user-invite-email.expires.label')
              "
              :description="
                $t(
                  'system.settings.editor.auth.internal.send-user-invite-email.expires.description',
                )
              "
            >
              <InputGroup>
                <InputNumber v-model="settings['auth.internal.send-user-invite-email.expires']" />
                <InputGroupAddon>{{ $t('general.label.hours') }}</InputGroupAddon>
              </InputGroup>
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- Auto logout -->
        <CEditorSection
          id="autoLogout"
          icon="pi pi-clock"
          :title="$t('system.settings.editor.auth.auto-logout.title')"
          :description="$t('system.settings.editor.auth.auto-logout.description')"
        >
          <CFormSection :columns="2">
            <CInputToggleCard
              v-model="settings['auth.auto-logout.enabled']"
              :label="$t('system.settings.editor.auth.auto-logout.enabled.label')"
              :description="$t('system.settings.editor.auth.auto-logout.enabled.description')"
            />

            <CFormGroup
              v-if="settings['auth.auto-logout.enabled']"
              :label="$t('system.settings.editor.auth.auto-logout.timeout.label')"
              :description="$t('system.settings.editor.auth.auto-logout.timeout.description')"
            >
              <InputGroup>
                <InputNumber
                  v-model="settings['auth.auto-logout.timeout']"
                  :min="IDLE_MIN_SECONDS"
                />
                <InputGroupAddon>{{ $t('general.label.seconds') }}</InputGroupAddon>
              </InputGroup>
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- External Authentication Providers -->
        <CEditorSection
          id="externalProviders"
          icon="pi pi-globe"
          :title="$t('system.settings.editor.external.title')"
          :description="$t('system.settings.editor.external.description')"
        >
          <div class="flex flex-col gap-4">
            <div class="flex items-center justify-between flex-wrap gap-2">
              <Button
                :label="$t('system.settings.editor.external.oidc.add')"
                icon="pi pi-plus"
                severity="primary"
                @click="newOIDC"
              />
              <CInputToggleCard
                v-model="external.enabled"
                :label="$t('system.settings.editor.external.enabled')"
                :description="$t('system.settings.editor.external.enabledDescription')"
              />
            </div>

            <CResourceTable
              v-if="external.enabled"
              :items="providerItems"
              :fields="providerFields"
              primary-key="tag"
            >
              <template #body-enabled="{ data }">
                <ToggleSwitch
                  :key="`${data.tag || ''}:${data.provider}:${tickRedirects}`"
                  :model-value="data.enabled"
                  :aria-label="$t('general.enabled')"
                  :data-test-id="`provider-enabled-${data.provider || data.tag}`"
                  @update:model-value="data.enable($event)"
                />
              </template>

              <template #body-provider="{ data }">
                <span :class="{ 'line-through opacity-40': data.deleted }">
                  {{ data.label || data.provider || data.tag }}
                </span>
              </template>

              <template #body-info="{ data }">
                <div class="flex flex-wrap items-center gap-2">
                  <span :class="{ 'line-through opacity-40': data.deleted }">
                    {{ data.info }}
                  </span>
                  <CPill
                    v-if="data.notConfigured && !data.deleted"
                    v-tooltip.top="$t('system.settings.editor.external.notConfiguredHint')"
                    tone="amber"
                    data-test-id="provider-not-configured"
                  >
                    {{ $t('system.settings.editor.external.notConfigured') }}
                  </CPill>
                </div>
              </template>

              <template #body-configure="{ data }">
                <div class="flex items-center justify-end gap-1">
                  <Button
                    :label="$t('system.settings.editor.external.configure')"
                    :disabled="data.deleted"
                    severity="secondary"
                    size="small"
                    outlined
                    :data-test-id="`provider-configure-${data.provider || data.tag}`"
                    @click="openEditor(data.editor)"
                  />
                  <Button
                    v-if="data.canDelete && !data.deleted"
                    v-tooltip.top="$t('general.label.delete')"
                    icon="pi pi-trash"
                    :aria-label="$t('general.label.delete')"
                    severity="danger"
                    size="small"
                    text
                    @click="data.toggleDelete()"
                  />
                  <Button
                    v-if="data.canDelete && data.deleted"
                    v-tooltip.top="$t('general.label.restore')"
                    icon="pi pi-replay"
                    :aria-label="$t('general.label.restore')"
                    severity="warn"
                    size="small"
                    text
                    @click="data.toggleDelete()"
                  />
                </div>
              </template>
            </CResourceTable>
          </div>
        </CEditorSection>

        <!-- Encryption the server cannot see, declared for every project -->
        <CEditorSection
          id="encryption"
          icon="pi pi-lock"
          :title="$t('system.settings.editor.encryption.title')"
          :description="$t('system.settings.editor.encryption.description')"
        >
          <CFormSection :columns="2">
            <CFormGroup
              v-for="d in ENCRYPTION"
              :key="d.key"
              :label="$t(`system.settings.editor.encryption.${d.label}.label`)"
            >
              <InputText
                v-model="settings[`encryption.${d.key}`]"
                :placeholder="$t(`system.settings.editor.encryption.${d.label}.placeholder`)"
                class="w-full"
                :data-test-id="`settings-encryption-${d.key}`"
              />
            </CFormGroup>
          </CFormSection>
        </CEditorSection>

        <!-- Auth background -->
        <CEditorSection
          id="background"
          icon="pi pi-image"
          :title="$t('system.settings.editor.bgScreen.title')"
          :description="$t('system.settings.editor.bgScreen.description')"
        >
          <div class="flex flex-col gap-6">
            <CFormGroup :label="$t('system.settings.editor.bgScreen.image.uploader.label')">
              <CFileDropZone
                accept="image/*"
                :uploading="bgUploading"
                :error="bgUploadError"
                :preview-url="bgImageUrl"
                :clearable="bgImageIsCustom"
                compact
                preview-max-width="100%"
                preview-max-height="200px"
                @select="onBgImageSelect"
                @clear="onBgImageClear"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.settings.editor.bgScreen.image.editor.label')">
              <Textarea
                v-model="settings['auth.ui.styles']"
                rows="16"
                class="w-full font-mono text-sm"
              />
            </CFormGroup>
          </div>
        </CEditorSection>
      </CEditorSections>
      <!-- Provider editor dialog -->
      <CDialog v-model:visible="modal.open" :title="modal.title" size="lg">
        <component
          :is="modal.component"
          v-if="modal.component && modal.data"
          v-model="modal.data"
        />
        <template #footer>
          <div class="flex justify-end gap-2">
            <Button
              :label="$t('general.label.cancel')"
              severity="secondary"
              text
              size="small"
              @click="modal.open = false"
            />
            <Button
              :label="$t('general.label.save')"
              :disabled="modalIncomplete"
              size="small"
              @click="applyModal"
            />
          </div>
        </template>
      </CDialog>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { isEqual } from 'lodash-es'
import { components, IDLE_MIN_SECONDS, useFileUpload } from '@planetcrust/human-vue'
import ExternalStd from './auth/ExternalStd.vue'
import ExternalOIDC from './auth/ExternalOIDC.vue'
import ExternalSAML from './auth/ExternalSAML.vue'
import { missingProviderFields, providerNotConfigured } from './providerReady'

const {
  CEditorSection,
  CEditorSections,
  CPageHeader,
  CFileDropZone,
  CLoadingState,
  CNotice,
  CPill,
  CResourceTable,
  CViewContainer,
} = components

const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings')

const loading = ref(false)
const saving = ref(false)
const settings = reactive({})

// The encryption an organisation declares, by setting key and label key.
const ENCRYPTION = [
  { key: 'cipher-suites', label: 'cipherSuites' },
  { key: 'hsts', label: 'hsts' },
  { key: 'internal-traffic', label: 'internalTraffic' },
  { key: 'backups', label: 'backups' },
  { key: 'key-rotation', label: 'keyRotation' },
  { key: 'secrets', label: 'secrets' },
  { key: 'deletion', label: 'deletion' },
]
const passwordSecurityEnabled = ref(true)

// Auth background image upload state
const {
  uploading: bgUploading,
  uploadError: bgUploadError,
  uploadFileRaw: uploadBgRaw,
} = useFileUpload()

const bgImageUrl = ref('')
const bgImageIsCustom = ref(false)

function refreshBgImage() {
  const raw = settings['auth.ui.background-image-src']
  bgImageIsCustom.value = typeof raw === 'string' && raw.startsWith('attachment:')
  if (bgImageIsCustom.value) {
    const m = /^attachment:(\d+)/.exec(raw)
    if (m) {
      bgImageUrl.value =
        $SystemAPI.baseURL +
        $SystemAPI.attachmentOriginalEndpoint({
          attachmentID: m[1],
          kind: 'settings',
          name: 'auth.ui.background-image-src',
        })
      return
    }
  }
  bgImageUrl.value = ''
}

async function onBgImageSelect(files) {
  const file = files[0]
  if (!file) return
  try {
    const endpoint =
      $SystemAPI.baseURL + $SystemAPI.settingsSetEndpoint({ key: 'auth.ui.background-image-src' })
    const token = $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : ''
    await uploadBgRaw(file, { url: endpoint, token })
    if ($Settings?.fetch) await $Settings.fetch()
    await loadSettings()
    $toast.toastSuccess(t('notification.settings.update.success'))
  } catch {
    // upload error tracked by composable
  }
}

async function onBgImageClear() {
  try {
    await $SystemAPI.settingsUpdate({
      values: [{ name: 'auth.ui.background-image-src', value: null }],
    })
    if ($Settings?.fetch) await $Settings.fetch()
    await loadSettings()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  }
}

function onEmailOtpToggle(v) {
  if (!v) settings['auth.multi-factor.email-otp.enforced'] = false
}

function onTotpToggle(v) {
  if (!v) settings['auth.multi-factor.totp.enforced'] = false
}

// External auth state
const external = reactive({
  enabled: false,
  saml: {},
  oidc: [],
  standard: [],
})

// Original state for dirty tracking
let originalExternal = null

// Modal state
const modal = reactive({
  open: false,
  component: null,
  title: '',
  data: null,
  updater: null,
  check: null,
})

// The editor open on a standard or OIDC provider that is enabled but cannot sign anyone in
const modalIncomplete = computed(
  () => !!modal.check && providerNotConfigured(modal.data, { oidc: modal.check === 'oidc' }),
)

// Switching on a provider that lacks its credentials opens its editor instead;
// the count re-mounts the switch, which otherwise keeps showing itself on
const tickRedirects = ref(0)

function enableProvider(key, i, val, editor) {
  const p = external[key][i]
  if (val && missingProviderFields(p, { oidc: key === 'oidc' }).length) {
    tickRedirects.value++
    openEditor({ ...editor, data: { ...p, enabled: true } })
    return
  }
  external[key][i].enabled = val
}

const idpStandard = ['google', 'github', 'facebook', 'linkedin']

const idpSecurity = {
  permittedRoles: [],
  prohibitedRoles: [],
  forcedRoles: [],
}

// Display names of the built-in providers, whose handles are lower case
const PROVIDER_LABELS = {
  google: 'Google',
  github: 'GitHub',
  facebook: 'Facebook',
  linkedin: 'LinkedIn',
}

const providerLabel = handle => PROVIDER_LABELS[handle] || handle

// Table items
const providerItems = computed(() => {
  const items = []

  // SAML row
  items.push({
    provider: external.saml.name,
    info: external.saml.idp?.url || '',
    tag: 'SAML',
    enabled: external.saml.enabled,
    enable: val => {
      external.saml.enabled = val
    },
    canDelete: false,
    deleted: false,
    editor: {
      component: ExternalSAML,
      data: external.saml,
      title: t('system.settings.editor.external.saml.title'),
      updater: changed => updater('saml', changed),
    },
  })

  // OIDC rows
  external.oidc.forEach((p, i) => {
    const editor = {
      component: ExternalOIDC,
      data: p,
      title: p.handle || t('system.settings.editor.external.oidc.title'),
      updater: changed => updater('oidc', changed, i),
      check: 'oidc',
    }

    items.push({
      provider: p.handle,
      tag: 'OIDC',
      info: p.issuer,
      enabled: p.enabled,
      notConfigured: providerNotConfigured(p, { oidc: true }),
      deleted: p.deleted,
      enable: val => enableProvider('oidc', i, val, editor),
      canDelete: true,
      toggleDelete: () => {
        external.oidc[i].deleted = !p.deleted
      },
      editor,
    })
  })

  // Standard rows
  external.standard.forEach((p, i) => {
    const editor = {
      component: ExternalStd,
      data: p,
      title: providerLabel(p.handle),
      updater: changed => updater('standard', changed, i),
      check: 'standard',
    }

    items.push({
      provider: p.handle,
      label: providerLabel(p.handle),
      info: p.key,
      enabled: p.enabled,
      notConfigured: providerNotConfigured(p),
      enable: val => enableProvider('standard', i, val, editor),
      canDelete: false,
      deleted: false,
      editor,
    })
  })

  return items
})

const providerFields = [
  {
    key: 'provider',
    header: t('system.settings.editor.external.table.header.provider'),
    headerStyle: 'width: 200px',
  },
  {
    key: 'enabled',
    header: t('system.settings.editor.external.table.header.enabled'),
    headerStyle: 'width: 100px',
  },
  { key: 'info', header: t('system.settings.editor.external.table.header.info') },
  { key: 'configure', header: '', headerStyle: 'width: 160px' },
]

function openEditor({ component, title, data, updater, check = null }) {
  modal.open = true
  modal.component = shallowRef(component)
  modal.title = title
  modal.updater = updater
  modal.check = check
  // Deep clone to avoid mutating original until confirmed
  modal.data = JSON.parse(JSON.stringify(data))
}

function applyModal() {
  if (modal.updater) {
    modal.updater(modal.data)
  }
  modal.open = false
}

function newOIDC() {
  const data = {
    handle: '',
    enabled: true,
    issuer: '',
    key: '',
    secret: '',
    scope: '',
    fresh: true,
    security: { ...idpSecurity },
  }

  openEditor({
    component: ExternalOIDC,
    title: t('system.settings.editor.external.oidc.add'),
    data,
    updater: changed => updater('oidc', changed, -1),
    check: 'oidc',
  })
}

function updater(key, val, i = undefined) {
  if (i === undefined) {
    Object.assign(external[key], val)
  } else if (i < 0) {
    external[key].push(val)
  } else {
    external[key][i] = val
  }
}

// Parse settings into structured external auth data
function prepareExternal(allSettings) {
  const extractKey = (name, type = 'string') => {
    const v = allSettings.find(s => s.name === `auth.external.${name}`)
    switch (type) {
      case 'boolean':
        return !!(v || { value: null }).value
      case 'array':
        return (v || { value: [] }).value || []
      case undefined:
        return v ? v.value : undefined
      default:
        return (v || { value: null }).value || ''
    }
  }

  const extractKeys = (provider, base = {}) => {
    const out = { ...base }
    for (const k in base) {
      out[k] = extractKey(
        `providers.${provider}.${k}`,
        Array.isArray(out[k]) ? 'array' : typeof out[k],
      )
    }
    return out
  }

  const extractSec = prefix => {
    return { ...idpSecurity, ...(extractKey(`${prefix}.security`, undefined) || {}) }
  }

  const data = {
    enabled: !!(allSettings.find(v => v.name === 'auth.external.enabled') || {}).value,

    saml: {
      enabled: extractKey('saml.enabled'),
      cert: extractKey('saml.cert'),
      name: extractKey('saml.name'),
      key: extractKey('saml.key'),
      'sign-method': extractKey('saml.sign-method'),
      'sign-requests': extractKey('saml.sign-requests', 'boolean'),
      binding: extractKey('saml.binding'),
      idp: {
        url: extractKey('saml.idp.url'),
        'ident-name': extractKey('saml.idp.ident-name'),
        'ident-handle': extractKey('saml.idp.ident-handle'),
        'ident-identifier': extractKey('saml.idp.ident-identifier'),
      },
      security: extractSec('saml'),
    },

    oidc: [],
    standard: [],
  }

  // Standard providers
  data.standard = idpStandard.map(handle => ({
    handle,
    ...extractKeys(handle, {
      enabled: false,
      secret: '',
      key: '',
      security: {},
      usage: [],
    }),
    security: extractSec(`providers.${handle}`),
  }))

  // OIDC providers (dynamic)
  const prefix = 'auth.external.providers.openid-connect.'
  const oidcHandles = [
    ...new Set(
      allSettings
        .filter(v => v.name.indexOf(prefix) === 0)
        .map(({ name }) => name.substring(prefix.length).split('.', 2)[0]),
    ),
  ]

  data.oidc = oidcHandles.map(handle => ({
    ...extractKeys('openid-connect.' + handle, {
      enabled: false,
      issuer: '',
      key: '',
      secret: '',
      scope: '',
      security: {},
    }),
    handle,
    security: extractSec('providers.openid-connect.' + handle),
    deleted: false,
  }))

  return data
}

// Convert structured external data back to flat settings for saving
function getExternalChanges() {
  const c = []
  const prefix = 'auth.external.providers'
  const o = originalExternal
  const e = external

  if (!isEqual(o.enabled, e.enabled)) {
    c.push({ name: 'auth.external.enabled', value: e.enabled })
  }

  const mapKeys = (pfx, wc, org, keys) => {
    for (const k of keys) {
      if (!isEqual(wc[k], org[k])) {
        c.push({ name: `${pfx}.${k}`, value: wc[k] })
      }
    }
  }

  // Standard providers
  e.standard.forEach((p, i) => {
    mapKeys(`${prefix}.${p.handle}`, p, o.standard[i], [
      'key',
      'secret',
      'enabled',
      'security',
      'usage',
    ])
  })

  // OIDC providers
  const oidcKeys = ['key', 'secret', 'enabled', 'issuer', 'scope', 'security']
  e.oidc.forEach((p, i) => {
    if (p.deleted) {
      ;[...oidcKeys, 'weight', 'redirect', 'label'].forEach(name =>
        c.push({ name: `${prefix}.openid-connect.${p.handle}.${name}`, value: null }),
      )
    } else {
      mapKeys(`${prefix}.openid-connect.${p.handle}`, p, o.oidc[i] || {}, oidcKeys)
    }
  })

  // SAML
  mapKeys('auth.external.saml', e.saml, o.saml, [
    'enabled',
    'name',
    'key',
    'cert',
    'sign-method',
    'sign-requests',
    'binding',
    'security',
  ])

  mapKeys('auth.external.saml.idp', e.saml.idp, o.saml.idp, [
    'url',
    'ident-name',
    'ident-handle',
    'ident-identifier',
  ])

  return c
}

async function loadSettings() {
  loading.value = true
  try {
    const authResult = await $SystemAPI.settingsList({ prefix: 'auth.' })
    const allSettings = authResult || []
    const declared = (await $SystemAPI.settingsList({ prefix: 'encryption.' })) || []

    for (const s of [...allSettings, ...declared]) {
      settings[s.name] = parseValue(s.value)
    }

    // Check password security from settings
    passwordSecurityEnabled.value = !!settings['auth.internal.passwordConstraints.passwordSecurity']

    refreshBgImage()

    // Parse external auth into structured data
    const parsed = prepareExternal(allSettings)
    Object.assign(external, parsed)
    originalExternal = JSON.parse(JSON.stringify(parsed))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

function parseValue(raw) {
  if (raw === null || raw === undefined) return ''
  if (typeof raw === 'boolean') return raw
  if (typeof raw === 'number') return raw
  if (typeof raw === 'object') {
    if ('@value' in raw) return raw['@value']
    return JSON.stringify(raw)
  }
  return raw
}

async function handleSave() {
  saving.value = true
  try {
    const values = Object.entries(settings).map(([name, value]) => ({
      name,
      value,
    }))

    // Add external auth changes
    const externalChanges = getExternalChanges()
    values.push(...externalChanges)

    await $SystemAPI.settingsUpdate({ values })
    $toast.toastSuccess(t('notification.settings.update.success'))

    // Reload to refresh original state
    await loadSettings()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
