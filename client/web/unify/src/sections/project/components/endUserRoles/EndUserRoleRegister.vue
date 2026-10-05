<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="eur-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="eur-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div
      v-if="editable && !loading && !failed && roles.length"
      class="flex items-center gap-2"
      data-test-id="eur-toolbar"
    >
      <Button
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        data-test-id="eur-new"
        @click="openNew"
      />
    </div>

    <CCardGrid v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="eur-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="eur-empty">
      <div class="flex flex-col items-center gap-3">
        <span>{{ $t(`${BASE}.empty`) }}</span>
        <Button
          v-if="editable"
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="eur-new"
          @click="openNew"
        />
      </div>
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="roles"
        data-key="roleID"
        :expanded-rows="expandedRows"
        data-test-id="eur-table"
      >
        <Column :header="$t(`${BASE}.columns.role`)">
          <template #body="{ data: r }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`eur-row-${r.roleID}`">
              <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="TILE">
                <i :class="ICON" />
              </span>
              <div class="min-w-0">
                <div
                  class="text-sm font-semibold text-color whitespace-normal break-words"
                  data-test-id="eur-row-name"
                >
                  {{ r.name }}
                </div>
                <MarkdownText
                  v-if="r.description"
                  :source="r.description"
                  class="text-xs text-muted-color"
                  data-test-id="eur-row-description"
                />
                <div v-else class="text-xs text-muted-color" data-test-id="eur-row-description">
                  {{ descriptionOf(r) }}
                </div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.members`)">
          <template #body="{ data: r }">
            <CPill :tone="r.userIDs.length ? 'green' : 'neutral'" data-test-id="eur-row-count">
              {{ countOf(r) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.holders`)">
          <template #body="{ data: r }">
            <span
              class="text-sm text-color whitespace-normal break-words"
              data-test-id="eur-row-meta"
            >
              {{ heldByOf(r) }}
            </span>
          </template>
        </Column>
        <Column>
          <template #body="{ data: r }">
            <div class="flex items-center justify-end gap-1">
              <Button
                v-if="canEdit(r)"
                v-tooltip.bottom="$t(`${BASE}.edit`)"
                icon="pi pi-pencil"
                severity="secondary"
                text
                size="small"
                :aria-label="$t(`${BASE}.edit`)"
                data-test-id="eur-row-edit"
                @click.stop="openEdit(r)"
              />
              <Button
                v-if="canDelete(r)"
                v-tooltip.bottom="$t(`${BASE}.delete`)"
                icon="pi pi-trash"
                severity="danger"
                text
                size="small"
                :aria-label="$t(`${BASE}.delete`)"
                data-test-id="eur-row-delete"
                @click.stop="remove(r)"
              />
              <Button
                v-tooltip.bottom="toggleLabel(r)"
                :icon="openID === r.roleID ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
                severity="secondary"
                outlined
                size="small"
                :aria-label="toggleLabel(r)"
                :aria-expanded="openID === r.roleID ? 'true' : 'false'"
                data-test-id="eur-row-toggle"
                @click.stop="toggle(r)"
              />
            </div>
          </template>
        </Column>
        <template #expansion="{ data: r }">
          <EndUserRoleHolders
            :role="r"
            :manageable="canManage(r)"
            :name-of="userName"
            :busy="busyFor(r)"
            test-id="eur-row"
            @add="addHolder(r, $event)"
            @remove="removeHolder(r, $event)"
          />
        </template>
      </DataTable>
    </div>

    <CCardGrid v-else data-test-id="eur-grid">
      <CCard
        v-for="r in roles"
        :key="r.roleID"
        :icon="ICON"
        hue="purple"
        :data-test-id="`eur-card-${r.roleID}`"
      >
        <template #title>
          <span data-test-id="eur-card-name">{{ r.name }}</span>
        </template>
        <template #subtitle>
          <span data-test-id="eur-card-kind">{{ $t(`${BASE}.kind`) }}</span>
        </template>
        <template #aside>
          <CPill :tone="r.userIDs.length ? 'green' : 'neutral'" data-test-id="eur-card-count">
            {{ countOf(r) }}
          </CPill>
        </template>
        <MarkdownText
          v-if="r.description"
          :source="r.description"
          data-test-id="eur-card-description"
        />
        <span v-else data-test-id="eur-card-description">{{ descriptionOf(r) }}</span>
        <template v-if="openID === r.roleID" #chips>
          <EndUserRoleHolders
            :role="r"
            :manageable="canManage(r)"
            :name-of="userName"
            :busy="busyFor(r)"
            test-id="eur-card"
            @add="addHolder(r, $event)"
            @remove="removeHolder(r, $event)"
          />
        </template>
        <template #footer>
          <span class="flex-1 min-w-0 whitespace-normal break-words" data-test-id="eur-card-meta">
            {{ heldByOf(r) }}
          </span>
          <Button
            v-if="canEdit(r)"
            v-tooltip.bottom="$t(`${BASE}.edit`)"
            icon="pi pi-pencil"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(`${BASE}.edit`)"
            data-test-id="eur-card-edit"
            @click.stop="openEdit(r)"
          />
          <Button
            v-if="canDelete(r)"
            v-tooltip.bottom="$t(`${BASE}.delete`)"
            icon="pi pi-trash"
            severity="danger"
            text
            size="small"
            :aria-label="$t(`${BASE}.delete`)"
            data-test-id="eur-card-delete"
            @click.stop="remove(r)"
          />
          <Button
            v-tooltip.bottom="toggleLabel(r)"
            :icon="openID === r.roleID ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
            severity="secondary"
            outlined
            size="small"
            :aria-label="toggleLabel(r)"
            :aria-expanded="openID === r.roleID ? 'true' : 'false'"
            data-test-id="eur-card-toggle"
            @click.stop="toggle(r)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <Dialog
      v-model:visible="dialog.visible"
      modal
      :header="$t(`${BASE}.dialog.${dialog.roleID ? 'editTitle' : 'newTitle'}`)"
      :style="{ width: '32rem' }"
      data-test-id="eur-dialog"
    >
      <div class="flex flex-col gap-4">
        <FormField id="eur-name" :label="$t(`${BASE}.dialog.name`)">
          <InputText
            id="eur-name"
            v-model="dialog.name"
            autofocus
            data-test-id="eur-dialog-name"
            @keydown.enter="submit"
          />
        </FormField>
        <FormField
          id="eur-description"
          :label="$t(`${BASE}.dialog.description`)"
          :hint="$t(`${BASE}.dialog.descriptionHint`)"
        >
          <MarkdownTextarea
            id="eur-description"
            v-model="dialog.description"
            rows="3"
            auto-resize
            data-test-id="eur-dialog-description"
          />
        </FormField>
      </div>
      <template #footer>
        <Button
          :label="$t(`${BASE}.dialog.cancel`)"
          severity="secondary"
          variant="text"
          data-test-id="eur-dialog-cancel"
          @click="dialog.visible = false"
        />
        <Button
          :label="$t(`${BASE}.dialog.${dialog.roleID ? 'save' : 'create'}`)"
          :disabled="!dialog.name.trim()"
          :loading="dialog.saving"
          data-test-id="eur-dialog-submit"
          @click="submit"
        />
      </template>
    </Dialog>
  </div>
</template>

<script setup>
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components, hue, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { heldBy, holderCount, nextEndUserRoleNumber } from '../../config/endUserRoles'
import { useConsoleStore } from '../../stores/console'
import FormField from '../shared/FormField.vue'
import SectionLead from '../shared/SectionLead.vue'
import EndUserRoleHolders from './EndUserRoleHolders.vue'

// Build › End-user roles: the access roles of the shown version and the
// people who hold each, as cards or a list. A role's holders show under it
// on demand. On the draft, roles are made, renamed, described and deleted
// here. Who holds a role is shared by every version, so people are added and
// removed on any version.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.endUserRoles'
const ICON = 'pi pi-id-card'
const TILE = hue('purple').solid

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const failed = ref(false)
const openID = ref('')
const busy = ref({})

const roles = computed(() => store.endUserRolesFor(props.project))

const expandedRows = computed(() =>
  openID.value && roles.value.some(r => r.roleID === openID.value) ? { [openID.value]: true } : {},
)

const countsLabel = computed(() => {
  const n = roles.value.length
  const people = holderCount(roles.value)
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.peopleCount`, { count: people }, people)]
    .filter(Boolean)
    .join(' · ')
})

const userName = id => store.userById(id)?.name || id

const countOf = r => t(`${BASE}.members`, { count: r.userIDs.length }, r.userIDs.length)

const descriptionOf = r => r.description || t(`${BASE}.noDescription`)

const heldByOf = r => {
  const { key, values } = heldBy(r.userIDs.map(userName))
  return t(`${BASE}.${key}`, values)
}

const canEdit = r => props.editable && r.canUpdate
const canDelete = r => props.editable && r.canDelete
const canManage = r => r.canManageMembers

const toggleLabel = r => t(`${BASE}.${openID.value === r.roleID ? 'hide' : 'show'}`)

const toggle = r => {
  openID.value = openID.value === r.roleID ? '' : r.roleID
}

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await store.loadEndUserRoles(props.project)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- create and edit -------------------------------------------------------

const dialog = reactive({ visible: false, roleID: '', name: '', description: '', saving: false })

const openNew = () => {
  const nameOf = n => t(`${BASE}.newName`, { n })
  Object.assign(dialog, {
    visible: true,
    roleID: '',
    name: nameOf(nextEndUserRoleNumber(roles.value, nameOf)),
    description: '',
    saving: false,
  })
}

const openEdit = r =>
  Object.assign(dialog, {
    visible: true,
    roleID: r.roleID,
    name: r.name,
    description: r.description,
    saving: false,
  })

const submit = async () => {
  if (!dialog.name.trim() || dialog.saving) return
  dialog.saving = true
  const values = { name: dialog.name, description: dialog.description }
  try {
    if (dialog.roleID) {
      const role = roles.value.find(r => r.roleID === dialog.roleID)
      await store.updateEndUserRole(props.project, role, values)
    } else {
      await store.createEndUserRole(props.project, values)
    }
    dialog.visible = false
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.${dialog.roleID ? 'saveFailed' : 'createFailed'}`))(err)
  } finally {
    dialog.saving = false
  }
}

const remove = r =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: r.name }),
    acceptProps: { 'data-test-id': 'eur-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.deleteEndUserRole(props.project, r)
        if (openID.value === r.roleID) openID.value = ''
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

// --- holders ---------------------------------------------------------------

// Holders of `r` whose removal is in flight.
const busyFor = r => r.userIDs.filter(id => busy.value[`${r.roleID}:${id}`])

const withBusy = async (key, fn) => {
  busy.value = { ...busy.value, [key]: true }
  try {
    await fn()
  } finally {
    const { [key]: _, ...rest } = busy.value
    busy.value = rest
  }
}

const addHolder = (r, user) => {
  store.rememberUsers([user])
  return withBusy(`${r.roleID}:add`, () =>
    store
      .setEndUserHolder(props.project, r, user.id, true)
      .catch(err => $toast?.toastErrorHandler(t(`${BASE}.addFailed`))(err)),
  )
}

const removeHolder = (r, userID) =>
  withBusy(`${r.roleID}:${userID}`, () =>
    store
      .setEndUserHolder(props.project, r, userID, false)
      .catch(err => $toast?.toastErrorHandler(t(`${BASE}.removeFailed`))(err)),
  )
</script>
