import type { Browser } from '@playwright/test'
import { type Api, contextAs, openApi } from '../../fixtures'

// A project's governance owner and builder, both no administrator, made
// through the e2e administrator's API with one password. Each user's ID goes
// into `userIDs` as soon as it exists, for `removeProject`.
export async function addOwnerAndBuilder(
  api: Api,
  projectID: string,
  { owner, builder, password }: { owner: string; builder: string; password: string },
  userIDs: string[],
) {
  const groups = await api.system('userGroupList', { limit: 1 })
  for (const [email, role] of [
    [owner, 'governance-owner'],
    [builder, 'builder'],
  ]) {
    const user = await api.system('userCreate', {
      email,
      name: email.split('@')[0],
      userGroupID: groups.set[0].userGroupID,
    })
    userIDs.push(user.userID)
    await api.system('userSetPassword', { userID: user.userID, password })
    await api.system('projectAddMember', { projectID, userID: user.userID, role })
  }
}

// Best-effort: an e2e- leftover is noise, not a failure.
export async function removeProject(api: Api, projectID: string, userIDs: string[]) {
  if (projectID) await api.system('projectDelete', { projectID }).catch(() => {})
  for (const userID of userIDs) await api.system('userDelete', { userID }).catch(() => {})
}

// Publishes a draft past its one gate: a new member holding the Data
// Protection Officer role raises Comply and the administrator signs it. The
// member's ID goes into `userIDs`, for `removeProject`.
export async function publishThroughOneGate(
  api: Api,
  browser: Browser,
  projectID: string,
  { email, password }: { email: string; password: string },
  userIDs: string[],
) {
  const groups = await api.system('userGroupList', { limit: 1 })
  const user = await api.system('userCreate', {
    email,
    name: email.split('@')[0],
    userGroupID: groups.set[0].userGroupID,
  })
  userIDs.push(user.userID)
  await api.system('projectAddMember', {
    projectID,
    userID: user.userID,
    role: 'data-protection-officer',
  })
  await api.system('userSetPassword', { userID: user.userID, password })
  await api.system('projectUpdateGates', { projectID, keys: ['comply'], quorum: 'one' })
  const context = await contextAs(browser, email, password)
  try {
    const raised = await (
      await openApi(context)
    ).system('projectRaiseGateRequest', { projectID, gate: 'comply', note: 'Ready' })
    const gate = raised.gates.find((g: any) => g.key === 'comply').request
    await api.system('projectSignGateRequest', { projectID, requestID: gate.id, note: 'Reviewed' })
  } finally {
    await context.close()
  }
  await api.system('projectPublish', { projectID, confirm: true })
}
