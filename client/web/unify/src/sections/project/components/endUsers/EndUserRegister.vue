<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="eu-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="eu-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <PrivacyNoticePanel
      v-if="!loading && !failed"
      :project="project"
      :people="people"
      :can-manage="canManage"
    />

    <div
      v-if="(canManage || filterable) && !loading && !failed"
      class="flex flex-wrap items-center gap-2"
    >
      <Button
        v-if="canManage"
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        data-test-id="eu-new"
        @click="openAdd"
      />
      <Button
        v-if="filterable"
        :label="$t(`${BASE}.needsToAccept`, { count: pendingCount })"
        icon="pi pi-filter"
        size="small"
        :severity="pendingOnly ? undefined : 'secondary'"
        :outlined="!pendingOnly"
        :aria-pressed="pendingOnly"
        class="ml-auto"
        data-test-id="eu-filter-pending"
        :data-active="pendingOnly"
        @click="pendingOnly = !pendingOnly"
      />
    </div>

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="eu-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="eu-no-roles">
      {{ $t(`${BASE}.noRoles`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!people.length" data-test-id="eu-empty">
      {{ $t(`${BASE}.empty`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="eu-all-accepted">
      {{ $t(`${BASE}.allAccepted`) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable :value="shown" data-key="id" data-test-id="eu-table">
        <Column :header="$t(`${BASE}.columns.user`)">
          <template #body="{ data: u }">
            <div class="min-w-0" :data-test-id="`eu-row-${u.id}`">
              <div
                class="text-sm font-semibold text-color whitespace-normal break-words"
                data-test-id="eu-row-name"
              >
                {{ u.name }}
              </div>
              <div
                class="text-xs text-muted-color whitespace-normal break-words"
                data-test-id="eu-row-email"
              >
                {{ u.email }}
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.roles`)">
          <template #body="{ data: u }">
            <div class="flex flex-wrap gap-1.5" data-test-id="eu-row-roles">
              <CPill
                v-for="r in u.roles"
                :key="r.roleID"
                tone="purple"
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
                class="text-xs text-muted-color whitespace-normal break-words"
                data-test-id="eu-row-privacy-detail"
              >
                {{ privacyDetail(u) }}
              </div>
            </div>
          </template>
        </Column>
        <Column>
          <template #body="{ data: u }">
            <div v-if="canManage || canActAs(u)" class="flex items-center justify-end gap-1">
              <Button
                v-if="canActAs(u)"
                v-tooltip.bottom="$t('system.users.editor.info.impersonate')"
                icon="pi pi-user"
                severity="secondary"
                text
                size="small"
                :aria-label="$t('system.users.editor.info.impersonate')"
                data-test-id="eu-row-act-as"
                @click.stop="actAs($event, u)"
              />
              <template v-if="canManage">
                <Button
                  v-tooltip.bottom="$t(`${BASE}.edit`)"
                  icon="pi pi-pencil"
                  severity="secondary"
                  text
                  size="small"
                  :aria-label="$t(`${BASE}.edit`)"
                  data-test-id="eu-row-edit"
                  @click.stop="openEdit(u)"
                />
                <Button
                  v-tooltip.bottom="$t(`${BASE}.remove`)"
                  icon="pi pi-user-minus"
                  severity="danger"
                  text
                  size="small"
                  :aria-label="$t(`${BASE}.remove`)"
                  data-test-id="eu-row-remove"
                  @click.stop="remove(u)"
                />
              </template>
            </div>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid :card-width="CARD_WIDTH" v-else data-test-id="eu-grid">
      <CCard
        v-for="u in shown"
        :key="u.id"
        icon="pi pi-user"
        hue="emerald"
        :data-test-id="`eu-card-${u.id}`"
      >
        <template #title>
          <span class="font-bold" data-test-id="eu-card-name">{{ u.name }}</span>
        </template>
        <template #subtitle>
          <span class="whitespace-normal break-words" data-test-id="eu-card-email">
            {{ u.email }}
          </span>
        </template>
        <template #chips>
          <CPill
            v-for="r in u.roles"
            :key="r.roleID"
            tone="purple"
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
            <span class="min-w-0">
              <span
                class="block whitespace-normal break-words"
                :class="privacyTone(u)"
                data-test-id="eu-card-privacy-text"
              >
                {{ privacyOf(u) }}
              </span>
              <span
                v-if="privacyDetail(u)"
                class="block text-xs text-muted-color whitespace-normal break-words"
                data-test-id="eu-card-privacy-detail"
              >
                {{ privacyDetail(u) }}
              </span>
            </span>
          </span>
          <Button
            v-if="canActAs(u)"
            v-tooltip.bottom="$t('system.users.editor.info.impersonate')"
            icon="pi pi-user"
            severity="secondary"
            text
            size="small"
            :aria-label="$t('system.users.editor.info.impersonate')"
            data-test-id="eu-card-act-as"
            @click.stop="actAs($event, u)"
          />
          <template v-if="canManage">
            <Button
              v-tooltip.bottom="$t(`${BASE}.edit`)"
              icon="pi pi-pencil"
              severity="secondary"
              text
              size="small"
              :aria-label="$t(`${BASE}.edit`)"
              data-test-id="eu-card-edit"
              @click.stop="openEdit(u)"
            />
            <Button
              v-tooltip.bottom="$t(`${BASE}.remove`)"
              icon="pi pi-user-minus"
              severity="danger"
              text
              size="small"
              :aria-label="$t(`${BASE}.remove`)"
              data-test-id="eu-card-remove"
              @click.stop="remove(u)"
            />
          </template>
        </template>
      </CCard>
    </CCardGrid>

    <EndUserDialog
      v-model:visible="dialog.visible"
      :user="dialog.user"
      :notice="notice.current"
      :describe-acceptance="privacyOf"
      :roles="manageableRoles"
      :exclude="people.map(u => u.id)"
      :can-create-users="canCreateUsers"
      :saving="dialog.saving"
      @submit="submit"
    />
  </div>
</template>

<script setup>
import { CARD_WIDTH } from '../../config/projects'
import { components, hue, useConfirmDelete, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { endUsersOf, needsToAccept } from '../../config/endUsers'
import { useConsoleStore } from '../../stores/console'
import { useImpersonate } from '@/utils/impersonate'
import { formatDay } from '../../utils/time'
import SectionLead from '../shared/SectionLead.vue'
import EndUserDialog from './EndUserDialog.vue'
import PrivacyNoticePanel from './PrivacyNoticePanel.vue'

// Build › End-users: the project's privacy notice, then the people who hold
// one of the version's end-user roles, each with the roles they hold and the
// notice version they accepted, as cards or a list, narrowed to those who
// still have to accept the current version on request. Who holds a role and
// the notice are shared by every version, so both are managed on any version
// by whoever may manage the roles' members.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.endUsers'
const GREEN = hue('green').text
const AMBER = hue('amber').text

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const rbac = useRBACStore()
const { confirmDelete } = useConfirmDelete()
const impersonate = useImpersonate()
const $Auth = inject('$Auth', null)

const loading = ref(true)
const failed = ref(false)

const roles = computed(() => store.endUserRolesFor(props.project))
const manageableRoles = computed(() => roles.value.filter(r => r.canManageMembers))
const canManage = computed(() => manageableRoles.value.length > 0)
const canCreateUsers = computed(() => rbac.can('system/', 'user.create'))

const notice = computed(() => store.privacyNoticeFor(props.project))

const people = computed(() =>
  endUsersOf(roles.value, id => store.userById(id), store.privacyStatusFor(props.project)),
)

const pendingOnly = ref(false)
const pendingCount = computed(() => people.value.filter(needsToAccept).length)
const filterable = computed(() => !!notice.value.current && people.value.length > 0)
const shown = computed(() =>
  pendingOnly.value && filterable.value ? people.value.filter(needsToAccept) : people.value,
)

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
const nameOf = id => store.userById(id)?.name || id

// Acting as an end user takes the impersonate permission on them, not the
// right to manage the roles they hold.
const canActAs = u => {
  const user = store.userById(u.id)
  return (
    !!user?.canImpersonate &&
    !user.suspended &&
    u.id !== String($Auth?.user?.userID) &&
    impersonate.available()
  )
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
    const by = t(`${BASE}.privacyRecordedBy`, { name: nameOf(a.recordedBy) })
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

// Roles `u` holds that the caller may not manage the members of; edits keep them.
const unmanaged = u =>
  (u.roles || []).map(r => r.roleID).filter(id => !manageableRoles.value.some(r => r.roleID === id))

const dialog = reactive({ visible: false, user: null, saving: false })

const openAdd = () => Object.assign(dialog, { visible: true, user: null, saving: false })

const openEdit = u => Object.assign(dialog, { visible: true, user: u, saving: false })

const submit = async form => {
  dialog.saving = true
  const editing = !!dialog.user
  try {
    let userID
    if (form.tab === 'new') {
      userID = (await store.createEndUser(props.project, { ...form, privacyAccepted: false })).id
    } else {
      userID = form.user.id
      store.rememberUsers([form.user])
      await store.setEndUserRoles(props.project, form.user.id, [
        ...form.roleIDs,
        ...unmanaged(form.user),
      ])
    }
    if (form.privacyAccepted) {
      await store.recordPrivacyAcceptance(props.project, userID, form.privacyNote)
    }
    dialog.visible = false
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.${editing ? 'saveFailed' : 'addFailed'}`))(err)
  } finally {
    dialog.saving = false
  }
}

const remove = u =>
  confirmDelete({
    header: t(`${BASE}.removeHeader`),
    message: t(`${BASE}.removeConfirm`, { name: u.name }),
    acceptProps: { label: t(`${BASE}.removeAccept`), 'data-test-id': 'eu-remove-confirm' },
    onConfirm: async () => {
      try {
        await store.setEndUserRoles(props.project, u.id, unmanaged(u))
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.removeFailed`))(err)
      }
    },
  })
</script>
