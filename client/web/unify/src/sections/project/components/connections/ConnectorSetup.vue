<template>
  <div class="flex flex-col" data-test-id="cs-setup">
    <RecordHeader
      :title="connectorName(entry)"
      :subtitle="provider"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="cs-back"
      @back="$emit('back')"
    >
      <template #tile>
        <ConnectorLogo :icon="entry.connection?.meta?.icon" :name="connectorName(entry)" />
      </template>
    </RecordHeader>

    <div class="p-5 flex flex-col gap-5">
      <p
        v-if="entry.connection?.meta?.description"
        class="text-sm text-muted-color max-w-3xl whitespace-normal break-words"
      >
        {{ entry.connection.meta.description }}
      </p>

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
        class="flex flex-wrap items-start gap-3 rounded-xl border border-amber-300 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/40 p-4 max-w-3xl"
        data-test-id="cs-sign-in-missing"
      >
        <i class="pi pi-info-circle text-amber-700 dark:text-amber-400 mt-0.5" />
        <div class="flex-1 min-w-60 flex flex-col gap-1">
          <span class="text-sm font-semibold text-color">
            {{ $t(`${BASE}.signInMissing.title`, { provider }) }}
          </span>
          <span class="text-sm text-muted-color whitespace-normal break-words">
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

      <div v-if="loading" class="flex justify-center py-10">
        <ProgressSpinner />
      </div>

      <CEmptyState v-else-if="failed" data-test-id="cs-failed">
        {{ $t(`${BASE}.loadFailed`) }}
      </CEmptyState>

      <ConnectionForm
        v-else-if="form"
        :connection="entry.connection"
        :cc="form === 'new' ? null : form"
        :project-i-d="projectID"
        :provider="provider"
        :oauth-ready="!signInMissing"
        :suggested-name="newConnectionName(connectorName(entry), connections)"
        :can-edit="canEdit"
        :backable="connections.length > 0"
        @back="form = null"
        @changed="onChanged"
        @ready="form = null"
        @deleted="onDeleted"
      />

      <section v-else class="flex flex-col gap-3" data-test-id="cs-connections">
        <h3 class="text-sm font-semibold text-color">{{ $t(`${BASE}.connections`) }}</h3>
        <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS">
          <CCard
            v-for="cc in connections"
            :key="cc.configurationID"
            :hue="STATE_HUE[connectionState(cc)]"
            icon="pi pi-link"
            clickable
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
    </div>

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
import RecordHeader from '../shared/RecordHeader.vue'
import ConnectionForm from './ConnectionForm.vue'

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

const { CCard, CCardGrid, CEmptyState, CPill } = components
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

// A save keeps the form on what was saved, so a new connection becomes the
// saved one it is now.
const onChanged = async saved => {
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
</script>
