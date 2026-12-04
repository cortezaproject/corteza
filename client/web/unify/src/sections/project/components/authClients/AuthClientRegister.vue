<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="ac-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ac-counts"
      >
        {{ $t(`${BASE}.count`, { count: clients.length }, clients.length) }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="ac-read-only">
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed && (loading || clients.length || canCreate)"
      :searchable="loading || !!clients.length"
      v-model:query="query"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="ac"
    >
      <template v-if="canCreate" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="ac-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CEmptyState v-if="failed" data-test-id="ac-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CPanel flush v-else-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="row => (row.shared ? '' : 'cursor-pointer')"
        data-test-id="ac-table"
        @row-click="!$event.data.shared && open($event.data.id)"
      >
        <Column :header="$t(`${BASE}.columns.client`)">
          <template #body="{ data: c }">
            <div
              class="flex items-center gap-3"
              :data-test-id="c.shared ? 'ac-row-shared' : `ac-row-${c.id}`"
            >
              <ItemTile
                v-if="!c.shared"
                :icon="c.tile.icon"
                :color="c.color"
                kind="system:auth-client"
                kind-fallback
              />
              <div class="min-w-0">
                <div class="text-item-title inline-flex flex-wrap items-center gap-1.5">
                  <span class="whitespace-normal break-words">{{ c.name }}</span>
                  <CLabelList
                    v-if="c.labels"
                    :labels="c.labels"
                    :projectID="String(project.projectID)"
                    small
                  />
                </div>
                <div class="text-caption whitespace-normal break-words">{{ c.subtitle }}</div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.grant`)">
          <template #body="{ data: c }">
            <CTypeChip :icon="c.grantIcon" :label="c.grantLabel" />
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.status`)">
          <template #body="{ data: c }">
            <CPill :tone="c.tone" :data-test-id="`ac-row-status-${c.status}`">
              {{ c.statusLabel }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.signsIn`)">
          <template #body="{ data: c }">
            <span class="text-sm whitespace-normal break-words">{{ c.where }}</span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: c }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(c)"
                :label="menuLabel(c)"
                :test-id="`ac-row-menu-${c.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else bare data-test-id="ac-none">
            {{ $t('project.console.register.none') }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      v-else-if="pending"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
    />

    <CCardGrid
      v-else
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      data-test-id="ac-grid"
    >
      <CCard
        v-for="c in paged"
        :key="c.id"
        :items="menuOf(c)"
        :menu-label="menuLabel(c)"
        :menu-test-id="`ac-menu-${c.id}`"
        :icon="c.tile.icon"
        :hue="c.tile.hue"
        :clickable="!c.shared"
        :data-test-id="c.shared ? 'ac-shared' : `ac-card-${c.id}`"
        @click="!c.shared && open(c.id)"
      >
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span class="font-bold whitespace-normal break-words" data-test-id="ac-card-name">
              {{ c.name }}
            </span>
            <CLabelList
              v-if="c.labels"
              :labels="c.labels"
              :projectID="String(project.projectID)"
              small
            />
          </span>
        </template>
        <template #subtitle>
          <span class="whitespace-normal break-words">{{ c.subtitle }}</span>
        </template>
        <template #aside>
          <CPill :tone="c.tone" :data-test-id="`ac-card-status-${c.status}`">
            {{ c.statusLabel }}
          </CPill>
        </template>
        <span v-if="c.description" class="whitespace-normal break-words">{{ c.description }}</span>
        <template #chips>
          <CTypeChip :icon="c.grantIcon" :label="c.grantLabel" />
        </template>
        <template #footer>
          <span class="flex-1 min-w-0 whitespace-normal break-words" data-test-id="ac-card-where">
            {{ c.where }}
          </span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="ac" />

    <CEmptyState v-if="!pending && !failed && !clients.length" data-test-id="ac-empty">
      {{ $t(`${BASE}.${canCreate ? 'empty' : 'emptyReadOnly'}`) }}
    </CEmptyState>
  </div>

  <AuthClientPanel
    v-else-if="openId === 'new' || openClient"
    :client="openClient"
    :projectID="String(project.projectID)"
    :editable="openClient ? openClient.canUpdate : canCreate"
    :deletable="!!openClient?.canDelete"
    :roles="roles"
    :groups="groups"
    :users="users"
    :write="writeClient"
    :reload="() => store.load(project)"
    :secret="secret && secret.id === openClient?.id ? secret.value : ''"
    @back="close"
    @created="c => replace(c.id)"
    @delete="remove"
    @regenerate="regenerate"
    @dismiss-secret="secret = null"
  />

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="ac-back"
    @back="close"
  />
</template>

<script setup>
import {
  components,
  useConfirmDelete,
  useHeldLoading,
  useRBACStore,
  useClientPages,
} from '@planetcrust/human-vue'
import ItemTile from '@/components/ItemTile.vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  actingUsers,
  authClientPayload,
  clientStatus,
  clientTile,
  grantIcon,
} from '../../config/authClients'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { personName, withNames } from '../../config/people'
import { endUsersOf } from '../../config/endUsers'
import { textMatches } from '../../config/registerFilters'
import {
  useAreaCapability,
  useReadOnlyLine,
  useRoleVersion,
} from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useAuthClientsStore } from '../../stores/authClients'
import { useConsoleStore } from '../../stores/console'
import { stampOf } from '../../composables/usePaneForm'
import { useItemMenu } from '../../composables/useItemMenu'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import AuthClientPanel from './AuthClientPanel.vue'

// Build › Auth clients: the OAuth2 clients the project's interfaces and
// outside systems sign in through, shared by every version, as cards or a
// list. The platform's own client, which Pages and Custom apps sign in
// through, leads the register and is the platform admins' to manage. A client
// opens in the pane, where a new client's secret, or a regenerated one, shows
// once.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.authClients'
const TONES = { enabled: 'positive', disabled: 'neutral', scheduled: 'info', expired: 'attention' }

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CLabelList,
  CPanel,
  CPill,
  CTableSkeleton,
  CTypeChip,
} = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useAuthClientsStore()
const consoleStore = useConsoleStore()
const rbac = useRBACStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const roleVersion = useRoleVersion(() => props.project)

const mayEdit = useAreaCapability(roleVersion, 'build.clients', 'edit')
const canCreate = computed(() => mayEdit.value || rbac.can('system/', 'auth-client.create'))
// Auth clients are changed on any version, so the line shows on any version.
const readOnly = useReadOnlyLine(roleVersion, true, canCreate)

const clients = computed(() => store.clientsFor(props.project))
const groups = computed(() => store.groupsFor(props.project))
const roles = computed(() => consoleStore.endUserRolesFor(roleVersion.value))
const users = computed(() =>
  withNames(
    actingUsers(
      endUsersOf(roles.value, id => consoleStore.userById(id)),
      consoleStore.membersFor(props.project),
    ),
    t('project.console.people.hidden'),
  ),
)

const nameOf = id => personName(id, consoleStore.userById)

const query = ref('')

const grantLabel = g => (g ? t(`${BASE}.grants.${g}`) : t(`${BASE}.grants.none`))

// "Sends people back to https://…" / "Acts as Ana".
const whereOf = c => {
  if (c.grant === 'client_credentials') {
    if (!c.impersonateUser) return ''
    const name = nameOf(c.impersonateUser)
    return name ? t(`${BASE}.actsAs`, { name }) : t(`${BASE}.actsAsHidden`)
  }
  if (!c.redirectURIs.length) return t(`${BASE}.noRedirect`)
  return t(`${BASE}.redirectsTo`, { uri: c.redirectURIs[0] }, c.redirectURIs.length)
}

const SHARED = computed(() => ({
  id: 'shared',
  shared: true,
  name: t(`${BASE}.shared.name`),
  subtitle: t(`${BASE}.shared.subtitle`),
  description: t(`${BASE}.shared.description`),
  grantIcon: grantIcon('authorization_code'),
  tile: clientTile({ enabled: true }),
  grantLabel: grantLabel('authorization_code'),
  status: 'shared',
  statusLabel: t(`${BASE}.shared.status`),
  tone: 'info',
  where: t(`${BASE}.shared.where`),
}))

const rows = computed(() => [
  ...(textMatches(query.value, SHARED.value.name) ? [SHARED.value] : []),
  ...clients.value
    .filter(c => textMatches(query.value, c.name, c.handle, c.description, ...c.redirectURIs))
    .map(c => {
      const status = clientStatus(c)
      return {
        ...c,
        subtitle: c.handle,
        grantIcon: grantIcon(c.grant),
        tile: clientTile(c),
        grantLabel: grantLabel(c.grant),
        status,
        statusLabel: t(`${BASE}.status.${status}`),
        tone: TONES[status],
        where: whereOf(c),
      }
    }),
])

const pages = useClientPages(rows, { resetOn: () => query.value })
const paged = pages.rows

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([
      store.load(props.project),
      consoleStore.loadEndUserRoles(roleVersion.value).catch(() => {}),
    ])
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(
  () => roleVersion.value.projectID,
  (id, was) => id !== was && consoleStore.loadEndUserRoles(roleVersion.value).catch(() => {}),
)

// --- the pane --------------------------------------------------------------

const { openId, open, replace, close } = useOpenPanel()

const openClient = computed(() =>
  openId.value && openId.value !== 'new'
    ? clients.value.find(c => c.id === openId.value) || null
    : null,
)

// A secret shown once: the client it is for and its value.
const secret = ref(null)

watch(openId, id => {
  if (secret.value?.id !== id) secret.value = null
})

// Stores the pane's form: a new client, whose secret is shown once, or the
// open one stamped with the version it was opened at.
const writeClient = async (form, opts) => {
  const open = openClient.value
  if (open) {
    return store.update(props.project, {
      ...authClientPayload(form, { client: open }),
      updatedAt: stampOf(open, opts),
    })
  }
  const { client, secret: value } = await store.create(
    props.project,
    authClientPayload(form, { projectID: props.project.projectID }),
  )
  secret.value = value ? { id: client.id, value } : null
  return client
}

const remove = c =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: c.name }),
    acceptProps: { label: t(`${BASE}.delete`), 'data-test-id': 'ac-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.remove(props.project, c.id)
        if (openId.value === c.id) close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

const regenerate = c =>
  confirmDelete({
    header: t(`${BASE}.regenerateHeader`),
    message: t(`${BASE}.regenerateConfirm`, { name: c.name }),
    acceptProps: { label: t(`${BASE}.regenerate`), 'data-test-id': 'ac-regenerate-confirm' },
    onConfirm: async () => {
      try {
        const value = await store.regenerateSecret(c.id)
        secret.value = value ? { id: c.id, value } : null
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.regenerateFailed`))(err)
      }
    },
  })

// An auth client's ⋮: Permissions, then Delete as its rights allow. The
// shared built-in client has none.
const itemMenu = useItemMenu()
const menuLabel = c => itemMenu.label(c.name)
const clientMenu = itemMenu.registerMenu({
  type: 'corteza::system:auth-client',
  nameOf: c => c.name,
  editable: true,
  canDelete: c => !!c.canDelete,
  onDelete: remove,
})
const menuOf = c => (c.shared ? [] : clientMenu(c))
</script>
