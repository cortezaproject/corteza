import { createMockSystemAPI, createTestPinia } from '@planetcrust/human-test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ownerRoleExpr } from '../config/permissions'
import {
  draftSource,
  landingFor,
  liveVersion,
  toVersion,
  useConsoleStore,
  versionLabel,
  versionState,
  workingVersion,
} from './console'

const row = (id, extra = {}) => ({
  projectID: id,
  status: 'draft',
  meta: { short: `Project ${id}` },
  updatedAt: '2026-09-01T10:00:00Z',
  ...extra,
})

describe('version mapping', () => {
  it('reads a revision status as current, draft or archive', () => {
    expect(versionState('active')).toBe('active')
    expect(versionState('draft')).toBe('draft')
    expect(versionState('deprecated')).toBe('archive')
    expect(versionState('archived')).toBe('archive')
  })

  // The original row is revision 0; people count versions from v1.
  it('labels revisions from v1', () => {
    expect(versionLabel({})).toBe('v1')
    expect(versionLabel({ revision: 2 })).toBe('v3')
    expect(toVersion(row('7', { revision: 1, status: 'active' }))).toEqual({
      id: '7',
      label: 'v2',
      state: 'active',
      revision: 1,
      status: 'active',
    })
  })
})

// Versions come newest first, as versionsFor returns them.
const v = (id, state) => ({ id, label: `v${id}`, state })

describe('draftSource', () => {
  const live = { id: '11', state: 'active', revision: 1 }
  const old = { id: '10', state: 'archive', revision: 0 }
  const may = { projectID: '11', canReviseProject: true }
  const projectOf = p => id => (id === '11' ? p : null)

  it('is the live project of a chain with no draft', () => {
    expect(draftSource([live, old], projectOf(may))).toBe(may)
  })

  it('is nothing while a draft is open', () => {
    const draft = { id: '12', state: 'draft', revision: 2 }
    expect(draftSource([draft, live, old], projectOf(may))).toBeNull()
  })

  it('is nothing without the right to revise the live version', () => {
    const mayNot = { projectID: '11', canReviseProject: false }
    expect(draftSource([live, old], projectOf(mayNot))).toBeNull()
  })

  it('is nothing for a chain that was never published', () => {
    expect(draftSource([old], projectOf(may))).toBeNull()
  })
})

describe('landing', () => {
  it('opens Setup on the draft of a live project', () => {
    expect(landingFor([v('3', 'draft'), v('2', 'active'), v('1', 'archive')])).toEqual({
      id: '3',
      stage: 'setup',
    })
    expect(landingFor([v('1', 'active')])).toEqual({ id: '1', stage: 'setup' })
  })

  it('opens Setup on the draft when nothing is live', () => {
    expect(landingFor([v('1', 'draft')])).toEqual({ id: '1', stage: 'setup' })
    expect(landingFor([v('2', 'archive'), v('1', 'draft')])).toEqual({ id: '1', stage: 'setup' })
  })

  it('falls back to the newest version, and to nothing without versions', () => {
    expect(landingFor([v('2', 'archive'), v('1', 'archive')])).toEqual({ id: '2', stage: 'setup' })
    expect(landingFor([])).toBeNull()
  })

  it('picks the live and the working version', () => {
    const chain = [v('3', 'draft'), v('2', 'active')]
    expect(liveVersion(chain).id).toBe('2')
    expect(workingVersion(chain).id).toBe('3')
    expect(liveVersion([v('1', 'draft')])).toBeNull()
    expect(workingVersion([v('2', 'active'), v('1', 'archive')]).id).toBe('2')
  })
})

describe('useConsoleStore', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: { user: { userID: 'U1' } } })
  })

  it('passes the search to the event log and hands back where the server stopped', async () => {
    api.projectEventLog = vi
      .fn()
      .mockResolvedValue({ set: [{ actionID: '9', actorID: '0' }], next: '7' })
    const store = useConsoleStore()
    const page = await store.loadEventLog({ projectID: '3' }, { query: 'policy' }, '12', 50)

    expect(api.projectEventLog).toHaveBeenCalledWith({
      projectID: '3',
      query: 'policy',
      beforeActionID: '12',
      limit: 50,
    })
    expect(page).toEqual({ set: [{ actionID: '9', actorID: '0' }], next: '7' })
  })

  it('passes the search to the MCP sessions and hands back their total', async () => {
    api.projectMcpSessions = vi.fn().mockResolvedValue({ set: [], total: 21 })
    const store = useConsoleStore()
    const page = await store.loadMcpSessions({ projectID: '3' }, '', { query: 'policy' }, 20)

    expect(api.projectMcpSessions).toHaveBeenCalledWith({
      projectID: '3',
      query: 'policy',
      limit: 20,
    })
    expect(page).toEqual({ set: [], total: 21 })
  })

  // Mine is every chain the user is a member of; membership lives on the
  // chain's root, so a revision head is matched through its root.
  it('scopes the landing to chains the user is a member of', async () => {
    const owner = [{ userID: 'U1', role: 'project-owner' }]
    api.projectList = vi.fn().mockResolvedValue({
      set: [
        row('1', { members: owner }),
        row('2', { members: [{ userID: 'U2', role: 'builder' }] }),
        row('12', { rootProjectID: '10', revision: 1, members: owner }),
      ],
    })
    api.projectListMembers = vi.fn()
    api.actionlogList = vi.fn()
    const store = useConsoleStore()
    await store.load()

    expect(api.projectList).toHaveBeenCalledTimes(2)
    expect(api.projectList).toHaveBeenCalledWith(
      expect.objectContaining({ liveOrHead: true, incMembers: true, incLastAction: true }),
    )
    expect(api.projectListMembers).not.toHaveBeenCalled()
    expect(api.actionlogList).not.toHaveBeenCalled()
    expect(store.scopedProjects).toHaveLength(3)
    store.setScope('mine')
    expect(store.scopedProjects.map(p => p.projectID)).toEqual(['1', '12'])
    expect(store.scopeCounts).toEqual({ mine: 2, all: 3 })
  })

  it('opens a revision with its chain as versions, newest first', async () => {
    api.projectRead = vi.fn().mockResolvedValue(row('11', { rootProjectID: '10', revision: 1 }))
    api.projectListRevisions = vi.fn().mockResolvedValue({
      set: [
        row('10', { status: 'deprecated' }),
        row('11', { rootProjectID: '10', revision: 1, status: 'active' }),
        row('12', { rootProjectID: '10', revision: 2, status: 'draft' }),
      ],
    })
    const store = useConsoleStore()
    const project = await store.fetchProject('11')

    expect(api.projectListMembers).toHaveBeenCalledWith({ projectID: '10' })
    expect(store.versionsFor(project).map(v => [v.id, v.label, v.state])).toEqual([
      ['12', 'v3', 'draft'],
      ['11', 'v2', 'active'],
      ['10', 'v1', 'archive'],
    ])
  })

  it('starts the next draft from the live version and loads its chain', async () => {
    const draft = row('12', { rootProjectID: '10', revision: 2 })
    api.projectCreateRevision = vi.fn().mockResolvedValue(draft)
    api.projectRead = vi.fn().mockResolvedValue(draft)
    api.projectListRevisions = vi.fn().mockResolvedValue({
      set: [row('11', { rootProjectID: '10', revision: 1, status: 'active' }), draft],
    })
    const store = useConsoleStore()
    const started = await store.startVersion({ projectID: '11' })

    expect(api.projectCreateRevision).toHaveBeenCalledWith({ projectID: '11' })
    expect(started.projectID).toBe('12')
    expect(store.versionsFor(started).map(v => [v.label, v.state])).toEqual([
      ['v3', 'draft'],
      ['v2', 'active'],
    ])
    expect(store.draftFor({ projectID: '11', rootProjectID: '10' })).toMatchObject({
      projectID: '12',
    })
  })

  it('creates a draft from a name and description and lists it first', async () => {
    api.projectCreate = vi.fn().mockResolvedValue(row('5', { meta: { short: 'Fleet' } }))
    const store = useConsoleStore()
    const project = await store.create({ name: ' Fleet ', description: ' Routes ' })

    expect(api.projectCreate).toHaveBeenCalledWith({
      status: 'draft',
      meta: { short: 'Fleet', description: 'Routes' },
    })
    expect(project.name).toBe('Fleet')
    expect(store.heads[0].projectID).toBe('5')

    await store.create({ name: 'Depot', icon: 'pi pi-truck', color: 'orange' })
    expect(api.projectCreate).toHaveBeenLastCalledWith({
      status: 'draft',
      meta: { short: 'Depot', description: '', icon: 'pi pi-truck', color: 'orange' },
    })

    await store.create({ name: 'Yard', domain: ' Logistics ' })
    expect(api.projectCreate).toHaveBeenLastCalledWith({
      status: 'draft',
      meta: { short: 'Yard', description: '', domain: 'Logistics' },
    })
  })

  // The landing lists a chain's live row; its draft in progress comes from
  // the chain's head, listed beside it.
  it('knows the draft being worked on beside a live version', async () => {
    api.projectList = vi.fn(({ headsOnly }) =>
      Promise.resolve({
        set: headsOnly
          ? [
              row('11', { rootProjectID: '10', revision: 1 }),
              row('20', { status: 'active' }),
              row('30'),
            ]
          : [row('10', { status: 'active' }), row('20', { status: 'active' }), row('30')],
      }),
    )
    const store = useConsoleStore()
    await store.load()

    expect(store.draftFor(store.projectById('10'))).toEqual({ projectID: '11', revision: 1 })
    expect(store.draftFor(store.projectById('20'))).toBeNull()
    expect(store.draftFor(store.projectById('30')), 'a draft is not its own draft').toBeNull()
  })

  // A Summary save writes the version it is on, with its meta and labels.
  it('saves a summary onto the version shown', async () => {
    api.projectRead = vi.fn().mockResolvedValue(row('5', { meta: { short: 'A' } }))
    api.projectUpdate = vi.fn().mockResolvedValue(row('5', { meta: { short: 'B', domain: 'ERP' } }))
    const store = useConsoleStore()
    const project = await store.fetchProject('5')
    await store.saveSummary(project, {
      meta: { short: 'B', domain: 'ERP' },
      labels: { team: 'ops' },
    })

    expect(api.projectUpdate).toHaveBeenCalledWith(
      expect.objectContaining({
        projectID: '5',
        labels: { team: 'ops' },
        meta: { short: 'B', domain: 'ERP' },
      }),
    )
    expect(store.projectById('5').meta.domain).toBe('ERP')
  })

  // Members come as one row per user and role; the console shows one person
  // with every role they hold.
  it('groups member rows per user, on the project and across the landing', async () => {
    api.projectList = vi.fn().mockResolvedValue({
      set: [
        row('1', {
          members: [
            { userID: 'U1', role: 'builder' },
            { userID: 'U1', role: 'project-owner' },
            { userID: 'U2', role: 'builder' },
          ],
        }),
        row('2', { members: [{ userID: 'U1', role: 'governance-owner' }] }),
      ],
    })
    api.userList = vi.fn().mockResolvedValue({
      set: [
        { userID: 'U1', name: 'Ana' },
        { userID: 'U2', name: 'Bo' },
      ],
    })
    const store = useConsoleStore()
    await store.load()

    expect(store.membersFor(store.projectById('1'))).toEqual([
      expect.objectContaining({ id: 'U1', name: 'Ana', roles: ['project-owner', 'builder'] }),
      expect.objectContaining({ id: 'U2', name: 'Bo', roles: ['builder'] }),
    ])
    const ana = store.orgMembers.find(m => m.id === 'U1')
    expect(ana.roles).toEqual(['project-owner', 'builder', 'governance-owner'])
    expect(ana.projects).toBe(2)
  })

  // When an action was last logged comes on the chain's rows; a chain without
  // one, or a user who cannot read the action log, has none.
  it('reads when each chain last changed from the landing rows', async () => {
    api.projectList = vi.fn().mockResolvedValue({
      set: [
        row('1', { lastActionAt: '2026-10-27T10:00:00Z' }),
        row('12', { rootProjectID: '10', revision: 1, lastActionAt: '2026-10-28T09:00:00Z' }),
        row('2'),
      ],
    })
    const store = useConsoleStore()
    await store.load()

    expect(store.lastActionOf(store.projectById('1'))).toBe('2026-10-27T10:00:00Z')
    expect(store.lastActionOf({ projectID: '11', rootProjectID: '10' })).toBe(
      '2026-10-28T09:00:00Z',
    )
    expect(store.lastActionOf(store.projectById('2'))).toBe('')
  })

  it("loads a version's roles in the fixed order and names their holders", async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({
      set: [
        { role: 'builder', capabilities: { setup: ['read'] }, userIDs: [7] },
        { role: 'organisation-owner', implicit: true, userIDs: ['9'] },
      ],
    })
    api.userList = vi.fn().mockResolvedValue({ set: [{ userID: '7', name: 'Kai' }] })
    const store = useConsoleStore()
    const project = { projectID: '11', rootProjectID: '10' }
    const roles = await store.loadRoles(project)

    expect(api.projectListRoles).toHaveBeenCalledWith({ projectID: '11' })
    expect(roles.map(r => r.role)).toEqual(['organisation-owner', 'builder'])
    expect(roles[1].userIDs).toEqual(['7'])
    expect(api.userList).toHaveBeenCalledWith(
      expect.objectContaining({ userID: ['9', '7'], incSuspended: true }),
    )
    expect(store.userById('7').name).toBe('Kai')
    expect(store.rolesFor(project)).toEqual(roles)
  })

  it('adds and removes a holder on the root, changes a role on the version', async () => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: [] })
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
    for (const m of [
      'projectAddMember',
      'projectRemoveMember',
      'projectUpdateRole',
      'projectResetRole',
    ]) {
      api[m] = vi.fn().mockResolvedValue({})
    }
    const store = useConsoleStore()
    const project = { projectID: '11', rootProjectID: '10' }
    await store.addMember(project, 'U2', 'builder')
    expect(api.projectAddMember).toHaveBeenCalledWith({
      projectID: '10',
      userID: 'U2',
      role: 'builder',
    })
    await store.removeMember(project, 'U2', 'builder')
    expect(api.projectRemoveMember).toHaveBeenCalledWith({
      projectID: '10',
      userID: 'U2',
      role: 'builder',
    })
    expect(api.projectListRoles).toHaveBeenCalledTimes(2)
    expect(api.projectListMembers).toHaveBeenCalledTimes(2)

    await store.updateRole(project, 'builder', { setup: ['read'] })
    expect(api.projectUpdateRole).toHaveBeenCalledWith({
      projectID: '11',
      role: 'builder',
      capabilities: { setup: ['read'] },
    })
    await store.resetRole(project, 'builder')
    expect(api.projectResetRole).toHaveBeenCalledWith({ projectID: '11', role: 'builder' })
  })

  it("counts My work, Watching, Triage, Major incidents, each Manage category's and each queue's open requests on the version shown", async () => {
    const total = ({ type, priority, queue, workerID, watcherID, untriaged }) =>
      workerID
        ? 1
        : untriaged
          ? 6
          : watcherID
            ? 4
            : priority
              ? 3
              : queue
                ? queue === 'first_line'
                  ? 5
                  : 0
                : type === 'incident'
                  ? 2
                  : 0
    api.projectRequestDeskList = vi.fn(params =>
      params.type === 'task'
        ? Promise.reject(new Error('nope'))
        : Promise.resolve({ filter: { total: total(params) }, set: [{}] }),
    )
    const store = useConsoleStore()
    const project = { projectID: '11', rootProjectID: '10' }
    await store.loadManageCounts(project)

    const open = ['new', 'assigned', 'in_progress', 'waiting_customer', 'waiting_third_party']
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      type: 'incident',
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      workerID: 'U1',
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      watcherID: 'U1',
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      type: 'incident',
      priority: ['critical'],
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      type: 'incident',
      queue: 'first_line',
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(api.projectRequestDeskList).toHaveBeenCalledWith({
      projectID: '11',
      versionID: '11',
      untriaged: true,
      status: open,
      limit: 1,
      incTotal: true,
    })
    expect(store.manageCounts(project)).toEqual({
      my: 1,
      watching: 4,
      triage: 6,
      major: 3,
      incidents: 2,
      features: 0,
      privacy: 0,
      reviews: 0,
      backlog: 0,
      'incidents.firstLine': 5,
      'incidents.aiBehaviour': 0,
      'incidents.problems': 0,
      'privacy.subjectAccess': 0,
      'privacy.erasure': 0,
      'privacy.breach': 0,
      'privacy.complaints': 0,
      'reviews.oversightReviews': 0,
      'reviews.postIncidentReviews': 0,
      'backlog.correctiveActions': 0,
      'backlog.fixes': 0,
      'backlog.workItems': 0,
    })
    expect(store.manageCounts({ projectID: '10' }), 'another version counts its own').toEqual({})
  })

  it('keeps the counts of the last load asked for when loads overlap', async () => {
    const replies = []
    api.projectRequestDeskList = vi.fn(
      () => new Promise(resolve => replies.push(n => resolve({ filter: { total: n } }))),
    )
    const store = useConsoleStore()
    const project = { projectID: '11' }
    const first = store.loadManageCounts(project)
    const second = store.loadManageCounts(project)
    await new Promise(r => setTimeout(r))
    replies.slice(7).forEach(r => r(0))
    await second
    replies.slice(0, 7).forEach(r => r(1))
    await first

    expect(store.manageCounts(project).incidents).toBe(0)
  })

  describe('end-users', () => {
    const project = { projectID: '11', rootProjectID: '10' }
    const role = (id, memberIDs) => ({
      roleID: id,
      name: `Role ${id}`,
      canManageMembersOnRole: true,
      memberIDs,
    })

    beforeEach(() => {
      const members = { 1: ['7'], 2: [] }
      api.roleList = vi.fn().mockResolvedValue({ set: [role('1', ['7']), role('2')] })
      api.roleMemberList = vi.fn(({ roleID }) => Promise.resolve([...members[roleID]]))
      api.roleMemberAdd = vi.fn(({ roleID, userID }) => {
        members[roleID].push(userID)
        return Promise.resolve()
      })
      api.roleMemberRemove = vi.fn(({ roleID, userID }) => {
        members[roleID] = members[roleID].filter(id => id !== userID)
        return Promise.resolve()
      })
      api.projectListPrivacyNotices = vi.fn().mockResolvedValue({
        set: [{ userID: '7', versionID: '91', acceptedAt: '2026-10-01T10:00:00Z', method: 'self' }],
      })
      api.projectPrivacyNotice = vi.fn().mockResolvedValue({
        current: { projectPrivacyNoticeVersionID: '91', number: 1, title: 'N', body: 'b' },
        draft: null,
        versions: [{ projectPrivacyNoticeVersionID: '91', number: 1, publishedBy: '3' }],
      })
      api.projectSetPrivacyNotice = vi.fn().mockResolvedValue({})
      api.projectSavePrivacyNoticeDraft = vi.fn().mockResolvedValue({})
      api.projectPublishPrivacyNotice = vi.fn().mockResolvedValue({})
      api.userList = vi.fn().mockResolvedValue({ set: [] })
      api.userRead = vi.fn().mockResolvedValue(null)
      api.projectListEndUsers = vi.fn().mockResolvedValue({ set: [{ userID: '8' }] })
      api.projectAddEndUser = vi.fn().mockResolvedValue({})
      api.projectRemoveEndUser = vi.fn().mockResolvedValue({})
    })

    it("keeps owner roles out of the end-user roles and finds or makes a role's one", async () => {
      const owner = {
        roleID: '9',
        name: 'Role 1 (own records)',
        meta: { context: { expr: ownerRoleExpr('1') } },
      }
      api.roleList = vi.fn().mockResolvedValue({ set: [role('1'), owner, role('2')] })
      api.roleMemberList = vi.fn().mockResolvedValue([])
      api.roleCreate = vi.fn().mockResolvedValue({ roleID: '12' })
      const store = useConsoleStore()
      await store.loadEndUserRoles(project)

      expect(store.endUserRolesFor(project).map(r => r.roleID)).toEqual(['1', '2'])
      expect(store.ownerRolesFor(project)).toEqual({ 1: '9' })
      expect(await store.ownerRoleOf(project, { roleID: '1' }, true)).toBe('9')

      const two = store.endUserRolesFor(project)[1]
      expect(await store.ownerRoleOf(project, two)).toBe('')
      expect(api.roleCreate).not.toHaveBeenCalled()
      expect(await store.ownerRoleOf(project, two, true)).toBe('12')
      expect(api.roleCreate).toHaveBeenCalledWith(
        expect.objectContaining({
          projectID: '11',
          meta: { context: expect.objectContaining({ expr: ownerRoleExpr('2') }) },
        }),
      )
    })

    it('reads the notice and its acceptances, shared by the chain', async () => {
      const store = useConsoleStore()
      await store.loadEndUsers(project)
      expect(api.projectListPrivacyNotices).toHaveBeenCalledWith({ projectID: '10' })
      expect(api.projectPrivacyNotice).toHaveBeenCalledWith({ projectID: '11' })
      expect(store.privacyNoticeFor(project).current).toMatchObject({ id: '91', number: 1 })
      expect(store.privacyNoticeFor({ projectID: '12', rootProjectID: '10' }).current?.id).toBe(
        '91',
      )
      expect(store.privacyStatusFor(project)('7')).toMatchObject({ state: 'accepted' })
      expect(store.privacyStatusFor(project)('8')).toMatchObject({ state: 'pending' })
    })

    it('saves the draft and publishes it on the shown version, then rereads the notice', async () => {
      const store = useConsoleStore()
      await store.savePrivacyNoticeDraft(project, { title: 'N', body: 'b2' })
      expect(api.projectSavePrivacyNoticeDraft).toHaveBeenCalledWith({
        projectID: '11',
        title: 'N',
        body: 'b2',
      })
      await store.publishPrivacyNotice(project)
      expect(api.projectPublishPrivacyNotice).toHaveBeenCalledWith({ projectID: '11' })
      expect(api.projectPrivacyNotice).toHaveBeenCalledTimes(2)
    })

    it("reads every role's holders off the role list", async () => {
      const store = useConsoleStore()
      await store.loadEndUserRoles(project)
      expect(api.roleList).toHaveBeenCalledWith(
        expect.objectContaining({ projectID: '11', incMembers: true }),
      )
      expect(api.roleMemberList).not.toHaveBeenCalled()
      expect(store.endUserRolesFor(project).map(r => [r.roleID, r.userIDs])).toEqual([
        ['1', ['7']],
        ['2', []],
      ])
    })

    it('lists the people added with no access beside the role holders, by the chain', async () => {
      const store = useConsoleStore()
      await store.loadEndUsers(project)
      expect(api.projectListEndUsers).toHaveBeenCalledWith({ projectID: '10' })
      expect(store.endUserIDsFor(project)).toEqual(['8'])
      const people = store.endUsersFor(project)
      expect(people.map(u => u.id).sort()).toEqual(['7', '8'])
      expect(people.find(u => u.id === '8')).toMatchObject({ roles: [], groupRoles: [] })
      expect(people.find(u => u.id === '7').roles.map(r => r.roleID)).toEqual(['1'])
    })

    it('adds a person on the chain and removes one on the shown version, giving no roles', async () => {
      const store = useConsoleStore()
      api.projectListEndUsers = vi
        .fn()
        .mockResolvedValue({ set: [{ userID: '8' }, { userID: '5' }] })
      await store.addEndUser(project, { id: '5', name: 'Bo' })
      expect(api.projectAddEndUser).toHaveBeenCalledWith({ projectID: '10', userID: '5' })
      expect(store.endUserIDsFor(project)).toEqual(['8', '5'])
      expect(store.userById('5')?.name).toBe('Bo')

      api.projectListEndUsers = vi.fn().mockResolvedValue({ set: [{ userID: '8' }] })
      await store.removeEndUser(project, '5')
      expect(api.projectRemoveEndUser).toHaveBeenCalledWith({ projectID: '11', userID: '5' })
      expect(store.endUserIDsFor(project)).toEqual(['8'])
      expect(api.roleMemberAdd).not.toHaveBeenCalled()
    })

    it('records an acceptance on their behalf with a trimmed note', async () => {
      const store = useConsoleStore()
      await store.recordPrivacyAcceptance(project, '8', ' signed paper copy ')
      expect(api.projectSetPrivacyNotice).toHaveBeenCalledWith({
        projectID: '11',
        userID: '8',
        accepted: true,
        note: 'signed paper copy',
      })
      expect(api.projectListPrivacyNotices).toHaveBeenCalledWith({ projectID: '10' })
    })

    it('creates a new user on the shown version and names them', async () => {
      api.projectCreateEndUser = vi
        .fn()
        .mockResolvedValue({ userID: '9', name: 'Ada', email: 'a@b.co' })
      const store = useConsoleStore()
      const u = await store.createEndUser(project, {
        name: 'Ada',
        email: 'a@b.co',
        privacyAccepted: true,
      })
      expect(api.projectCreateEndUser).toHaveBeenCalledWith({
        projectID: '11',
        name: 'Ada',
        email: 'a@b.co',
        privacyNoticeAccepted: true,
      })
      expect(u).toMatchObject({ id: '9', name: 'Ada' })
      expect(store.userById('9')?.name).toBe('Ada')
    })
  })
})

describe('desk settings', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    api.llmProviderList = vi.fn().mockResolvedValue({ set: [] })
    createTestPinia({ $SystemAPI: api, $Auth: { user: { userID: 'U1' } } })
  })

  it('sends one request for loads that overlap, and fails them together', async () => {
    let fail
    api.settingsCurrent = vi.fn(() => new Promise((_, reject) => (fail = reject)))
    const store = useConsoleStore()

    const first = store.loadDeskSettings()
    const second = store.loadDeskSettings()
    expect(api.settingsCurrent).toHaveBeenCalledTimes(1)

    const refused = new Error('refused')
    fail(refused)
    const errors = await Promise.all([first.catch(e => e), second.catch(e => e)])
    expect(errors).toEqual([refused, refused])
    expect(errors[0]).toBe(errors[1])
    expect(store.deskSettingsLoaded).toBe(false)
  })

  it('reads the settings again after a save, not a load already under way', async () => {
    api.settingsCurrent = vi
      .fn()
      .mockResolvedValueOnce({ desk: { sla: { high: 'old' } } })
      .mockResolvedValue({ desk: { sla: { high: 'new' } } })
    api.projectRequestDeskSettings = vi.fn().mockResolvedValue({})
    const store = useConsoleStore()

    const before = store.loadDeskSettings()
    await store.saveDeskSettings({ sla: {}, queues: {}, advisor: {}, approvals: {}, reason: 'r' })
    await before
    expect(api.settingsCurrent).toHaveBeenCalledTimes(2)
    expect(store.deskSla).toEqual({ high: 'new' })
  })
})
