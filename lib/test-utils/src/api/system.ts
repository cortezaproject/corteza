import { vi } from 'vitest'
import type { MockFn } from './compose'

export type MockSystemAPI = {
  userList: MockFn
  userRead: MockFn
  userCreate: MockFn
  userUpdate: MockFn
  userDelete: MockFn
  roleList: MockFn
  roleRead: MockFn
  roleCreate: MockFn
  roleUpdate: MockFn
  roleDelete: MockFn
  roleMemberList: MockFn
  roleMemberAdd: MockFn
  roleMemberRemove: MockFn
  permissionsEffective: MockFn
  applicationList: MockFn
  applicationRead: MockFn
  authClientList: MockFn
  authClientRead: MockFn
  actionlogList: MockFn
  settingsList: MockFn
  settingsUpdate: MockFn
  projectList: MockFn
  projectRead: MockFn
  projectCreate: MockFn
  projectUpdate: MockFn
  projectListMembers: MockFn
  projectListRevisions: MockFn
  projectPolicyList: MockFn
  projectPolicyRead: MockFn
  projectPolicyCreate: MockFn
  projectPolicyUpdate: MockFn
  projectPolicyDelete: MockFn
  projectSensitiveDataList: MockFn
  projectSensitiveDataRead: MockFn
  projectSensitiveDataCreate: MockFn
  projectSensitiveDataUpdate: MockFn
  projectSensitiveDataDelete: MockFn
  projectKnowledgeRegisterList: MockFn
  projectKnowledgeRegisterRead: MockFn
  projectKnowledgeRegisterCreate: MockFn
  projectKnowledgeRegisterUpdate: MockFn
  projectKnowledgeRegisterDelete: MockFn
  projectSetDataGovernance: MockFn
  projectPersonalDataGroupList: MockFn
  projectPersonalDataGroupRead: MockFn
  projectPersonalDataGroupCreate: MockFn
  projectPersonalDataGroupUpdate: MockFn
  projectPersonalDataGroupDelete: MockFn
  projectRiskFrameworkList: MockFn
  projectRiskFrameworkRead: MockFn
  projectRiskFrameworkCreate: MockFn
  projectRiskFrameworkUpdate: MockFn
  projectRiskFrameworkDelete: MockFn
  projectAiSystemList: MockFn
  projectAiSystemRead: MockFn
  projectAiSystemCreate: MockFn
  projectAiSystemUpdate: MockFn
  projectAiSystemDelete: MockFn
  projectAiSystemEntryAdd: MockFn
  projectAiSystemEntryRemove: MockFn
  projectFriaScenarioList: MockFn
  projectFriaScenarioRead: MockFn
  projectFriaScenarioCreate: MockFn
  projectFriaScenarioUpdate: MockFn
  projectFriaScenarioDelete: MockFn
  [key: string]: MockFn
}

const listResult = () => ({ set: [], filter: { total: 0 } })

export function createMockSystemAPI(overrides: Partial<MockSystemAPI> = {}): MockSystemAPI {
  return {
    userList: vi.fn().mockResolvedValue(listResult()),
    userRead: vi.fn().mockResolvedValue({}),
    userCreate: vi.fn().mockResolvedValue({}),
    userUpdate: vi.fn().mockResolvedValue({}),
    userDelete: vi.fn().mockResolvedValue({}),
    roleList: vi.fn().mockResolvedValue(listResult()),
    roleRead: vi.fn().mockResolvedValue({}),
    roleCreate: vi.fn().mockResolvedValue({}),
    roleUpdate: vi.fn().mockResolvedValue({}),
    roleDelete: vi.fn().mockResolvedValue({}),
    roleMemberList: vi.fn().mockResolvedValue(listResult()),
    roleMemberAdd: vi.fn().mockResolvedValue({}),
    roleMemberRemove: vi.fn().mockResolvedValue({}),
    permissionsEffective: vi.fn().mockResolvedValue([]),
    applicationList: vi.fn().mockResolvedValue(listResult()),
    applicationRead: vi.fn().mockResolvedValue({}),
    authClientList: vi.fn().mockResolvedValue(listResult()),
    authClientRead: vi.fn().mockResolvedValue({}),
    actionlogList: vi.fn().mockResolvedValue(listResult()),
    settingsList: vi.fn().mockResolvedValue([]),
    settingsUpdate: vi.fn().mockResolvedValue({}),

    // Projects: the rows, their revision chain and members. Reads echo an
    // empty row; tests seed what they need.
    projectList: vi.fn().mockResolvedValue(listResult()),
    projectRead: vi.fn().mockResolvedValue({ projectID: '1' }),
    projectCreate: vi.fn().mockResolvedValue({ projectID: '1' }),
    projectUpdate: vi.fn().mockResolvedValue({ projectID: '1' }),
    projectListMembers: vi.fn().mockResolvedValue(listResult()),
    projectListRevisions: vi.fn().mockResolvedValue(listResult()),

    // Project policies. Writes echo an id so mappers produce usable rows.
    projectPolicyList: vi.fn().mockResolvedValue(listResult()),
    projectPolicyRead: vi.fn().mockResolvedValue({ projectPolicyID: '1' }),
    projectPolicyCreate: vi.fn().mockResolvedValue({ projectPolicyID: '1' }),
    projectPolicyUpdate: vi.fn().mockResolvedValue({ projectPolicyID: '1' }),
    projectPolicyDelete: vi.fn().mockResolvedValue({}),

    // Project sensitive data register.
    projectSensitiveDataList: vi.fn().mockResolvedValue(listResult()),
    projectSensitiveDataRead: vi.fn().mockResolvedValue({ projectSensitiveDataID: '1' }),
    projectSensitiveDataCreate: vi.fn().mockResolvedValue({ projectSensitiveDataID: '1' }),
    projectSensitiveDataUpdate: vi.fn().mockResolvedValue({ projectSensitiveDataID: '1' }),
    projectSensitiveDataDelete: vi.fn().mockResolvedValue({}),

    // Project knowledge register and the Data Governance answers.
    projectKnowledgeRegisterList: vi.fn().mockResolvedValue(listResult()),
    projectKnowledgeRegisterRead: vi.fn().mockResolvedValue({ projectKnowledgeRegisterID: '1' }),
    projectKnowledgeRegisterCreate: vi.fn().mockResolvedValue({ projectKnowledgeRegisterID: '1' }),
    projectKnowledgeRegisterUpdate: vi.fn().mockResolvedValue({ projectKnowledgeRegisterID: '1' }),
    projectKnowledgeRegisterDelete: vi.fn().mockResolvedValue({}),
    projectSetDataGovernance: vi.fn().mockResolvedValue({}),
    projectPersonalDataGroupList: vi.fn().mockResolvedValue(listResult()),
    projectPersonalDataGroupRead: vi.fn().mockResolvedValue({ projectPersonalDataGroupID: '1' }),
    projectPersonalDataGroupCreate: vi.fn().mockResolvedValue({ projectPersonalDataGroupID: '1' }),
    projectPersonalDataGroupUpdate: vi.fn().mockResolvedValue({ projectPersonalDataGroupID: '1' }),
    projectPersonalDataGroupDelete: vi.fn().mockResolvedValue({}),

    // Project risk frameworks.
    projectRiskFrameworkList: vi.fn().mockResolvedValue(listResult()),
    projectRiskFrameworkRead: vi.fn().mockResolvedValue({ projectRiskFrameworkID: '1' }),
    projectRiskFrameworkCreate: vi.fn().mockResolvedValue({ projectRiskFrameworkID: '1' }),
    projectRiskFrameworkUpdate: vi.fn().mockResolvedValue({ projectRiskFrameworkID: '1' }),
    projectRiskFrameworkDelete: vi.fn().mockResolvedValue({}),

    // AI systems + FRIA risk scenarios (persisted 2026-07-30). The create/
    // update mocks echo back an id so the store's mappers, which key their
    // caches off it, produce usable rows rather than `undefined` ids.
    projectAiSystemList: vi.fn().mockResolvedValue(listResult()),
    projectAiSystemRead: vi.fn().mockResolvedValue({ projectAiSystemID: '1', entries: [] }),
    projectAiSystemCreate: vi.fn().mockResolvedValue({ projectAiSystemID: '1', entries: [] }),
    projectAiSystemUpdate: vi.fn().mockResolvedValue({ projectAiSystemID: '1', entries: [] }),
    projectAiSystemDelete: vi.fn().mockResolvedValue({}),
    projectAiSystemEntryAdd: vi.fn().mockResolvedValue({}),
    projectAiSystemEntryRemove: vi.fn().mockResolvedValue({}),
    projectFriaScenarioList: vi.fn().mockResolvedValue(listResult()),
    projectFriaScenarioRead: vi.fn().mockResolvedValue({ projectFriaScenarioID: '1' }),
    projectFriaScenarioCreate: vi.fn().mockResolvedValue({ projectFriaScenarioID: '1' }),
    projectFriaScenarioUpdate: vi.fn().mockResolvedValue({ projectFriaScenarioID: '1' }),
    projectFriaScenarioDelete: vi.fn().mockResolvedValue({}),

    ...overrides,
  }
}
