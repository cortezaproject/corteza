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

    <RegisterToolbar
      v-if="!failed"
      v-model:query="query"
      :search-placeholder="$t(`${BASE}.registerSearch`)"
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
      :status="form.saving ? 'saving' : savedAt && !formDirty ? 'saved' : 'idle'"
      :saved-at="savedAt"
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
            :manageable="canManage(formRole)"
            :name-of="userName"
            :busy="busyFor(formRole)"
            test-id="eur-panel"
            @add="addHolder(formRole, $event)"
            @remove="removeHolder(formRole, $event)"
            @add-group="setGroup(formRole, $event, true)"
            @remove-group="setGroup(formRole, $event, false)"
          />
        </CFormGroup>
      </CPanel>
    </PanelBody>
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
import MarkdownText from '@/components/MarkdownText.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import {
  components,
  useConfirmDelete,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import ItemTileInput from '@/components/ItemTileInput.vue'
import { cardTile } from '@/utils/itemNav'
import { isEqual } from 'lodash-es'
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { heldBy, holderCount, nextEndUserRoleNumber } from '../../config/endUserRoles'
import { roleHolderIDs } from '../../config/userGroups'
import { textMatches } from '../../config/registerFilters'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import { useConsoleStore } from '../../stores/console'
import PanelBody from '../shared/PanelBody.vue'
import PanelHeader from '../shared/PanelHeader.vue'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import EndUserRoleHolders from './EndUserRoleHolders.vue'

// Build › End-user roles: the access roles of the shown version and the people
// who hold each, as cards or a list, with its labels. A role opens in the pane
// with its name, description, labels and holders. On the draft, roles are
// made, renamed, described, labelled and deleted there; name, description and
// labels wait for Save. Who holds a role is shared by every version, so people
// are added and removed on any version.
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
  CEmptyState,
  CEntityLabel,
  CInputLabel,
  CLabelList,
  CPanel,
  CPill,
  CTableSkeleton,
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

const userName = id => store.userById(id)?.name || id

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
const canManage = r => r.canManageMembers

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

// Name, description and labels as edited, kept until Save; going back drops
// them.
const form = reactive({
  name: '',
  description: '',
  icon: '',
  color: '',
  labels: {},
  saving: false,
})

// The open role's tile as picked so far.
const formTile = computed(() => tileOf(form))
const savedAt = ref(null)

const nameOfNew = n => t(`${BASE}.newName`, { n })

watch(
  [openId, () => formRole.value?.roleID],
  () => {
    savedAt.value = null
    const r = formRole.value
    Object.assign(form, {
      name: r ? r.name : nameOfNew(nextEndUserRoleNumber(roles.value, nameOfNew)),
      description: r ? r.description || '' : '',
      icon: r?.icon || '',
      color: r?.color || '',
      labels: { ...(r?.labels || {}) },
      saving: false,
    })
  },
  { immediate: true },
)

// Whether the name, description and labels can be changed.
const formWritable = computed(() => (formRole.value ? canEdit(formRole.value) : props.editable))

const formDirty = computed(() =>
  formRole.value
    ? form.name !== formRole.value.name ||
      form.description !== (formRole.value.description || '') ||
      form.icon !== (formRole.value.icon || '') ||
      form.color !== (formRole.value.color || '') ||
      !isEqual(form.labels, formRole.value.labels || {})
    : openId.value === 'new',
)

useUnsavedGuard(formDirty)

// The role's description, or how many hold it without one.
const descriptionOrCount = r => r.description || countOf(r)

const openNew = () => open('new')

const openRole = r => open(r.roleID)

const submit = async () => {
  if (!form.name.trim() || form.saving || !formDirty.value) return
  form.saving = true
  const values = {
    name: form.name,
    description: form.description,
    icon: form.icon,
    color: form.color,
    labels: form.labels,
  }
  const existing = formRole.value
  try {
    if (existing) {
      await store.updateEndUserRole(props.project, existing, values)
      savedAt.value = new Date()
    } else {
      const created = await store.createEndUserRole(props.project, values)
      replace(created.roleID)
    }
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.${existing ? 'saveFailed' : 'createFailed'}`))(err)
  } finally {
    form.saving = false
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
        if (openId.value === r.roleID) close()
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

const setGroup = (r, groupID, held) =>
  withBusy(`${r.roleID}:${groupID}`, () =>
    store
      .setEndUserGroupHolder(props.project, r, groupID, held)
      .catch(err =>
        $toast?.toastErrorHandler(
          t(`project.console.userGroups.${held ? 'giveFailed' : 'takeFailed'}`),
        )(err),
      ),
  )

const removeHolder = (r, userID) =>
  withBusy(`${r.roleID}:${userID}`, () =>
    store
      .setEndUserHolder(props.project, r, userID, false)
      .catch(err => $toast?.toastErrorHandler(t(`${BASE}.removeFailed`))(err)),
  )
</script>
