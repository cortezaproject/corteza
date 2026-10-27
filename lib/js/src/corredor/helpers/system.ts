import {
  extractID,
  genericPermissionUpdater,
  isFresh,
  kv,
  ListResponse,
  PermissionRole,
  PermissionResource,
} from './shared'
import { System as SystemAPI } from '../../api-clients'
import GeneratedSystemHelper from './system.gen'
import { User, Role, Application, Notification, Reminder } from '../../system/'
import { IsHumanID } from '../../cast'

interface SystemContext {
  SystemAPI: SystemAPI
  $user?: User
  $role?: Role
  $application?: Application
}

interface UserListFilter {
  [key: string]: string | boolean | number | { [key: string]: string } | undefined
  userID?: string
  roleID?: string
  query?: string
  username?: string
  email?: string
  handle?: string
  kind?: string
  incDeleted?: boolean
  incSuspended?: boolean
  deleted?: boolean
  suspended?: boolean
  labels?: { [key: string]: string }
  limit?: number
  pageCursor?: string
  sort?: string
}

interface RoleListFilter {
  [key: string]: string | boolean | number | { [key: string]: string } | undefined
  query?: string
  deleted?: boolean
  archived?: boolean
  labels?: { [key: string]: string }
  limit?: number
  pageCursor?: string
  sort?: string
}

/**
 * A compose record as a script holds it: a Record instance, or the raw shape
 * the API returns, whose values are a list of { name, value }.
 */
interface RecordLike {
  recordID: string
  moduleID?: string
  namespaceID?: string
  values?: { [name: string]: unknown } | { name: string; value: unknown }[]
  module?: { name?: string }
}

interface AskAgentOptions {
  record?: RecordLike
  conversation?: string
}

interface NotifyContent {
  title: string
  description?: string
  link?: string
  record?: RecordLike
  pageID?: string
}

interface ReminderPayload {
  [key: string]: unknown
  title?: string
  notes?: string
}

interface RemindOptions {
  resource?: string
  record?: RecordLike
}

/**
 * Helpers to determine if specific object looks like the type we are interested in.
 * It does not rely on instanceof, because of bundling issues.
 */
function isUser(o: any) {
  return o && !!o.userID
}
function isRole(o: any) {
  return o && !!o.roleID
}
function isRecord(o: any): o is RecordLike {
  return !!o && typeof o === 'object' && !!o.recordID
}

/**
 * A record's values as one { name: value } object, whichever shape it holds them in.
 */
function recordValues(record: RecordLike): { [name: string]: unknown } {
  const { values } = record
  if (Array.isArray(values)) {
    return values.reduce((acc: { [name: string]: unknown }, v) => {
      if (v && v.name) {
        acc[v.name] = v.value
      }
      return acc
    }, {})
  }

  return values && typeof values === 'object' ? { ...values } : {}
}

/**
 * What a record page's agent chat block tells an agent about its record.
 */
function recordContext(record: RecordLike): { [key: string]: unknown } {
  const ctx: { [key: string]: unknown } = {}
  if (record.namespaceID) ctx.namespaceID = String(record.namespaceID)
  if (record.moduleID) ctx.moduleID = String(record.moduleID)
  if (record.recordID) ctx.recordID = String(record.recordID)
  ctx.recordValues = recordValues(record)
  return ctx
}

/**
 * The name a record goes by in a notification that carries no title of its own.
 */
function recordTitle(record: RecordLike): string {
  let name: string | undefined
  try {
    // Record's module getter throws when the record was built without one
    name = record.module?.name
  } catch {
    name = undefined
  }

  return `${name || 'Record'} ${record.recordID}`
}

/**
 * The record half of a notification's config.
 */
function recordNotification(
  record: RecordLike,
  title: string,
  description = '',
  pageID?: string,
): { [key: string]: unknown } {
  return {
    title,
    description,
    recordID: String(record.recordID),
    moduleID: record.moduleID ? String(record.moduleID) : undefined,
    namespaceID: record.namespaceID ? String(record.namespaceID) : undefined,
    pageID,
  }
}

/**
 * An instant as the ISO 8601 string the API takes.
 */
function isoTime(at: Date | string | number): string {
  const d = at instanceof Date ? at : new Date(at)
  if (isNaN(d.getTime())) {
    throw new Error(`invalid time: ${String(at)}`)
  }

  return d.toISOString()
}

/**
 * SystemHelper provides layer over System API and utilities that simplify automation script writing
 */
export default class SystemHelper extends GeneratedSystemHelper {
  readonly $user?: User
  readonly $role?: Role
  readonly $application?: Application

  constructor(ctx: SystemContext) {
    super(ctx)

    this.$user = ctx.$user
    this.$role = ctx.$role
    this.$application = ctx.$application
  }

  /**
   * Searches for users
   *
   * @example
   * System.findUsers('some-joe').then(({ set }) => {
   *   // do something with users (User[]) in set
   * })
   *
   * @param filter - filter object (or filtering conditions when string)
   * @property filter.query - Find %query% in email, handle, username, name...
   * @property filter.username - Filter by username
   * @property filter.handle - Filter by handle
   * @property filter.email - Filter by email
   * @property filter.kind - Filter by kind ('normal' - default, 'bot')
   * @property filter.incDeleted - Include deleted users
   * @property filter.incSuspended - Include suspended users
   * @property filter.sort - Sort results
   * @property filter.perPage - max returned records per page
   * @property filter.page - page to return (1-based)
   */
  async findUsers(filter?: string | UserListFilter): Promise<ListResponse<User[], UserListFilter>> {
    if (typeof filter === 'string') {
      filter = { query: filter }
    }

    return this.SystemAPI.userList(filter || {}).then(res => {
      res.set = (res.set as any[]).map(u => new User(u))
      return res as unknown as ListResponse<User[], UserListFilter>
    })
  }

  /**
   * Finds user by ID
   *
   * @example
   * System.findUserByID()
   *
   * @param user
   */
  async findUserByID(user: string | User): Promise<User> {
    const userID = extractID(user, 'userID')
    return this.SystemAPI.userRead({ userID }).then(u => new User(u))
  }

  /**
   * Finds user by email
   *
   * @example
   * System.findUserByEmail('name@example.tld').then(user => {
   *   // do something with user
   * })
   *
   * @param email
   */
  async findUserByEmail(email: string): Promise<User> {
    return this.findUsers({ email }).then(res => {
      if (!Array.isArray(res.set) || res.set.length === 0) {
        throw new Error('user not found')
      }

      return new User(res.set[0])
    })
  }

  /**
   * Finds user by handle
   *
   * @example
   * System.findUserByHandle('some-handle').then(user => {
   *   // do something with user
   * })
   *
   * @param handle
   */
  async findUserByHandle(handle: string): Promise<User> {
    return this.findUsers({ handle }).then(res => {
      if (!Array.isArray(res.set) || res.set.length === 0 || !res.set) {
        throw new Error('user not found')
      }

      return new User(res.set[0])
    })
  }

  /**
   * Updates or creates user
   *
   * @example
   * System.findUserByHandle('some-handle').then(user => {
   *   user.handle = 'better-handle'
   *   return System.saveUser(user)
   * })
   *
   * @param user
   */
  async saveUser(user: User): Promise<User> {
    return Promise.resolve(user).then(user => {
      if (isFresh(user.userID)) {
        return this.SystemAPI.userCreate(kv(user)).then(user => new User(user))
      } else {
        return this.SystemAPI.userUpdate(kv(user)).then(user => new User(user))
      }
    })
  }

  /**
   * Sets/updates password for the user
   *
   * @example
   * System.findUserByHandle('some-handle').then(user => {
   *   user.handle = 'better-handle'
   *   return System.saveUser(user)
   * })
   *
   * @param password
   * @param user
   */
  async setPassword(password: string, user: User | undefined = this.$user): Promise<User> {
    return this.resolveUser(user).then(user => {
      const { userID } = user
      if (isFresh(userID)) {
        throw new Error('Cannot set password for non existing user')
      }

      return this.SystemAPI.userSetPassword({ password, userID }).then(u => new User(u))
    })
  }

  /**
   * Deletes user
   *
   * @example
   * System.findUserByHandle('soon-to-be-deleted').then(user => {
   *   return System.deleteUser(user)
   * })
   *
   * @param user
   */
  async deleteUser(user: string | User): Promise<unknown> {
    return Promise.resolve(user).then(user => {
      const userID = extractID(user, 'userID')

      if (!isFresh(userID)) {
        return this.SystemAPI.userDelete({ userID })
      }
    })
  }

  /**
   * Searches for roles
   *
   * @param filter
   */
  async findRoles(filter?: string | RoleListFilter): Promise<ListResponse<Role[], RoleListFilter>> {
    if (typeof filter === 'string') {
      filter = { query: filter }
    }

    return this.SystemAPI.roleList(filter || {}).then(res => {
      res.set = (res.set as any[]).map(r => new Role(r))
      return res as unknown as ListResponse<Role[], RoleListFilter>
    })
  }

  /**
   * Finds user by ID
   *
   * @param role
   */
  async findRoleByID(role: string | Role): Promise<Role> {
    const roleID = extractID(role, 'roleID')
    return this.SystemAPI.roleRead({ roleID }).then(r => new Role(r))
  }

  /**
   * Finds role by handle
   *
   * @example
   * System.findRoleByHandle('some-handle').then(user => {
   *   // do something with role
   * })
   *
   * @param handle
   */
  async findRoleByHandle(handle: string): Promise<Role> {
    return this.findRoles(handle).then(res => {
      if (!Array.isArray(res.set) || res.set.length === 0 || !res.set) {
        throw new Error('role not found')
      }

      return new Role(res.set[0])
    })
  }

  /**
   *
   * @param role
   */
  async saveRole(role: Role): Promise<Role> {
    return Promise.resolve(role).then(role => {
      if (isFresh(role.roleID)) {
        return this.SystemAPI.roleCreate(kv(role)).then(role => new Role(role))
      } else {
        return this.SystemAPI.roleUpdate(kv(role)).then(role => new Role(role))
      }
    })
  }

  /**
   * Deletes a role
   *
   * @example
   * System.findUserByHandle('soon-to-be-deleted').then(user => {
   *   return System.deleteUser(user)
   * })
   *
   * @param role
   */
  async deleteRole(role: Role): Promise<unknown> {
    return Promise.resolve(role).then(role => {
      const roleID = extractID(role, 'roleID')

      if (!isFresh(roleID)) {
        return this.SystemAPI.roleDelete({ roleID })
      }
    })
  }

  /**
   * Assign role to user
   *
   * @example
   * addUserToRole('user-we-can-trust', 'admins')
   *
   * @param user resolvable user input
   * @param role resolvable role input
   */
  async addUserToRole(user: User | string, role: Role | string): Promise<unknown> {
    let userID: string
    let roleID: string

    return this.resolveUser(user, this.$user)
      .then(user => {
        userID = extractID(user, 'userID')
        return this.resolveRole(role, this.$role)
      })
      .then(role => {
        roleID = extractID(role, 'roleID')
        return this.SystemAPI.roleMemberAdd({ roleID, userID })
      })
  }

  /**
   * Remove role from user
   * @example
   * addUserToRole('user-we-can-trust', 'admins')
   *
   * @param user - resolvable user input
   * @param role - resolvable role input
   */
  async removeUserFromRole(user: User | string, role: Role | string): Promise<unknown> {
    let userID: string
    let roleID: string

    return this.resolveUser(user, this.$user)
      .then(user => {
        userID = extractID(user, 'userID')
        return this.resolveRole(role, this.$role)
      })
      .then(role => {
        roleID = extractID(role, 'roleID')
        return this.SystemAPI.roleMemberRemove({ roleID, userID })
      })
  }

  /**
   * Resolves users from the arguments and returns first valid
   *
   * Knows how to resolve from:
   *  - string that looks like an ID - find by id (fallback to find-by-handle)
   *  - string that looks like an email - find by email (fallback to find-by-handle)
   *  - string - find by handle
   *  - User object
   *  - object with userID or ownerID properties
   */
  async resolveUser(...args: unknown[]): Promise<User> {
    for (let u of args) {
      // Resolve pending promises if any...
      u = await u

      if (!u) {
        continue
      }

      if (typeof u === 'string') {
        try {
          if (IsHumanID(u)) {
            // Looks like an ID, try to find it and fall back to handle
            return await this.findUserByID(u)
          } else if (u.indexOf('@') > 0) {
            return await this.findUserByEmail(u)
          }
        } catch (e) {
          console.error(e)
        }

        // Always fall back to handle
        return this.findUserByHandle(u)
      }

      if (typeof u !== 'object') {
        continue
      }

      if (isUser(u)) {
        // Already got what we need
        return Promise.resolve(u as User)
      }

      // Other kind of object with properties that might hold user ID
      const { userID, ownerID } = u as { userID?: string; ownerID?: string }
      return this.resolveUser(userID, ownerID)
    }

    return Promise.reject(new Error('unexpected input type for user resolver'))
  }

  /**
   * Resolves users from the arguments and returns first valid
   *
   * Knows how to resolve from:
   *  - string that looks like an ID - find by id (fallback to find-by-handle)
   *  - string - find by handle
   *  - Role object
   *  - object with roleID property
   */
  async resolveRole(...args: unknown[]): Promise<Role> {
    for (let r of args) {
      // Resolve pending promises if any...
      r = await r

      if (!r) {
        continue
      }

      if (typeof r === 'string') {
        if (IsHumanID(r)) {
          // Looks like an ID, try to find it and fall back to handle
          return this.findRoleByID(r).catch(() => this.findRoleByHandle(r as string))
        }

        return this.findRoleByHandle(r)
      }

      if (typeof r !== 'object') {
        continue
      }

      if (isRole(r)) {
        // Already got what we need
        return r as Role
      }

      // Other kind of object with properties that might hold role ID
      const { roleID } = r as { roleID?: string }
      return this.resolveRole(roleID)
    }

    return Promise.reject(Error('unexpected input type for role resolver'))
  }

  /**
   * Allows access for the given role for the given System resource
   *
   * @example
   * // Allows users with `someRole` to access the newly created user
   * await Compose.allow({
   *    role: someRole,
   *    resource: newUser,
   *    operation: 'read',
   * })
   */
  async allow(...pr: { role: PermissionRole; resource: PermissionResource; operation: string }[]) {
    const rr = pr.map(p => ({
      role: p.role,
      resource: p.resource,
      operation: p.operation,
      access: 'allow',
    }))
    return genericPermissionUpdater(this.SystemAPI, rr)
  }

  /**
   * Denies access for the given role for the given System resource
   *
   * @example
   * // Denies users with `someRole` from accessing the newly created user
   * await Compose.deny({
   *    role: someRole,
   *    resource: newUser,
   *    operation: 'read',
   * })
   */
  async deny(...pr: { role: PermissionRole; resource: PermissionResource; operation: string }[]) {
    const rr = pr.map(p => ({
      role: p.role,
      resource: p.resource,
      operation: p.operation,
      access: 'deny',
    }))
    return genericPermissionUpdater(this.SystemAPI, rr)
  }

  /**
   * Inherits access for the given role for the given System resource
   *
   * @example
   * // Uses inherited permissions for the `sameRole` for the newly created user
   * await Compose.inherit({
   *    role: someRole,
   *    resource: newUser,
   *    operation: 'read',
   * })
   */
  async inherit(
    ...pr: { role: PermissionRole; resource: PermissionResource; operation: string }[]
  ) {
    const rr = pr.map(p => ({
      role: p.role,
      resource: p.resource,
      operation: p.operation,
      access: 'inherit',
    }))
    return genericPermissionUpdater(this.SystemAPI, rr)
  }

  /**
   * Runs an AI agent on a prompt and returns what it answered
   *
   * The run is the script's own: it uses the agent's tools with the script's
   * token. Nobody is there to approve a tool the agent is set to ask about, so
   * a run that stops to ask throws rather than waiting.
   *
   * @example
   * const summary = await System.askAgent('support-triage', 'Summarise this ticket', { record: $record })
   *
   * @example
   * // Continue a conversation started earlier; System.agentExec() returns its conversationID
   * await System.askAgent('support-triage', 'And who should handle it?', { conversation: conversationID })
   *
   * @param agent - agent ID, handle or Agent object
   * @param prompt - what to ask
   * @param options.record - record the agent is asked about; its IDs and values reach the agent as data
   * @param options.conversation - ID of a conversation with this agent to continue
   * @returns the agent's final answer
   * @throws when the run is awaiting approval of a tool, or failed
   */
  async askAgent(
    agent: string | { agentID: string },
    prompt: string,
    { record, conversation }: AskAgentOptions = {},
  ): Promise<string> {
    const agentID = await this.resolveRef('agent', agent)
    if (!agentID || isFresh(agentID as string)) {
      throw new Error('agent not found')
    }

    const res = await this.SystemAPI.agentExec({
      agentID,
      input: prompt,
      conversationID: conversation || undefined,
      context: record ? recordContext(record) : undefined,
    })

    const status = res.status as string | undefined
    if (status === 'awaiting_approval') {
      const pending = (res.pendingApproval || {}) as { tool?: string; title?: string }
      const tool = pending.title || pending.tool || 'a tool'
      const err = new Error(
        `agent ${String(agent)} stopped to ask for approval to use ${tool}; ` +
          'a script cannot approve it, so set that tool not to ask on the agent',
      ) as Error & { [_: string]: unknown }
      err.status = status
      err.pendingApproval = res.pendingApproval
      err.conversationID = res.conversationID
      throw err
    }

    if (status && status !== 'complete') {
      throw new Error(`agent ${String(agent)} run ended as ${status}`)
    }

    return typeof res.output === 'string' ? res.output : ''
  }

  /**
   * Sends an in-app notification to one or more users
   *
   * Given a record, or content naming one, the notification opens that record.
   * Notifying anybody but yourself needs the right to assign notifications,
   * unless the script runs inside a project and notifies its people.
   *
   * @example
   * await System.notify('jane@example.tld', { title: 'Quote approved', link: '/compose/ns/crm' })
   *
   * @example
   * await System.notify([$record.ownedBy, 'sales-lead'], $record)
   *
   * @example
   * await System.notify(user, { title: 'Overdue', description: 'Due yesterday', record: $record })
   *
   * @param users - one user or a list: IDs, handles, emails or User objects
   * @param content - title with an optional description and link, or a record
   * @returns the notifications created, one per user
   */
  async notify(users: unknown, content: NotifyContent | RecordLike): Promise<Notification[]> {
    const list = Array.isArray(users) ? users : [users]
    if (list.length === 0) {
      throw new Error('no users to notify')
    }

    let kind = 'simple'
    let config: { [key: string]: unknown }

    if (isRecord(content)) {
      kind = 'record'
      config = { record: recordNotification(content, recordTitle(content)) }
    } else {
      const { title, description = '', link, record, pageID } = content as NotifyContent
      if (!title) {
        throw new Error('notification title is empty')
      }

      if (record) {
        kind = 'record'
        config = { record: recordNotification(record, title, description, pageID) }
      } else {
        config = { simple: { title, description, link } }
      }
    }

    const out: Notification[] = []
    for (const u of list) {
      const recipient = extractID(await this.resolveUser(u), 'userID')
      const n = await this.SystemAPI.notificationCreate({ kind, config, recipient })
      out.push(new Notification(n))
    }

    return out
  }

  /**
   * Sets a reminder for a user
   *
   * The reminder shows in the user's reminder list and pops up at the given
   * time. Reminding anybody but yourself needs the right to assign reminders.
   *
   * @example
   * await System.remind($invoker, new Date(Date.now() + 86400000), 'Call the customer back')
   *
   * @example
   * await System.remind('jane', '2026-11-03T09:00:00Z', { title: 'Renewal', notes: 'Send the quote' }, { record: $record })
   *
   * @param user - ID, handle, email or User object
   * @param at - when to remind: a Date, an ISO 8601 string or a timestamp in milliseconds; empty for no time
   * @param payload - a title, or { title, notes, link } as the reminder list shows them
   * @param options.record - record the reminder is about
   * @param options.resource - what the reminder is about, as a resource string; the user when left out
   * @returns the reminder created
   */
  async remind(
    user: unknown,
    at: Date | string | number | null | undefined,
    payload: string | ReminderPayload,
    { resource, record }: RemindOptions = {},
  ): Promise<Reminder> {
    const assignedTo = extractID(await this.resolveUser(user), 'userID')

    const body = typeof payload === 'string' ? { title: payload } : { ...payload }
    if (!body.title && !body.notes) {
      throw new Error('reminder has neither a title nor notes')
    }

    if (!resource) {
      resource = record ? `compose:record:${record.recordID}` : `system:user:${assignedTo}`
    }

    const res = await this.SystemAPI.reminderCreate({
      resource,
      assignedTo,
      payload: body,
      remindAt: at === null || at === undefined || at === '' ? undefined : isoTime(at),
    })

    return new Reminder(res)
  }
}
