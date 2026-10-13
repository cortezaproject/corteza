<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ headerTitle }}</span>
  </Teleport>

  <div class="flex flex-col h-full">
    <CViewContainer scroll>
      <Card
        :pt="{
          body: { class: 'p-4 flex flex-col gap-2' },
          content: { class: 'p-0' },
        }"
        class="shrink-0"
      >
        <template #content>
          <div class="flex items-center justify-between gap-3 flex-wrap">
            <div class="flex items-center gap-3 min-w-0 flex-1">
              <ConnectorLogo
                v-if="connection"
                :icon="connection.meta?.icon"
                :name="connection.meta?.short || connection.handle"
              />
              <div class="flex flex-col gap-0.5 min-w-0">
                <span
                  v-if="connection?.meta?.description"
                  class="text-sm text-muted-color whitespace-normal break-words"
                >
                  {{ connection.meta.description }}
                </span>
                <span
                  v-if="installedFor"
                  class="text-xs text-muted-color whitespace-normal break-words"
                  data-test-id="configure-installed-for"
                >
                  {{ $t('system.connections.list.installedForProject') }}
                  <router-link
                    :to="{ name: 'project.open', params: { projectId: installedFor } }"
                    class="text-primary hover:underline"
                  >
                    {{ installedForName || installedFor }}
                  </router-link>
                </span>
              </div>
              <CPill
                v-if="connection?.updateAvailable"
                tone="amber"
                class="shrink-0"
                data-test-id="configure-update-available"
              >
                {{ $t('system.connections.list.updateAvailable') }}
              </CPill>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Button
                v-if="connection?.source === 'catalog'"
                :label="
                  connection.updateAvailable
                    ? $t('system.connections.list.update')
                    : $t('system.connections.resync.button')
                "
                :icon="connection.updateAvailable ? 'pi pi-refresh' : 'pi pi-sync'"
                :severity="connection.updateAvailable ? 'warn' : 'secondary'"
                :outlined="!connection.updateAvailable"
                data-test-id="configure-resync"
                size="small"
                :loading="resyncing || updating === connection.connectionID"
                v-tooltip.bottom="$t('system.connections.resync.hint')"
                @click="connection.updateAvailable ? confirmUpdate(connection) : handleResync()"
              />
              <Button
                v-if="oauthAppHandle && providerConfigured"
                :label="
                  $t('system.connections.authSetup.credentialsButton', { provider: providerName })
                "
                icon="pi pi-key"
                severity="secondary"
                outlined
                size="small"
                @click="authModal = true"
              />
              <CInputDelete
                v-if="connection?.canDeleteConnection"
                :label="$t('system.connections.list.uninstall')"
                :message="$t('system.connections.list.uninstallConfirm')"
                :header="connection.meta?.short || connection.handle"
                icon="pi pi-trash"
                severity="secondary"
                outlined
                size="small"
                @confirm="handleUninstall"
              />
              <CPermissionsButton
                v-if="canGrant && connection?.connectionID && connection?.status === 'active'"
                v-tooltip.bottom="$t('general.label.permissions')"
                :resource="`corteza::system:connection/${connection.connectionID}`"
                :title="connection.meta?.short || connection.handle || connection.connectionID"
                :target="connection.meta?.short || connection.handle || connection.connectionID"
              />
            </div>
          </div>
        </template>
      </Card>

      <div
        v-if="signInMissing"
        class="flex flex-wrap items-start gap-3 rounded-xl border border-amber-300 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/40 p-4 shrink-0"
        data-test-id="configure-sign-in-missing"
      >
        <i class="pi pi-info-circle text-amber-700 dark:text-amber-400 mt-0.5" />
        <div class="flex-1 min-w-60 flex flex-col gap-1">
          <span class="text-sm font-semibold text-color">
            {{ $t('system.connections.signIn.title', { provider: providerName }) }}
          </span>
          <span class="text-sm text-muted-color whitespace-normal break-words">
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

      <ConfiguredConnectionsPanel
        v-if="connection"
        :connection="connection"
        class="flex-1 min-h-0"
      />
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
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components, useRBACStore } from '@planetcrust/human-vue'
import ConfiguredConnectionsPanel from './ConfiguredConnectionsPanel.vue'
import ConnectionAuthSetup from './ConnectionAuthSetup.vue'
import ConnectorLogo from './ConnectorLogo.vue'
import { connectorTagLabel } from './tags'
import { useConnectorUpdate } from './useConnectorUpdate'

const { CInputDelete, CPill, CViewContainer } = components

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

// The project that installed this connector from its Setup › Connections,
// named once read; an unreadable project shows by its ID.
const installedFor = computed(() => connection.value?.labels?.installedByProject || '')
const installedForName = ref('')
watch(installedFor, async projectID => {
  installedForName.value = ''
  if (!projectID) return
  try {
    const p = await $SystemAPI.projectRead({ projectID })
    installedForName.value = p?.meta?.short || p?.handle || ''
  } catch {
    installedForName.value = ''
  }
})

const providerName = computed(() => connectorTagLabel(t, te, oauthAppHandle.value))

function handleAuthSaved() {
  providerConfigured.value = true
  authModal.value = false
}

const resyncing = ref(false)
const { updating, confirmUpdate } = useConnectorUpdate(() => loadConnection())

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
