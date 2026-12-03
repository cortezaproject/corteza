import { system } from '@planetcrust/human-js'
import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'
import {
  newEndUserRolePayload,
  sortEndUserRoles,
  toEndUserRole,
  updatedEndUserRolePayload,
} from '../config/endUserRoles'
import {
  acceptancesByUser,
  EMPTY_NOTICE,
  endUsersOf,
  newEndUserPayload,
  privacyStatus,
  toNotice,
} from '../config/endUsers'
import {
  newUserGroupPayload,
  sortUserGroups,
  toUserGroup,
  updatedUserGroupPayload,
} from '../config/userGroups'
import { ownerRoleBase, ownerRolePayload } from '../config/permissions'
import { groupMembers, orderRoles, sortRoles } from '../config/projectRoles'
import { deskQuery, personQuery, queueCounts, sectionFilter, viewQuery } from '../config/desk'
import { OPEN_STATUSES, SECTION_TYPES } from '../config/requests'
import { slaWarnShare } from '../config/sla'
import { listAll } from '@/utils/listAll'

// Rows a history list shows a page at a time unless the viewer picks another.
export const MCP_SESSION_PAGE = 20
export const EVENT_LOG_PAGE = 50

// Version state a revision's status reads as in the picker: the live one is
// current, the draft is the one being edited, everything else is history.
const VERSION_STATE = {
  active: 'active',
  published: 'active',
  draft: 'draft',
}

export const versionState = status => VERSION_STATE[status] || 'archive'

// Revision numbers start at 0 on the original; people count from v1.
export const versionLabel = project => `v${(Number(project?.revision) || 0) + 1}`

export const toVersion = project => ({
  id: String(project.projectID),
  label: versionLabel(project),
  state: versionState(project.status),
  revision: Number(project.revision) || 0,
  status: project.status,
})

// A version state's StatusPill tone and icon.
export const VERSION_TONE = { active: 'live', draft: 'draft', archive: 'archive' }
export const VERSION_ICON = { active: 'pi pi-bolt', draft: 'pi pi-pencil', archive: 'pi pi-save' }

// Of a chain's versions (newest first): the live one, if any.
export const liveVersion = versions => versions.find(v => v.state === 'active') || null

// The live project a chain's next draft may start from, `projectOf` giving a
// version's project: none while a draft is open, or when the viewer may not
// revise the live version.
export const draftSource = (versions, projectOf) => {
  if (versions.some(v => v.state === 'draft')) return null
  const live = liveVersion(versions)
  const project = live ? projectOf(live.id) : null
  return project?.canReviseProject ? project : null
}

// The version edited in the stage bar: the draft, else the newest.
export const workingVersion = versions =>
  versions.find(v => v.state === 'draft') || versions[0] || null

// Where opening a project lands: Setup on the working version.
export const landingFor = versions => {
  const working = workingVersion(versions)
  return working ? { id: working.id, stage: 'setup' } : null
}

const toUser = u => ({
  id: String(u.userID),
  name: u.name || u.username || u.email || u.handle || String(u.userID),
  email: u.email || '',
  // Avatar picture and colours, read by the console's avatars.
  meta: u.meta || {},
  suspended: !!u.suspendedAt,
  canImpersonate: !!u.canImpersonateUser,
  canSuspend: !!u.canSuspendUser,
  canUnsuspend: !!u.canUnsuspendUser,
})

// Console state over the backend: the chain heads the landing lists, every
// project row opened since (any revision), each chain's revisions, members
// and roles, and the user directory that names them. Chains are keyed by
// their root project ID.
export const useConsoleStore = defineStore('project-console', () => {
  const $SystemAPI = inject('$SystemAPI')
  const $Auth = inject('$Auth', null)

  const heads = ref([])
  const byId = ref({})
  const revisionsByRoot = ref({})
  const membersByRoot = ref({})
  const rolesByVersion = ref({})
  const endUserRolesByVersion = ref({})
  const userGroupsByRoot = ref({})
  const gatesByVersion = ref({})
  const approvalsByKey = ref({})
  const privacyByRoot = ref({})
  const noticeByRoot = ref({})
  const endUserIDsByRoot = ref({})
  const users = ref([])
  const manageCountsByVersion = ref({})
  const lastActionByRoot = ref({})
  const scope = ref('all')
  const loaded = ref(false)

  const currentUserID = computed(() => String($Auth?.user?.userID || ''))

  const absorb = raw => {
    const id = String(raw.projectID)
    const prev = byId.value[id]
    if (prev) {
      prev.apply(raw)
      return prev
    }
    byId.value[id] = new system.Project(raw)
    return byId.value[id]
  }

  const rootOf = project => String(project?.rootProjectID || project?.projectID || '')

  const projectById = computed(() => id => byId.value[String(id)] || null)

  const userById = computed(() => id => users.value.find(u => u.id === String(id)) || null)

  const membersOf = computed(() => project => membersByRoot.value[rootOf(project)] || [])

  // A member the reader may not read: no name, never their ID in its place.
  const asUser = id => userById.value(id) || { id, name: '', email: '', hidden: true }

  // Members of the project's chain, one per user, with the roles they hold.
  const membersFor = computed(
    () => project =>
      groupMembers(membersOf.value(project)).map(m => ({ ...asUser(m.userID), roles: m.roles })),
  )

  // The chain's roles in the fixed order, each with its holders.
  // A version's project roles: who holds each (shared by the chain) and what
  // each may do on that version.
  const rolesFor = computed(
    () => project => rolesByVersion.value[String(project?.projectID || '')] || [],
  )

  const isMine = project => membersOf.value(project).some(m => m.userID === currentUserID.value)

  const scopedProjects = computed(() =>
    scope.value === 'mine' ? heads.value.filter(isMine) : heads.value,
  )

  const scopeCounts = computed(() => ({
    mine: heads.value.filter(isMine).length,
    all: heads.value.length,
  }))

  // Everyone holding a role on any loaded chain, with the roles they hold.
  const orgMembers = computed(() => {
    const out = new Map()
    for (const [root, list] of Object.entries(membersByRoot.value)) {
      for (const m of list) {
        const entry = out.get(m.userID) || {
          ...asUser(m.userID),
          roles: new Set(),
          projects: new Set(),
        }
        if (m.role) entry.roles.add(m.role)
        entry.projects.add(root)
        out.set(m.userID, entry)
      }
    }
    return [...out.values()].map(e => ({
      ...e,
      roles: sortRoles([...e.roles]),
      projects: e.projects.size,
    }))
  })

  // Whether a chain's versions have been listed, not only its head absorbed.
  const hasVersions = computed(() => root => !!revisionsByRoot.value[String(root)])

  const versionsFor = computed(() => project => {
    const chain = revisionsByRoot.value[rootOf(project)]
    const list = chain?.length ? chain : project ? [project] : []
    return list.map(toVersion).sort((a, b) => b.revision - a.revision)
  })

  async function loadUsers() {
    if (users.value.length) return
    const { set = [] } = await $SystemAPI
      .userList({ limit: 1000, sort: 'name' })
      .catch(() => ({ set: [] }))
    users.value = set.map(toUser)
  }

  // Users the directory does not hold yet (suspended ones, or past its page),
  // fetched by ID so every holder has a name.
  async function ensureUsers(ids) {
    const missing = [...new Set(ids.map(String))].filter(id => id && !userById.value(id))
    if (!missing.length) return
    const { set = [] } = await $SystemAPI
      .userList({ userID: missing, incSuspended: true, limit: missing.length })
      .catch(() => ({ set: [] }))
    const listed = new Set(set.map(u => String(u.userID)))
    // Users the directory search does not return (another user group) still
    // read by ID.
    const read = await Promise.all(
      missing
        .filter(id => !listed.has(id))
        .map(userID => $SystemAPI.userRead({ userID }).catch(() => null)),
    )
    const found = [...set, ...read.filter(Boolean)].map(toUser)
    users.value = [...users.value, ...found.filter(u => !userById.value(u.id))]
  }

  // People found elsewhere (a search), added to the directory by ID.
  function rememberUsers(list) {
    const fresh = (list || []).filter(u => u?.id && !userById.value(u.id))
    if (fresh.length)
      users.value = [...users.value, ...fresh.map(u => ({ suspended: false, ...u }))]
  }

  // One row per user and role held on the chain.
  const toMembers = set => (set || []).map(m => ({ userID: String(m.userID), role: m.role || '' }))

  async function loadMembers(rootId) {
    const { set = [] } = await $SystemAPI
      .projectListMembers({ projectID: rootId })
      .catch(() => ({ set: [] }))
    membersByRoot.value[rootId] = toMembers(set)
  }

  async function loadRoles(project) {
    const id = String(project.projectID)
    const { set = [] } = await $SystemAPI.projectListRoles({ projectID: id })
    const roles = orderRoles(set).map(r => ({
      ...r,
      capabilities: r.capabilities || {},
      defaults: r.defaults || {},
      userIDs: (r.userIDs || []).map(String),
    }))
    await ensureUsers(roles.flatMap(r => r.userIDs))
    rolesByVersion.value[id] = roles
    return roles
  }

  const reloadRoster = project => Promise.all([loadRoles(project), loadMembers(rootOf(project))])

  async function addMember(project, userID, role) {
    await $SystemAPI.projectAddMember({ projectID: rootOf(project), userID, role })
    await reloadRoster(project)
  }

  async function removeMember(project, userID, role) {
    await $SystemAPI.projectRemoveMember({ projectID: rootOf(project), userID, role })
    await reloadRoster(project)
  }

  // Sets a role's matrix; `updatedAt` is its capabilitiesChangedAt as read.
  async function updateRole(project, role, capabilities, updatedAt) {
    await $SystemAPI.projectUpdateRole({
      projectID: project.projectID,
      role,
      capabilities,
      updatedAt: updatedAt || undefined,
    })
    await loadRoles(project)
  }

  async function resetRole(project, role) {
    await $SystemAPI.projectResetRole({ projectID: project.projectID, role })
    await loadRoles(project)
  }

  // Approval gates of one version: its gate set, each gate's standing and
  // every request raised against it.
  const gatesFor = computed(
    () => project => gatesByVersion.value[String(project?.projectID || '')] || null,
  )

  const keepGates = (project, view) => {
    gatesByVersion.value[String(project.projectID)] = view
    return view
  }

  async function loadGates(project) {
    const view = await $SystemAPI.projectGates({ projectID: project.projectID })
    const ids = (view.requests || []).flatMap(r => [
      r.requestedBy,
      r.sentBackBy,
      ...(r.signatures || []).map(s => s.by),
    ])
    await ensureUsers(ids.filter(id => id && id !== '0').map(String))
    return keepGates(project, view)
  }

  async function updateGates(project, settings) {
    const view = await $SystemAPI.projectUpdateGates({ projectID: project.projectID, ...settings })
    return keepGates(project, view)
  }

  // Raises a request on a gate, or edits the caller's own open one, as a
  // normal or emergency change.
  async function raiseGate(project, gate, note, changeType = 'normal') {
    await $SystemAPI.projectRaiseGateRequest({
      projectID: project.projectID,
      gate,
      note,
      changeType,
    })
    return loadGates(project)
  }

  async function signGate(project, requestID, note) {
    await $SystemAPI.projectSignGateRequest({ projectID: project.projectID, requestID, note })
    return loadGates(project)
  }

  async function sendBackGate(project, requestID, note) {
    await $SystemAPI.projectSendBackGateRequest({ projectID: project.projectID, requestID, note })
    return loadGates(project)
  }

  // Who an event log's entries name: their actors and whoever a service
  // level warning or breach told.
  const eventPeople = set =>
    set
      .flatMap(e => [String(e.actorID || ''), ...(e.sla?.notifiedIDs || []).map(String)])
      .filter(id => id && id !== '0')

  // The configuration changes recorded against a version, newest first; a
  // page older than `before` (an action ID) when given.
  // A page of the version's event log under `query` (see config/eventLog),
  // its actors' names loaded: `{ set, next }`, `next` where the server
  // stopped before the page filled, when it did.
  async function loadEventLog(project, query = {}, before = '', limit = EVENT_LOG_PAGE) {
    const { set = [], next = '' } = await $SystemAPI.projectEventLog({
      projectID: project.projectID,
      ...query,
      ...(before ? { beforeActionID: before } : {}),
      limit,
    })
    await ensureUsers(eventPeople(set))
    return { set, next }
  }

  // A page of the MCP sessions that called tools in the project, newest first,
  // older than `before` (a session ID) when given; their people loaded:
  // `{ set, total }`, the total of every page under `query` on the first.
  async function loadMcpSessions(project, before = '', query = {}, limit = MCP_SESSION_PAGE) {
    const { set = [], total } = await $SystemAPI.projectMcpSessions({
      projectID: project.projectID,
      ...query,
      ...(before ? { beforeSessionID: before } : {}),
      limit,
    })
    await ensureUsers(set.map(s => s.userID))
    return { set, total }
  }

  // A page of the organisation's MCP sessions, every call counted.
  async function loadOrgMcpSessions(before = '', query = {}, limit = MCP_SESSION_PAGE) {
    const { set = [] } = await $SystemAPI.mcpSessionList({
      ...query,
      ...(before ? { beforeSessionID: before } : {}),
      limit,
    })
    await ensureUsers(set.map(s => s.userID))
    return set
  }

  // The people, MCP clients and projects the organisation's MCP history can
  // be filtered by, the people loaded.
  async function loadOrgMcpSessionFacets() {
    const facets = await $SystemAPI.mcpSessionFacets()
    await ensureUsers(facets.userIDs || [])
    return {
      userIDs: facets.userIDs || [],
      clientNames: facets.clientNames || [],
      projects: facets.projects || [],
    }
  }

  // One MCP session with every call it made, organisation-wide.
  async function loadOrgMcpSession(sessionID) {
    const s = await $SystemAPI.mcpSessionRead({ sessionID })
    await ensureUsers([s.userID, ...eventPeople(s.changes || [])])
    return s
  }

  // The people and MCP clients a project's MCP history can be filtered by,
  // the people loaded.
  async function loadMcpSessionFacets(project) {
    const facets = await $SystemAPI.projectMcpSessionFacets({ projectID: project.projectID })
    await ensureUsers(facets.userIDs || [])
    return { userIDs: facets.userIDs || [], clientNames: facets.clientNames || [] }
  }

  // One MCP session as the project's history shows it, with its calls and
  // what it changed; the people of both loaded.
  async function loadMcpSession(project, sessionID) {
    const s = await $SystemAPI.projectMcpSession({ projectID: project.projectID, sessionID })
    await ensureUsers([s.userID, ...eventPeople(s.changes || [])])
    return s
  }

  // One event's chain of cause and effect as the caller's log shows it; what
  // it does not show comes back as blank, hidden entries.
  async function loadEventChain(project, actionID) {
    const chain = await $SystemAPI.projectEventChain({ projectID: project.projectID, actionID })
    const set = chain.set || []
    await ensureUsers(eventPeople(set))
    return { entries: set, traced: chain.traced !== false, truncated: !!chain.truncated }
  }

  async function loadEventLogCounts(project, query = {}) {
    const counts = await $SystemAPI.projectEventLogCounts({
      projectID: project.projectID,
      ...query,
    })
    await ensureUsers(counts.actors || [])
    return counts
  }

  async function loadChangelog(project, before = '') {
    const { set = [] } = await $SystemAPI.projectChangelog({
      projectID: project.projectID,
      ...(before ? { beforeActionID: before } : {}),
      limit: 50,
    })
    const members = set.flatMap(e =>
      (e.delta || []).filter(d => d.key === 'member').flatMap(d => d.new || []),
    )
    await ensureUsers(
      [...set.map(e => String(e.actorID)), ...members.map(String)].filter(id => id && id !== '0'),
    )
    return set
  }

  // What publishing a draft would change, and the mappings it suggests.
  const loadPlan = project => $SystemAPI.projectGetDeploymentPlan({ projectID: project.projectID })

  // Publishes a draft; its chain is read again so the version picker follows.
  async function publish(project, { mappings = [], discardRecords = false } = {}) {
    const raw = await $SystemAPI.projectPublish({
      projectID: project.projectID,
      confirm: true,
      mappings,
      discardRecords,
    })
    await fetchProject(project.projectID)
    return raw
  }

  // Gate requests the user may see: of one version, or with `all` of every
  // version of its project.
  const approvalsKey = (project, all) => `${project?.projectID || ''}:${all ? 'all' : 'one'}`

  const approvalsFor = computed(
    () => (project, all) => approvalsByKey.value[approvalsKey(project, all)] || null,
  )

  const DESK_APPROVALS = 'desk'
  const deskApprovals = computed(() => approvalsByKey.value[DESK_APPROVALS] || null)

  // A loaded list of gate requests, kept once the people it names are known.
  async function keepApprovals(key, set) {
    const ids = set.flatMap(r => [
      r.requestedBy,
      r.sentBackBy,
      ...(r.signatures || []).map(s => s.by),
    ])
    await ensureUsers(ids.filter(id => id && id !== '0').map(String))
    approvalsByKey.value[key] = set
    return set
  }

  async function loadApprovals(project, all) {
    const { set = [] } = await $SystemAPI.projectApprovals({
      projectID: project.projectID,
      allVersions: !!all,
    })
    return keepApprovals(approvalsKey(project, all), set)
  }

  // Gate requests the user may see on every version of every project, as the
  // Service Desk lists them; each names its chain's root as `projectID`.
  async function loadDeskApprovals() {
    const { set = [] } = await $SystemAPI.projectRequestDeskApprovals()
    return keepApprovals(DESK_APPROVALS, set)
  }

  // The Service Desk's settings: each queue's owner and the month its
  // handling is next reviewed, by the queue as a request stores it; the
  // service levels requests are raised with; and every save, newest first.
  const deskQueues = ref({})
  const deskSla = ref({})
  const deskAdvisor = ref({})
  // The decision target of each change type of a gate request.
  const deskApprovalTargets = ref({})
  // The intake channels New request offers, as saved (none: the defaults).
  const deskIntake = ref({})
  const deskProviders = ref([])
  const deskSettingsLoaded = ref(false)
  const deskChangeLog = ref([])
  const deskWarn = computed(() => slaWarnShare(deskSla.value))

  const takeDesk = desk => {
    deskQueues.value = desk.queues || {}
    deskSla.value = desk.sla || {}
    deskAdvisor.value = desk.advisor || {}
    deskApprovalTargets.value = desk.approvals || {}
    deskIntake.value = desk.intake || {}
    deskChangeLog.value = desk.changeLog || []
  }

  // One request at a time: callers that overlap share it, and its failure.
  let deskLoading = null
  function loadDeskSettings() {
    deskLoading ||= fetchDeskSettings().finally(() => {
      deskLoading = null
    })
    return deskLoading
  }

  async function fetchDeskSettings() {
    const [settings, providers] = await Promise.all([
      $SystemAPI.settingsCurrent(),
      $SystemAPI.llmProviderList({}).catch(() => null),
    ])
    takeDesk(settings?.desk || {})
    deskSettingsLoaded.value = true
    if (providers) deskProviders.value = (providers.set || []).filter(p => !p.isGuard)
    const people = [
      ...Object.values(deskQueues.value).map(q => q.ownerID),
      deskSla.value.escalateTo,
      ...deskChangeLog.value.map(c => c.by),
    ]
    await ensureUsers(people.filter(Boolean)).catch(() => {})
    return deskQueues.value
  }

  // Saves the desk's service levels, queues, triage advisor, approval
  // decision targets and intake channels with why they change; the server
  // logs the save.
  async function saveDeskSettings({ sla, queues, advisor, approvals, intake, reason }) {
    await $SystemAPI.projectRequestDeskSettings({ sla, queues, advisor, approvals, intake, reason })
    return fetchDeskSettings()
  }

  // End-user roles: system roles of one version (not the chain), each with
  // the IDs of the people who hold it.
  const endUserRolesFor = computed(
    () => project => endUserRolesByVersion.value[String(project?.projectID || '')] || [],
  )

  // A version's owner roles (Build › Permissions' "only their own"), by the
  // ID of the end-user role each is for.
  const ownerRolesByVersion = ref({})
  const ownerRolesFor = computed(
    () => project => ownerRolesByVersion.value[String(project?.projectID || '')] || {},
  )

  async function loadEndUserRoles(project) {
    const id = String(project.projectID)
    const { set = [] } = await listAll($SystemAPI, 'roleList', {
      projectID: id,
      incMembers: true,
      limit: 1000,
    })
    const owners = {}
    for (const r of set || []) {
      const base = ownerRoleBase(r)
      if (base) owners[base] = String(r.roleID)
    }
    const roles = sortEndUserRoles((set || []).filter(r => !ownerRoleBase(r))).map(r =>
      toEndUserRole(r, (r.memberIDs || []).map(String)),
    )
    await ensureUsers(roles.flatMap(r => r.userIDs))
    endUserRolesByVersion.value[id] = roles
    ownerRolesByVersion.value[id] = owners
    return roles
  }

  // The owner role of an end-user role, made when `create` is set and it has
  // none; '' otherwise.
  async function ownerRoleOf(project, role, create = false) {
    const id = String(project.projectID)
    const known = (ownerRolesByVersion.value[id] || {})[role.roleID]
    if (known || !create) return known || ''
    const raw = await $SystemAPI.roleCreate(ownerRolePayload(id, role))
    ownerRolesByVersion.value[id] = {
      ...(ownerRolesByVersion.value[id] || {}),
      [role.roleID]: String(raw.roleID),
    }
    return String(raw.roleID)
  }

  const putEndUserRole = (project, role) => {
    const id = String(project.projectID)
    const list = endUserRolesByVersion.value[id] || []
    const at = list.findIndex(r => r.roleID === role.roleID)
    endUserRolesByVersion.value[id] =
      at < 0 ? [...list, role] : list.map((r, i) => (i === at ? role : r))
    return role
  }

  async function createEndUserRole(project, values) {
    const raw = await $SystemAPI.roleCreate(
      newEndUserRolePayload({ ...values, projectID: project.projectID }),
    )
    return putEndUserRole(project, toEndUserRole(raw))
  }

  async function updateEndUserRole(project, role, values, opts) {
    const raw = await $SystemAPI.roleUpdate(updatedEndUserRolePayload(role, values, opts))
    return putEndUserRole(project, toEndUserRole(raw, role.userIDs))
  }

  async function deleteEndUserRole(project, role) {
    await $SystemAPI.roleDelete({ roleID: role.roleID })
    const id = String(project.projectID)
    endUserRolesByVersion.value[id] = (endUserRolesByVersion.value[id] || []).filter(
      r => r.roleID !== role.roleID,
    )
  }

  // Gives the project's user group `groupID` the role (`held`) or takes it
  // away.
  async function setEndUserGroupHolder(project, role, groupID, held) {
    const call = held ? 'roleMemberAddGroup' : 'roleMemberRemoveGroup'
    await $SystemAPI[call]({ roleID: role.roleID, userGroupID: groupID })
    const ids = new Set(role.groupIDs)
    if (held) ids.add(String(groupID))
    else ids.delete(String(groupID))
    return putEndUserRole(project, { ...role, groupIDs: [...ids] })
  }

  // Build › User groups: the project's own user groups, shared by every
  // version, each with the IDs of its members.
  const userGroupsFor = computed(() => project => userGroupsByRoot.value[rootOf(project)] || [])

  const groupMemberIDs = userGroupID =>
    $SystemAPI
      .userGroupMemberList({ userGroupID })
      .then(ids => (Array.isArray(ids) ? ids.map(String) : []))

  async function loadUserGroups(project) {
    const root = rootOf(project)
    const { set = [] } = await listAll($SystemAPI, 'userGroupList', {
      projectID: root,
      limit: 1000,
    })
    const groups = await Promise.all(
      sortUserGroups(set || []).map(async raw =>
        toUserGroup(raw, await groupMemberIDs(raw.userGroupID)),
      ),
    )
    await ensureUsers(groups.flatMap(g => g.memberIDs))
    userGroupsByRoot.value[root] = groups
    return groups
  }

  const putUserGroup = (project, group) => {
    const root = rootOf(project)
    const list = userGroupsByRoot.value[root] || []
    const at = list.findIndex(g => g.userGroupID === group.userGroupID)
    userGroupsByRoot.value[root] =
      at < 0 ? [...list, group] : list.map((g, i) => (i === at ? group : g))
    return group
  }

  // A new group, then the roles it gives and its members. The group stands
  // whatever happens to them; `failed` holds the role and user IDs not applied.
  async function createUserGroup(project, values, { roleIDs = [], memberIDs = [] } = {}) {
    const raw = await $SystemAPI.userGroupCreate(
      newUserGroupPayload({ ...values, projectID: project.projectID }),
    )
    const group = putUserGroup(project, toUserGroup(raw))
    const failed = { roleIDs: [], memberIDs: [] }

    for (const roleID of roleIDs) {
      const role = endUserRolesFor.value(project).find(r => r.roleID === String(roleID))
      await (
        role
          ? setEndUserGroupHolder(project, role, group.userGroupID, true)
          : Promise.reject(new Error('unknown role'))
      ).catch(() => failed.roleIDs.push(String(roleID)))
    }

    for (const userID of memberIDs) {
      await $SystemAPI
        .userGroupMemberAdd({ userGroupID: group.userGroupID, userID })
        .catch(() => failed.memberIDs.push(String(userID)))
    }
    if (!memberIDs.length) return { group, failed }

    const groups = await refreshGroupMembers(project)
    return { group: groups.find(g => g.userGroupID === group.userGroupID) || group, failed }
  }

  async function updateUserGroup(project, group, values) {
    const raw = await $SystemAPI.userGroupUpdate(updatedUserGroupPayload(group, values))
    return putUserGroup(project, toUserGroup(raw, group.memberIDs))
  }

  async function deleteUserGroup(project, group) {
    await $SystemAPI.userGroupDelete({ userGroupID: group.userGroupID })
    const root = rootOf(project)
    userGroupsByRoot.value[root] = (userGroupsByRoot.value[root] || []).filter(
      g => g.userGroupID !== group.userGroupID,
    )
    for (const r of endUserRolesFor.value(project)) {
      if (r.groupIDs.includes(group.userGroupID))
        putEndUserRole(project, {
          ...r,
          groupIDs: r.groupIDs.filter(id => id !== group.userGroupID),
        })
    }
  }

  // Puts `userID` in the group (`member`), out of whichever of the project's
  // groups they were in, or takes them out, back to the default group; then
  // reads every group's members back.
  // Every group's members again: joining one group leaves another.
  async function refreshGroupMembers(project) {
    const root = rootOf(project)
    const groups = await Promise.all(
      (userGroupsByRoot.value[root] || []).map(async g => ({
        ...g,
        memberIDs: await groupMemberIDs(g.userGroupID),
      })),
    )
    await ensureUsers(groups.flatMap(g => g.memberIDs))
    userGroupsByRoot.value[root] = groups
    return groups
  }

  async function setUserGroupMember(project, group, userID, member) {
    const call = member ? 'userGroupMemberAdd' : 'userGroupMemberRemove'
    await $SystemAPI[call]({ userGroupID: group.userGroupID, userID })
    const groups = await refreshGroupMembers(project)
    return groups.find(g => g.userGroupID === group.userGroupID)
  }

  // End-users: the people added to the project, holding one of a version's
  // end-user roles, or in one of its user groups. Who they are is shared by
  // every version, as are the privacy notice, its versions and who accepted
  // which.
  const privacyNoticeFor = computed(
    () => project => noticeByRoot.value[rootOf(project)] || EMPTY_NOTICE,
  )

  // Where each person stands with the notice, by user ID (privacyStatus).
  const privacyStatusFor = computed(() => project => {
    const accepted = privacyByRoot.value[rootOf(project)] || {}
    const notice = privacyNoticeFor.value(project)
    return userID => privacyStatus(accepted[String(userID)], notice)
  })

  // The people named on acceptances and versions, so the register can name them.
  const nameNoticePeople = root => {
    const ids = new Set()
    for (const list of Object.values(privacyByRoot.value[root] || {})) {
      for (const a of list) if (a.recordedBy) ids.add(a.recordedBy)
    }
    for (const v of noticeByRoot.value[root]?.versions || []) {
      if (v.publishedBy) ids.add(v.publishedBy)
      if (v.createdBy) ids.add(v.createdBy)
    }
    return ids.size ? ensureUsers([...ids]) : null
  }

  async function loadPrivacyNotices(project) {
    const root = rootOf(project)
    const { set = [] } = await $SystemAPI.projectListPrivacyNotices({ projectID: root })
    privacyByRoot.value[root] = acceptancesByUser(set)
  }

  async function loadPrivacyNotice(project) {
    const root = rootOf(project)
    const raw = await $SystemAPI.projectPrivacyNotice({ projectID: project.projectID })
    noticeByRoot.value[root] = toNotice(raw)
  }

  // IDs of the people added to the project's end-users.
  const endUserIDsFor = computed(() => project => endUserIDsByRoot.value[rootOf(project)] || [])

  // The version's end-users, each with their roles, group and where they
  // stand with the privacy notice (endUsersOf).
  const endUsersFor = computed(
    () => project =>
      endUsersOf(
        endUserRolesFor.value(project),
        id => userById.value(id),
        privacyStatusFor.value(project),
        userGroupsFor.value(project),
        endUserIDsFor.value(project),
      ),
  )

  async function loadEndUserIDs(project) {
    const root = rootOf(project)
    const { set = [] } = await $SystemAPI.projectListEndUsers({ projectID: root })
    const ids = (set || []).map(r => String(r.userID))
    await ensureUsers(ids)
    endUserIDsByRoot.value[root] = ids
  }

  async function loadEndUsers(project) {
    await Promise.all([
      loadEndUserRoles(project),
      // groups the caller may not list leave the people as their roles say
      loadUserGroups(project).catch(() => []),
      loadEndUserIDs(project),
      loadPrivacyNotices(project),
      loadPrivacyNotice(project),
    ])
    await nameNoticePeople(rootOf(project))
  }

  // Writes the title and text of the notice's next version, as its draft;
  // `updatedAt` is the newest version's stamp as the editor opened it.
  async function savePrivacyNoticeDraft(project, { title, body, checklist, updatedAt }) {
    await $SystemAPI.projectSavePrivacyNoticeDraft({
      projectID: project.projectID,
      title,
      body,
      checklist,
      updatedAt: updatedAt || undefined,
    })
    await loadPrivacyNotice(project)
    await nameNoticePeople(rootOf(project))
  }

  // Publishes the draft, which every end-user is then asked to accept.
  async function publishPrivacyNotice(project) {
    await $SystemAPI.projectPublishPrivacyNotice({ projectID: project.projectID })
    await loadPrivacyNotice(project)
    await nameNoticePeople(rootOf(project))
  }

  // Records on the user's behalf that they accepted the current version;
  // `versionID` is the version the recorder was shown, refused once a newer
  // one is published.
  async function recordPrivacyAcceptance(project, userID, note = '', versionID = '') {
    await $SystemAPI.projectSetPrivacyNotice({
      projectID: project.projectID,
      userID,
      accepted: true,
      note: String(note || '').trim(),
      versionID: versionID || undefined,
    })
    await loadPrivacyNotices(project)
    await nameNoticePeople(rootOf(project))
  }

  // Suspends or unsuspends a person's account, everywhere in @Human, and
  // marks them so in the directory.
  async function setSuspended(userID, suspended) {
    const id = String(userID)
    if (suspended) await $SystemAPI.userSuspend({ userID: id })
    else await $SystemAPI.userUnsuspend({ userID: id })
    users.value = users.value.map(u => (u.id === id ? { ...u, suspended } : u))
  }

  const suspendUser = userID => setSuspended(userID, true)
  const unsuspendUser = userID => setSuspended(userID, false)

  // Adds an existing platform user to the project's end-users, with no
  // access.
  async function addEndUser(project, user) {
    rememberUsers([user])
    await $SystemAPI.projectAddEndUser({ projectID: rootOf(project), userID: user.id })
    await loadEndUserIDs(project)
  }

  // Takes the person off the project's end-users, with the version's
  // end-user roles they hold directly and their place in a project group.
  async function removeEndUser(project, userID) {
    await $SystemAPI.projectRemoveEndUser({ projectID: project.projectID, userID })
    await Promise.all([
      loadEndUserRoles(project),
      loadUserGroups(project).catch(() => []),
      loadEndUserIDs(project),
    ])
  }

  // A platform user made for this version, in the default user group, added
  // to the project's end-users with no access and, when accepted, the
  // current privacy notice recorded on their behalf.
  async function createEndUser(project, values) {
    const raw = await $SystemAPI.projectCreateEndUser(newEndUserPayload(project.projectID, values))
    rememberUsers([toUser(raw)])
    await loadEndUsers(project)
    return toUser(raw)
  }

  async function listRevisions(projectId) {
    const { set = [] } = await $SystemAPI.projectListRevisions({ projectID: projectId })
    const chain = set.map(absorb)
    const root = rootOf(chain[0] || byId.value[String(projectId)])
    if (root) revisionsByRoot.value[root] = chain
    return chain
  }

  // The landing: one row per chain, its live version or else its head, with
  // its members and when an action was last logged on it, and the user
  // directory. A chain whose action log the user cannot read goes by its own
  // row.
  async function load() {
    const [{ set = [] }, { set: headSet = [] }] = await Promise.all([
      listAll($SystemAPI, 'projectList', {
        liveOrHead: true,
        incMembers: true,
        incLastAction: true,
        incViewer: true,
        limit: 500,
        sort: 'createdAt DESC',
      }),
      listAll($SystemAPI, 'projectList', { headsOnly: true, limit: 500 }).catch(() => ({
        set: [],
      })),
      loadUsers(),
    ])
    draftsByRoot.value = Object.fromEntries(
      headSet
        .filter(h => h.status === 'draft')
        .map(h => [rootOf(h), { projectID: String(h.projectID), revision: h.revision }]),
    )
    const projects = set.map(absorb)
    const last = {}
    projects.forEach((project, i) => {
      const root = rootOf(project)
      membersByRoot.value[root] = toMembers(set[i].members)
      if (set[i].lastActionAt) last[root] = set[i].lastActionAt
    })
    lastActionByRoot.value = { ...lastActionByRoot.value, ...last }
    heads.value = projects.sort(
      (a, b) => new Date(b.updatedAt || b.createdAt) - new Date(a.updatedAt || a.createdAt),
    )
    loaded.value = true
  }

  const lastActionOf = project => lastActionByRoot.value[rootOf(project)] || ''

  // Each chain's draft in progress, by root, as the landing last listed it.
  const draftsByRoot = ref({})

  // The draft being worked on beside the version shown, if there is one.
  const draftFor = computed(() => project => {
    const draft = draftsByRoot.value[rootOf(project)]
    return draft && draft.projectID !== String(project?.projectID) ? draft : null
  })

  // One project row for the shell, with its chain's revisions and members.
  async function fetchProject(id) {
    const project = absorb(await $SystemAPI.projectRead({ projectID: String(id) }))
    const root = rootOf(project)
    await Promise.all([listRevisions(project.projectID), loadMembers(root), loadUsers()])
    return project
  }

  // Starts the next draft version of a chain from its live version, and loads
  // the draft with the chain it now belongs to.
  async function startVersion(live) {
    const raw = await $SystemAPI.projectCreateRevision({ projectID: String(live.projectID) })
    const draft = await fetchProject(raw.projectID)
    draftsByRoot.value[rootOf(draft)] = {
      projectID: String(draft.projectID),
      revision: draft.revision,
    }
    return draft
  }

  // Deletes a draft version, or the project when the version is its chain's
  // only one. Gives back the version that opens next, or null when the
  // project went.
  async function deleteVersion(project) {
    const id = String(project.projectID)
    const root = rootOf(project)
    const next = await $SystemAPI.projectDeleteVersion({ projectID: id })
    delete byId.value[id]
    delete draftsByRoot.value[root]
    heads.value = heads.value.filter(p => String(p.projectID) !== id)
    if (!next?.projectID) {
      heads.value = heads.value.filter(p => rootOf(p) !== root)
      delete revisionsByRoot.value[root]
      return null
    }
    revisionsByRoot.value[root] = (revisionsByRoot.value[root] || []).filter(
      p => String(p.projectID) !== id,
    )
    return absorb(next)
  }

  // The icon and colour a project is shown with, when they were chosen.
  const look = (icon, color) => ({ ...(icon ? { icon } : {}), ...(color ? { color } : {}) })

  async function create({
    name = '',
    description = '',
    domain = '',
    icon = '',
    color = '',
    labels = {},
  }) {
    const raw = await $SystemAPI.projectCreate({
      status: 'draft',
      meta: {
        short: name.trim(),
        description: description.trim(),
        ...(domain.trim() ? { domain: domain.trim() } : {}),
        ...look(icon, color),
      },
      ...(Object.keys(labels || {}).length ? { labels } : {}),
    })
    const project = absorb(raw)
    heads.value.unshift(project)
    await loadMembers(rootOf(project))
    return project
  }

  // Saves a version's Setup › Project Summary: its meta and labels.
  async function saveSummary(project, { meta, labels }) {
    const raw = await $SystemAPI.projectUpdate({
      projectID: project.projectID,
      handle: project.handle,
      status: project.status,
      config: project.config,
      labels,
      updatedAt: project.updatedAt,
      meta,
    })
    return absorb(raw)
  }

  // The open requests of My work and of each Manage category on the version
  // shown, as the desk lists them; of overlapping loads, the last one asked
  // for stands.
  const manageCountsAsked = {}
  async function loadManageCounts(project) {
    const id = String(project?.projectID || '')
    const asked = (manageCountsAsked[id] = (manageCountsAsked[id] || 0) + 1)
    const base = deskQuery({ projectID: id })
    const views = [
      ['my', personQuery('my', currentUserID.value)],
      ['watching', personQuery('watching', currentUserID.value)],
      ['triage', viewQuery('triage')],
      ['major', deskQuery({ projectID: id, ...sectionFilter('major') })],
      ...Object.entries(SECTION_TYPES).map(([key, type]) => [key, { type }]),
      ...queueCounts(),
    ]
    const entries = await Promise.all(
      views.map(([key, params]) =>
        Promise.resolve()
          .then(() =>
            $SystemAPI.projectRequestDeskList({
              ...base,
              ...params,
              status: OPEN_STATUSES,
              limit: 1,
              incTotal: true,
            }),
          )
          .then(({ filter = {} } = {}) => [key, Number(filter.total) || 0])
          .catch(() => [key, null]),
      ),
    )
    if (asked !== manageCountsAsked[id]) return
    manageCountsByVersion.value[id] = Object.fromEntries(entries.filter(([, n]) => n != null))
  }

  const manageCounts = computed(
    () => project => manageCountsByVersion.value[String(project?.projectID || '')] || {},
  )

  const setScope = value => {
    scope.value = value
  }

  return {
    heads,
    lastActionOf,
    users,
    scope,
    loaded,
    currentUserID,
    projectById,
    userById,
    membersFor,
    rolesFor,
    gatesFor,
    approvalsFor,
    deskApprovals,
    deskQueues,
    endUserRolesFor,
    ownerRolesFor,
    ownerRoleOf,
    scopedProjects,
    scopeCounts,
    orgMembers,
    versionsFor,
    deleteVersion,
    draftFor,
    hasVersions,
    manageCounts,
    rootOf,
    load,
    fetchProject,
    listRevisions,
    create,
    startVersion,
    saveSummary,
    loadManageCounts,
    loadRoles,
    ensureUsers,
    rememberUsers,
    suspendUser,
    unsuspendUser,
    addMember,
    removeMember,
    updateRole,
    resetRole,
    loadGates,
    loadApprovals,
    loadDeskApprovals,
    loadDeskSettings,
    saveDeskSettings,
    deskSla,
    deskAdvisor,
    deskIntake,
    deskApprovalTargets,
    deskProviders,
    deskSettingsLoaded,
    deskChangeLog,
    deskWarn,
    loadPlan,
    loadChangelog,
    loadEventLog,
    loadEventChain,
    loadMcpSessions,
    loadMcpSessionFacets,
    loadOrgMcpSessions,
    loadOrgMcpSessionFacets,
    loadOrgMcpSession,
    loadMcpSession,
    loadEventLogCounts,
    publish,
    updateGates,
    raiseGate,
    signGate,
    sendBackGate,
    loadEndUserRoles,
    createEndUserRole,
    updateEndUserRole,
    deleteEndUserRole,
    setEndUserGroupHolder,
    userGroupsFor,
    loadUserGroups,
    createUserGroup,
    updateUserGroup,
    deleteUserGroup,
    setUserGroupMember,
    privacyNoticeFor,
    privacyStatusFor,
    loadEndUsers,
    endUserIDsFor,
    endUsersFor,
    loadEndUserIDs,
    loadPrivacyNotice,
    savePrivacyNoticeDraft,
    publishPrivacyNotice,
    recordPrivacyAcceptance,
    addEndUser,
    removeEndUser,
    createEndUser,
    setScope,
  }
})
