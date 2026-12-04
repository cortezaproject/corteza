<template>
  <div class="flex flex-col" data-test-id="cs-setup">
    <PanelHeader
      :title="headerTitle"
      :subtitle="headerSubtitle"
      :back-label="toCards ? $t(`${BASE}.allConnections`) : $t(`${BASE}.back`)"
      back-test-id="cs-back"
      :editable="!!form && canEdit"
      :savable="!!form && canEdit"
      :save-label="formRef?.submitLabel"
      :save-test-id="formRef?.oauth ? 'cs-sign-in' : 'cs-save'"
      :can-save="!!formRef?.canSubmit && !formRef?.busy"
      :dirty="!!formRef?.dirty"
      :status="headerStatus"
      :saved-at="savedAt"
      :error="formRef?.error"
      :deletable="!!form && !!formRef?.editing && canEdit"
      :delete-label="$t(`${BASE}.delete`)"
      @back="goBack"
      @save="formRef?.submit()"
      @delete="formRef?.remove()"
    >
      <template #tile>
        <ConnectorLogo :icon="entry.connection?.meta?.icon" :name="connectorName(entry)" />
      </template>
      <template v-if="form && formRef?.editing" #actions>
        <Button
          v-if="formRef?.oauth && formRef?.signedIn && !formRef?.dirty"
          :label="$t(`${BASE}.signInAgain`, { provider })"
          icon="pi pi-sign-in"
          size="small"
          severity="secondary"
          variant="outlined"
          :loading="formRef?.busy === 'connect'"
          :disabled="!!formRef?.busy"
          data-test-id="cs-sign-in-again"
          @click="formRef?.signInAgain()"
        />
        <Button
          :label="$t(`${BASE}.check`)"
          icon="pi pi-verified"
          size="small"
          severity="secondary"
          variant="outlined"
          :loading="formRef?.busy === 'check'"
          :disabled="!!formRef?.busy"
          data-test-id="cs-check"
          @click="formRef?.check()"
        />
      </template>
    </PanelHeader>

    <PanelBody class="flex flex-col gap-4">
      <ConnectorUpdateNotice
        v-if="!entry.missing && entry.connection?.updateAvailable"
        :entry="entry"
        class="max-w-3xl"
      />

      <p
        v-if="entry.missing"
        class="flex items-start gap-2 text-sm text-amber-700 dark:text-amber-400 max-w-3xl whitespace-normal break-words"
        data-test-id="cs-missing"
      >
        <i class="pi pi-exclamation-triangle mt-0.5" />
        <span>{{ $t('project.console.connections.catalogue.missing') }}</span>
      </p>

      <div
        v-else-if="signInMissing"
        class="flex flex-wrap items-start gap-3 rounded-xl border border-amber-300 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/40 p-4"
        data-test-id="cs-sign-in-missing"
      >
        <i class="pi pi-info-circle text-amber-700 dark:text-amber-400 mt-0.5" />
        <div class="flex-1 min-w-60 flex flex-col gap-1">
          <span class="text-sm font-semibold text-color">
            {{ $t(`${BASE}.signInMissing.title`, { provider }) }}
          </span>
          <span class="text-description">
            {{
              canRegister
                ? $t(`${BASE}.signInMissing.admin`, { provider })
                : $t(`${BASE}.signInMissing.others`, { provider })
            }}
          </span>
        </div>
        <Button
          v-if="canRegister"
          :label="$t(`${BASE}.signInMissing.action`, { provider })"
          icon="pi pi-key"
          size="small"
          data-test-id="cs-register-sign-in"
          @click="registering = true"
        />
      </div>

      <CLoadingState v-if="loading" />

      <CEmptyState v-else-if="failed" data-test-id="cs-failed">
        {{ $t(`${BASE}.loadFailed`) }}
      </CEmptyState>

      <CPanel v-else-if="form">
        <ConnectionForm
          ref="formRef"
          :connection="entry.connection"
          :cc="form === 'new' ? null : form"
          :project-i-d="projectID"
          :provider="provider"
          :oauth-ready="!signInMissing"
          :suggested-name="newConnectionName(connectorName(entry), connections)"
          :can-edit="canEdit"
          @changed="onChanged"
          @ready="form = null"
          @deleted="onDeleted"
        />
      </CPanel>

      <section v-else data-test-id="cs-connections">
        <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
          <CCard
            v-for="cc in connections"
            :key="cc.configurationID"
            :hue="STATE_HUE[connectionState(cc)]"
            icon="pi pi-link"
            clickable
            :items="menuOf(cc)"
            :menu-label="itemMenu.label(cc.name)"
            :data-test-id="`cs-connection-${cc.configurationID}`"
            @click="form = cc"
          >
            <template #title>{{ cc.name }}</template>
            <template #aside>
              <CPill
                :tone="STATE_HUE[connectionState(cc)]"
                :data-test-id="`cs-state-${cc.configurationID}`"
              >
                {{ $t(`${BASE}.states.${connectionState(cc)}`) }}
              </CPill>
            </template>
            {{ $t(`${BASE}.stateHints.${connectionState(cc)}`, { provider }) }}
          </CCard>
          <button
            v-if="canEdit && !entry.missing"
            type="button"
            class="rounded-xl border border-dashed border-surface p-4 flex items-center justify-center gap-2 text-sm font-medium text-primary hover:border-primary transition min-h-28"
            data-test-id="cs-new"
            @click="form = 'new'"
          >
            <i class="pi pi-plus" />
            {{ $t(`${BASE}.newConnection`) }}
          </button>
        </CCardGrid>
        <CEmptyState v-if="!connections.length && !(canEdit && !entry.missing)">
          {{ $t(`${BASE}.none`) }}
        </CEmptyState>
      </section>
    </PanelBody>

    <ConnectionAuthSetup
      v-if="canRegister && entry.oauthApp"
      v-model:visible="registering"
      :provider="entry.oauthApp"
      :already-configured="false"
      @saved="onRegistered"
      @skip="registering = false"
    />
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import ConnectionAuthSetup from '../../../admin/views/system/Connection/ConnectionAuthSetup.vue'
import ConnectorLogo from '../../../admin/views/system/Connection/ConnectorLogo.vue'
import { connectorTagLabel } from '../../../admin/views/system/Connection/tags'
import { connectionState, newConnectionName } from '../../config/connectionSetup'
import { connectorName, connectorProvider } from '../../config/connections'
import { CARD_COLUMNS, CARD_MIN_WIDTH } from '../../config/projects'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import ConnectionForm from './ConnectionForm.vue'
import ConnectorUpdateNotice from './ConnectorUpdateNotice.vue'
import { useItemMenu } from '../../composables/useItemMenu'

// A connector open in Build › Connections: what it is and who provides it,
// this project's connections of it as cards, and the form for a new or a
// saved one in their place. With no connection yet it opens on the form for
// the first. When the provider sign-in it offers is not registered on the
// instance, someone allowed to change instance settings registers it here;
// anyone else is told an administrator does it once. `refresh` asks the host
// to read the connectors again.
const props = defineProps({
  entry: { type: Object, required: true },
  projectID: { type: String, required: true },
  canEdit: { type: Boolean, default: false },
})

const emit = defineEmits(['back', 'refresh'])

const BASE = 'project.console.connections.setup'

const STATE_HUE = { connected: 'green', signIn: 'amber', unfinished: 'amber' }

const { CCard, CCardGrid, CEmptyState, CLoadingState, CPanel, CPill } = components
const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const rbac = useRBACStore()

const provider = computed(() =>
  connectorProvider(props.entry, tag => connectorTagLabel(t, te, tag)),
)

const signInMissing = computed(() => !!props.entry.oauthApp && !props.entry.oauthReady)
const canRegister = computed(() => rbac.can('system/', 'settings.manage'))
const registering = ref(false)

const connections = ref([])
const loading = ref(true)
const failed = ref(false)
// The connection in the form: 'new', a saved one, or none for the cards.
const form = ref(null)

const load = async ({ openFirst = false } = {}) => {
  failed.value = false
  try {
    const { set = [] } = await $SystemAPI.configuredConnectionList({
      connectionID: props.entry.connection.connectionID,
      projectID: props.projectID,
      limit: 200,
    })
    connections.value = set || []
    if (openFirst && !connections.value.length && props.canEdit && !props.entry.missing) {
      form.value = 'new'
    }
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => load({ openFirst: true }))

watch(
  () => props.entry.connection?.connectionID,
  () => {
    form.value = null
    loading.value = true
    load({ openFirst: true })
  },
)

const formRef = ref(null)
const savedAt = ref(null)
// "Saved" belongs to the connection that was saved: it stays while a new one
// becomes the saved one, and goes when another opens.
watch(
  () => (form.value === 'new' ? 'new' : form.value?.configurationID || ''),
  (now, was) => {
    if (was === 'new' && now) return
    savedAt.value = null
  },
)

// With a connection open and others to go back to, back goes to the cards.
const toCards = computed(() => !!form.value && connections.value.length > 0)
const goBack = () => (toCards.value ? (form.value = null) : emit('back'))

const connectorLine = computed(() =>
  [connectorName(props.entry), provider.value].filter(Boolean).join(' · '),
)
const headerTitle = computed(() => {
  if (form.value === 'new') return t(`${BASE}.newTitle`)
  if (form.value) return form.value.name
  return connectorName(props.entry)
})
const headerSubtitle = computed(() => (form.value ? connectorLine.value : provider.value))

const headerStatus = computed(() => {
  if (['save', 'connect'].includes(formRef.value?.busy)) return 'saving'
  if (formRef.value?.status === 'error') return 'error'
  return savedAt.value ? 'saved' : 'idle'
})

// A save keeps the form on what was saved, so a new connection becomes the
// saved one it is now.
const onChanged = async saved => {
  savedAt.value = new Date()
  await load()
  emit('refresh')
  if (form.value && saved?.configurationID) {
    form.value = connections.value.find(c => c.configurationID === saved.configurationID) || saved
  }
}

const onDeleted = async () => {
  form.value = null
  await load()
  emit('refresh')
}

const onRegistered = () => {
  registering.value = false
  emit('refresh')
}

// A connection card's ⋮: Permissions on the connection for whoever may grant,
// then Delete for whoever may change the project's connections.
const itemMenu = useItemMenu()
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:configured-connection',
  idOf: cc => cc.configurationID,
  nameOf: cc => cc.name,
  editable: computed(() => props.canEdit),
  canGrant: cc => !!cc.canGrant,
  canDelete: cc => cc.canDeleteConfiguredConnection !== false,
  onDelete: cc =>
    itemMenu.confirmRemove({
      name: cc.name,
      header: cc.name,
      message: t(`${BASE}.deleteConfirm`),
      remove: () => $SystemAPI.configuredConnectionDelete({ connectionID: cc.configurationID }),
      after: onDeleted,
    }),
})
</script>
