<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ headerTitle }}</span>
  </Teleport>

  <div class="flex flex-col h-full">
    <CViewContainer class="flex-1 min-h-0" width="sections">
      <CEditorSections>
        <template #toolbar>
          <CPageHeader
            v-if="connection"
            :title="connectorName"
            :description="connection.meta?.description"
            data-test-id="configure-header"
          >
            <template #tile>
              <ConnectorLogo :icon="connection.meta?.icon" :name="connectorName" />
            </template>
            <template v-if="connection.meta?.description" #description>
              <CMarkdownLine :source="connection.meta.description" />
            </template>
            <template v-if="connection.updateAvailable" #actions>
              <CPill tone="amber" data-test-id="configure-update-available">
                {{ $t('system.connections.list.updateAvailable') }}
              </CPill>
            </template>
            <template v-if="hasHeaderActions" #toolbar>
              <div
                class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 w-full border-t border-surface"
              >
                <div class="flex flex-wrap items-center gap-2">
                  <Button
                    v-if="installed && connection.source === 'catalog'"
                    :label="
                      connection.updateAvailable
                        ? $t('system.connections.list.update')
                        : $t('system.connections.resync.button')
                    "
                    :icon="connection.updateAvailable ? 'pi pi-refresh' : 'pi pi-sync'"
                    :severity="connection.updateAvailable ? 'warn' : 'secondary'"
                    :text="!connection.updateAvailable"
                    data-test-id="configure-resync"
                    size="small"
                    :loading="resyncing || updating === connection.connectionID"
                    v-tooltip.bottom="$t('system.connections.resync.hint')"
                    @click="connection.updateAvailable ? confirmUpdate(connection) : handleResync()"
                  />
                  <Button
                    v-if="installed && oauthAppHandle && providerConfigured"
                    :label="
                      $t('system.connections.authSetup.credentialsButton', {
                        provider: providerName,
                      })
                    "
                    icon="pi pi-key"
                    severity="info"
                    outlined
                    size="small"
                    data-test-id="configure-sign-in"
                    @click="authModal = true"
                  />
                </div>
                <div class="ms-auto flex flex-wrap items-center gap-2">
                  <CInputDelete
                    v-if="installed && connection.canDeleteConnection"
                    :label="$t('system.connections.list.uninstall')"
                    :message="$t('system.connections.list.uninstallConfirm')"
                    :header="connectorName"
                    icon="pi pi-trash"
                    severity="danger"
                    outlined
                    size="small"
                    data-test-id="configure-uninstall"
                    @confirm="handleUninstall"
                  />
                  <CPermissionsButton
                    v-if="mayGrant"
                    v-tooltip.bottom="$t('general.label.permissions')"
                    :resource="`corteza::system:connection/${connection.connectionID}`"
                    :title="connectorName || connection.connectionID"
                    :target="connectorName || connection.connectionID"
                  />
                </div>
              </div>
            </template>
          </CPageHeader>
        </template>

        <ConnectorSetupSteps v-if="setupSteps" :steps="setupSteps" />

        <div
          v-if="installed && signInMissing"
          class="flex flex-wrap items-start gap-3 rounded-xl border border-amber-300 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/40 p-4 shrink-0"
          data-test-id="configure-sign-in-missing"
        >
          <i class="pi pi-info-circle text-amber-700 dark:text-amber-400 mt-0.5" />
          <div class="flex-1 min-w-60 flex flex-col gap-1">
            <span class="text-sm font-semibold text-color">
              {{ $t('system.connections.signIn.title', { provider: providerName }) }}
            </span>
            <span class="text-description">
              {{ $t('system.connections.signIn.body', { provider: providerName }) }}
              <template v-if="hasServiceAccount">
                {{ $t('system.connections.signIn.serviceAccount') }}
              </template>
            </span>
          </div>
          <Button
            :label="$t('system.connections.authSetup.title', { provider: providerName })"
            icon="pi pi-key"
            size="small"
            data-test-id="configure-register-sign-in"
            @click="authModal = true"
          />
        </div>

        <CEditorSection
          v-if="connection && !installed"
          id="install"
          icon="pi pi-download"
          :title="$t('system.connections.list.install')"
          :description="$t('system.connections.install.body', { name: connectorName })"
          data-test-id="configure-install"
        >
          <Button
            :label="$t('system.connections.list.install')"
            icon="pi pi-download"
            size="small"
            :loading="installing"
            data-test-id="configure-install-button"
            @click="handleInstall"
          />
        </CEditorSection>

        <CEditorSection
          v-if="connection && installed"
          id="connections"
          resource="system:connection"
          :title="$t('system.connections.sections.connections.title')"
          :description="
            $t('system.connections.sections.connections.description', { name: connectorName })
          "
          flush
        >
          <ConfiguredConnectionsPanel
            :connection="connection"
            embedded
            @count="connectionCount = $event"
          />
        </CEditorSection>

        <CEditorSection
          v-if="connection && hasCapabilities"
          id="capabilities"
          icon="pi pi-gift"
          :title="$t('system.connections.sections.capabilities.title')"
          :description="
            $t('system.connections.sections.capabilities.description', { name: connectorName })
          "
        >
          <ConnectorCapabilities :connection="connection" />
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <ConnectionAuthSetup
      v-if="oauthAppHandle"
      v-model:visible="authModal"
      :provider="oauthAppHandle"
      :already-configured="providerConfigured"
      @saved="handleAuthSaved"
      @skip="authModal = false"
    />

    <CEditorActions :back-to="{ name: 'system.connections' }" />

    <ConnectorUpdateDialog
      :connector="pending"
      :busy="!!updating"
      @accept="accept"
      @cancel="cancel"
    />
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useRBACStore } from '@planetcrust/human-vue'
import ConfiguredConnectionsPanel from './ConfiguredConnectionsPanel.vue'
import ConnectionAuthSetup from './ConnectionAuthSetup.vue'
import ConnectorCapabilities from './ConnectorCapabilities.vue'
import ConnectorLogo from './ConnectorLogo.vue'
import ConnectorSetupSteps from './ConnectorSetupSteps.vue'
import { connectorTagLabel } from './tags'
import ConnectorUpdateDialog from './ConnectorUpdateDialog.vue'
import { useConnectorUpdate } from './useConnectorUpdate'

const {
  CEditorSection,
  CEditorSections,
  CInputDelete,
  CMarkdownLine,
  CPageHeader,
  CPill,
  CViewContainer,
} = components

const route = useRoute()
const router = useRouter()
const { t, te } = useI18n()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))

const connection = ref(null)

// OAuth connectors register their client id/secret in a setup dialog, opened
// from the sign-in banner while the provider has none, else the header button.
const OAUTH_METHOD = 'oauth2_authorization_code'
const authModal = ref(false)
const oauthAppHandle = ref('')
const providerConfigured = ref(false)

// The OAuth app handle the connector authenticates with, if any.
function oauthHandleOf(conn) {
  const svc = conn?.service
  if (!svc) return ''
  if (svc.auth?.method === OAUTH_METHOD) return svc.auth.oauthApp || ''
  const opt = (svc.authOptions || []).find(o => o.method === OAUTH_METHOD)
  return opt?.oauthApp || ''
}

// A provider is configured once its credentials live in settings; the backend
// only surfaces an app entry when at least one of its keys is set.
async function isProviderConfigured(handle) {
  if (!handle) return true
  try {
    const current = await $SystemAPI.settingsCurrent()
    const apps = current?.connection?.oauth?.apps || []
    return apps.some(a => a?.handle === handle)
  } catch {
    return false
  }
}

// The connector signs in with a provider this instance is not registered
// with yet; a connector offering another method can still be used meanwhile.
const signInMissing = computed(() => !!oauthAppHandle.value && !providerConfigured.value)
const hasServiceAccount = computed(() =>
  (connection.value?.service?.authOptions || []).some(o => o.method !== OAUTH_METHOD),
)

// A library connector is installed once it is imported and active; until
// then its page offers the install and nothing else.
const installed = computed(
  () =>
    !!connection.value &&
    (connection.value.source !== 'catalog' || connection.value.status === 'active'),
)
const hasCapabilities = computed(
  () =>
    !!connection.value?.operations?.length ||
    (connection.value?.resources || []).some(
      r => r.webhooks?.length || Object.keys(r.operations || {}).length,
    ),
)
const connectorName = computed(() => connection.value?.meta?.short || connection.value?.handle)

const mayGrant = computed(
  () => canGrant.value && !!connection.value?.connectionID && connection.value?.status === 'active',
)

// Whether the header has any button to put on its row under the title.
const hasHeaderActions = computed(() => {
  const c = connection.value
  if (!c) return false
  return (
    mayGrant.value ||
    (installed.value &&
      (c.source === 'catalog' ||
        c.canDeleteConnection ||
        !!(oauthAppHandle.value && providerConfigured.value)))
  )
})
const installing = ref(false)

async function handleInstall() {
  installing.value = true
  try {
    const imported = await $SystemAPI.connectionImport({ catalogID: connection.value.catalogID })
    const id = imported?.connectionID || connection.value.connectionID
    if (String(id) === String(connection.value.connectionID)) await loadConnection()
    else router.replace({ name: 'system.connections.configure', params: { connectionID: id } })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.connection.fetch.error'))(e)
  } finally {
    installing.value = false
  }
}

// The way from the library to a working connection: install, register the
// provider sign-in when the connector offers one, add a connection. Shown
// until the first connection exists.
const connectionCount = ref(null)
const setupSteps = computed(() => {
  if (!connection.value || connection.value.source !== 'catalog') return null
  if (installed.value && connectionCount.value !== 0) return null
  const steps = [{ key: 'install', done: installed.value }]
  if (oauthAppHandle.value) steps.push({ key: 'signIn', done: providerConfigured.value })
  steps.push({ key: 'connection', done: false })
  const current = steps.findIndex(s => !s.done)
  return steps.map((s, i) => ({
    key: s.key,
    label: t(`system.connections.steps.${s.key}`, { provider: providerName.value }),
    state: s.done ? 'done' : i === current ? 'current' : 'todo',
  }))
})

const providerName = computed(() => connectorTagLabel(t, te, oauthAppHandle.value))

function handleAuthSaved() {
  providerConfigured.value = true
  authModal.value = false
}

const resyncing = ref(false)
const { pending, updating, confirmUpdate, accept, cancel } = useConnectorUpdate(() =>
  loadConnection(),
)

// Re-import the connector definition from the catalog and refresh its automation
// functions live. Typed client method isn't generated, so call the axios instance.
async function handleResync() {
  if (!connection.value?.connectionID) return
  resyncing.value = true
  try {
    await $SystemAPI.api().post(`/connections/${connection.value.connectionID}/resync`)
    $toast.toastSuccess(t('system.connections.resync.success'))
    await loadConnection()
  } catch (e) {
    const detail = e?.response?.data?.error?.message || e?.message
    const prefix = t('system.connections.resync.error')
    $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
  } finally {
    resyncing.value = false
  }
}

// Uninstall removes the imported connection; the backend rejects it while any
// configured connection still references it, so surface that detail.
async function handleUninstall() {
  try {
    await $SystemAPI.connectionDelete({ connectionID: connection.value.connectionID })
    $toast.toastSuccess(t('notification.connection.delete.success'))
    router.push({ name: 'system.connections' })
  } catch (e) {
    const detail = e?.response?.data?.error?.message || e?.message
    const prefix = t('notification.connection.delete.error')
    $toast.toastDanger(detail ? `${prefix}: ${detail}` : prefix)
  }
}

const headerTitle = computed(() => {
  return (
    connection.value?.meta?.short ||
    connection.value?.handle ||
    t('system.connections.configurePage.title')
  )
})

async function loadConnection() {
  try {
    const loaded = await $SystemAPI.connectionRead({
      connectionID: route.params.connectionID,
    })
    if (loaded?.source === 'local' && loaded?.status === 'draft') {
      router.replace({
        name: 'system.connections.edit',
        params: { connectionID: route.params.connectionID },
      })
      return
    }
    connection.value = loaded

    const handle = oauthHandleOf(loaded)
    oauthAppHandle.value = handle
    providerConfigured.value = await isProviderConfigured(handle)
  } catch (e) {
    $toast.toastErrorHandler(t('notification.connection.fetch.error'))(e)
    router.push({ name: 'system.connections' })
  }
}

onMounted(() => loadConnection())

watch(() => route.params.connectionID, loadConnection)
</script>
