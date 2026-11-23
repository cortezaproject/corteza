<template>
  <CLoadingState v-if="!loaded" fill />

  <div v-else ref="root" class="flex flex-col h-full">
    <CEditorSections pinned-headers class="flex-1 min-h-0 w-full p-4 md:p-6">
      <!-- Permission grid: the `header` slot and the role bar stay put, the
           resource type cards scroll below them. The label column has a fixed
           width so the role columns line up across the bar and the cards
           whether or not a scrollbar shows. Another part loading dims both. -->
      <template #toolbar>
        <div class="flex flex-col gap-4">
          <slot name="header" />
          <div
            v-if="canGrant"
            class="flex bg-surface border border-surface rounded-xl transition-opacity"
            :class="{ 'opacity-60 pointer-events-none': reloading }"
          >
            <div class="w-96 shrink-0 px-4 py-3 flex items-center text-sm text-muted-color">
              {{ $t('permissions.ui.click-on-cell-to-cycle') }}
            </div>
            <div class="flex">
              <div
                v-for="role in roles"
                :key="role.ID"
                class="w-48 flex flex-col items-center justify-center px-3 py-3 border-s border-surface cursor-pointer group"
                @click="hideRole(role)"
              >
                <span
                  v-for="(n, index) in role.name"
                  :key="index"
                  :title="n"
                  class="text-center text-primary text-sm font-semibold max-w-full whitespace-normal break-words"
                >
                  {{ n }}
                </span>
                <span
                  class="text-xs mt-1"
                  :class="role.mode === 'edit' ? 'text-primary' : 'text-muted-color'"
                >
                  {{ $t(`permissions.ui.${role.mode === 'edit' ? 'edit' : 'evaluate'}.title`) }}
                </span>

                <CTypeChip
                  v-if="role.bypass"
                  v-tooltip.bottom="$t('permissions.ui.bypass.description')"
                  class="mt-1"
                  icon="pi pi-shield"
                  :label="$t('permissions.ui.bypass.label')"
                />

                <span
                  v-if="role.inactive"
                  class="text-xs mt-1 px-1.5 py-0.5 rounded-full border border-surface text-muted-color"
                  :title="$t('permissions.ui.inactive.tooltip')"
                >
                  {{ $t('permissions.ui.inactive.label') }}
                </span>

                <i
                  class="pi pi-times text-muted-color text-xs mt-1 opacity-0 group-hover:opacity-100 transition-opacity"
                />
              </div>

              <div
                v-if="roles.length < 8"
                class="w-32 flex items-center justify-center gap-2 px-3 py-3 border-s border-surface cursor-pointer rounded-e-xl hover:bg-emphasis"
                @click="addDialogVisible = true"
              >
                <i class="pi pi-plus text-primary" />
                <span class="text-primary text-sm font-medium">
                  {{ $t('permissions.ui.add.label') }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </template>

      <div v-if="!canGrant" class="flex justify-center py-6">
        <CNotice tone="negative">
          {{ $t('permissions.ui.not-allowed') }}
        </CNotice>
      </div>

      <CEditorSectionAnchor
        v-for="card in canGrant ? cards : []"
        :id="card.type"
        :key="card.type"
        :title="cardTitle(card)"
        :icon="cardIcon(card)"
        :group="card.group ? $t(groupLabelKey(card.group)) : ''"
        v-slot="{ current }"
        class="shrink-0 bg-surface border border-surface rounded-xl transition-opacity"
        :class="{ 'opacity-60 pointer-events-none': reloading }"
        :data-permission-card="card.short"
      >
        <!-- Resource type: stays under the role bar while its rows scroll by,
             drawn as the card's own rounded top over the card's edge, with the
             page colour behind its corners. -->
        <div
          class="sticky z-[5] top-[calc(var(--editor-sections-toolbar,0px)_-_1px)] -mx-px -mt-px body-bg"
          data-permission-type-heading
        >
          <div
            class="flex items-center gap-3 px-4 py-3 bg-surface border border-surface rounded-t-xl"
          >
            <span
              v-if="cardIcon(card)"
              class="w-8 h-8 rounded-md grid place-items-center shrink-0 text-sm transition-colors"
              :class="current ? 'bg-primary text-primary-contrast' : 'bg-emphasis text-muted-color'"
              :data-current="current || undefined"
              data-permission-card-icon
            >
              <i :class="cardIcon(card)" />
            </span>
            <span
              class="text-base font-semibold transition-colors"
              :class="current ? 'text-primary' : 'text-color'"
              :data-current="current || undefined"
            >
              {{ cardTitle(card) }}
            </span>
            <span class="text-xs text-muted-color tabular-nums">
              {{ card.rows.length }}
            </span>
          </div>
        </div>

        <template v-for="(row, index) in card.rows" :key="`${row.op}@${row.any}`">
          <!-- Band: the type's create and list rows, then its own -->
          <div
            v-if="row.band && (index === 0 || card.rows[index - 1].band !== row.band)"
            class="px-4 py-1.5 bg-emphasis border-b border-surface text-xs font-semibold uppercase tracking-wide text-muted-color"
            :data-permission-band="row.band"
          >
            {{ bandTitle(card, row.band) }}
          </div>

          <!-- Operation row -->
          <div
            class="flex border-b border-surface last:border-b-0 last:rounded-b-xl hover:bg-emphasis transition-colors"
            :data-permission-row="row.op"
          >
            <div
              class="w-96 shrink-0 px-4 py-2.5 flex items-center text-sm text-color"
              :title="operationTitle(row)"
            >
              {{ operationTitle(row) }}
            </div>
            <div class="flex">
              <div
                v-for="role in roles"
                :key="role.ID"
                class="w-48 flex items-center justify-center border-s border-surface py-2.5 text-lg"
                :class="{
                  'cursor-pointer hover:bg-highlight': isEditable(role) || role.mode === 'eval',
                  'bg-emphasis': !isEditable(role),
                  'cursor-not-allowed': !isEditable(role) && role.mode !== 'eval',
                  'bg-amber-500/15': checkChange(role.ID, row.any, row.op),
                }"
                :data-explain-cell="role.mode === 'eval' || undefined"
                :title="
                  getRuleTooltip(
                    ruleAccess(role.ID, row.any, row.op) === 'unknown-context',
                    !!role.userID,
                  ) || (role.mode === 'eval' ? $t('permissions.ui.explain.cell') : '')
                "
                @click="onCell(role, row)"
              >
                <i
                  v-if="ruleAccess(role.ID, row.any, row.op) === 'unknown-context'"
                  class="pi pi-question text-muted-color"
                />
                <i
                  v-else-if="ruleAccess(role.ID, row.any, row.op) === 'allow'"
                  class="pi pi-check text-green-500"
                />
                <i
                  v-else-if="ruleAccess(role.ID, row.any, row.op) === 'deny'"
                  class="pi pi-times text-red-500"
                />
              </div>

              <div v-if="roles.length < 8" class="w-32 border-s border-surface" />
            </div>
          </div>
        </template>
      </CEditorSectionAnchor>
    </CEditorSections>

    <CEditorActions v-if="canGrant">
      <Button
        :label="$t('permissions.ui.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="onSubmit"
      />
    </CEditorActions>

    <!-- What decided an evaluated cell -->
    <CPermissionExplain
      v-model:visible="explain.visible"
      :api="api"
      :resource="explain.resource"
      :operation="explain.operation"
      :operation-label="explain.label"
      :role-i-d="explain.roleIDs"
      :user-i-d="explain.userID"
      :who="explain.who"
    />

    <!-- Add role dialog -->
    <CDialog
      v-model:visible="addDialogVisible"
      :title="$t('permissions.ui.edit-or-eval')"
      size="lg"
    >
      <div class="flex flex-col gap-4">
        <CSegmented
          v-model="add.mode"
          :options="modeOptions"
          fluid
          test-id="permissions-add-mode"
        />

        <p class="text-sm text-muted-color">
          {{
            add.mode === 'edit'
              ? $t('permissions.ui.add.edit.description')
              : $t('permissions.ui.add.evaluate.description')
          }}
        </p>

        <CFormGroup :label="$t('permissions.ui.add.role.label')">
          <CInputRole
            v-model="add.roleID"
            :placeholder="$t('permissions.ui.add.role.placeholder')"
            :disabled="add.mode === 'eval' && !!add.userID"
            :clear-on-select="add.mode === 'eval'"
            @select="onRoleSelected"
          />

          <!-- Show selected roles as chips in eval mode -->
          <div
            v-if="add.mode === 'eval' && add.selectedRoles.length"
            class="flex flex-wrap gap-1 mt-1"
          >
            <Chip
              v-for="role in add.selectedRoles"
              :key="role.roleID"
              :label="role.name || role.handle || role.roleID"
              removable
              @remove="removeSelectedRole(role.roleID)"
            />
          </div>
        </CFormGroup>

        <CFormGroup :label="$t('permissions.ui.add.user.label')" v-if="add.mode === 'eval'">
          <CInputUser
            v-model="add.userID"
            :placeholder="$t('permissions.ui.add.user.placeholder')"
            :disabled="add.selectedRoles.length > 0"
            @select="onUserSelected"
          />
        </CFormGroup>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('permissions.ui.cancel')"
            severity="secondary"
            text
            size="small"
            @click="addDialogVisible = false"
          />
          <Button
            :label="$t('permissions.ui.add.save')"
            size="small"
            :disabled="!addEnabled"
            @click="onAdd"
          />
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, resourceKind, useUnsavedGuard } from '@planetcrust/human-vue'
import { groupLabelKey, permissionCards } from './permissionGroups'

const {
  CEditorSectionAnchor,
  CEditorSections,
  CInputRole,
  CInputUser,
  CLoadingState,
  CNotice,
  CPermissionExplain,
  CSegmented,
  CTypeChip,
} = components

const { t, te } = useI18n()

const props = defineProps({
  api: {
    type: Object,
    required: true,
  },
  component: {
    type: String,
    required: true,
  },
})

const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')

const LS_KEY = 'permissionList.roles'

// State: `loaded` once the first part has loaded; `reloading` while another
// part loads in place of the one shown.
const loaded = ref(false)
const reloading = ref(false)
const root = ref(null)
const saving = ref(false)
const canGrant = ref(false)
const permissions = ref({})
const resources = ref(new Set())
const roles = ref([])
const rolePermissions = ref([])
const permissionChanges = ref([])

// Add dialog
const addDialogVisible = ref(false)
const add = ref({
  mode: 'edit',
  roleID: null,
  userID: null,
  selectedUser: null,
  selectedRole: null,
  selectedRoles: [],
})

const modeOptions = [
  { label: t('permissions.ui.edit.title'), value: 'edit' },
  { label: t('permissions.ui.evaluate.description'), value: 'eval' },
]

// Computed
// The part's cards, grouped and ordered for the rail (permissionGroups.js).
const cards = computed(() => permissionCards(props.component, permissions.value))

const addEnabled = computed(() => {
  const { mode, selectedRole, selectedRoles, userID } = add.value
  if (mode === 'edit') return !!selectedRole
  if (mode === 'eval') return selectedRoles.length > 0 || !!userID
  return false
})

// Watch mode changes to reset
watch(
  () => add.value.mode,
  () => {
    add.value.roleID = null
    add.value.userID = null
    add.value.selectedUser = null
    add.value.selectedRole = null
    add.value.selectedRoles = []
  },
)

function onRoleSelected(role) {
  if (add.value.mode === 'edit') {
    // In edit mode, store the full role object
    add.value.selectedRole = role
  } else {
    // In eval mode, accumulate roles
    if (!add.value.selectedRoles.some(r => r.roleID === role.roleID)) {
      add.value.selectedRoles.push(role)
    }
  }
}

function onUserSelected(user) {
  add.value.selectedUser = user
}

function removeSelectedRole(roleID) {
  add.value.selectedRoles = add.value.selectedRoles.filter(r => r.roleID !== roleID)
}

// LocalStorage helpers
function getIncludedRoles() {
  try {
    return JSON.parse(localStorage.getItem(LS_KEY) || '[]')
  } catch {
    return []
  }
}

function setIncludedRoles(rr) {
  const filtered = rr.map(({ mode, ID, roleID, userID, name }) => ({
    mode,
    ID,
    roleID,
    userID,
    name,
  }))
  localStorage.setItem(LS_KEY, JSON.stringify(filtered))
}

// Permission checks
// Where a click takes a cell: granting stays the first click on an unset one
const NEXT_ACCESS = { inherit: 'allow', allow: 'deny', deny: 'inherit' }

// Cell access: allow, deny, unknown-context, or inherit — inherit has no rule and renders blank
function ruleAccess(ID, res, op) {
  const rp = rolePermissions.value.find(r => r.ID === ID)
  return (rp && rp.rules[`${op}@${res}`]) || 'inherit'
}

// A cell differs from the access it was loaded with. Cycled back around to
// where it started, it is clean again — the ring makes that reachable.
function changedFromLoaded(ID, key) {
  const current = (rolePermissions.value.find(r => r.ID === ID) || { rules: {} }).rules[key]
  const initial = (permissionChanges.value.find(r => r.ID === ID) || { rules: {} }).rules?.[key]
  return initial ? current !== initial : false
}

function checkChange(ID, res, op) {
  return changedFromLoaded(ID, `${op}@${res}`)
}

// What the guard asks: is any cell tinted? Same test, so the warning and the
// tint can never disagree.
function isDirty() {
  if (saving.value) return false
  return permissionChanges.value.some(({ ID, rules }) =>
    Object.keys(rules).some(key => changedFromLoaded(ID, key)),
  )
}

useUnsavedGuard({ isDirty, messageKey: 'general.editor.unsavedChanges' })

function ruleChange(ID, res, op) {
  const key = `${op}@${res}`
  const rp = rolePermissions.value.find(r => r.ID === ID)
  if (!rp) return

  // Track initial value
  let pc = permissionChanges.value.find(r => r.ID === ID)
  if (!pc) {
    pc = { ID, rules: {} }
    permissionChanges.value.push(pc)
  }
  if (!pc.rules[key]) {
    pc.rules[key] = rp.rules[key] || 'inherit'
  }

  rp.rules[key] = NEXT_ACCESS[ruleAccess(ID, res, op)] || 'allow'
}

function roleRules(rules, mode = 'edit', types = permissions.value) {
  return (rules || []).reduce((map, { resource, operation, access, resolution }) => {
    const [type] = resource.split('/', 2)
    const p = types[type]
    if (p && p.ops.indexOf(operation) > -1) {
      if (mode === 'eval') {
        if (resolution === 'unknown-context') access = 'unknown-context'
        else if (access === 'inherit') access = 'deny'
      }
      map[`${operation}@${resource}`] = access
    }
    return map
  }, {})
}

// Translation helpers
function humanize(str) {
  return str
    .replace(/-/g, ' ')
    .replace(/\.\w/g, m => ' ' + m[1])
    .replace(/^./, m => m.toUpperCase())
}

// A type's name, or a card of operations' own (Messaging).
function typeTitle(short) {
  const key = `permissions.resources.${props.component}.${short}.label`
  return te(key) ? t(key) : humanize(short)
}

function cardTitle(card) {
  if (card.operations) return t(`permissions.ui.cards.${card.short}`)
  return typeTitle(card.short)
}

const cardIcon = card => resourceKind(card.kind)?.icon || ''

// The row's label, read under the type it belongs to: the component's for a
// create or list row drawn in a type's card.
function operationTitle({ source, op }) {
  const key = `permissions.resources.${props.component}.${source}.operations.${op}.title`
  return te(key) ? t(key) : humanize(op)
}

// A band's heading: the plural (`items`, else the card's name) over the
// type's create and list rows, the singular (`item`) over its own.
function bandTitle(card, band) {
  const base = `permissions.resources.${props.component}.${card.short}`
  if (band === 'component') {
    const label = te(`${base}.items`) ? t(`${base}.items`) : cardTitle(card)
    return t('permissions.ui.bands.component', { label })
  }
  const item = `${base}.item`
  return te(item)
    ? t('permissions.ui.bands.each', { item: t(item) })
    : t('permissions.ui.bands.each-one')
}

// A role that has been deleted or archived is no longer part of anyone's
// security context, so its column is shown for what it holds and nothing more.
// Its rules stay in place and apply again once the role is restored.
// A bypass role is allowed everything before any rule is read, so its column
// shows allow throughout and takes no changes.
async function readRoleState(roleID) {
  try {
    const r = await $SystemAPI.roleRead({ roleID })
    return { inactive: !!(r.deletedAt || r.archivedAt), bypass: !!r.isBypass }
  } catch {
    // unreadable role: whatever the reason, it can not be granted through here
    return { inactive: true, bypass: false }
  }
}

async function isInactiveRole(roleID) {
  return (await readRoleState(roleID)).inactive
}

// Every operation of every listed type, allowed.
function allAllowed(types = permissions.value) {
  return Object.values(types).reduce((map, { any, ops }) => {
    ops.forEach(op => (map[`${op}@${any}`] = 'allow'))
    return map
  }, {})
}

// An edited role's cell cycles its access; an evaluated one shows what
// decided it
const explain = ref({
  visible: false,
  resource: '',
  operation: '',
  label: '',
  roleIDs: [],
  userID: '',
  who: '',
})

function onCell(role, row) {
  if (isEditable(role)) {
    ruleChange(role.ID, row.any, row.op)
    return
  }

  if (role.mode !== 'eval') return

  explain.value = {
    visible: true,
    resource: row.any,
    operation: row.op,
    label: operationTitle(row),
    roleIDs: role.userID ? [] : (role.roleID || []).map(String),
    userID: role.userID ? String(role.userID) : '',
    who: (role.name || []).join(', '),
  }
}

function isEditable(role) {
  return role.mode === 'edit' && !role.inactive && !role.bypass
}

function getRuleTooltip(isUnknown = false, isUser = false) {
  if (!isUnknown) return ''
  return t(`permissions.ui.tooltip.unknown-context.${isUser ? 'user' : 'role'}`)
}

// API methods. A read lands in `into`: the grid's own columns, or the next
// part's while it loads.
const shown = () => ({
  roles: roles.value,
  rolePermissions: rolePermissions.value,
  resource: [...resources.value],
})

async function readPermissions({ name, roleID }, into = shown()) {
  const { resource } = into
  try {
    const [rr, { inactive, bypass }] = await Promise.all([
      props.api.permissionsRead({ resource, roleID }),
      readRoleState(roleID),
    ])
    const ID = `edit-${roleID}`
    const rules = bypass ? allAllowed(into.permissions) : roleRules(rr, 'edit', into.permissions)
    into.rolePermissions.push({ resource: '', ID, rules })
    into.roles.push({ mode: 'edit', ID, roleID, name, inactive, bypass })
  } catch (e) {
    $toast.toastErrorHandler(t('permissions.ui.notification.save.failed'))(e)
  }
}

async function evaluatePermissions({ name, roleID, userID }, into = shown()) {
  const { resource } = into
  try {
    const [rr, states] = await Promise.all([
      props.api.permissionsTrace({ resource, roleID, userID }),
      userID ? [] : Promise.all((roleID || []).map(isInactiveRole)),
    ])
    const ID = userID ? `eval-${userID}` : `eval-${roleID.join('-')}`
    into.rolePermissions.push({ resource: '', ID, rules: roleRules(rr, 'eval', into.permissions) })
    into.roles.push({ mode: 'eval', ID, roleID, userID, name, inactive: states.some(Boolean) })
  } catch (e) {
    $toast.toastErrorHandler(t('permissions.ui.notification.save.failed'))(e)
  }
}

// Loads the part's operations and the stored role columns, then shows them
// in one go. A part that cannot be listed cannot be granted. Only the latest
// load lands: switching parts quickly drops the answers of the earlier ones.
let generation = 0

async function load() {
  const mine = ++generation
  const current = () => mine === generation
  reloading.value = loaded.value
  try {
    let perms
    try {
      perms = await props.api.permissionsList()
    } catch {
      if (current()) canGrant.value = false
      return
    }
    if (!current()) return

    const res = new Set()
    const types = (perms || []).reduce((map, { type, any, op }) => {
      res.add(any)
      if (!map[type]) map[type] = { any, ops: [] }
      map[type].ops.push(op)
      return map
    }, {})
    const next = { roles: [], rolePermissions: [], resource: [...res], permissions: types }
    await Promise.all(
      getIncludedRoles().map(({ mode, name, roleID, userID }) =>
        mode === 'edit'
          ? readPermissions({ name, roleID }, next)
          : evaluatePermissions({ name, roleID, userID }, next),
      ),
    )
    if (!current()) return

    canGrant.value = true
    permissions.value = types
    resources.value = res
    roles.value = next.roles
    rolePermissions.value = next.rolePermissions
    permissionChanges.value = []
    if (reloading.value) {
      await nextTick()
      root.value?.querySelector('[data-editor-sections-scroller]')?.scrollTo?.({ top: 0 })
    }
  } catch (e) {
    $toast.toastErrorHandler(t('permissions.ui.notification.save.failed'))(e)
  } finally {
    if (current()) {
      loaded.value = true
      reloading.value = false
    }
  }
}

// Submit
async function onSubmit() {
  saving.value = true
  try {
    const editable = new Set(roles.value.filter(isEditable).map(({ ID }) => ID))
    const editRoles = rolePermissions.value.filter(({ ID }) => editable.has(ID))
    await Promise.all(
      editRoles.map(({ ID, rules }) => {
        const roleID = ID.split('-')[1]
        const externalRules = []
        Object.entries(rules).forEach(([key, value]) => {
          const [operation, resource] = key.split('@', 2)
          externalRules.push({ roleID, resource, operation, access: value })
        })
        return props.api.permissionsUpdate({ roleID, rules: externalRules })
      }),
    )

    // Re-evaluate eval roles after save
    const evalRoles = roles.value.filter(({ mode }) => mode === 'eval')
    await Promise.all(
      evalRoles.map(({ roleID, userID }) => {
        return props.api.permissionsTrace({ roleID, userID }).then(rr => {
          const ID = userID ? `eval-${userID}` : `eval-${roleID.join('-')}`
          rolePermissions.value = [
            ...rolePermissions.value.filter(rp => rp.ID !== ID),
            { resource: '', ID, rules: roleRules(rr, 'eval') },
          ]
        })
      }),
    )

    permissionChanges.value = []
    $toast.toastSuccess(t('permissions.ui.notification.save.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('permissions.ui.notification.save.failed'))(e)
  } finally {
    saving.value = false
  }
}

// Add role
function onAdd() {
  const { mode, selectedRole, selectedRoles, selectedUser, userID } = add.value

  if (mode === 'edit' && selectedRole) {
    const rid = selectedRole.roleID
    const name = [selectedRole.name || selectedRole.handle || rid]
    const ID = `edit-${rid}`
    if (roles.value.some(r => r.ID === ID)) {
      addDialogVisible.value = false
      return
    }
    readPermissions({ roleID: rid, name })
      .then(() => {
        setIncludedRoles(roles.value)
      })
      .catch($toast.toastErrorHandler(t('permissions.ui.notification.save.failed')))
  } else if (mode === 'eval') {
    let uid = null
    let rids = []
    let name = []

    if (userID) {
      uid = userID
      // The picked node carries the name; a stale one is worth less than the ID.
      const picked = selectedUser?.userID === userID ? selectedUser : null
      name = [picked ? picked.name || picked.username || picked.email || uid : uid]
    } else if (selectedRoles.length) {
      rids = selectedRoles.map(r => r.roleID)
      name = selectedRoles.map(r => r.name || r.handle || r.roleID)
    }

    const ID = uid ? `eval-${uid}` : `eval-${rids.join('-')}`
    if (roles.value.some(r => r.ID === ID)) {
      addDialogVisible.value = false
      return
    }
    evaluatePermissions({ name, roleID: rids, userID: uid })
      .then(() => {
        setIncludedRoles(roles.value)
      })
      .catch($toast.toastErrorHandler(t('permissions.ui.notification.save.failed')))
  }

  add.value = {
    mode: 'edit',
    roleID: null,
    userID: null,
    selectedUser: null,
    selectedRole: null,
    selectedRoles: [],
  }
  addDialogVisible.value = false
}

// Hide role
function hideRole(role) {
  roles.value = roles.value.filter(r => r.ID !== role.ID)
  rolePermissions.value = rolePermissions.value.filter(r => r.ID !== role.ID)
  setIncludedRoles(roles.value)
}

onMounted(load)
watch(() => props.component, load)
</script>
