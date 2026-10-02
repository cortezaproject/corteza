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

    <div v-if="canManage && !loading && !failed" class="flex items-center gap-2">
      <Button
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        data-test-id="eu-new"
        @click="openAdd"
      />
    </div>

    <CCardGrid v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="eu-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="eu-no-roles">
      {{ $t(`${BASE}.noRoles`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!people.length" data-test-id="eu-empty">
      {{ $t(`${BASE}.empty`) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable :value="people" data-key="id" data-test-id="eu-table">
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
            <span
              class="text-sm whitespace-normal break-words"
              :class="u.acceptedAt ? 'text-color' : 'text-muted-color'"
              data-test-id="eu-row-privacy"
            >
              {{ privacyOf(u) }}
            </span>
          </template>
        </Column>
        <Column>
          <template #body="{ data: u }">
            <div v-if="canManage" class="flex items-center justify-end gap-1">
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
            </div>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid v-else data-test-id="eu-grid">
      <CCard
        v-for="u in people"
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
            class="flex-1 min-w-0 flex items-center gap-1.5 whitespace-normal break-words"
            data-test-id="eu-card-privacy"
          >
            <i
              :class="u.acceptedAt ? `pi pi-check-circle ${GREEN}` : 'pi pi-minus-circle'"
              class="text-xs"
            />
            {{ privacyOf(u) }}
          </span>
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
      :roles="manageableRoles"
      :exclude="people.map(u => u.id)"
      :can-create-users="canCreateUsers"
      :saving="dialog.saving"
      @submit="submit"
    />
  </div>
</template>

<script setup>
import { components, hue, useConfirmDelete, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { endUsersOf } from '../../config/endUsers'
import { useConsoleStore } from '../../stores/console'
import { formatDay } from '../../utils/time'
import SectionLead from '../shared/SectionLead.vue'
import EndUserDialog from './EndUserDialog.vue'

// Build › End-users: the people who hold one of the version's end-user roles,
// each with the roles they hold and whether they accepted the privacy notice,
// as cards or a list. Who holds a role is shared by every version, so people
// are added, edited and removed on any version by whoever may manage the
// roles' members.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.endUsers'
const GREEN = hue('green').text

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t, locale } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const rbac = useRBACStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const failed = ref(false)

const roles = computed(() => store.endUserRolesFor(props.project))
const manageableRoles = computed(() => roles.value.filter(r => r.canManageMembers))
const canManage = computed(() => manageableRoles.value.length > 0)
const canCreateUsers = computed(() => rbac.can('system/', 'user.create'))

const people = computed(() => {
  const accepted = store.privacyAcceptedFor(props.project)
  return endUsersOf(
    roles.value,
    id => store.userById(id),
    id => accepted[id],
  )
})

const countsLabel = computed(() => {
  const n = people.value.length
  const ok = people.value.filter(u => u.acceptedAt).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.acceptedCount`, { count: ok }, ok)].join(
    ' · ',
  )
})

const privacyOf = u =>
  u.acceptedAt
    ? t(`${BASE}.privacyAccepted`, { date: formatDay(u.acceptedAt, locale.value) })
    : t(`${BASE}.privacyNone`)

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
    if (form.tab === 'new') {
      await store.createEndUser(props.project, form)
    } else {
      store.rememberUsers([form.user])
      await store.setEndUserRoles(props.project, form.user.id, [
        ...form.roleIDs,
        ...unmanaged(form.user),
      ])
      await store.setPrivacyNotice(props.project, form.user.id, form.privacyAccepted)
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
