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

    <RegisterToolbar
      v-if="!loading && !failed"
      v-model:query="query"
      :search-placeholder="$t(`${BASE}.registerSearch`)"
      :shown="$t('project.console.register.shown', { shown: shown.length, total: roles.length })"
      test-id="eur"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="eur-new"
          @click="openNew"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="eur-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="eur-empty">
      {{ roles.length ? $t('project.console.register.none') : $t(`${BASE}.empty`) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="shown"
        data-key="roleID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="eur-table"
        @row-click="openRole($event.data)"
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
            <span class="text-sm text-color whitespace-nowrap" data-test-id="eur-row-count">
              {{ countOf(r) }}
            </span>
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
      </DataTable>
    </div>

    <CCardGrid :card-width="CARD_WIDTH" v-else data-test-id="eur-grid">
      <CCard
        v-for="r in shown"
        :key="r.roleID"
        :icon="ICON"
        hue="purple"
        clickable
        :data-test-id="`eur-card-${r.roleID}`"
        @click="openRole(r)"
      >
        <template #title>
          <span data-test-id="eur-card-name">{{ r.name }}</span>
        </template>
        <template #subtitle>
          <span data-test-id="eur-card-kind">{{ $t(`${BASE}.kind`) }}</span>
        </template>
        <MarkdownText
          v-if="r.description"
          :source="r.description"
          data-test-id="eur-card-description"
        />
        <span v-else data-test-id="eur-card-description">{{ descriptionOf(r) }}</span>
        <template #chips>
          <CPill
            variant="outline"
            :tone="r.userIDs.length ? 'green' : 'plain'"
            data-test-id="eur-card-count"
          >
            {{ countOf(r) }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="eur-card-meta">{{ heldByOf(r) }}</span>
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
            :disabled="!dialogWritable"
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
            :disabled="!dialogWritable"
            rows="3"
            auto-resize
            data-test-id="eur-dialog-description"
          />
        </FormField>
        <FormField v-if="dialogRole" id="eur-holders" :label="$t(`${BASE}.dialog.holders`)">
          <EndUserRoleHolders
            :role="dialogRole"
            :manageable="canManage(dialogRole)"
            :name-of="userName"
            :busy="busyFor(dialogRole)"
            test-id="eur-dialog"
            @add="addHolder(dialogRole, $event)"
            @remove="removeHolder(dialogRole, $event)"
          />
        </FormField>
      </div>
      <template #footer>
        <Button
          v-if="dialogRole && canDelete(dialogRole)"
          :label="$t(`${BASE}.delete`)"
          icon="pi pi-trash"
          severity="danger"
          variant="text"
          class="mr-auto"
          data-test-id="eur-dialog-delete"
          @click="remove(dialogRole)"
        />
        <Button
          :label="$t(`${BASE}.dialog.${dialogWritable ? 'cancel' : 'close'}`)"
          severity="secondary"
          variant="text"
          data-test-id="eur-dialog-cancel"
          @click="dialog.visible = false"
        />
        <Button
          v-if="dialogWritable"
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
import { CARD_WIDTH } from '../../config/projects'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components, hue, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { heldBy, holderCount, nextEndUserRoleNumber } from '../../config/endUserRoles'
import { textMatches } from '../../config/registerFilters'
import { useConsoleStore } from '../../stores/console'
import FormField from '../shared/FormField.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import EndUserRoleHolders from './EndUserRoleHolders.vue'

// Build › End-user roles: the access roles of the shown version and the
// people who hold each, as cards or a list. A role opens in a dialog with its
// name, description and holders. On the draft, roles are made, renamed,
// described and deleted there. Who holds a role is shared by every version,
// so people are added and removed on any version.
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
const busy = ref({})
const query = ref('')

const roles = computed(() => store.endUserRolesFor(props.project))

const shown = computed(() =>
  roles.value.filter(r => textMatches(query.value, r.name, r.description)),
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

// The role the dialog shows, as the store holds it now; none while creating.
const dialogRole = computed(() => roles.value.find(r => r.roleID === dialog.roleID) || null)

// Whether the dialog's name and description can be changed.
const dialogWritable = computed(() =>
  dialogRole.value ? canEdit(dialogRole.value) : props.editable,
)

const openRole = r =>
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
        if (dialog.roleID === r.roleID) dialog.visible = false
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
