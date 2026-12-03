<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="eu-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="eu-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="eu-read-only">
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed && (loading || people.length || canManage)"
      :searchable="loading || !!people.length"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="eu"
    >
      <template v-if="canManage" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="eu-new"
          @click="openAdd"
        />
      </template>
    </RegisterToolbar>

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        :row-hover="canManage"
        :row-class="() => (canManage ? 'cursor-pointer' : '')"
        data-test-id="eu-table"
        @row-click="canManage && openEdit($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.user`)">
          <template #body="{ data: u }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`eu-row-${u.id}`">
              <CUserAvatar :userID="u.id" :name="u.name" :hidden="u.hidden" size="lg" tooltip="" />
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span class="text-item-title" data-test-id="eu-row-name">{{ u.name }}</span>
                  <CPill
                    v-if="isSuspended(u)"
                    tone="negative"
                    icon="pi pi-ban"
                    data-test-id="eu-row-suspended"
                  >
                    {{ $t(`${BASE}.suspended`) }}
                  </CPill>
                </div>
                <div class="text-caption" data-test-id="eu-row-email">
                  {{ u.email }}
                </div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.roles`)">
          <template #body="{ data: u }">
            <div class="flex flex-wrap gap-1.5" data-test-id="eu-row-roles">
              <CPill
                v-if="u.group"
                tone="purple"
                variant="outline"
                icon="pi pi-users"
                :data-test-id="`eu-group-${u.group.userGroupID}`"
              >
                {{ u.group.name }}
              </CPill>
              <CPill
                v-for="r in u.groupRoles"
                :key="r.roleID"
                tone="purple"
                variant="outline"
                icon="pi pi-id-card"
                :data-test-id="`eu-role-${r.roleID}`"
              >
                {{ r.name }}
              </CPill>
              <CPill
                v-for="r in u.roles"
                :key="r.roleID"
                tone="plain"
                variant="outline"
                icon="pi pi-id-card"
                :data-test-id="`eu-role-${r.roleID}`"
              >
                {{ r.name }}
              </CPill>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.privacy`)">
          <template #body="{ data: u }">
            <div class="min-w-0" data-test-id="eu-row-privacy" :data-state="u.privacy?.state">
              <div class="text-sm whitespace-normal break-words" :class="privacyTone(u)">
                {{ privacyOf(u) }}
              </div>
              <div
                v-if="privacyDetail(u)"
                class="text-caption"
                data-test-id="eu-row-privacy-detail"
              >
                {{ privacyDetail(u) }}
              </div>
            </div>
          </template>
        </Column>
        <Column v-if="people.some(hasMenu)" class="w-12">
          <template #body="{ data: u }">
            <Button
              v-if="hasMenu(u)"
              icon="pi pi-ellipsis-v"
              severity="secondary"
              text
              size="small"
              :aria-label="$t(`${BASE}.menu.open`, { name: u.name })"
              data-test-id="eu-row-menu"
              @click.stop="showMenu($event, u)"
            />
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="failed" data-test-id="eu-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="eu-grid"
    >
      <CCard
        v-for="u in paged"
        :key="u.id"
        :icon="userKind.icon"
        :hue="userKind.hue"
        :clickable="canManage"
        :data-test-id="`eu-card-${u.id}`"
        @click="canManage && openEdit(u)"
      >
        <template #title>
          <span class="font-bold" data-test-id="eu-card-name">{{ u.name }}</span>
        </template>
        <template #subtitle>
          <span class="whitespace-normal break-words" data-test-id="eu-card-email">
            {{ u.email }}
          </span>
        </template>
        <template #aside>
          <CPill
            v-if="isSuspended(u)"
            tone="negative"
            icon="pi pi-ban"
            data-test-id="eu-card-suspended"
          >
            {{ $t(`${BASE}.suspended`) }}
          </CPill>
          <CPill v-else tone="positive" data-test-id="eu-card-active">
            {{ $t(`${BASE}.active`) }}
          </CPill>
        </template>
        <template v-if="hasMenu(u)" #menu>
          <Button
            icon="pi pi-ellipsis-v"
            severity="secondary"
            text
            size="small"
            aria-haspopup="true"
            :aria-expanded="menuFor === u ? 'true' : 'false'"
            :aria-label="$t(`${BASE}.menu.open`, { name: u.name })"
            data-test-id="eu-card-menu"
            @click="showMenu($event, u)"
          />
        </template>
        <template #chips>
          <CPill
            v-if="u.group"
            tone="purple"
            variant="outline"
            icon="pi pi-users"
            :data-test-id="`eu-group-${u.group.userGroupID}`"
          >
            {{ u.group.name }}
          </CPill>
          <CPill
            v-for="r in u.groupRoles"
            :key="r.roleID"
            tone="purple"
            variant="outline"
            icon="pi pi-id-card"
            :data-test-id="`eu-role-${r.roleID}`"
          >
            {{ r.name }}
          </CPill>
          <CPill
            v-for="r in u.roles"
            :key="r.roleID"
            tone="plain"
            variant="outline"
            icon="pi pi-id-card"
            :data-test-id="`eu-role-${r.roleID}`"
          >
            {{ r.name }}
          </CPill>
        </template>
        <template #footer>
          <span
            class="flex-1 min-w-0 flex items-start gap-1.5"
            data-test-id="eu-card-privacy"
            :data-state="u.privacy?.state"
          >
            <i :class="privacyIcon(u)" class="text-xs mt-1" />
            <span
              class="min-w-0 whitespace-normal break-words"
              :class="privacyTone(u)"
              data-test-id="eu-card-privacy-text"
            >
              {{ privacyOf(u) }}
            </span>
          </span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="eu" />

    <Menu ref="menuRef" :model="menuModel" popup data-test-id="eu-menu" @hide="menuFor = null">
      <template #item="{ item, props: menuProps }">
        <a v-bind="menuProps.action" :class="item.class" :data-test-id="`eu-menu-${item.key}`">
          <span :class="item.icon" />
          <span class="ms-2">{{ item.label }}</span>
        </a>
      </template>
    </Menu>
  </div>

  <EndUserPanel
    v-else-if="canManage && (openId === 'new' || openUser)"
    :user="openUser"
    :notice="notice.current"
    :describe-acceptance="privacyOf"
    :describe-detail="privacyDetail"
    :groups="groups"
    :exclude="people.map(u => u.id)"
    :can-create-users="canCreateUsers"
    :write="writeEntry"
    removable
    @back="close"
    @created="u => replace(u.id)"
    @remove="remove"
    @group="moveToGroup"
  />

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="eu-back"
    @back="close"
  />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import {
  components,
  hue,
  resourceKind,
  useConfirmDelete,
  useRBACStore,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { menuItemsOf, needsToAccept } from '../../config/endUsers'
import { personName, withNames } from '../../config/people'
import { useEditOrUpdate, useRoleVersion } from '../../composables/useAreaCapability'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useConsoleStore } from '../../stores/console'
import { useImpersonate } from '@/utils/impersonate'
import { formatDay } from '../../utils/time'
import PanelMissing from '../shared/PanelMissing.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import EndUserPanel from './EndUserPanel.vue'

const userKind = resourceKind('system:user')

// Build › End-users: the people added to the project, holding one of the
// version's end-user roles or in one of its user groups, each with their
// group, the roles they hold and the privacy notice version they accepted,
// as cards or a list, searchable and narrowed by whether they accepted the
// current version. A person is added with no access; roles reach them
// through their user group. One opens in the pane, where their group is
// picked, an acceptance is recorded on their behalf and they are removed.
// End-users are shared by every version, so they are managed on any version
// by an editor of End-users. The notice itself is Policies and Risk's.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.endUsers'
const GREEN = hue('green').text
const AMBER = hue('amber').text

const { CCard, CCardGrid, CEmptyState, CPanel, CPill, CTableSkeleton, CUserAvatar } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const rbac = useRBACStore()
const { confirmDelete } = useConfirmDelete()
const impersonate = useImpersonate()
const $Auth = inject('$Auth', null)

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const roleVersion = useRoleVersion(() => props.project)
// Build › End-users by the matrix, or update on the project.
const canManage = useEditOrUpdate(roleVersion, ['build.users'])
// Read-only once the roles have arrived: before then canManage is false for
// editors too.
const readOnly = computed(() => !!store.rolesFor(roleVersion.value).length && !canManage.value)
const canCreateUsers = computed(() => rbac.can('system/', 'user.create'))

const notice = computed(() => store.privacyNoticeFor(props.project))

const groups = computed(() => store.userGroupsFor(props.project))

const people = computed(() =>
  withNames(store.endUsersFor(props.project), t('project.console.people.hidden')),
)

const query = ref('')
const filter = ref({ status: '' })

const privacyState = u => (needsToAccept(u) ? 'pending' : u.privacy?.state || 'none')

// Narrowing by notice acceptance, offered once a notice is published.
const filters = computed(() =>
  notice.value.current
    ? [
        statusFilter({
          quick: true,
          label: t(`${BASE}.columns.privacy`),
          all: t('project.console.register.allStatuses'),
          items: people.value,
          statusOf: privacyState,
          labelOf: key => t(`${BASE}.privacyStates.${key}`),
          order: ['pending', 'accepted', 'none'],
        }),
      ]
    : [],
)

const shown = computed(() =>
  people.value.filter(
    u =>
      (!filter.value.status || privacyState(u) === filter.value.status) &&
      textMatches(
        query.value,
        u.name,
        u.email,
        u.group?.name,
        ...[...(u.roles || []), ...(u.groupRoles || [])].map(r => r.name),
      ),
  ),
)

const pages = useClientPages(shown, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!people.value.length) {
    return { id: 'eu-empty', text: t(`${BASE}.${readOnly.value ? 'emptyReadOnly' : 'empty'}`) }
  }
  if (!shown.value.length) return { id: 'eu-none', text: t('project.console.register.none') }
  return null
})

const countsLabel = computed(() => {
  const n = people.value.length
  const parts = [t(`${BASE}.count`, { count: n }, n)]
  const current = notice.value.current
  if (current) {
    const ok = people.value.filter(u => u.privacy?.state === 'accepted').length
    parts.push(t(`${BASE}.acceptedCount`, { count: ok, number: current.number }, ok))
  } else {
    parts.push(t(`${BASE}.noNotice`))
  }
  return parts.join(' · ')
})

const day = iso => formatDay(iso, locale.value)

const isSuspended = u => !!store.userById(u.id)?.suspended

// What the viewer may do to a person from their menu (menuItemsOf). Acting as
// them and suspending their account take the permissions on the user, not
// the right to manage End-users; removing takes the latter.
const menuOf = u =>
  menuItemsOf(store.userById(u.id), {
    self: u.id === String($Auth?.user?.userID),
    canAct: impersonate.available(),
    canRemove: canManage.value,
  })

const hasMenu = u => menuOf(u).length > 0

const MENU_ICONS = {
  actAs: 'pi pi-user',
  suspend: 'pi pi-ban',
  unsuspend: 'pi pi-check-circle',
  remove: 'pi pi-trash',
}

// One popup serves every card and row; show() re-anchors it on the button
// clicked rather than closing it.
const menuRef = ref(null)
const menuModel = ref([])
// The end user whose menu is open, so their card keeps its ⋮ shown.
const menuFor = ref(null)
const showMenu = (event, u) => {
  const run = {
    actAs: e => actAs(e, u),
    suspend: () => suspend(u),
    unsuspend: () => unsuspend(u),
    remove: () => remove(u),
  }
  menuModel.value = menuOf(u).map(key => ({
    key,
    label: t(`${BASE}.menu.${key}`),
    icon: MENU_ICONS[key],
    class: key === 'remove' ? 'text-red-600' : undefined,
    command: ({ originalEvent }) => run[key](originalEvent),
  }))
  menuFor.value = u
  menuRef.value?.show(event, event.currentTarget)
}

const suspend = u =>
  confirmDelete({
    header: t(`${BASE}.suspendHeader`),
    message: t(`${BASE}.suspendConfirm`, { name: u.name }),
    acceptProps: { label: t(`${BASE}.menu.suspend`), 'data-test-id': 'eu-suspend-confirm' },
    onConfirm: async () => {
      try {
        await store.suspendUser(u.id)
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.suspendFailed`))(err)
      }
    },
  })

const unsuspend = async u => {
  try {
    await store.unsuspendUser(u.id)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.unsuspendFailed`))(err)
  }
}

// Opens on the version's namespace, the application its end users work in.
const actAs = (event, u) => {
  const ns = String(props.project?.config?.namespaceID || '')
  impersonate.confirmStart(event, {
    userID: u.id,
    label: u.name || u.email,
    route: ns && ns !== '0' ? { name: 'pages', params: { slug: ns } } : '/',
  })
}

// "Accepted v2 on 03 Oct 2026" / "Hasn't accepted the current notice (v3)".
const privacyOf = u => {
  const p = u.privacy
  if (!p || p.state === 'none') return t(`${BASE}.privacyNoNotice`)
  if (p.state === 'accepted') {
    return t(`${BASE}.privacyAccepted`, { number: p.last.number, date: day(p.last.acceptedAt) })
  }
  return t(`${BASE}.privacyPending`, { number: p.current })
}

// How the current acceptance was given, or what they accepted before.
const privacyDetail = u => {
  const a = u.privacy?.last
  if (!a) return ''
  if (u.privacy.state === 'accepted') {
    if (a.method === 'self') return t(`${BASE}.privacyBySelf`)
    const name = personName(a.recordedBy, store.userById)
    const by = name ? t(`${BASE}.privacyRecordedBy`, { name }) : t(`${BASE}.privacyRecorded`)
    return a.note ? `${by} · ${a.note}` : by
  }
  return t(`${BASE}.privacyLastAccepted`, { number: a.number, date: day(a.acceptedAt) })
}

const privacyTone = u => (u.privacy?.state === 'accepted' ? 'text-color' : 'text-muted-color')

const privacyIcon = u => {
  const state = u.privacy?.state
  if (state === 'accepted') return `pi pi-check-circle ${GREEN}`
  if (state === 'pending') return `pi pi-exclamation-circle ${AMBER}`
  return 'pi pi-minus-circle'
}

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await store.loadEndUsers(props.project)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- add and edit ----------------------------------------------------------

const { openId, open, replace, close } = useOpenPanel()

// The person open in the pane; none while adding.
const openUser = computed(() =>
  openId.value && openId.value !== 'new'
    ? people.value.find(u => u.id === openId.value) || null
    : null,
)

const openAdd = () => open('new')

const openEdit = u => open(u.id)

// Stores the pane's entry: a new person, or one picked, added with no
// access, then an acceptance recorded on their behalf. Resolves to the
// person's ID.
const writeEntry = async form => {
  let userID
  if (form.tab === 'new') {
    userID = (await store.createEndUser(props.project, { ...form, privacyAccepted: false })).id
  } else {
    userID = form.user.id
    if (!openUser.value) await store.addEndUser(props.project, form.user)
  }
  if (form.privacyAccepted) {
    try {
      await store.recordPrivacyAcceptance(
        props.project,
        userID,
        form.privacyNote,
        form.privacyVersionID,
      )
    } catch (err) {
      if (err?.type === 'privacyNoticeNotCurrent') await store.loadPrivacyNotice(props.project)
      throw err
    }
  }
  return { id: userID }
}

// Puts the open person in the project's group `groupID`, or out of theirs
// when it is empty.
const moveToGroup = async groupID => {
  const u = openUser.value
  if (!u) return
  const to = groups.value.find(g => g.userGroupID === groupID)
  const from = u.group && groups.value.find(g => g.userGroupID === u.group.userGroupID)
  try {
    if (to) await store.setUserGroupMember(props.project, to, u.id, true)
    else if (from) await store.setUserGroupMember(props.project, from, u.id, false)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.userGroups.addFailed'))(err)
  }
}

const remove = u =>
  confirmDelete({
    header: t(`${BASE}.removeHeader`),
    message: t(`${BASE}.removeConfirm`, { name: u.name }),
    acceptProps: { label: t(`${BASE}.removeAccept`), 'data-test-id': 'eu-remove-confirm' },
    onConfirm: async () => {
      try {
        await store.removeEndUser(props.project, u.id)
        close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.removeFailed`))(err)
      }
    },
  })
</script>
