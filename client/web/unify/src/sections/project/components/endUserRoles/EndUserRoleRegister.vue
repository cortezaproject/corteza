<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="eur-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="eur-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="eur-read-only">
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed"
      v-model:query="query"
      :search-placeholder="$t(`${BASE}.registerSearch`)"
      test-id="eur"
    >
      <template v-if="canCreate" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="eur-new"
          @click="openNew"
        />
      </template>
    </RegisterToolbar>

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="roleID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="eur-table"
        @row-click="openRole($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.role`)">
          <template #body="{ data: r }">
            <CEntityLabel
              lift
              size="sm"
              :icon="tileOf(r).icon"
              :hue="tileOf(r).hue"
              :data-test-id="`eur-row-${r.roleID}`"
            >
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  <span data-test-id="eur-row-name">{{ r.name }}</span>
                  <CLabelList :labels="r.labels" :projectID="project.projectID" small />
                </span>
              </template>
              <template #subtitle>
                <MarkdownText
                  v-if="r.description"
                  :source="r.description"
                  data-test-id="eur-row-description"
                />
                <span v-else data-test-id="eur-row-description">{{ descriptionOf(r) }}</span>
              </template>
            </CEntityLabel>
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
            <span class="text-body" data-test-id="eur-row-meta">
              {{ heldByOf(r) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: r }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(r)"
                :label="menuLabel(r)"
                :test-id="`eur-row-menu-${r.roleID}`"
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

    <CEmptyState v-else-if="failed" data-test-id="eur-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="eur-grid"
    >
      <CCard
        v-for="r in paged"
        :key="r.roleID"
        :items="menuOf(r)"
        :menu-label="menuLabel(r)"
        :menu-test-id="`eur-menu-${r.roleID}`"
        :icon="tileOf(r).icon"
        :hue="tileOf(r).hue"
        clickable
        :data-test-id="`eur-card-${r.roleID}`"
        @click="openRole(r)"
      >
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="eur-card-name">{{ r.name }}</span>
            <CLabelList :labels="r.labels" :projectID="project.projectID" small />
          </span>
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
            :tone="holdersOf(r).length ? 'positive' : 'plain'"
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

    <RegisterPager :pages="pages" test-id="eur" />
  </div>

  <div v-else-if="openId === 'new' || formRole" class="flex flex-col" data-test-id="eur-panel">
    <PanelHeader
      :title="formRole ? formRole.name : $t(`${BASE}.form.newTitle`)"
      :subtitle="formRole ? descriptionOrCount(formRole) : ''"
      :icon="formTile.icon"
      :tint="formTile.hue"
      :back-label="$t(`${BASE}.back`)"
      back-test-id="eur-back"
      :delete-label="$t(`${BASE}.delete`)"
      :editable="formWritable || (!!formRole && canDelete(formRole))"
      :deletable="!!formRole && canDelete(formRole)"
      :savable="formWritable"
      :save-label="$t(`${BASE}.form.${formRole ? 'save' : 'create'}`)"
      save-test-id="eur-panel-submit"
      :can-save="!!form.name.trim()"
      :status="saving.status.value"
      :saved-at="saving.savedAt.value"
      :error="saving.error.value"
      :dirty="formDirty"
      @back="close"
      @save="submit"
      @delete="remove(formRole)"
    />

    <PanelBody class="flex flex-col gap-4">
      <CPanel>
        <CFormGroup input-id="eur-name" :label="$t(`${BASE}.form.name`)">
          <InputText
            id="eur-name"
            v-model="form.name"
            :disabled="!formWritable"
            autofocus
            data-test-id="eur-panel-name"
            @keydown.enter="submit"
          />
        </CFormGroup>
        <CFormGroup
          input-id="eur-description"
          :label="$t(`${BASE}.form.description`)"
          :description="$t(`${BASE}.form.descriptionHint`)"
        >
          <MarkdownTextarea
            id="eur-description"
            v-model="form.description"
            :disabled="!formWritable"
            rows="3"
            auto-resize
            data-test-id="eur-panel-description"
          />
        </CFormGroup>
        <ItemTileInput
          :icon="form.icon"
          :color="form.color"
          :disabled="!formWritable"
          test-id="eur-panel"
          @update:icon="form.icon = $event || ''"
          @update:color="form.color = $event || ''"
        />
        <CFormGroup
          :label="$t('general.resourceLabels.field.label')"
          :description="$t('general.resourceLabels.field.help')"
          data-test-id="eur-panel-labels"
        >
          <CInputLabel
            v-model="form.labels"
            :projectID="project.projectID"
            :disabled="!formWritable"
          />
        </CFormGroup>
        <CFormGroup v-if="formRole" input-id="eur-holders" :label="$t(`${BASE}.form.holders`)">
          <EndUserRoleHolders
            :role="formRole"
            :groups="groups"
            :projectID="String(project.projectID)"
            :name-of="userName"
            :hidden-of="id => isHidden(id, store.userById)"
            test-id="eur-panel"
          />
        </CFormGroup>
      </CPanel>
    </PanelBody>

    <CSaveConflictDialog
      :visible="!!saving.conflict.value"
      :subject="$t('general.editor.conflict.subject.role')"
      :conflict="saving.conflict.value"
      :busy="saving.status.value === 'saving'"
      @keep="saving.keepEditing()"
      @overwrite="saving.overwrite()"
      @reload="saving.reload()"
    />
  </div>

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="eur-back"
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
import ItemTileInput from '@/components/ItemTileInput.vue'
import { cardTile } from '@/utils/itemNav'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { heldBy, holderCount, nextEndUserRoleNumber } from '../../config/endUserRoles'
import { roleHolderIDs } from '../../config/userGroups'
import { textMatches } from '../../config/registerFilters'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import { useItemMenu } from '../../composables/useItemMenu'
import { usePaneForm } from '../../composables/usePaneForm'
import { useConsoleStore } from '../../stores/console'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import EndUserRoleHolders from './EndUserRoleHolders.vue'

// Build › Roles: the access roles of the shown version and who holds each, as
// cards or a list, with its labels. A role opens in the pane with its name,
// description, labels and holders. On the draft, roles are made, renamed,
// described, labelled and deleted there; name, description and labels wait
// for Save. Holders show read-only: people get a role through a user group.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.endUserRoles'
// A role's tile: its own icon and colour, else the role kind's.
const tileOf = r => cardTile({ icon: r.icon, color: r.color, kind: 'system:role' })

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CEntityLabel,
  CInputLabel,
  CLabelList,
  CPanel,
  CPill,
  CSaveConflictDialog,
  CTableSkeleton,
} = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const query = ref('')

const roles = computed(() => store.endUserRolesFor(props.project))
const groups = computed(() => store.userGroupsFor(props.project))

const shown = computed(() =>
  roles.value.filter(r => textMatches(query.value, r.name, r.description)),
)

const pages = useClientPages(shown, { resetOn: () => query.value })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!shown.value.length)
    return {
      id: 'eur-empty',
      text: roles.value.length ? t('project.console.register.none') : t(`${BASE}.empty`),
    }
  return null
})

const countsLabel = computed(() => {
  const n = roles.value.length
  const people = holderCount(roles.value, groups.value)
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.peopleCount`, { count: people }, people)]
    .filter(Boolean)
    .join(' · ')
})

const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

// Everyone holding the role, directly or through one of the project's groups.
const holdersOf = r => roleHolderIDs(r, groups.value)

const countOf = r => t(`${BASE}.members`, { count: holdersOf(r).length }, holdersOf(r).length)

const descriptionOf = r => r.description || t(`${BASE}.noDescription`)

const groupName = id => groups.value.find(g => g.userGroupID === id)?.name || id

// The groups holding the role first, then its people.
const heldByOf = r => {
  const { key, values } = heldBy([...r.groupIDs.map(groupName), ...r.userIDs.map(userName)])
  return t(`${BASE}.${key}`, values)
}

const canEdit = r => props.editable && r.canUpdate
const canDelete = r => props.editable && r.canDelete

// A new role takes Build › Roles edit by the project role, or the platform's
// role.create.
const rbac = useRBACStore()
const editsRoles = useAreaCapability(() => props.project, 'build.roles', 'edit')
const canCreate = computed(
  () => props.editable && (editsRoles.value || rbac.can('system/', 'role.create')),
)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  () => canCreate.value || roles.value.some(r => r.canUpdate || r.canDelete),
)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([
      store.loadEndUserRoles(props.project),
      // groups the caller may not list leave the holders as the roles say
      store.loadUserGroups(props.project).catch(() => []),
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

// The role open in the pane, as the store holds it now; none while creating.
const formRole = computed(() =>
  openId.value && openId.value !== 'new'
    ? roles.value.find(r => r.roleID === openId.value) || null
    : null,
)

const nameOfNew = n => t(`${BASE}.newName`, { n })

// Whether the name, description and labels can be changed.
const formWritable = computed(() => (formRole.value ? canEdit(formRole.value) : canCreate.value))

// Name, description and labels as edited, kept until Save; going back drops
// them.
const {
  form,
  saving,
  save,
  dirty: formDirty,
} = usePaneForm({
  item: () => formRole.value,
  id: r => r?.roleID,
  key: () => `${openId.value}:${formRole.value?.roleID || ''}`,
  toForm: r => ({
    name: r ? r.name : nameOfNew(nextEndUserRoleNumber(roles.value, nameOfNew)),
    description: r ? r.description || '' : '',
    icon: r?.icon || '',
    color: r?.color || '',
    labels: { ...(r?.labels || {}) },
  }),
  snapshot: f =>
    JSON.stringify([f.name, f.description, f.icon, f.color, Object.entries(f.labels).sort()]),
  write: (f, opts) => {
    const values = { ...f, labels: { ...f.labels } }
    return formRole.value
      ? store.updateEndUserRole(props.project, formRole.value, values, opts)
      : store.createEndUserRole(props.project, values)
  },
  editable: formWritable,
  reload: () => store.loadEndUserRoles(props.project),
  onCreated: created => replace(created.roleID),
  onError: err =>
    $toast?.toastErrorHandler(t(`${BASE}.${formRole.value ? 'saveFailed' : 'createFailed'}`))(err),
})

// The open role's tile as picked so far.
const formTile = computed(() => tileOf(form))

// The role's description, or how many hold it without one.
const descriptionOrCount = r => r.description || countOf(r)

const openNew = () => open('new')

const openRole = r => open(r.roleID)

const submit = () => form.name.trim() && save()

const remove = r =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: r.name }),
    acceptProps: { 'data-test-id': 'eur-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.deleteEndUserRole(props.project, r)
        if (openId.value === r.roleID) close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

// An end-user role's ⋮: Permissions, then Delete as its rights allow.
const itemMenu = useItemMenu()
const menuLabel = r => itemMenu.label(r.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:role',
  idOf: r => r.roleID,
  nameOf: r => r.name,
  editable: true,
  canDelete,
  onDelete: remove,
})
</script>
