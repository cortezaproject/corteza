<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.oauthApps.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div class="h-full flex flex-col gap-4 min-h-0">
      <Card :pt="{ root: { class: 'shrink-0' }, content: { class: 'p-0' } }">
        <template #content>
          <div class="flex flex-col gap-4">
            <p class="text-sm text-muted-color">{{ $t('system.oauthApps.intro') }}</p>

            <div class="flex flex-col gap-1.5">
              <label class="block font-medium text-sm">
                {{ $t('system.oauthApps.redirectUrl') }}
              </label>
              <span class="block text-xs text-muted-color">
                {{ $t('system.oauthApps.redirectUrlHint') }}
              </span>
              <div class="flex items-center gap-2 mt-1">
                <InputText :model-value="redirectURL" readonly class="w-full font-mono text-sm" />
                <Button
                  icon="pi pi-copy"
                  severity="secondary"
                  outlined
                  size="small"
                  v-tooltip.bottom="$t('general.label.copy')"
                  @click="copyRedirectURL"
                />
              </div>
            </div>
          </div>
        </template>
      </Card>
      <Card
        :pt="{
          root: { class: 'overflow-hidden flex-1 min-h-0 flex flex-col min-w-0' },
          header: {
            class: 'p-3 w-full border-b shrink-0',
          },
          body: {
            class: 'p-0 flex flex-col flex-1 min-h-0 min-w-0',
          },
          content: {
            class: 'flex-1 overflow-auto min-h-0 min-w-0 p-3',
          },
        }"
      >
        <template #header>
          <div class="flex items-center gap-2">
            <Button
              :label="$t('system.oauthApps.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              data-test-id="oauth-app-add"
              @click="openEditor(null)"
            />
          </div>
        </template>
        <template #content>
          <CLoadingState v-if="loading" size="sm" />

          <CEmptyState v-else-if="!apps.length" bare>
            {{ $t('system.oauthApps.empty') }}
          </CEmptyState>

          <div v-else class="flex flex-col gap-2">
            <button
              v-for="app in apps"
              :key="app.handle"
              type="button"
              class="flex items-center gap-3 rounded-md border border-surface-200 dark:border-surface-700 p-3 text-start cursor-pointer hover:border-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              :data-test-id="`oauth-app-${app.handle}`"
              @click="openEditor(app)"
            >
              <span
                class="flex items-center justify-center w-9 h-9 rounded-md bg-surface-100 dark:bg-surface-800 text-muted-color shrink-0"
              >
                <i class="pi pi-key" />
              </span>
              <span class="flex flex-col min-w-0 flex-1">
                <span class="font-medium whitespace-normal break-words">
                  {{ providerLabel(app.handle) }}
                </span>
                <span class="text-caption">
                  {{ $t('system.oauthApps.credentialsSet') }}
                </span>
              </span>
              <i class="pi pi-chevron-right text-xs text-muted-color shrink-0" />
            </button>
          </div>
        </template>
      </Card>
    </div>
  </CViewContainer>

  <CDialog
    v-model:visible="modal"
    size="xl"
    :title="
      editing.isNew
        ? $t('system.oauthApps.editor.createTitle')
        : $t('system.oauthApps.editor.editTitle')
    "
  >
    <div
      class="grid grid-cols-1 md:grid-cols-[minmax(0,5fr)_minmax(0,4fr)] gap-4 md:gap-6 md:h-[min(36rem,65vh)]"
    >
      <div class="md:overflow-y-auto md:min-h-0">
        <OAuthSetupGuide
          :blueprint="selectedProvider"
          :provider-name="providerLabel(editing.handle)"
        />
      </div>

      <div class="flex flex-col gap-4 md:overflow-y-auto md:min-h-0" data-test-id="oauth-app-form">
        <CFormGroup :label="$t('system.oauthApps.editor.handle')" required>
          <CInputSelect
            v-if="editing.isNew && availableProviders.length"
            v-model="editing.handle"
            :options="availableProviders"
            :option-label="p => providerLabel(p.handle)"
            option-value="handle"
            :placeholder="$t('system.oauthApps.editor.selectProvider')"
            class="w-full"
          />
          <InputText
            v-else-if="editing.isNew"
            v-model="editing.handle"
            placeholder="google"
            class="w-full"
          />
          <InputText v-else :model-value="providerLabel(editing.handle)" disabled class="w-full" />
        </CFormGroup>

        <OAuthRedirectField :url="redirectURL" />

        <CFormGroup :label="$t('system.oauthApps.editor.clientId')" :required="editing.isNew">
          <InputText
            v-model="editing.clientID"
            autocomplete="off"
            :placeholder="editing.isNew ? '' : $t('system.oauthApps.editor.keepPlaceholder')"
            class="w-full"
          />
        </CFormGroup>

        <CFormGroup :label="$t('system.oauthApps.editor.clientSecret')" :required="editing.isNew">
          <Password
            v-model="editing.clientSecret"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="editing.isNew ? '' : $t('system.oauthApps.editor.keepPlaceholder')"
            toggle-mask
            :feedback="false"
            input-class="w-full"
            class="w-full"
          />
        </CFormGroup>
      </div>
    </div>

    <template #footer>
      <div class="flex items-center gap-2 w-full">
        <CInputDelete
          v-if="!editing.isNew"
          :label="$t('general.label.delete')"
          :message="$t('system.oauthApps.deleteConfirm')"
          :header="providerLabel(editing.handle)"
          size="small"
          data-test-id="oauth-app-delete"
          @confirm="handleDelete(editing)"
        />
        <Button
          :label="$t('general.label.cancel')"
          class="ms-auto"
          severity="secondary"
          text
          size="small"
          @click="modal = false"
        />
        <Button
          :label="$t('general.label.save')"
          size="small"
          :loading="saving"
          @click="handleSave"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { connectorTagLabel } from './tags'
import OAuthRedirectField from './OAuthRedirectField.vue'
import OAuthSetupGuide from './OAuthSetupGuide.vue'

const { CEmptyState, CInputDelete, CInputSelect, CLoadingState, CViewContainer } = components

const { t, te } = useI18n()

// A provider by its readable name ("Google"), not its handle.
const providerLabel = handle => connectorTagLabel(t, te, handle)
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth')

const REDIRECT_PATH = '/oauth2/connection/callback'
const APP_KEYS = [
  'client-id',
  'client-secret',
  'auth-url',
  'token-url',
  'auth-params',
  'pkce',
  'identity-url',
  'identity-email-field',
]

const loading = ref(false)
const saving = ref(false)
const modal = ref(false)
const apps = ref([])
const redirectURL = ref('')
const catalogProviders = ref([])

const editing = reactive({
  isNew: true,
  handle: '',
  clientID: '',
  clientSecret: '',
})

// All providers the catalog defines — the create picker. Picking one that is
// already configured just re-enters its credentials.
const availableProviders = computed(() => catalogProviders.value.filter(p => p.handle))

// The blueprint for the provider being edited — drives the setup guidance.
const selectedProvider = computed(() =>
  catalogProviders.value.find(p => p.handle === editing.handle),
)

function appPrefix(handle) {
  return `connection.oauth.apps.${handle}.`
}

// Catalog provider blueprints, via the raw client (typed method not generated).
async function loadProviders() {
  try {
    const res = await $SystemAPI.api().get('/connections/oauth-apps')
    const payload = res?.data?.response ?? res?.data
    catalogProviders.value = Array.isArray(payload) ? payload : []
  } catch {
    // Catalog unavailable — the form falls back to a free-text provider name.
    catalogProviders.value = []
  }
}

async function load() {
  loading.value = true
  try {
    const current = await $SystemAPI.settingsCurrent()
    const oauth = current?.connection?.oauth || {}
    // Endpoints come from the provider catalog now; settings hold only the
    // credentials. The backend drops a provider whose keys were all deleted.
    apps.value = (oauth.apps || []).filter(a => a && a.handle)
    const authBase = ($Auth?.authURL || `${window.location.origin}/auth`).replace(/\/$/, '')
    redirectURL.value = oauth.redirectURL || `${authBase}${REDIRECT_PATH}`
  } catch (e) {
    $toast.toastErrorHandler(t('system.oauthApps.loadError'))(e)
  } finally {
    loading.value = false
  }
}

function openEditor(app) {
  Object.assign(editing, {
    isNew: !app,
    handle: app?.handle || '',
    clientID: '',
    clientSecret: '',
  })
  modal.value = true
}

function validate() {
  if (!editing.handle.trim()) return t('system.oauthApps.editor.handleRequired')
  if (editing.isNew && (!editing.clientID.trim() || !editing.clientSecret.trim())) {
    return t('system.oauthApps.editor.credentialsRequired')
  }
  return ''
}

async function handleSave() {
  const error = validate()
  if (error) {
    $toast.toastWarning(error)
    return
  }

  const prefix = appPrefix(editing.handle.trim())
  // Only credentials + the shared redirect live in settings; endpoints come
  // from the provider catalog. Secrets are write-only — sent only when typed.
  const values = [{ name: 'connection.oauth.redirect-url', value: redirectURL.value }]
  if (editing.clientID.trim()) {
    values.push({ name: `${prefix}client-id`, value: editing.clientID.trim() })
  }
  if (editing.clientSecret.trim()) {
    values.push({ name: `${prefix}client-secret`, value: editing.clientSecret.trim() })
  }

  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({ values })
    $toast.toastSuccess(t('system.oauthApps.saveSuccess'))
    modal.value = false
    await load()
  } catch (e) {
    $toast.toastErrorHandler(t('system.oauthApps.saveError'))(e)
  } finally {
    saving.value = false
  }
}

async function handleDelete(app) {
  const prefix = appPrefix(app.handle)
  const values = APP_KEYS.map(k => ({ name: `${prefix}${k}`, value: null }))
  try {
    await $SystemAPI.settingsUpdate({ values })
    modal.value = false
    $toast.toastSuccess(t('system.oauthApps.deleteSuccess'))
    await load()
  } catch (e) {
    $toast.toastErrorHandler(t('system.oauthApps.deleteError'))(e)
  }
}

async function copyRedirectURL() {
  try {
    await navigator.clipboard.writeText(redirectURL.value)
    $toast.toastSuccess(t('general.label.copied'))
  } catch {
    // Clipboard may be blocked; the field is selectable as a fallback.
  }
}

onMounted(() => {
  load()
  loadProviders()
})
</script>
