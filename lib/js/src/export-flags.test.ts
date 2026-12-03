import { expect } from 'chai'
import { NgAutomation } from './automation/types/taq'
import { Workflow } from './automation/types/workflow'
import { Application } from './system/types/application'
import { Project } from './system/types/project'
import { Role } from './system/types/role'
import { Template } from './system/types/template'

// Each type keeps the export flag the server sends with its items
const CASES: [string, new (i?: Record<string, unknown>) => object, string][] = [
  ['a TAQ', NgAutomation, 'canExportNgAutomation'],
  ['a workflow', Workflow, 'canExportWorkflow'],
  ['an application', Application, 'canExportApplication'],
  ['a project', Project, 'canExportProject'],
  ['a role', Role, 'canExportRole'],
  ['a template', Template, 'canExportTemplate'],
]

describe('export flags', () => {
  CASES.forEach(([name, Type, flag]) => {
    it(`${name} defaults ${flag} to false and takes the server value`, () => {
      expect((new Type({}) as Record<string, unknown>)[flag]).to.equal(false)
      expect((new Type({ [flag]: true }) as Record<string, unknown>)[flag]).to.equal(true)
    })
  })
})
