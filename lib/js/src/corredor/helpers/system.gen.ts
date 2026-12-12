// This is a generated file.
// Run `pnpm run codegen` in lib/js to rebuild it.
//
// A method here mirrors one endpoint of the REST spec, so a change the server
// makes to that endpoint reaches scripts as soon as this file is regenerated.
// Over the raw API client a method adds two things and nothing else: every ID
// in the endpoint's path also accepts the object it names or its handle, and a
// response is cast into its resource class where one exists. The curated helper
// that extends this class is where a breaking endpoint change is absorbed.

import { AxiosRequestConfig } from 'axios'
import { System as SystemAPI } from '../../api-clients'
import { Attachment } from '../../shared'
import {
  Agent,
  Application,
  AuthClient,
  Chatbot,
  ChatbotSession,
  Connection,
  LlmProvider,
  Notification,
  Project,
  ProjectAiSystem,
  Reminder,
  Role,
  Template,
  User,
  UserGroup,
} from '../../system'
import { Args, IdArgs, KV, ListResponse, RefSpec, argsOf, castSet, resolveRef } from './shared'

// Where a handle, a slug or a name arriving in place of an ID is looked up.
const refs: RefSpec = {
  authClient: { idField: 'clientID', list: 'authClientList', by: ['handle'], parents: [] },
  chartColorScheme: { idField: 'schemeID', list: 'chartColorSchemeList', by: [], parents: [] },
  role: { idField: 'roleID', list: 'roleList', by: ['handle', 'name'], parents: [] },
  userGroup: { idField: 'userGroupID', list: 'userGroupList', by: [], parents: [] },
  user: { idField: 'userID', list: 'userList', by: ['handle', 'email'], parents: [] },
  application: { idField: 'applicationID', list: 'applicationList', by: ['name'], parents: [] },
  reminder: { idField: 'reminderID', list: 'reminderList', by: [], parents: [] },
  notification: { idField: 'notificationID', list: 'notificationList', by: [], parents: [] },
  attachment: { idField: 'attachmentID', list: undefined, by: [], parents: [] },
  template: { idField: 'templateID', list: 'templateList', by: ['handle'], parents: [] },
  mcpSession: { idField: 'sessionID', list: 'mcpSessionList', by: [], parents: [] },
  connection: { idField: 'connectionID', list: 'connectionList', by: ['handle'], parents: [] },
  configuredConnection: {
    idField: 'connectionID',
    list: 'configuredConnectionList',
    by: [],
    parents: [],
  },
  agent: { idField: 'agentID', list: 'agentList', by: ['handle'], parents: [] },
  llmProvider: { idField: 'llmProviderID', list: 'llmProviderList', by: [], parents: [] },
  knowledgeBase: {
    idField: 'knowledgeBaseID',
    list: 'knowledgeBaseList',
    by: ['handle'],
    parents: [],
  },
  labelDefinition: {
    idField: 'labelDefinitionID',
    list: 'labelDefinitionList',
    by: [],
    parents: [],
  },
  aiConversation: { idField: 'aiConversationID', list: 'aiConversationList', by: [], parents: [] },
  chat: { idField: 'roomID', list: undefined, by: [], parents: [] },
  chatbot: { idField: 'chatbotID', list: 'chatbotList', by: ['handle'], parents: [] },
  chatbotSession: { idField: 'sessionID', list: 'chatbotSessionList', by: [], parents: [] },
  project: { idField: 'projectID', list: 'projectList', by: ['handle'], parents: [] },
  projectAiSystem: {
    idField: 'projectAiSystemID',
    list: 'projectAiSystemList',
    by: ['handle'],
    parents: ['projectID'],
  },
  projectFriaScenario: {
    idField: 'projectFriaScenarioID',
    list: 'projectFriaScenarioList',
    by: [],
    parents: ['projectID'],
  },
  projectPolicy: {
    idField: 'projectPolicyID',
    list: 'projectPolicyList',
    by: [],
    parents: ['projectID'],
  },
  projectSensitiveData: {
    idField: 'projectSensitiveDataID',
    list: 'projectSensitiveDataList',
    by: [],
    parents: ['projectID'],
  },
  projectExternalForm: {
    idField: 'projectExternalFormID',
    list: 'projectExternalFormList',
    by: [],
    parents: ['projectID'],
  },
  projectPwa: { idField: 'projectPwaID', list: 'projectPwaList', by: [], parents: ['projectID'] },
  projectCdn: { idField: 'projectCdnID', list: 'projectCdnList', by: [], parents: ['projectID'] },
  projectDpia: {
    idField: 'projectDpiaID',
    list: 'projectDpiaList',
    by: [],
    parents: ['projectID'],
  },
  projectKnowledgeRegister: {
    idField: 'projectKnowledgeRegisterID',
    list: 'projectKnowledgeRegisterList',
    by: [],
    parents: ['projectID'],
  },
  projectRuntimeEnforcement: {
    idField: 'projectRuntimeEnforcementID',
    list: 'projectRuntimeEnforcementList',
    by: [],
    parents: ['projectID'],
  },
  projectMonitoringRule: {
    idField: 'projectMonitoringRuleID',
    list: 'projectMonitoringRuleList',
    by: [],
    parents: ['projectID'],
  },
  projectRequest: {
    idField: 'requestID',
    list: 'projectRequestList',
    by: [],
    parents: ['projectID'],
  },
  projectSubmission: {
    idField: 'submissionID',
    list: 'projectSubmissionList',
    by: [],
    parents: ['projectID'],
  },
  projectRiskFramework: {
    idField: 'projectRiskFrameworkID',
    list: 'projectRiskFrameworkList',
    by: ['handle'],
    parents: ['projectID'],
  },
  tenant: { idField: 'tenantID', list: 'tenantList', by: ['handle'], parents: [] },
}

export default class GeneratedSystemHelper {
  readonly SystemAPI: SystemAPI

  constructor(ctx: { SystemAPI: SystemAPI }) {
    this.SystemAPI = ctx.SystemAPI
  }

  // Turns an object, an ID or a handle into the ID the endpoint wants.
  protected resolveRef(entity: string, value: unknown, context: KV = {}): Promise<unknown> {
    return resolveRef(this.SystemAPI, refs, entity, value, context)
  }

  // Impersonate a user
  authImpersonate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.authImpersonate(args, extra)
  }

  // End impersonation and revoke its token
  authImpersonateEnd(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.authImpersonateEnd(extra)
  }

  // List clients
  // Mirrors SystemAPI.authClientList.
  findAuthClients(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<AuthClient[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.authClientList(args, extra).then(r => castSet(r, v => new AuthClient(v)))
  }

  // Create client
  // Mirrors SystemAPI.authClientCreate.
  createAuthClient(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<AuthClient> {
    const args = argsOf(a)
    return this.SystemAPI.authClientCreate(args, extra).then(r => new AuthClient(r))
  }

  // Update user details
  // Mirrors SystemAPI.authClientUpdate.
  async updateAuthClient(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<AuthClient> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientUpdate(args, extra).then(r => new AuthClient(r))
  }

  // Read client details
  // Mirrors SystemAPI.authClientRead.
  async findAuthClientByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<AuthClient> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientRead(args, extra).then(r => new AuthClient(r))
  }

  // Remove client
  // Mirrors SystemAPI.authClientDelete.
  async deleteAuthClient(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientDelete(args, extra)
  }

  // Undelete client
  // Mirrors SystemAPI.authClientUndelete.
  async undeleteAuthClient(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientUndelete(args, extra)
  }

  // Regenerate client's secret
  async authClientRegenerateSecret(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientRegenerateSecret(args, extra)
  }

  // Exposes client's secret
  async authClientExposeSecret(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'clientID')
    args.clientID = await this.resolveRef('authClient', args.clientID, args)
    return this.SystemAPI.authClientExposeSecret(args, extra)
  }

  // Evaluate expressions
  expressionEvaluate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.expressionEvaluate(args, extra)
  }

  // List settings
  settingsList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.settingsList(args, extra)
  }

  // Update settings
  settingsUpdate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.settingsUpdate(args, extra)
  }

  // Get a value for a key
  settingsGet(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.settingsGet(args, extra)
  }

  // Set value for specific setting
  settingsSet(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.settingsSet(args, extra)
  }

  // Current compose settings
  settingsCurrent(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.settingsCurrent(extra)
  }

  // How the server protects data in transit and at rest, as configured when it started
  settingsEncryption(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.settingsEncryption(extra)
  }

  // List the chart colour schemes a chart may use
  // Mirrors SystemAPI.chartColorSchemeList.
  findChartColorSchemes(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chartColorSchemeList(args, extra)
  }

  // Create a chart colour scheme
  // Mirrors SystemAPI.chartColorSchemeCreate.
  createChartColorScheme(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chartColorSchemeCreate(args, extra)
  }

  // Change a chart colour scheme's name and colours
  // Mirrors SystemAPI.chartColorSchemeUpdate.
  async updateChartColorScheme(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'schemeID')
    args.schemeID = await this.resolveRef('chartColorScheme', args.schemeID, args)
    return this.SystemAPI.chartColorSchemeUpdate(args, extra)
  }

  // Delete a chart colour scheme
  // Mirrors SystemAPI.chartColorSchemeDelete.
  async deleteChartColorScheme(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'schemeID')
    args.schemeID = await this.resolveRef('chartColorScheme', args.schemeID, args)
    return this.SystemAPI.chartColorSchemeDelete(args, extra)
  }

  // Update role details
  // Mirrors SystemAPI.roleCreate.
  createRole(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Role> {
    const args = argsOf(a)
    return this.SystemAPI.roleCreate(args, extra).then(r => new Role(r))
  }

  // Update role details
  // Mirrors SystemAPI.roleUpdate.
  async updateRole(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Role> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleUpdate(args, extra).then(r => new Role(r))
  }

  // Archive role
  async roleArchive(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleArchive(args, extra)
  }

  // Unarchive role
  async roleUnarchive(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleUnarchive(args, extra)
  }

  // Undelete role
  // Mirrors SystemAPI.roleUndelete.
  async undeleteRole(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleUndelete(args, extra)
  }

  // Move role to different organisation
  async roleMove(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleMove(args, extra)
  }

  // Merge one role into another
  async roleMerge(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleMerge(args, extra)
  }

  // Returns all role members
  async roleMemberList(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleMemberList(args, extra)
  }

  // Add user group to a user group
  async roleMemberAddGroup(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.roleMemberAddGroup(args, extra)
  }

  // Add member to a role
  async roleMemberAdd(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.roleMemberAdd(args, extra)
  }

  // Remove member from a role
  async roleMemberRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.roleMemberRemove(args, extra)
  }

  // Remove user group from a role
  async roleMemberRemoveGroup(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.roleMemberRemoveGroup(args, extra)
  }

  // Fire system:role trigger
  async roleTriggerScript(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleTriggerScript(args, extra)
  }

  // Clone permission settings to a role
  async roleCloneRules(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.roleCloneRules(args, extra)
  }

  // List user groups
  // Mirrors SystemAPI.userGroupList.
  findUserGroups(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<UserGroup[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.userGroupList(args, extra).then(r => castSet(r, v => new UserGroup(v)))
  }

  // Update user groups details
  // Mirrors SystemAPI.userGroupCreate.
  createUserGroup(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<UserGroup> {
    const args = argsOf(a)
    return this.SystemAPI.userGroupCreate(args, extra).then(r => new UserGroup(r))
  }

  // Update user group details
  // Mirrors SystemAPI.userGroupUpdate.
  async updateUserGroup(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<UserGroup> {
    const args = argsOf(a, 'userGroupID')
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.userGroupUpdate(args, extra).then(r => new UserGroup(r))
  }

  // Read user group details and memberships
  // Mirrors SystemAPI.userGroupRead.
  async findUserGroupByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<UserGroup> {
    const args = argsOf(a, 'userGroupID')
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.userGroupRead(args, extra).then(r => new UserGroup(r))
  }

  // Remove user group
  // Mirrors SystemAPI.userGroupDelete.
  async deleteUserGroup(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userGroupID')
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.userGroupDelete(args, extra)
  }

  // Undelete user group
  // Mirrors SystemAPI.userGroupUndelete.
  async undeleteUserGroup(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userGroupID')
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.userGroupUndelete(args, extra)
  }

  // Returns all user group members
  async userGroupMemberList(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userGroupID')
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    return this.SystemAPI.userGroupMemberList(args, extra)
  }

  // Add member to a user group
  async userGroupMemberAdd(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userGroupMemberAdd(args, extra)
  }

  // Remove a member from a project's user group, back to the default group
  async userGroupMemberRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.userGroupID = await this.resolveRef('userGroup', args.userGroupID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userGroupMemberRemove(args, extra)
  }

  // Create user
  // Mirrors SystemAPI.userCreate.
  createUser(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<User> {
    const args = argsOf(a)
    return this.SystemAPI.userCreate(args, extra).then(r => new User(r))
  }

  // Update user details
  // Mirrors SystemAPI.userUpdate.
  async updateUser(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<User> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userUpdate(args, extra).then(r => new User(r))
  }

  // Patch user (experimental)
  async userPartialUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userPartialUpdate(args, extra)
  }

  // Suspend user
  async userSuspend(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userSuspend(args, extra)
  }

  // Unsuspend user
  async userUnsuspend(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userUnsuspend(args, extra)
  }

  // Undelete user
  // Mirrors SystemAPI.userUndelete.
  async undeleteUser(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userUndelete(args, extra)
  }

  // Set's or changes user's password
  async userSetPassword(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userSetPassword(args, extra)
  }

  // Add member to a role
  async userMembershipList(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userMembershipList(args, extra)
  }

  // Add role to a user
  async userMembershipAdd(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userMembershipAdd(args, extra)
  }

  // Remove role from a user
  async userMembershipRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roleID = await this.resolveRef('role', args.roleID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userMembershipRemove(args, extra)
  }

  // Fire system:user trigger
  async userTriggerScript(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userTriggerScript(args, extra)
  }

  // Remove all auth sessions of user
  async userSessionsRemove(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userSessionsRemove(args, extra)
  }

  // Email the user an invitation to set a password and sign in
  async userSendInvite(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userSendInvite(args, extra)
  }

  // List user's credentials
  async userListCredentials(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userListCredentials(args, extra)
  }

  // List user's credentials
  async userDeleteCredentials(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userDeleteCredentials(args, extra)
  }

  // User's profile avatar
  async userProfileAvatar(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userProfileAvatar(args, extra)
  }

  // User profile avatar initial
  async userProfileAvatarInitial(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userProfileAvatarInitial(args, extra)
  }

  // delete user's profile avatar
  async userDeleteAvatar(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'userID')
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.userDeleteAvatar(args, extra)
  }

  // Export users
  userExport(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.userExport(args, extra)
  }

  // Import users
  userImport(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.userImport(args, extra)
  }

  // Search drivers
  dalDriverList(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.dalDriverList(extra)
  }

  // Search schema alterations
  dalSchemaAlterationList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dalSchemaAlterationList(args, extra)
  }

  // Read alteration details
  dalSchemaAlterationRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'alterationID')
    return this.SystemAPI.dalSchemaAlterationRead(args, extra)
  }

  // Apply alterations
  dalSchemaAlterationApply(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dalSchemaAlterationApply(args, extra)
  }

  // Dismiss alterations
  dalSchemaAlterationDismiss(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dalSchemaAlterationDismiss(args, extra)
  }

  // Search connections (Directory)
  dalConnectionList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dalConnectionList(args, extra)
  }

  // Create connection
  dalConnectionCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dalConnectionCreate(args, extra)
  }

  // Update connection details
  dalConnectionUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dalConnectionUpdate(args, extra)
  }

  // Read connection details
  dalConnectionRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dalConnectionRead(args, extra)
  }

  // Remove connection
  dalConnectionDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dalConnectionDelete(args, extra)
  }

  // Undelete connection
  dalConnectionUndelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dalConnectionUndelete(args, extra)
  }

  // List applications
  // Mirrors SystemAPI.applicationList.
  findApplications(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<Application[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.applicationList(args, extra).then(r =>
      castSet(r, v => new Application(v)),
    )
  }

  // Create application
  // Mirrors SystemAPI.applicationCreate.
  createApplication(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Application> {
    const args = argsOf(a)
    return this.SystemAPI.applicationCreate(args, extra).then(r => new Application(r))
  }

  // Update user details
  // Mirrors SystemAPI.applicationUpdate.
  async updateApplication(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Application> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationUpdate(args, extra).then(r => new Application(r))
  }

  // Read the HTML source of a custom application
  async applicationSourceRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationSourceRead(args, extra)
  }

  // Replace the HTML source of a custom application
  async applicationSourceSet(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationSourceSet(args, extra)
  }

  // Answer one call of a custom app's page as the signed-in viewer, held to what the page declares
  applicationBridge(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.applicationBridge(args, extra)
  }

  // Read who may open a custom application by its public link, and as whom
  async applicationPublicRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationPublicRead(args, extra)
  }

  // What the user a public custom application runs as may do with each module it declares
  async applicationPublicCheck(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationPublicCheck(args, extra)
  }

  // Open a custom application to anyone with its link, or close it again
  async applicationPublicSet(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationPublicSet(args, extra)
  }

  // Link a custom application to a draft project version
  async applicationLink(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationLink(args, extra)
  }

  // Unlink a custom application from its draft project version
  async applicationUnlink(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationUnlink(args, extra)
  }

  // Upload application assets
  applicationUpload(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.applicationUpload(args, extra)
  }

  // Flag application
  async applicationFlagCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationFlagCreate(args, extra)
  }

  // Unflag application
  async applicationFlagDelete(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationFlagDelete(args, extra)
  }

  // Read application details
  // Mirrors SystemAPI.applicationRead.
  async findApplicationByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Application> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationRead(args, extra).then(r => new Application(r))
  }

  // Remove application
  // Mirrors SystemAPI.applicationDelete.
  async deleteApplication(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationDelete(args, extra)
  }

  // Undelete application
  // Mirrors SystemAPI.applicationUndelete.
  async undeleteApplication(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationUndelete(args, extra)
  }

  // Fire system:application trigger
  async applicationTriggerScript(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'applicationID')
    args.applicationID = await this.resolveRef('application', args.applicationID, args)
    return this.SystemAPI.applicationTriggerScript(args, extra)
  }

  // Reorder applications
  applicationReorder(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.applicationReorder(args, extra)
  }

  // List labels
  labelList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.labelList(args, extra)
  }

  // Delete label
  labelDelete(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.labelDelete(args, extra)
  }

  // Retrieve defined permissions
  permissionsList(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.permissionsList(extra)
  }

  // Effective rules for current user
  permissionsEffective(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.permissionsEffective(args, extra)
  }

  // Evaluate rules for given user/role combo
  permissionsTrace(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.permissionsTrace(args, extra)
  }

  // Retrieve role permissions
  async permissionsRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.permissionsRead(args, extra)
  }

  // Remove all defined role permissions
  async permissionsDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.permissionsDelete(args, extra)
  }

  // Update permission settings
  async permissionsUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roleID')
    args.roleID = await this.resolveRef('role', args.roleID, args)
    return this.SystemAPI.permissionsUpdate(args, extra)
  }

  // List/read reminders
  // Mirrors SystemAPI.reminderList.
  findReminders(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<Reminder[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.reminderList(args, extra).then(r => castSet(r, v => new Reminder(v)))
  }

  // Add new reminder
  // Mirrors SystemAPI.reminderCreate.
  createReminder(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Reminder> {
    const args = argsOf(a)
    return this.SystemAPI.reminderCreate(args, extra).then(r => new Reminder(r))
  }

  // Update reminder
  // Mirrors SystemAPI.reminderUpdate.
  async updateReminder(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Reminder> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderUpdate(args, extra).then(r => new Reminder(r))
  }

  // Read reminder by ID
  // Mirrors SystemAPI.reminderRead.
  async findReminderByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Reminder> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderRead(args, extra).then(r => new Reminder(r))
  }

  // Delete reminder
  // Mirrors SystemAPI.reminderDelete.
  async deleteReminder(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderDelete(args, extra)
  }

  // Dismiss reminder
  async reminderDismiss(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderDismiss(args, extra)
  }

  // Undismiss reminder
  async reminderUndismiss(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderUndismiss(args, extra)
  }

  // Snooze reminder
  async reminderSnooze(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'reminderID')
    args.reminderID = await this.resolveRef('reminder', args.reminderID, args)
    return this.SystemAPI.reminderSnooze(args, extra)
  }

  // List/read notifications
  // Mirrors SystemAPI.notificationList.
  findNotifications(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<Notification[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.notificationList(args, extra).then(r =>
      castSet(r, v => new Notification(v)),
    )
  }

  // Add new notification
  // Mirrors SystemAPI.notificationCreate.
  createNotification(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Notification> {
    const args = argsOf(a)
    return this.SystemAPI.notificationCreate(args, extra).then(r => new Notification(r))
  }

  // Update notification
  // Mirrors SystemAPI.notificationUpdate.
  async updateNotification(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Notification> {
    const args = argsOf(a, 'notificationID')
    args.notificationID = await this.resolveRef('notification', args.notificationID, args)
    return this.SystemAPI.notificationUpdate(args, extra).then(r => new Notification(r))
  }

  // Read notification by ID
  // Mirrors SystemAPI.notificationRead.
  async findNotificationByID(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<Notification> {
    const args = argsOf(a, 'notificationID')
    args.notificationID = await this.resolveRef('notification', args.notificationID, args)
    return this.SystemAPI.notificationRead(args, extra).then(r => new Notification(r))
  }

  // Delete notification
  // Mirrors SystemAPI.notificationDelete.
  async deleteNotification(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'notificationID')
    args.notificationID = await this.resolveRef('notification', args.notificationID, args)
    return this.SystemAPI.notificationDelete(args, extra)
  }

  // Mark notification as read
  async notificationMarkAsRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'notificationID')
    args.notificationID = await this.resolveRef('notification', args.notificationID, args)
    return this.SystemAPI.notificationMarkAsRead(args, extra)
  }

  // Mark notification as unread
  async notificationMarkAsUnread(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'notificationID')
    args.notificationID = await this.resolveRef('notification', args.notificationID, args)
    return this.SystemAPI.notificationMarkAsUnread(args, extra)
  }

  // Mark all notifications as read for current user
  notificationMarkAllAsRead(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.notificationMarkAllAsRead(extra)
  }

  // Mark all notifications as unread for current user
  notificationMarkAllAsUnread(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.notificationMarkAllAsUnread(extra)
  }

  // Upload an attachment for use in automation steps
  automationAttachmentUpload(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationAttachmentUpload(args, extra)
  }

  // Attachment details
  // Mirrors SystemAPI.attachmentRead.
  async findAttachmentByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Attachment> {
    const args = argsOf(a)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.attachmentRead(args, extra).then(r => new Attachment(r))
  }

  // Delete attachment
  // Mirrors SystemAPI.attachmentDelete.
  async deleteAttachment(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.attachmentDelete(args, extra)
  }

  // Serves attached file
  async attachmentOriginal(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.attachmentOriginal(args, extra)
  }

  // Serves preview of an attached file
  async attachmentPreview(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.attachmentPreview(args, extra)
  }

  // List templates
  // Mirrors SystemAPI.templateList.
  findTemplates(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<Template[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.templateList(args, extra).then(r => castSet(r, v => new Template(v)))
  }

  // Create template
  // Mirrors SystemAPI.templateCreate.
  createTemplate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Template> {
    const args = argsOf(a)
    return this.SystemAPI.templateCreate(args, extra).then(r => new Template(r))
  }

  // Read template
  // Mirrors SystemAPI.templateRead.
  async findTemplateByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Template> {
    const args = argsOf(a, 'templateID')
    args.templateID = await this.resolveRef('template', args.templateID, args)
    return this.SystemAPI.templateRead(args, extra).then(r => new Template(r))
  }

  // Update template
  // Mirrors SystemAPI.templateUpdate.
  async updateTemplate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Template> {
    const args = argsOf(a, 'templateID')
    args.templateID = await this.resolveRef('template', args.templateID, args)
    return this.SystemAPI.templateUpdate(args, extra).then(r => new Template(r))
  }

  // Delete template
  // Mirrors SystemAPI.templateDelete.
  async deleteTemplate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'templateID')
    args.templateID = await this.resolveRef('template', args.templateID, args)
    return this.SystemAPI.templateDelete(args, extra)
  }

  // Undelete template
  // Mirrors SystemAPI.templateUndelete.
  async undeleteTemplate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'templateID')
    args.templateID = await this.resolveRef('template', args.templateID, args)
    return this.SystemAPI.templateUndelete(args, extra)
  }

  // Render drivers
  templateRenderDrivers(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.templateRenderDrivers(extra)
  }

  // Render template
  async templateRender(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.templateID = await this.resolveRef('template', args.templateID, args)
    return this.SystemAPI.templateRender(args, extra)
  }

  // Named things the caller can read whose name matches, for the spotlight
  // Mirrors SystemAPI.searchList.
  findSearches(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.searchList(args, extra)
  }

  // System statistics for the admin dashboard
  statsList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.statsList(args, extra)
  }

  // One inventory resource in depth, for the dashboard's drill-down
  statsDetail(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.statsDetail(args, extra)
  }

  // The events behind one chart bucket, for the dashboard's drill-down
  statsEvents(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.statsEvents(args, extra)
  }

  // List all available automation scripts for system resources
  automationList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationList(args, extra)
  }

  // Serves client scripts bundle
  automationBundle(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationBundle(args, extra)
  }

  // Triggers execution of a specific script on a system service level
  automationTriggerScript(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationTriggerScript(args, extra)
  }

  // Runs any server script once at system level, outside its trigger, without applying what it returns
  automationTestScript(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationTestScript(args, extra)
  }

  // Lists what Corredor scripts did, newest first
  automationRuns(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.automationRuns(args, extra)
  }

  // One script run, with what it logged
  automationRun(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'runID')
    return this.SystemAPI.automationRun(args, extra)
  }

  // Logged events
  actionlogList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.actionlogList(args, extra)
  }

  // Aggregated event log report
  actionlogReport(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.actionlogReport(args, extra)
  }

  // List the MCP sessions held with the server across the organisation, newest first
  // Mirrors SystemAPI.mcpSessionList.
  findMcpSessions(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.mcpSessionList(args, extra)
  }

  // List the people, MCP clients and projects of the organisation's MCP sessions, for its filters
  mcpSessionFacets(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.mcpSessionFacets(extra)
  }

  // Read one MCP session, its tool calls in every project and what it changed
  // Mirrors SystemAPI.mcpSessionRead.
  async findMcpSessionByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('mcpSession', args.sessionID, args)
    return this.SystemAPI.mcpSessionRead(args, extra)
  }

  // Messaging queues
  queuesList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.queuesList(args, extra)
  }

  // Create messaging queue
  queuesCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.queuesCreate(args, extra)
  }

  // Messaging queue details
  queuesRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'queueID')
    return this.SystemAPI.queuesRead(args, extra)
  }

  // Update queue details
  queuesUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'queueID')
    return this.SystemAPI.queuesUpdate(args, extra)
  }

  // Messaging queue delete
  queuesDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'queueID')
    return this.SystemAPI.queuesDelete(args, extra)
  }

  // Messaging queue undelete
  queuesUndelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'queueID')
    return this.SystemAPI.queuesUndelete(args, extra)
  }

  // List routes
  apigwRouteList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwRouteList(args, extra)
  }

  // Create route
  apigwRouteCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwRouteCreate(args, extra)
  }

  // Update route details
  apigwRouteUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwRouteUpdate(args, extra)
  }

  // Read route details
  apigwRouteRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwRouteRead(args, extra)
  }

  // Remove route
  apigwRouteDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwRouteDelete(args, extra)
  }

  // Undelete route
  apigwRouteUndelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwRouteUndelete(args, extra)
  }

  // List filters
  apigwFilterList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwFilterList(args, extra)
  }

  // Create filter
  apigwFilterCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwFilterCreate(args, extra)
  }

  // Update filter details
  apigwFilterUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'filterID')
    return this.SystemAPI.apigwFilterUpdate(args, extra)
  }

  // Read filter details
  apigwFilterRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'filterID')
    return this.SystemAPI.apigwFilterRead(args, extra)
  }

  // Remove filter
  apigwFilterDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'filterID')
    return this.SystemAPI.apigwFilterDelete(args, extra)
  }

  // Undelete filter
  apigwFilterUndelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'filterID')
    return this.SystemAPI.apigwFilterUndelete(args, extra)
  }

  // Filter definitions
  apigwFilterDefFilter(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwFilterDefFilter(args, extra)
  }

  // Proxy auth definitions
  apigwFilterDefProxyAuth(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.apigwFilterDefProxyAuth(extra)
  }

  // List aggregated list of routes
  apigwProfilerAggregation(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwProfilerAggregation(args, extra)
  }

  // List hits per route
  apigwProfilerRoute(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwProfilerRoute(args, extra)
  }

  // Hit details
  apigwProfilerHit(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'hitID')
    return this.SystemAPI.apigwProfilerHit(args, extra)
  }

  // Purge all profiler hits
  apigwProfilerPurgeAll(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.apigwProfilerPurgeAll(extra)
  }

  // Purge route profiler hits
  apigwProfilerPurge(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'routeID')
    return this.SystemAPI.apigwProfilerPurge(args, extra)
  }

  // Purge profiler hits on one request path
  apigwProfilerPurgePath(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.apigwProfilerPurgePath(args, extra)
  }

  // List resources translations
  localeListResource(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.localeListResource(args, extra)
  }

  // Create resource translation
  localeCreateResource(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.localeCreateResource(args, extra)
  }

  // Update resource translation
  localeUpdateResource(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'translationID')
    return this.SystemAPI.localeUpdateResource(args, extra)
  }

  // Read resource translation details
  localeReadResource(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'translationID')
    return this.SystemAPI.localeReadResource(args, extra)
  }

  // Remove resource translation
  localeDeleteResource(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'translationID')
    return this.SystemAPI.localeDeleteResource(args, extra)
  }

  // Undelete resource translation
  localeUndeleteResource(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'translationID')
    return this.SystemAPI.localeUndeleteResource(args, extra)
  }

  // List all available languages
  localeList(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.localeList(extra)
  }

  // List all available translation in a language for a specific webapp
  localeGet(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.localeGet(args, extra)
  }

  // List connections
  // Mirrors SystemAPI.connectionList.
  findConnections(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<Connection[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.connectionList(args, extra).then(r => castSet(r, v => new Connection(v)))
  }

  // Create connection
  // Mirrors SystemAPI.connectionCreate.
  createConnection(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Connection> {
    const args = argsOf(a)
    return this.SystemAPI.connectionCreate(args, extra).then(r => new Connection(r))
  }

  // Update connection
  // Mirrors SystemAPI.connectionUpdate.
  async updateConnection(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Connection> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionUpdate(args, extra).then(r => new Connection(r))
  }

  // Read connection
  // Mirrors SystemAPI.connectionRead.
  async findConnectionByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Connection> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionRead(args, extra).then(r => new Connection(r))
  }

  // Delete connection
  // Mirrors SystemAPI.connectionDelete.
  async deleteConnection(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionDelete(args, extra)
  }

  // Undelete connection
  // Mirrors SystemAPI.connectionUndelete.
  async undeleteConnection(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionUndelete(args, extra)
  }

  // Enable connection (lock draft local connection to active)
  async connectionEnable(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionEnable(args, extra)
  }

  // Generate connection via builder agent
  connectionGenerate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.connectionGenerate(args, extra)
  }

  // Import a connection from the catalog into the local store
  connectionImport(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.connectionImport(args, extra)
  }

  // Re-import a catalog connection's definition and refresh its functions
  async connectionResync(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionResync(args, extra)
  }

  // List OAuth provider blueprints from the catalog
  connectionListOAuthApps(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.connectionListOAuthApps(extra)
  }

  // Configure a connection (create configured connection)
  async connectionConfigure(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionConfigure(args, extra)
  }

  // Update connection configuration
  async connectionUpdateConfiguration(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.connectionID = await this.resolveRef('connection', args.connectionID, args)
    return this.SystemAPI.connectionUpdateConfiguration(args, extra)
  }

  // List configured connections
  // Mirrors SystemAPI.configuredConnectionList.
  findConfiguredConnections(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.configuredConnectionList(args, extra)
  }

  // Read configured connection
  // Mirrors SystemAPI.configuredConnectionRead.
  async findConfiguredConnectionByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionRead(args, extra)
  }

  // Delete configured connection
  // Mirrors SystemAPI.configuredConnectionDelete.
  async deleteConfiguredConnection(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionDelete(args, extra)
  }

  // Enable configured connection (validate, provision, lock to active)
  async configuredConnectionEnable(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionEnable(args, extra)
  }

  // Check configured connection health (connectivity, auth, probe)
  async configuredConnectionCheck(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionCheck(args, extra)
  }

  // Refresh discovered resources (e.g. Google spreadsheets and tabs)
  async configuredConnectionRefreshDiscovery(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionRefreshDiscovery(args, extra)
  }

  // Get the column headers of a Google Sheet tab
  async configuredConnectionSheetColumns(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionSheetColumns(args, extra)
  }

  // Get the worksheets of a Google spreadsheet
  async configuredConnectionSheetTabs(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionSheetTabs(args, extra)
  }

  // Get the upcoming events of a Google calendar
  async configuredConnectionCalendarEvents(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    args.connectionID = await this.resolveRef('configuredConnection', args.connectionID, args)
    return this.SystemAPI.configuredConnectionCalendarEvents(args, extra)
  }

  // List available MCP tools
  mcpListTools(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.mcpListTools(extra)
  }

  // Check SMTP server configuration settings
  smtpConfigurationCheckerCheck(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.smtpConfigurationCheckerCheck(args, extra)
  }

  // List agents
  // Mirrors SystemAPI.agentList.
  findAgents(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<ListResponse<Agent[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.agentList(args, extra).then(r => castSet(r, v => new Agent(v)))
  }

  // Create agent
  // Mirrors SystemAPI.agentCreate.
  createAgent(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Agent> {
    const args = argsOf(a)
    return this.SystemAPI.agentCreate(args, extra).then(r => new Agent(r))
  }

  // Read agent details
  // Mirrors SystemAPI.agentRead.
  async findAgentByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Agent> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentRead(args, extra).then(r => new Agent(r))
  }

  // List the chatbots, workflows, TAQs and pages that use the agent
  async agentUsage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentUsage(args, extra)
  }

  // Tokens the agent's model calls used over a range, in total, per bucket, by model and by conversation
  async agentTokenUsage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentTokenUsage(args, extra)
  }

  // List what checks the agent's turns, the platform's input screening and its project's runtime enforcements
  async agentSafety(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentSafety(args, extra)
  }

  // Update agent details
  // Mirrors SystemAPI.agentUpdate.
  async updateAgent(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Agent> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentUpdate(args, extra).then(r => new Agent(r))
  }

  // Delete agent
  // Mirrors SystemAPI.agentDelete.
  async deleteAgent(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentDelete(args, extra)
  }

  // Undelete agent
  // Mirrors SystemAPI.agentUndelete.
  async undeleteAgent(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentUndelete(args, extra)
  }

  // Execute agent
  async agentExec(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentExec(args, extra)
  }

  // Upload a file to send to the agent with the caller's next message
  async agentFileUpload(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentFileUpload(args, extra)
  }

  // Take back a file the caller uploaded to the agent and has not sent
  async agentFileDiscard(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.agentFileDiscard(args, extra)
  }

  // Execute agent, streaming the run as server-sent events
  async agentExecStream(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'agentID')
    args.agentID = await this.resolveRef('agent', args.agentID, args)
    return this.SystemAPI.agentExecStream(args, extra)
  }

  // Tokens used through each LLM provider the caller can update, over a range
  llmProviderTokenUsageTotals(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.llmProviderTokenUsageTotals(args, extra)
  }

  // Tokens the model calls through the provider used over a range, in total, per bucket, by model and by agent
  async llmProviderTokenUsage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderTokenUsage(args, extra)
  }

  // List LLM providers
  // Mirrors SystemAPI.llmProviderList.
  findLlmProviders(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<LlmProvider[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.llmProviderList(args, extra).then(r =>
      castSet(r, v => new LlmProvider(v)),
    )
  }

  // Create LLM provider
  // Mirrors SystemAPI.llmProviderCreate.
  createLlmProvider(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<LlmProvider> {
    const args = argsOf(a)
    return this.SystemAPI.llmProviderCreate(args, extra).then(r => new LlmProvider(r))
  }

  // Read LLM provider
  // Mirrors SystemAPI.llmProviderRead.
  async findLlmProviderByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<LlmProvider> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderRead(args, extra).then(r => new LlmProvider(r))
  }

  // Update LLM provider
  // Mirrors SystemAPI.llmProviderUpdate.
  async updateLlmProvider(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<LlmProvider> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderUpdate(args, extra).then(r => new LlmProvider(r))
  }

  // Delete LLM provider
  // Mirrors SystemAPI.llmProviderDelete.
  async deleteLlmProvider(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderDelete(args, extra)
  }

  // List available models for an LLM provider
  async llmProviderModels(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderModels(args, extra)
  }

  // Validate LLM provider connection
  async llmProviderValidate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'llmProviderID')
    args.llmProviderID = await this.resolveRef('llmProvider', args.llmProviderID, args)
    return this.SystemAPI.llmProviderValidate(args, extra)
  }

  // List knowledge bases
  // Mirrors SystemAPI.knowledgeBaseList.
  findKnowledgeBases(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.knowledgeBaseList(args, extra)
  }

  // Create knowledge base
  // Mirrors SystemAPI.knowledgeBaseCreate.
  createKnowledgeBase(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.knowledgeBaseCreate(args, extra)
  }

  // Read knowledge base
  // Mirrors SystemAPI.knowledgeBaseRead.
  async findKnowledgeBaseByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseRead(args, extra)
  }

  // Update knowledge base
  // Mirrors SystemAPI.knowledgeBaseUpdate.
  async updateKnowledgeBase(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseUpdate(args, extra)
  }

  // Delete knowledge base
  // Mirrors SystemAPI.knowledgeBaseDelete.
  async deleteKnowledgeBase(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseDelete(args, extra)
  }

  // Undelete knowledge base
  // Mirrors SystemAPI.knowledgeBaseUndelete.
  async undeleteKnowledgeBase(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseUndelete(args, extra)
  }

  // List the files and web pages a knowledge base searches
  async knowledgeBaseSources(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSources(args, extra)
  }

  // Add a file to a knowledge base
  async knowledgeBaseSourceUpload(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSourceUpload(args, extra)
  }

  // Add a web page to a knowledge base
  async knowledgeBaseSourceAddUrl(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSourceAddUrl(args, extra)
  }

  // Read a knowledge source again
  async knowledgeBaseSourceRefresh(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSourceRefresh(args, extra)
  }

  // Remove a file or web page from a knowledge base
  async knowledgeBaseSourceDelete(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSourceDelete(args, extra)
  }

  // Search a knowledge base the way its agents do
  async knowledgeBaseSearch(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'knowledgeBaseID')
    args.knowledgeBaseID = await this.resolveRef('knowledgeBase', args.knowledgeBaseID, args)
    return this.SystemAPI.knowledgeBaseSearch(args, extra)
  }

  // List labels in the catalogue
  // Mirrors SystemAPI.labelDefinitionList.
  findLabelDefinitions(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.labelDefinitionList(args, extra)
  }

  // Create label
  // Mirrors SystemAPI.labelDefinitionCreate.
  createLabelDefinition(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.labelDefinitionCreate(args, extra)
  }

  // Read label
  // Mirrors SystemAPI.labelDefinitionRead.
  async findLabelDefinitionByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'labelDefinitionID')
    args.labelDefinitionID = await this.resolveRef('labelDefinition', args.labelDefinitionID, args)
    return this.SystemAPI.labelDefinitionRead(args, extra)
  }

  // Update label
  // Mirrors SystemAPI.labelDefinitionUpdate.
  async updateLabelDefinition(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'labelDefinitionID')
    args.labelDefinitionID = await this.resolveRef('labelDefinition', args.labelDefinitionID, args)
    return this.SystemAPI.labelDefinitionUpdate(args, extra)
  }

  // Delete label
  // Mirrors SystemAPI.labelDefinitionDelete.
  async deleteLabelDefinition(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'labelDefinitionID')
    args.labelDefinitionID = await this.resolveRef('labelDefinition', args.labelDefinitionID, args)
    return this.SystemAPI.labelDefinitionDelete(args, extra)
  }

  // List AI conversations
  // Mirrors SystemAPI.aiConversationList.
  findAiConversations(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.aiConversationList(args, extra)
  }

  // List who started an agent's conversations, for its History filter
  aiConversationStarters(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.aiConversationStarters(args, extra)
  }

  // Name the @Human links an assistant's reply holds, as the caller may see them
  aiConversationLinks(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.aiConversationLinks(args, extra)
  }

  // Read AI conversation details
  // Mirrors SystemAPI.aiConversationRead.
  async findAiConversationByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationRead(args, extra)
  }

  // Delete AI conversation
  // Mirrors SystemAPI.aiConversationDelete.
  async deleteAiConversation(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationDelete(args, extra)
  }

  // Serve a file sent in the conversation, to the person who started it
  async aiConversationFileOriginal(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.aiConversationFileOriginal(args, extra)
  }

  // Undelete AI conversation
  // Mirrors SystemAPI.aiConversationUndelete.
  async undeleteAiConversation(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationUndelete(args, extra)
  }

  // Continue AI conversation
  async aiConversationContinue(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationContinue(args, extra)
  }

  // List the caller's agent runs that are still going
  aiConversationRunning(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.aiConversationRunning(extra)
  }

  // Follow a running agent run as server-sent events, from its start
  async aiConversationStream(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationStream(args, extra)
  }

  // Stop the agent run going on in a conversation
  async aiConversationStop(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'aiConversationID')
    args.aiConversationID = await this.resolveRef('aiConversation', args.aiConversationID, args)
    return this.SystemAPI.aiConversationStop(args, extra)
  }

  // List the rooms and private conversations the caller is in, most recently active first
  chatRoomList(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.chatRoomList(extra)
  }

  // Start a room, or open the private conversation with these people
  chatRoomCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chatRoomCreate(args, extra)
  }

  // Read a room the caller is in
  async chatRoomRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatRoomRead(args, extra)
  }

  // Rename a room
  async chatRoomUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatRoomUpdate(args, extra)
  }

  // Set which assistant answers @Human in a room, and how many earlier messages it is given
  async chatRoomAssistant(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatRoomAssistant(args, extra)
  }

  // Add a person to a room
  async chatMemberAdd(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMemberAdd(args, extra)
  }

  // Remove a person from a room, or leave it
  async chatMemberRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.chatMemberRemove(args, extra)
  }

  // Make a person in a room an owner, a moderator or a member
  async chatMemberRole(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.chatMemberRole(args, extra)
  }

  // Choose how loudly a room reaches the caller, and whether its bells are also emailed
  async chatNotifications(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatNotifications(args, extra)
  }

  // Show a room as unread to the caller until they open it again
  async chatMarkUnread(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMarkUnread(args, extra)
  }

  // Take a private conversation out of the caller's list until someone writes in it or the caller starts it again
  async chatClose(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatClose(args, extra)
  }

  // List a room's messages, newest first
  async chatMessageList(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMessageList(args, extra)
  }

  // Post a message to a room
  async chatMessageCreate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMessageCreate(args, extra)
  }

  // Edit a message the caller wrote
  async chatMessageUpdate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMessageUpdate(args, extra)
  }

  // Delete a message the caller wrote; its place in the room stays, without its text
  async chatMessageDelete(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatMessageDelete(args, extra)
  }

  // Upload a file to send with the caller's next message in a room
  async chatAttachmentUpload(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAttachmentUpload(args, extra)
  }

  // Take back a file the caller uploaded and has not sent
  async chatAttachmentDiscard(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.chatAttachmentDiscard(args, extra)
  }

  // Serve a file sent in a room the caller is in
  async chatAttachmentOriginal(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.chatAttachmentOriginal(args, extra)
  }

  // Serve the preview of a picture sent in a room the caller is in
  async chatAttachmentPreview(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.chatAttachmentPreview(args, extra)
  }

  // Put an emoji on a message; once per person and emoji
  async chatReactionAdd(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatReactionAdd(args, extra)
  }

  // Take the caller's emoji off a message
  async chatReactionRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatReactionRemove(args, extra)
  }

  // Mark a room read up to a message
  // Mirrors SystemAPI.chatRead.
  async findChatByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatRead(args, extra)
  }

  // Count the caller's unread messages across all rooms
  chatUnread(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.chatUnread(extra)
  }

  // Name the @Human links a message holds, as the caller may see them
  chatLinks(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chatLinks(args, extra)
  }

  // Count the instance's conversations, active people, messages and files
  chatAdminOverview(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.chatAdminOverview(extra)
  }

  // List every room and private conversation, without a word of what they say
  chatAdminRoomList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chatAdminRoomList(args, extra)
  }

  // Read a room or private conversation and its people
  async chatAdminRoomRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomRead(args, extra)
  }

  // What was done to a room or private conversation, without its messages, reactions or uploads
  async chatAdminRoomHistory(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomHistory(args, extra)
  }

  // Rename a room, set its topic and its tile
  async chatAdminRoomUpdate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomUpdate(args, extra)
  }

  // Set which assistant answers @Human in a room, and how many earlier messages it is given
  async chatAdminRoomAssistant(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomAssistant(args, extra)
  }

  // Add a person to a room
  async chatAdminMemberAdd(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminMemberAdd(args, extra)
  }

  // Remove a person from a room
  async chatAdminMemberRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.chatAdminMemberRemove(args, extra)
  }

  // Make a person in a room an owner, a moderator or a member
  async chatAdminMemberRole(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.chatAdminMemberRole(args, extra)
  }

  // Delete a room or private conversation; its people no longer see it, and it can be restored
  async chatAdminRoomDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomDelete(args, extra)
  }

  // Restore a deleted room or private conversation
  async chatAdminRoomUndelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomUndelete(args, extra)
  }

  // Erase a deleted room or private conversation for good, with its messages, emoji and files
  async chatAdminRoomPurge(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'roomID')
    args.roomID = await this.resolveRef('chat', args.roomID, args)
    return this.SystemAPI.chatAdminRoomPurge(args, extra)
  }

  // List every file sent or uploaded in Messaging, without its name or contents
  chatAdminFileList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.chatAdminFileList(args, extra)
  }

  // Delete a file; the message it was sent with says it was removed by an administrator
  async chatAdminFileDelete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'attachmentID')
    args.attachmentID = await this.resolveRef('attachment', args.attachmentID, args)
    return this.SystemAPI.chatAdminFileDelete(args, extra)
  }

  // List chatbots
  // Mirrors SystemAPI.chatbotList.
  findChatbots(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<ListResponse<Chatbot[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.chatbotList(args, extra).then(r => castSet(r, v => new Chatbot(v)))
  }

  // Create chatbot
  // Mirrors SystemAPI.chatbotCreate.
  createChatbot(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Chatbot> {
    const args = argsOf(a)
    return this.SystemAPI.chatbotCreate(args, extra).then(r => new Chatbot(r))
  }

  // Read chatbot details
  // Mirrors SystemAPI.chatbotRead.
  async findChatbotByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Chatbot> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotRead(args, extra).then(r => new Chatbot(r))
  }

  // Update chatbot details
  // Mirrors SystemAPI.chatbotUpdate.
  async updateChatbot(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Chatbot> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotUpdate(args, extra).then(r => new Chatbot(r))
  }

  // Delete chatbot
  // Mirrors SystemAPI.chatbotDelete.
  async deleteChatbot(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotDelete(args, extra)
  }

  // Undelete chatbot
  // Mirrors SystemAPI.chatbotUndelete.
  async undeleteChatbot(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotUndelete(args, extra)
  }

  // Regenerate chatbot widget key
  async chatbotRegenerateWidgetKey(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotRegenerateWidgetKey(args, extra)
  }

  // Upload chatbot asset
  async chatbotUploadAsset(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'chatbotID')
    args.chatbotID = await this.resolveRef('chatbot', args.chatbotID, args)
    return this.SystemAPI.chatbotUploadAsset(args, extra)
  }

  // List sessions (widget + preview, aggregated)
  // Mirrors SystemAPI.chatbotSessionList.
  findChatbotSessions(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<ChatbotSession[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.chatbotSessionList(args, extra).then(r =>
      castSet(r, v => new ChatbotSession(v)),
    )
  }

  // Read session with steps
  // Mirrors SystemAPI.chatbotSessionRead.
  async findChatbotSessionByID(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ChatbotSession> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionRead(args, extra).then(r => new ChatbotSession(r))
  }

  // Force-advance session step (admin)
  async chatbotSessionAdvanceStep(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionAdvanceStep(args, extra)
  }

  // Close session (admin)
  async chatbotSessionClose(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionClose(args, extra)
  }

  // Accept pending handoff
  async chatbotSessionHandoffAccept(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionHandoffAccept(args, extra)
  }

  // Send operator message
  async chatbotSessionOperatorMessage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionOperatorMessage(args, extra)
  }

  // Complete handoff
  async chatbotSessionHandoffComplete(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionHandoffComplete(args, extra)
  }

  // SSE stream of session events
  async chatbotSessionStream(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    args.sessionID = await this.resolveRef('chatbotSession', args.sessionID, args)
    return this.SystemAPI.chatbotSessionStream(args, extra)
  }

  // List projects
  // Mirrors SystemAPI.projectList.
  findProjects(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<ListResponse<Project[], KV>> {
    const args = argsOf(a)
    return this.SystemAPI.projectList(args, extra).then(r => castSet(r, v => new Project(v)))
  }

  // Create project
  // Mirrors SystemAPI.projectCreate.
  createProject(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<Project> {
    const args = argsOf(a)
    return this.SystemAPI.projectCreate(args, extra).then(r => new Project(r))
  }

  // Read project details
  // Mirrors SystemAPI.projectRead.
  async findProjectByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Project> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRead(args, extra).then(r => new Project(r))
  }

  // Update project details
  // Mirrors SystemAPI.projectUpdate.
  async updateProject(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<Project> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectUpdate(args, extra).then(r => new Project(r))
  }

  // Remove project
  // Mirrors SystemAPI.projectDelete.
  async deleteProject(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectDelete(args, extra)
  }

  // Undelete project
  // Mirrors SystemAPI.projectUndelete.
  async undeleteProject(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectUndelete(args, extra)
  }

  // Archive project
  async projectArchive(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectArchive(args, extra)
  }

  // Restore an archived project
  async projectUnarchive(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectUnarchive(args, extra)
  }

  // List project members
  async projectListMembers(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListMembers(args, extra)
  }

  // Add project member
  async projectAddMember(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectAddMember(args, extra)
  }

  // Remove project member, or one of their roles
  async projectRemoveMember(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.projectRemoveMember(args, extra)
  }

  // List project roles with their capabilities and holders
  async projectListRoles(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListRoles(args, extra)
  }

  // Set the capabilities of a project role
  async projectUpdateRole(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectUpdateRole(args, extra)
  }

  // Reset the capabilities of a project role to its defaults
  async projectResetRole(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectResetRole(args, extra)
  }

  // List the installed connectors and whether each is permitted in the project
  async projectListConnections(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListConnections(args, extra)
  }

  // Set which installed connectors the project may use
  async projectSetConnections(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSetConnections(args, extra)
  }

  // List the active LLM providers and whether each is permitted in the project
  async projectListAiProviders(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListAiProviders(args, extra)
  }

  // Set which LLM providers the project's agents may run on, and the default
  async projectSetAiProviders(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSetAiProviders(args, extra)
  }

  // Read the infrastructure the project declares and where its backups are held
  async projectGetInfrastructure(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectGetInfrastructure(args, extra)
  }

  // Set the infrastructure the project declares and where its backups are held
  async projectSetInfrastructure(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSetInfrastructure(args, extra)
  }

  // List the privacy notice acceptances recorded on the project, every version's
  async projectListPrivacyNotices(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListPrivacyNotices(args, extra)
  }

  // Record on a user's behalf that they accepted the current privacy notice version, or withdraw that record
  async projectSetPrivacyNotice(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.projectSetPrivacyNotice(args, extra)
  }

  // Read the project's privacy notice, its current version, its draft and every version
  async projectPrivacyNotice(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPrivacyNotice(args, extra)
  }

  // Save the draft of the next privacy notice version, starting one when there is none
  async projectSavePrivacyNoticeDraft(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSavePrivacyNoticeDraft(args, extra)
  }

  // Publish the draft privacy notice version, making it the one end-users accept
  async projectPublishPrivacyNotice(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPublishPrivacyNotice(args, extra)
  }

  // Whether the caller, as an end-user of the project, has to accept the current privacy notice version
  async projectPrivacyNoticeSelf(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPrivacyNoticeSelf(args, extra)
  }

  // Accept the current privacy notice version as the caller
  async projectAcceptPrivacyNotice(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectAcceptPrivacyNotice(args, extra)
  }

  // List the people added to the project's end-users, shared by every version
  async projectListEndUsers(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListEndUsers(args, extra)
  }

  // Add an existing platform user to the project's end-users, with no access
  async projectAddEndUser(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.projectAddEndUser(args, extra)
  }

  // Remove a person from the project's end-users, with every end-user role they hold and their place in a project user group
  async projectRemoveEndUser(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.projectRemoveEndUser(args, extra)
  }

  // Create a platform user in the default user group and add them to the project's end-users
  async projectCreateEndUser(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectCreateEndUser(args, extra)
  }

  // Get project resource graph
  async projectGraph(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectGraph(args, extra)
  }

  // Create a draft revision of the project
  async projectCreateRevision(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectCreateRevision(args, extra)
  }

  // Delete a draft version of the project, or the whole project when it is the only version
  async projectDeleteVersion(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectDeleteVersion(args, extra)
  }

  // Export this version of the project as a package
  async projectExportPackage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectExportPackage(args, extra)
  }

  // Export this version of the project as a bundle, a .zip of the package and the files it reads
  async projectExportPackageBundle(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectExportPackageBundle(args, extra)
  }

  // Report what installing a project package on this instance needs
  projectCheckPackage(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectCheckPackage(args, extra)
  }

  // Install a project package as a draft project, or as a draft version of a project
  projectInstallPackage(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectInstallPackage(args, extra)
  }

  // Report what installing an uploaded project bundle on this instance needs
  projectCheckPackageBundle(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectCheckPackageBundle(args, extra)
  }

  // Install an uploaded project bundle as a draft project, or as a draft version of a project
  projectInstallPackageBundle(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectInstallPackageBundle(args, extra)
  }

  // List project revisions
  async projectListRevisions(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectListRevisions(args, extra)
  }

  // List a version's approval gates, their state and the requests raised against them
  async projectGates(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectGates(args, extra)
  }

  // List the configuration changes recorded against a project version, newest first
  async projectChangelog(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectChangelog(args, extra)
  }

  // List what was recorded against a project version, newest first, reads left out
  async projectEventLog(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectEventLog(args, extra)
  }

  // Read one event's chain of cause and effect as the caller's event log shows it, what it does not show as blanks
  async projectEventChain(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectEventChain(args, extra)
  }

  // Count what was recorded against a project version, by day, as the event log lists it
  async projectEventLogCounts(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectEventLogCounts(args, extra)
  }

  // List the MCP sessions that called tools in the project, newest first
  async projectMcpSessions(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMcpSessions(args, extra)
  }

  // List the people and MCP clients of the project's MCP sessions, for its filters
  async projectMcpSessionFacets(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMcpSessionFacets(args, extra)
  }

  // Read one MCP session as the project's history shows it, its tool calls and what it changed
  async projectMcpSession(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMcpSession(args, extra)
  }

  // List the gate requests the caller may see, on one version or every version of the project
  async projectApprovals(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectApprovals(args, extra)
  }

  // Set the approval gates of a draft version
  async projectUpdateGates(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectUpdateGates(args, extra)
  }

  // Ask for sign-off on one approval gate of a draft version
  async projectRaiseGateRequest(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRaiseGateRequest(args, extra)
  }

  // Sign an open gate request for every named role the caller holds
  async projectSignGateRequest(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectSignGateRequest(args, extra)
  }

  // Send an open gate request back to its requester
  async projectSendBackGateRequest(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectSendBackGateRequest(args, extra)
  }

  // Compute deployment plan (diff, risk, suggested mapping) for a draft revision
  async projectGetDeploymentPlan(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectGetDeploymentPlan(args, extra)
  }

  // Publish a draft project
  async projectPublish(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPublish(args, extra)
  }

  // List AI systems
  // Mirrors SystemAPI.projectAiSystemList.
  async findProjectAiSystems(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ListResponse<ProjectAiSystem[], KV>> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectAiSystemList(args, extra).then(r =>
      castSet(r, v => new ProjectAiSystem(v)),
    )
  }

  // Create AI system
  // Mirrors SystemAPI.projectAiSystemCreate.
  async createProjectAiSystem(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ProjectAiSystem> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectAiSystemCreate(args, extra).then(r => new ProjectAiSystem(r))
  }

  // Read AI system
  // Mirrors SystemAPI.projectAiSystemRead.
  async findProjectAiSystemByID(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ProjectAiSystem> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectAiSystemID = await this.resolveRef('projectAiSystem', args.projectAiSystemID, args)
    return this.SystemAPI.projectAiSystemRead(args, extra).then(r => new ProjectAiSystem(r))
  }

  // Update AI system
  // Mirrors SystemAPI.projectAiSystemUpdate.
  async updateProjectAiSystem(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<ProjectAiSystem> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectAiSystemID = await this.resolveRef('projectAiSystem', args.projectAiSystemID, args)
    return this.SystemAPI.projectAiSystemUpdate(args, extra).then(r => new ProjectAiSystem(r))
  }

  // Delete AI system
  // Mirrors SystemAPI.projectAiSystemDelete.
  async deleteProjectAiSystem(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectAiSystemID = await this.resolveRef('projectAiSystem', args.projectAiSystemID, args)
    return this.SystemAPI.projectAiSystemDelete(args, extra)
  }

  // Add resource to AI system
  async projectAiSystemEntryAdd(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectAiSystemID = await this.resolveRef('projectAiSystem', args.projectAiSystemID, args)
    return this.SystemAPI.projectAiSystemEntryAdd(args, extra)
  }

  // Remove resource from AI system
  async projectAiSystemEntryRemove(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectAiSystemID = await this.resolveRef('projectAiSystem', args.projectAiSystemID, args)
    return this.SystemAPI.projectAiSystemEntryRemove(args, extra)
  }

  // List FRIA risk scenarios
  // Mirrors SystemAPI.projectFriaScenarioList.
  async findProjectFriaScenarios(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectFriaScenarioList(args, extra)
  }

  // Create FRIA risk scenario
  // Mirrors SystemAPI.projectFriaScenarioCreate.
  async createProjectFriaScenario(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectFriaScenarioCreate(args, extra)
  }

  // Read FRIA risk scenario
  // Mirrors SystemAPI.projectFriaScenarioRead.
  async findProjectFriaScenarioByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectFriaScenarioID = await this.resolveRef(
      'projectFriaScenario',
      args.projectFriaScenarioID,
      args,
    )
    return this.SystemAPI.projectFriaScenarioRead(args, extra)
  }

  // Update FRIA risk scenario
  // Mirrors SystemAPI.projectFriaScenarioUpdate.
  async updateProjectFriaScenario(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectFriaScenarioID = await this.resolveRef(
      'projectFriaScenario',
      args.projectFriaScenarioID,
      args,
    )
    return this.SystemAPI.projectFriaScenarioUpdate(args, extra)
  }

  // Delete FRIA risk scenario
  // Mirrors SystemAPI.projectFriaScenarioDelete.
  async deleteProjectFriaScenario(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectFriaScenarioID = await this.resolveRef(
      'projectFriaScenario',
      args.projectFriaScenarioID,
      args,
    )
    return this.SystemAPI.projectFriaScenarioDelete(args, extra)
  }

  // List policies
  // Mirrors SystemAPI.projectPolicyList.
  async findProjectPolicies(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPolicyList(args, extra)
  }

  // Create policy
  // Mirrors SystemAPI.projectPolicyCreate.
  async createProjectPolicy(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPolicyCreate(args, extra)
  }

  // Read policy
  // Mirrors SystemAPI.projectPolicyRead.
  async findProjectPolicyByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPolicyID = await this.resolveRef('projectPolicy', args.projectPolicyID, args)
    return this.SystemAPI.projectPolicyRead(args, extra)
  }

  // Update policy
  // Mirrors SystemAPI.projectPolicyUpdate.
  async updateProjectPolicy(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPolicyID = await this.resolveRef('projectPolicy', args.projectPolicyID, args)
    return this.SystemAPI.projectPolicyUpdate(args, extra)
  }

  // Delete policy
  // Mirrors SystemAPI.projectPolicyDelete.
  async deleteProjectPolicy(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPolicyID = await this.resolveRef('projectPolicy', args.projectPolicyID, args)
    return this.SystemAPI.projectPolicyDelete(args, extra)
  }

  // List sensitive data register entries
  // Mirrors SystemAPI.projectSensitiveDataList.
  async findProjectSensitiveDatas(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSensitiveDataList(args, extra)
  }

  // Create sensitive data register entry
  // Mirrors SystemAPI.projectSensitiveDataCreate.
  async createProjectSensitiveData(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSensitiveDataCreate(args, extra)
  }

  // Read sensitive data register entry
  // Mirrors SystemAPI.projectSensitiveDataRead.
  async findProjectSensitiveDataByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectSensitiveDataID = await this.resolveRef(
      'projectSensitiveData',
      args.projectSensitiveDataID,
      args,
    )
    return this.SystemAPI.projectSensitiveDataRead(args, extra)
  }

  // Update sensitive data register entry
  // Mirrors SystemAPI.projectSensitiveDataUpdate.
  async updateProjectSensitiveData(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectSensitiveDataID = await this.resolveRef(
      'projectSensitiveData',
      args.projectSensitiveDataID,
      args,
    )
    return this.SystemAPI.projectSensitiveDataUpdate(args, extra)
  }

  // Delete sensitive data register entry
  // Mirrors SystemAPI.projectSensitiveDataDelete.
  async deleteProjectSensitiveData(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectSensitiveDataID = await this.resolveRef(
      'projectSensitiveData',
      args.projectSensitiveDataID,
      args,
    )
    return this.SystemAPI.projectSensitiveDataDelete(args, extra)
  }

  // List external forms
  // Mirrors SystemAPI.projectExternalFormList.
  async findProjectExternalForms(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectExternalFormList(args, extra)
  }

  // Create external form
  // Mirrors SystemAPI.projectExternalFormCreate.
  async createProjectExternalForm(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectExternalFormCreate(args, extra)
  }

  // Read external form
  // Mirrors SystemAPI.projectExternalFormRead.
  async findProjectExternalFormByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectExternalFormID = await this.resolveRef(
      'projectExternalForm',
      args.projectExternalFormID,
      args,
    )
    return this.SystemAPI.projectExternalFormRead(args, extra)
  }

  // Update external form
  // Mirrors SystemAPI.projectExternalFormUpdate.
  async updateProjectExternalForm(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectExternalFormID = await this.resolveRef(
      'projectExternalForm',
      args.projectExternalFormID,
      args,
    )
    return this.SystemAPI.projectExternalFormUpdate(args, extra)
  }

  // Delete external form
  // Mirrors SystemAPI.projectExternalFormDelete.
  async deleteProjectExternalForm(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectExternalFormID = await this.resolveRef(
      'projectExternalForm',
      args.projectExternalFormID,
      args,
    )
    return this.SystemAPI.projectExternalFormDelete(args, extra)
  }

  // List progressive web apps
  // Mirrors SystemAPI.projectPwaList.
  async findProjectPwas(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPwaList(args, extra)
  }

  // Create progressive web app
  // Mirrors SystemAPI.projectPwaCreate.
  async createProjectPwa(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectPwaCreate(args, extra)
  }

  // Read progressive web app
  // Mirrors SystemAPI.projectPwaRead.
  async findProjectPwaByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPwaID = await this.resolveRef('projectPwa', args.projectPwaID, args)
    return this.SystemAPI.projectPwaRead(args, extra)
  }

  // Update progressive web app
  // Mirrors SystemAPI.projectPwaUpdate.
  async updateProjectPwa(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPwaID = await this.resolveRef('projectPwa', args.projectPwaID, args)
    return this.SystemAPI.projectPwaUpdate(args, extra)
  }

  // Delete progressive web app
  // Mirrors SystemAPI.projectPwaDelete.
  async deleteProjectPwa(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectPwaID = await this.resolveRef('projectPwa', args.projectPwaID, args)
    return this.SystemAPI.projectPwaDelete(args, extra)
  }

  // List content delivery networks
  // Mirrors SystemAPI.projectCdnList.
  async findProjectCdns(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectCdnList(args, extra)
  }

  // Create content delivery network
  // Mirrors SystemAPI.projectCdnCreate.
  async createProjectCdn(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectCdnCreate(args, extra)
  }

  // Read content delivery network
  // Mirrors SystemAPI.projectCdnRead.
  async findProjectCdnByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectCdnID = await this.resolveRef('projectCdn', args.projectCdnID, args)
    return this.SystemAPI.projectCdnRead(args, extra)
  }

  // Update content delivery network
  // Mirrors SystemAPI.projectCdnUpdate.
  async updateProjectCdn(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectCdnID = await this.resolveRef('projectCdn', args.projectCdnID, args)
    return this.SystemAPI.projectCdnUpdate(args, extra)
  }

  // Delete content delivery network
  // Mirrors SystemAPI.projectCdnDelete.
  async deleteProjectCdn(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectCdnID = await this.resolveRef('projectCdn', args.projectCdnID, args)
    return this.SystemAPI.projectCdnDelete(args, extra)
  }

  // Switch cdnjs, the platform's default CDN, on or off for a project version
  async projectCdnCdnjs(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectCdnCdnjs(args, extra)
  }

  // List DPIA processes
  // Mirrors SystemAPI.projectDpiaList.
  async findProjectDpias(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectDpiaList(args, extra)
  }

  // Create DPIA process
  // Mirrors SystemAPI.projectDpiaCreate.
  async createProjectDpia(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectDpiaCreate(args, extra)
  }

  // Read DPIA process
  // Mirrors SystemAPI.projectDpiaRead.
  async findProjectDpiaByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectDpiaID = await this.resolveRef('projectDpia', args.projectDpiaID, args)
    return this.SystemAPI.projectDpiaRead(args, extra)
  }

  // Update DPIA process
  // Mirrors SystemAPI.projectDpiaUpdate.
  async updateProjectDpia(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectDpiaID = await this.resolveRef('projectDpia', args.projectDpiaID, args)
    return this.SystemAPI.projectDpiaUpdate(args, extra)
  }

  // Delete DPIA process
  // Mirrors SystemAPI.projectDpiaDelete.
  async deleteProjectDpia(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectDpiaID = await this.resolveRef('projectDpia', args.projectDpiaID, args)
    return this.SystemAPI.projectDpiaDelete(args, extra)
  }

  // List knowledge register entries
  // Mirrors SystemAPI.projectKnowledgeRegisterList.
  async findProjectKnowledgeRegisters(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectKnowledgeRegisterList(args, extra)
  }

  // Create knowledge register entry
  // Mirrors SystemAPI.projectKnowledgeRegisterCreate.
  async createProjectKnowledgeRegister(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectKnowledgeRegisterCreate(args, extra)
  }

  // Read knowledge register entry
  // Mirrors SystemAPI.projectKnowledgeRegisterRead.
  async findProjectKnowledgeRegisterByID(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectKnowledgeRegisterID = await this.resolveRef(
      'projectKnowledgeRegister',
      args.projectKnowledgeRegisterID,
      args,
    )
    return this.SystemAPI.projectKnowledgeRegisterRead(args, extra)
  }

  // Update knowledge register entry
  // Mirrors SystemAPI.projectKnowledgeRegisterUpdate.
  async updateProjectKnowledgeRegister(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectKnowledgeRegisterID = await this.resolveRef(
      'projectKnowledgeRegister',
      args.projectKnowledgeRegisterID,
      args,
    )
    return this.SystemAPI.projectKnowledgeRegisterUpdate(args, extra)
  }

  // Delete knowledge register entry
  // Mirrors SystemAPI.projectKnowledgeRegisterDelete.
  async deleteProjectKnowledgeRegister(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectKnowledgeRegisterID = await this.resolveRef(
      'projectKnowledgeRegister',
      args.projectKnowledgeRegisterID,
      args,
    )
    return this.SystemAPI.projectKnowledgeRegisterDelete(args, extra)
  }

  // List runtime enforcements
  // Mirrors SystemAPI.projectRuntimeEnforcementList.
  async findProjectRuntimeEnforcements(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRuntimeEnforcementList(args, extra)
  }

  // Create runtime enforcement
  // Mirrors SystemAPI.projectRuntimeEnforcementCreate.
  async createProjectRuntimeEnforcement(
    a: IdArgs = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRuntimeEnforcementCreate(args, extra)
  }

  // Read runtime enforcement
  // Mirrors SystemAPI.projectRuntimeEnforcementRead.
  async findProjectRuntimeEnforcementByID(
    a: Args = {},
    extra: AxiosRequestConfig = {},
  ): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRuntimeEnforcementID = await this.resolveRef(
      'projectRuntimeEnforcement',
      args.projectRuntimeEnforcementID,
      args,
    )
    return this.SystemAPI.projectRuntimeEnforcementRead(args, extra)
  }

  // Update runtime enforcement
  // Mirrors SystemAPI.projectRuntimeEnforcementUpdate.
  async updateProjectRuntimeEnforcement(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRuntimeEnforcementID = await this.resolveRef(
      'projectRuntimeEnforcement',
      args.projectRuntimeEnforcementID,
      args,
    )
    return this.SystemAPI.projectRuntimeEnforcementUpdate(args, extra)
  }

  // Delete runtime enforcement
  // Mirrors SystemAPI.projectRuntimeEnforcementDelete.
  async deleteProjectRuntimeEnforcement(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRuntimeEnforcementID = await this.resolveRef(
      'projectRuntimeEnforcement',
      args.projectRuntimeEnforcementID,
      args,
    )
    return this.SystemAPI.projectRuntimeEnforcementDelete(args, extra)
  }

  // List monitoring rules
  // Mirrors SystemAPI.projectMonitoringRuleList.
  async findProjectMonitoringRules(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMonitoringRuleList(args, extra)
  }

  // Events a rule step can watch
  async projectMonitoringRuleEvents(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMonitoringRuleEvents(args, extra)
  }

  // Create monitoring rule
  // Mirrors SystemAPI.projectMonitoringRuleCreate.
  async createProjectMonitoringRule(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectMonitoringRuleCreate(args, extra)
  }

  // Read monitoring rule
  // Mirrors SystemAPI.projectMonitoringRuleRead.
  async findProjectMonitoringRuleByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectMonitoringRuleID = await this.resolveRef(
      'projectMonitoringRule',
      args.projectMonitoringRuleID,
      args,
    )
    return this.SystemAPI.projectMonitoringRuleRead(args, extra)
  }

  // Update monitoring rule
  // Mirrors SystemAPI.projectMonitoringRuleUpdate.
  async updateProjectMonitoringRule(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectMonitoringRuleID = await this.resolveRef(
      'projectMonitoringRule',
      args.projectMonitoringRuleID,
      args,
    )
    return this.SystemAPI.projectMonitoringRuleUpdate(args, extra)
  }

  // Delete monitoring rule
  // Mirrors SystemAPI.projectMonitoringRuleDelete.
  async deleteProjectMonitoringRule(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectMonitoringRuleID = await this.resolveRef(
      'projectMonitoringRule',
      args.projectMonitoringRuleID,
      args,
    )
    return this.SystemAPI.projectMonitoringRuleDelete(args, extra)
  }

  // List a rule's firings, newest first
  async projectMonitoringRuleFirings(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectMonitoringRuleID = await this.resolveRef(
      'projectMonitoringRule',
      args.projectMonitoringRuleID,
      args,
    )
    return this.SystemAPI.projectMonitoringRuleFirings(args, extra)
  }

  // Read the events behind one firing
  async projectMonitoringRuleEvidence(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectMonitoringRuleID = await this.resolveRef(
      'projectMonitoringRule',
      args.projectMonitoringRuleID,
      args,
    )
    return this.SystemAPI.projectMonitoringRuleEvidence(args, extra)
  }

  // List requests
  // Mirrors SystemAPI.projectRequestList.
  async findProjectRequests(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRequestList(args, extra)
  }

  // Raise a request
  // Mirrors SystemAPI.projectRequestCreate.
  async createProjectRequest(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRequestCreate(args, extra)
  }

  // Read request
  // Mirrors SystemAPI.projectRequestRead.
  async findProjectRequestByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestRead(args, extra)
  }

  // Update request
  // Mirrors SystemAPI.projectRequestUpdate.
  async updateProjectRequest(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestUpdate(args, extra)
  }

  // Delete request
  // Mirrors SystemAPI.projectRequestDelete.
  async deleteProjectRequest(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestDelete(args, extra)
  }

  // Assign several requests at once, all or none; a new one becomes assigned
  async projectRequestAssign(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRequestAssign(args, extra)
  }

  // Confirm several requests awaiting triage at once, as they are filed, all or none
  async projectRequestTriage(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRequestTriage(args, extra)
  }

  // Ask the triage advisor again about a request awaiting triage; returns the request with what it said
  async projectRequestAdvise(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestAdvise(args, extra)
  }

  // What happened to the request, newest first: raised, saved (with what changed), carried over
  async projectRequestTimeline(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestTimeline(args, extra)
  }

  // Its collaborators and watchers, and the people who can read it and so may be added
  async projectRequestPeople(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestPeople(args, extra)
  }

  // Add a collaborator or watcher; watching it yourself needs read, anything else edit
  async projectRequestAddPerson(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestAddPerson(args, extra)
  }

  // Take a collaborator or watcher off; leaving it yourself needs read, anyone else edit
  async projectRequestRemovePerson(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.projectRequestRemovePerson(args, extra)
  }

  // Its team discussion, oldest first
  async projectRequestMessages(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestMessages(args, extra)
  }

  // Post to its team discussion; needs read. Mentioned readers are notified
  async projectRequestPostMessage(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestPostMessage(args, extra)
  }

  // Change a message; only its author may. The earlier body is kept
  async projectRequestEditMessage(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.requestID = await this.resolveRef('projectRequest', args.requestID, args)
    return this.SystemAPI.projectRequestEditMessage(args, extra)
  }

  // List submissions
  // Mirrors SystemAPI.projectSubmissionList.
  async findProjectSubmissions(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSubmissionList(args, extra)
  }

  // The obligations of a regime, each with how many of its rows a project can answer
  async projectSubmissionCatalogue(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSubmissionCatalogue(args, extra)
  }

  // Generate a submission: every row the project can answer is read from it
  // Mirrors SystemAPI.projectSubmissionCreate.
  async createProjectSubmission(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectSubmissionCreate(args, extra)
  }

  // Read submission
  // Mirrors SystemAPI.projectSubmissionRead.
  async findProjectSubmissionByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionRead(args, extra)
  }

  // Update its scope and deadline
  // Mirrors SystemAPI.projectSubmissionUpdate.
  async updateProjectSubmission(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionUpdate(args, extra)
  }

  // Read every row from the project again, keeping what people wrote
  async projectSubmissionRegenerate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionRegenerate(args, extra)
  }

  // Write the answer to one requirement, and accept it or take the acceptance back
  async projectSubmissionAnswer(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionAnswer(args, extra)
  }

  // Move it to its next status: to review, submitted, then acknowledged
  async projectSubmissionAdvance(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionAdvance(args, extra)
  }

  // The report as a PDF
  async projectSubmissionExport(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionExport(args, extra)
  }

  // Delete submission
  // Mirrors SystemAPI.projectSubmissionDelete.
  async deleteProjectSubmission(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.submissionID = await this.resolveRef('projectSubmission', args.submissionID, args)
    return this.SystemAPI.projectSubmissionDelete(args, extra)
  }

  // List requests across projects
  // Mirrors SystemAPI.projectRequestDeskList.
  findProjectRequestDesks(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectRequestDeskList(args, extra)
  }

  // List the gate requests the caller may see on every version of every project they may read
  projectRequestDeskApprovals(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.projectRequestDeskApprovals(extra)
  }

  // Count each queue's requests the caller may read: open, unassigned, near breach, breached, and of those resolved in the last 30 days how many met their service level
  projectRequestDeskOverview(extra: AxiosRequestConfig = {}): Promise<KV> {
    return this.SystemAPI.projectRequestDeskOverview(extra)
  }

  // Save the Service Desk settings with why they change; the change is logged with who made it and when, and a new warning share moves every open request's warning
  projectRequestDeskSettings(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.projectRequestDeskSettings(args, extra)
  }

  // List risk frameworks
  // Mirrors SystemAPI.projectRiskFrameworkList.
  async findProjectRiskFrameworks(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRiskFrameworkList(args, extra)
  }

  // Create risk framework
  // Mirrors SystemAPI.projectRiskFrameworkCreate.
  async createProjectRiskFramework(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'projectID')
    args.projectID = await this.resolveRef('project', args.projectID, args)
    return this.SystemAPI.projectRiskFrameworkCreate(args, extra)
  }

  // Read risk framework
  // Mirrors SystemAPI.projectRiskFrameworkRead.
  async findProjectRiskFrameworkByID(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRiskFrameworkID = await this.resolveRef(
      'projectRiskFramework',
      args.projectRiskFrameworkID,
      args,
    )
    return this.SystemAPI.projectRiskFrameworkRead(args, extra)
  }

  // Update risk framework
  // Mirrors SystemAPI.projectRiskFrameworkUpdate.
  async updateProjectRiskFramework(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRiskFrameworkID = await this.resolveRef(
      'projectRiskFramework',
      args.projectRiskFrameworkID,
      args,
    )
    return this.SystemAPI.projectRiskFrameworkUpdate(args, extra)
  }

  // Delete risk framework
  // Mirrors SystemAPI.projectRiskFrameworkDelete.
  async deleteProjectRiskFramework(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.projectID = await this.resolveRef('project', args.projectID, args)
    args.projectRiskFrameworkID = await this.resolveRef(
      'projectRiskFramework',
      args.projectRiskFrameworkID,
      args,
    )
    return this.SystemAPI.projectRiskFrameworkDelete(args, extra)
  }

  // Upload what is to be imported and open an import session on it; a bundle (.zip), a project package (.json), a namespace export (.zip of YAML) or a YAML file
  bundleImportUpload(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.bundleImportUpload(args, extra)
  }

  // Report what the import session would do to each namespace, module, page, chart, workflow and project, and why it would be refused; writes nothing
  bundleImportPlan(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    return this.SystemAPI.bundleImportPlan(args, extra)
  }

  // Run the import session; everything is checked first and nothing is written when anything refuses
  bundleImportApply(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    return this.SystemAPI.bundleImportApply(args, extra)
  }

  // Fetch an export by the link another instance gave and open an import session on it; only from a host this instance's promotion.fetch-hosts setting names
  bundleImportFetch(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.bundleImportFetch(args, extra)
  }

  // Close the import session and delete its upload
  bundleImportDiscard(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'sessionID')
    return this.SystemAPI.bundleImportDiscard(args, extra)
  }

  // Write an export as the caller and give a link another instance can fetch it by, once, within 15 minutes; the whole instance (what it holds outside projects and every live project) unless select names what goes in
  bundleExportLink(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.bundleExportLink(args, extra)
  }

  // List tenants
  // Mirrors SystemAPI.tenantList.
  findTenants(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.tenantList(args, extra)
  }

  // Create tenant
  // Mirrors SystemAPI.tenantCreate.
  createTenant(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.tenantCreate(args, extra)
  }

  // Read tenant details
  // Mirrors SystemAPI.tenantRead.
  async findTenantByID(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantRead(args, extra)
  }

  // Update tenant details
  // Mirrors SystemAPI.tenantUpdate.
  async updateTenant(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantUpdate(args, extra)
  }

  // Remove tenant
  // Mirrors SystemAPI.tenantDelete.
  async deleteTenant(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantDelete(args, extra)
  }

  // Undelete tenant
  // Mirrors SystemAPI.tenantUndelete.
  async undeleteTenant(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantUndelete(args, extra)
  }

  // Suspend tenant
  async tenantSuspend(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantSuspend(args, extra)
  }

  // Activate tenant
  async tenantActivate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantActivate(args, extra)
  }

  // Archive tenant
  async tenantArchive(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantArchive(args, extra)
  }

  // List tenant members
  async tenantListMembers(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantListMembers(args, extra)
  }

  // Invite tenant member
  async tenantAddMember(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'tenantID')
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    return this.SystemAPI.tenantAddMember(args, extra)
  }

  // Update tenant member
  async tenantUpdateMember(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.tenantUpdateMember(args, extra)
  }

  // Remove tenant member
  async tenantRemoveMember(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.tenantRemoveMember(args, extra)
  }

  // Suspend tenant member
  async tenantSuspendMember(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.tenantSuspendMember(args, extra)
  }

  // Activate tenant member
  async tenantActivateMember(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    args.tenantID = await this.resolveRef('tenant', args.tenantID, args)
    args.userID = await this.resolveRef('user', args.userID, args)
    return this.SystemAPI.tenantActivateMember(args, extra)
  }

  // List DML connections
  dmlConnectionList(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlConnectionList(args, extra)
  }

  // Create DML connection
  dmlConnectionCreate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlConnectionCreate(args, extra)
  }

  // Read DML connection
  dmlConnectionRead(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dmlConnectionRead(args, extra)
  }

  // List external models for a DML connection
  dmlConnectionModels(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dmlConnectionModels(args, extra)
  }

  // Create DML mapping
  dmlMappingCreate(a: IdArgs = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a, 'connectionID')
    return this.SystemAPI.dmlMappingCreate(args, extra)
  }

  // Read DML mapping
  dmlMappingRead(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlMappingRead(args, extra)
  }

  // Update DML mapping
  dmlMappingUpdate(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlMappingUpdate(args, extra)
  }

  // Delete DML mapping
  dmlMappingDelete(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlMappingDelete(args, extra)
  }

  // Start DML import run (applies schema then imports data)
  dmlImportRun(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlImportRun(args, extra)
  }

  // Read DML import run status
  dmlImportRunRead(a: Args = {}, extra: AxiosRequestConfig = {}): Promise<KV> {
    const args = argsOf(a)
    return this.SystemAPI.dmlImportRunRead(args, extra)
  }
}
