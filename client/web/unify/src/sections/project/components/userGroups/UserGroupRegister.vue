<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="ug-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ug-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="ug-read-only">
      {{ $t('project.console.userGroups.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:query="query"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="ug"
    >
      <template v-if="canCreate" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="ug-new"
          @click="openNew"
        />
      </template>
    </RegisterToolbar>

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="userGroupID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="ug-table"
        @row-click="openGroup($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.group`)">
          <template #body="{ data: g }">
            <CEntityLabel
              lift
              size="sm"
              :icon="TILE.icon"
              :hue="TILE.hue"
              :data-test-id="`ug-row-${g.userGroupID}`"
            >
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  <span data-test-id="ug-row-name">{{ g.name }}</span>
                  <CLabelList :labels="g.labels" :projectID="project.projectID" small />
                </span>
              </template>
              <template #subtitle>
                <MarkdownText v-if="g.description" :source="g.description" />
                <span v-else>{{ $t(`${BASE}.noDescription`) }}</span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.members`)">
          <template #body="{ data: g }">
            <span class="text-sm text-color whitespace-nowrap" data-test-id="ug-row-count">
              {{ countOf(g) }}
            </span>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.roles`)">
          <template #body="{ data: g }">
            <span class="flex flex-wrap gap-1.5">
              <CPill
                v-for="r in rolesOf(g)"
                :key="r.roleID"
                tone="purple"
                variant="outline"
                icon="pi pi-id-card"
              >
                {{ r.name }}
              </CPill>
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: g }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(g)"
                :label="menuLabel(g)"
                :test-id="`ug-row-menu-${g.userGroupID}`"
              />
            </span>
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

    <CEmptyState v-else-if="failed" data-test-id="ug-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="ug-grid"
    >
      <CCard
        v-for="g in paged"
        :key="g.userGroupID"
        :items="menuOf(g)"
        :menu-label="menuLabel(g)"
        :menu-test-id="`ug-menu-${g.userGroupID}`"
        :icon="TILE.icon"
        :hue="TILE.hue"
        clickable
        :data-test-id="`ug-card-${g.userGroupID}`"
        @click="openGroup(g)"
      >
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="ug-card-name">{{ g.name }}</span>
            <CLabelList :labels="g.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <template #subtitle>
          <span>{{ $t(`${BASE}.kind`) }}</span>
        </template>
        <MarkdownText v-if="g.description" :source="g.description" />
        <span v-else>{{ $t(`${BASE}.noDescription`) }}</span>
        <template #chips>
          <CPill
            variant="outline"
            :tone="g.memberIDs.length ? 'positive' : 'plain'"
            data-test-id="ug-card-count"
          >
            {{ countOf(g) }}
          </CPill>
          <CPill
            v-for="r in rolesOf(g)"
            :key="r.roleID"
            tone="purple"
            variant="outline"
            icon="pi pi-id-card"
            :data-test-id="`ug-card-role-${r.roleID}`"
          >
            {{ r.name }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="ug-card-meta">{{ membersLine(g) }}</span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="ug" />
  </div>

  <div v-else-if="openId === 'new' || formGroup" class="flex flex-col" data-test-id="ug-panel">
    <PanelHeader
      :title="formGroup ? formGroup.name : $t(`${BASE}.form.newTitle`)"
      :subtitle="formGroup ? formGroup.description || countOf(formGroup) : ''"
      :icon="TILE.icon"
      :tint="TILE.hue"
      :back-label="$t('project.console.sections.userGroups')"
      back-test-id="ug-back"
      :delete-label="$t(`${BASE}.deleteHeader`)"
      :editable="formWritable || (!!formGroup && formGroup.canDelete)"
      :deletable="!!formGroup && formGroup.canDelete"
      :savable="formWritable"
      :save-label="$t(`${BASE}.form.${formGroup ? 'save' : 'create'}`)"
      save-test-id="ug-panel-submit"
      :can-save="!!form.name.trim()"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="formDirty"
      @back="close"
      @save="submit"
      @delete="remove(formGroup)"
    />

    <PanelBody class="flex flex-col gap-4">
      <CPanel>
        <CFormGroup input-id="ug-name" :label="$t(`${BASE}.form.name`)">
          <InputText
            id="ug-name"
            v-model="form.name"
            :disabled="!formWritable"
            autofocus
            data-test-id="ug-panel-name"
            @keydown.enter="submit"
          />
        </CFormGroup>
        <CFormGroup
          input-id="ug-description"
          :label="$t(`${BASE}.form.description`)"
          :description="$t(`${BASE}.form.descriptionHint`)"
        >
          <MarkdownTextarea
            id="ug-description"
            v-model="form.description"
            :disabled="!formWritable"
            rows="3"
            auto-resize
            data-test-id="ug-panel-description"
          />
        </CFormGroup>
        <CFormGroup
          :label="$t('general.resourceLabels.field.label')"
          :description="$t('general.resourceLabels.field.help')"
          data-test-id="ug-panel-labels"
        >
          <CInputLabel
            v-model="form.labels"
            :projectID="project.projectID"
            :disabled="!formWritable"
          />
        </CFormGroup>

        <CFormGroup
          input-id="ug-roles"
          :label="$t(`${BASE}.form.roles`)"
          :description="$t(`${BASE}.form.rolesHint`)"
        >
          <div
            class="w-full flex flex-col gap-2 rounded-lg border border-surface p-3"
            data-test-id="ug-panel-roles"
          >
            <div v-if="formRoles.length" class="flex flex-wrap gap-1.5">
              <span
                v-for="r in formRoles"
                :key="r.roleID"
                class="inline-flex items-center gap-1 rounded-full border border-surface py-0.5 ps-2 pe-1 text-xs font-medium whitespace-nowrap"
                :data-test-id="`ug-role-${r.roleID}`"
              >
                <i class="pi pi-id-card text-xs text-muted-color" aria-hidden="true" />
                {{ r.name }}
                <button
                  v-if="r.canManageMembers"
                  v-tooltip.bottom="removeRoleLabel(r)"
                  type="button"
                  class="w-5 h-5 rounded-full grid place-items-center text-muted-color hover:bg-emphasis hover:text-color"
                  :aria-label="removeRoleLabel(r)"
                  :disabled="!!busy[`role:${r.roleID}`]"
                  :data-test-id="`ug-role-remove-${r.roleID}`"
                  @click="setRole(r, false)"
                >
                  <i
                    class="pi text-xs"
                    :class="busy[`role:${r.roleID}`] ? 'pi-spin pi-spinner' : 'pi-times'"
                  />
                </button>
              </span>
            </div>
            <div v-if="roleOptions.length" class="w-full max-w-sm">
              <CInputSelect
                input-id="ug-roles"
                :model-value="null"
                :options="roleOptions"
                option-label="name"
                option-value="roleID"
                filter
                :placeholder="$t(`${BASE}.form.rolesSearch`)"
                data-test-id="ug-panel-role-add"
                @update:model-value="id => id && setRole(roleById(id), true)"
              />
            </div>
          </div>
        </CFormGroup>

        <CFormGroup
          input-id="ug-members"
          :label="$t(`${BASE}.form.members`)"
          :description="$t(`${BASE}.form.membersHint`)"
        >
          <div
            class="w-full flex flex-col gap-2 rounded-lg border border-surface p-3"
            data-test-id="ug-panel-members"
          >
            <div v-if="formMemberIDs.length" class="flex flex-wrap gap-1.5">
              <span v-for="id in formMemberIDs" :key="id" :data-test-id="`ug-member-${id}`">
                <HolderPill
                  :userID="id"
                  :name="userName(id)"
                  :hidden="isHidden(id, store.userById)"
                  :removable="formManagesMembers"
                  :remove-label="$t(`${BASE}.remove`, { name: userName(id), group: form.name })"
                  :busy="!!busy[`member:${id}`]"
                  :test-id="`ug-member-remove-${id}`"
                  @remove="setMember(id, false)"
                />
              </span>
            </div>
            <p v-else class="text-sm text-muted-color" data-test-id="ug-panel-nobody">
              {{ $t(`${BASE}.nobody`) }}
            </p>
            <div v-if="formManagesMembers && memberOptions.length" class="w-full max-w-sm">
              <CInputUser
                input-id="ug-members"
                :model-value="null"
                :users="memberOptions.map(o => o.id)"
                clear-on-select
                :placeholder="$t(`${BASE}.form.membersSearch`)"
                data-test-id="ug-panel-member-add"
                @select="user => setMember(user.userID, true)"
              >
                <template #option="{ option }">
                  <span
                    class="w-full min-w-0 flex items-start justify-between gap-3"
                    :data-test-id="`ug-member-option-${option.userID}`"
                  >
                    <CUserAvatar :user="option" with-name class="min-w-0" />
                    <span class="text-caption whitespace-normal break-words">
                      {{ memberWhere[option.userID] }}
                    </span>
                  </span>
                </template>
              </CInputUser>
            </div>
          </div>
        </CFormGroup>
      </CPanel>
    </PanelBody>
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t('project.console.sections.userGroups')"
    back-test-id="ug-back"
    @back="close"
  />
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { isHidden, listedName } from '../../config/people'
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import {
  components,
  useConfirmDelete,
  useHeldLoading,
  useClientPages,
  useRBACStore,
} from '@planetcrust/human-vue'
import { cardTile } from '@/utils/itemNav'
import { computed, inject, onMounted, ref } from 'vue'
import {
  useAreaCapability,
  useReadOnlyLine,
  useRoleVersion,
} from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useI18n } from 'vue-i18n'
import { heldByAll, nextUserGroupNumber, rolesGivenBy } from '../../config/userGroups'
import { textMatches } from '../../config/registerFilters'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useItemMenu } from '../../composables/useItemMenu'
import { usePaneForm } from '../../composables/usePaneForm'
import { useConsoleStore } from '../../stores/console'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import HolderPill from '../roles/HolderPill.vue'

// Build › User groups: the project's own user groups, the same on every
// version, as cards or a list. A group opens in the pane with its name,
// description and labels, which wait for Save, and the roles it gives and its
// members, which change on the spot. Only the project's end-users can be
// members: a person is in one group at a time, so the server refuses anyone
// it would pull out of an organisation group.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// The live version's matrices say who edits user groups, as the server reads
// them; the platform's user-group.create counts too. User groups are changed
// on any version, so New and the line show on any version.
const rbac = useRBACStore()
const roleVersion = useRoleVersion(() => props.project)
const mayEdit = useAreaCapability(roleVersion, 'build.userGroups', 'edit')
const canCreate = computed(() => mayEdit.value || rbac.can('system/', 'user-group.create'))
const readOnly = useReadOnlyLine(roleVersion, true, canCreate)

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.userGroups'
const TILE = cardTile({ kind: 'system:user-group' })

const {
  CCard,
  CCardGrid,
  CEmptyState,
  CEntityLabel,
  CInputLabel,
  CInputSelect,
  CInputUser,
  CItemMenu,
  CLabelList,
  CPanel,
  CPill,
  CTableSkeleton,
  CUserAvatar,
} = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const busy = ref({})
const query = ref('')

const groups = computed(() => store.userGroupsFor(props.project))
const roles = computed(() => store.endUserRolesFor(props.project))

const shown = computed(() =>
  groups.value.filter(g => textMatches(query.value, g.name, g.description)),
)

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

const emptyState = computed(() => {
  if (!shown.value.length)
    return {
      id: 'ug-empty',
      text: groups.value.length
        ? t('project.console.register.none')
        : t(`${BASE}.${readOnly.value ? 'emptyReadOnly' : 'empty'}`),
    }
  return null
})

const countsLabel = computed(() => {
  const n = groups.value.length
  const people = new Set(groups.value.flatMap(g => g.memberIDs)).size
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.peopleCount`, { count: people }, people)]
    .filter(Boolean)
    .join(' · ')
})

const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

const countOf = g => t(`${BASE}.members`, { count: g.memberIDs.length }, g.memberIDs.length)

const rolesOf = g => rolesGivenBy(roles.value, g.userGroupID)

const membersLine = g => {
  const { key, values } = heldByAll(g.memberIDs.map(userName))
  return t(`${BASE}.${key}`, values)
}

const removeRoleLabel = r => t(`${BASE}.removeRole`, { role: r.name, group: form.name })

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([
      store.loadUserGroups(props.project),
      store.loadEndUserRoles(props.project),
      // people added with no access, offered as members alongside the rest
      store.loadEndUserIDs(props.project).catch(() => []),
    ])
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- create and edit -------------------------------------------------------

const { openId, open, replace, close } = useOpenPanel()

const formGroup = computed(() =>
  openId.value && openId.value !== 'new'
    ? groups.value.find(g => g.userGroupID === openId.value) || null
    : null,
)

const nameOfNew = n => t(`${BASE}.newName`, { n })

const formWritable = computed(() => (formGroup.value ? formGroup.value.canUpdate : canCreate.value))

// The open group's name, description and labels as edited, kept until Save. A
// new group's roles and members are held here too until it is created.
const {
  form,
  saving,
  save,
  dirty: formDirty,
} = usePaneForm({
  item: () => formGroup.value,
  id: g => g?.userGroupID,
  key: () => `${openId.value}:${formGroup.value?.userGroupID || ''}`,
  toForm: g => ({
    name: g ? g.name : nameOfNew(nextUserGroupNumber(groups.value, nameOfNew)),
    description: g ? g.description : '',
    labels: { ...(g?.labels || {}) },
    roleIDs: [],
    memberIDs: [],
  }),
  snapshot: f =>
    JSON.stringify([
      f.name,
      f.description,
      Object.entries(f.labels).sort(),
      [...f.roleIDs].sort(),
      [...f.memberIDs].sort(),
    ]),
  write: f => (formGroup.value ? updateGroup(f) : createGroup(f)),
  editable: formWritable,
  onCreated: group => replace(group.userGroupID),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${formGroup.value ? 'saveFailed' : 'createFailed'}`))(err),
})

const values = f => ({ name: f.name, description: f.description, labels: { ...f.labels } })

const updateGroup = f => store.updateUserGroup(props.project, formGroup.value, values(f))

// Creates the group with the roles and members picked for it, saying which of
// those could not be given.
const createGroup = async f => {
  const { group, failed } = await store.createUserGroup(props.project, values(f), {
    roleIDs: f.roleIDs,
    memberIDs: f.memberIDs,
  })
  const missed = [
    ...failed.roleIDs.map(id => roleById(id)?.name || id),
    ...failed.memberIDs.map(userName),
  ]
  if (missed.length)
    $toast?.toastWarning(t(`${BASE}.createPartly`, { name: group.name, items: missed.join(', ') }))
  return group
}

const openNew = () => open('new')
const openGroup = g => open(g.userGroupID)

const submit = () => form.name.trim() && save()

// A group with members is not deleted: they are taken out of it first.
const remove = g => {
  if (g.memberIDs.length) {
    $toast?.toastWarning(t(`${BASE}.deleteHasMembers`, { name: g.name }))
    return
  }
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: g.name }),
    acceptProps: { 'data-test-id': 'ug-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.deleteUserGroup(props.project, g)
        if (openId.value === g.userGroupID) close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })
}

// --- roles and members -----------------------------------------------------

const withBusy = async (key, fn) => {
  busy.value = { ...busy.value, [key]: true }
  try {
    await fn()
  } finally {
    const { [key]: _, ...rest } = busy.value
    busy.value = rest
  }
}

const roleById = id => roles.value.find(r => r.roleID === id)

// The roles the open group gives, or those picked for a new one.
const formRoles = computed(() =>
  formGroup.value ? rolesOf(formGroup.value) : form.roleIDs.map(roleById).filter(Boolean),
)

const formMemberIDs = computed(() => (formGroup.value ? formGroup.value.memberIDs : form.memberIDs))

const formManagesMembers = computed(() =>
  formGroup.value ? formGroup.value.canManageMembers : formWritable.value,
)

const toggle = (ids, id, on) => (on ? [...new Set([...ids, id])] : ids.filter(x => x !== id))

// The end-user roles the open group could be given.
const roleOptions = computed(() => {
  if (!formWritable.value && !formGroup.value) return []
  const held = new Set(formRoles.value.map(r => r.roleID))
  return roles.value.filter(r => r.canManageMembers && !held.has(r.roleID))
})

const setRole = (r, held) => {
  const g = formGroup.value
  if (!r) return
  if (!g) {
    form.roleIDs = toggle(form.roleIDs, r.roleID, held)
    return
  }
  return withBusy(`role:${r.roleID}`, () =>
    store
      .setEndUserGroupHolder(props.project, r, g.userGroupID, held)
      .catch(err =>
        $toast?.toastErrorHandler(t(`${BASE}.${held ? 'giveFailed' : 'takeFailed'}`))(err),
      ),
  )
}

// The project's end-users not in the open group, each with where they are now.
const memberOptions = computed(() => {
  const inGroup = new Set(formMemberIDs.value)
  return store
    .endUsersFor(props.project)
    .filter(u => !inGroup.has(u.id))
    .map(u => ({
      id: u.id,
      name: u.name || t('project.console.people.hidden'),
      where: u.group ? t(`${BASE}.inGroup`, { group: u.group.name }) : t(`${BASE}.inNoGroup`),
    }))
})
// Where each person on offer is today, shown beside their name in the list.
const memberWhere = computed(() =>
  Object.fromEntries(memberOptions.value.map(o => [o.id, o.where])),
)

const setMember = (userID, member) => {
  const g = formGroup.value
  if (!g) {
    form.memberIDs = toggle(form.memberIDs, userID, member)
    return
  }
  return withBusy(`member:${userID}`, () =>
    store
      .setUserGroupMember(props.project, g, userID, member)
      .catch(err =>
        $toast?.toastErrorHandler(t(`${BASE}.${member ? 'addFailed' : 'removeFailed'}`))(err),
      ),
  )
}

// A user group's ⋮: Permissions, then Delete as its rights allow.
const itemMenu = useItemMenu()
const menuLabel = g => itemMenu.label(g.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:user-group',
  idOf: g => g.userGroupID,
  nameOf: g => g.name,
  editable: true,
  canDelete: g => !!g.canDelete,
  onDelete: remove,
})
</script>
