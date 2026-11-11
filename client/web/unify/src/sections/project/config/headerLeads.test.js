import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'

// The descriptions under the project, desk and compliance page headers, each
// one line beside a count and a view switch on a 1536px-wide page (1920×1080
// at 125%). A project's name is reckoned at 24 characters, a stage's at 17,
// a count or version at 3.
const MAX = 85
const PLACEHOLDER = { project: 24, stage: 17 }

const root = join(dirname(fileURLToPath(import.meta.url)), '../../../../../../..')
const console_ = yaml.load(
  readFileSync(join(root, 'locale/en/human-webapp/project.yaml'), 'utf8'),
).console

const leaves = (node, path) =>
  typeof node === 'string'
    ? [[path, node]]
    : Object.entries(node || {}).flatMap(([k, v]) => leaves(v, `${path}.${k}`))

const rendered = text =>
  text
    .replace(/\{'@'\}/g, '@')
    .replace(/\{(\w+)\}/g, (_, name) => 'x'.repeat(PLACEHOLDER[name] || 3))

const HEADER_LEADS = [
  ['console.leads', console_.leads],
  ['console.subLeads', console_.subLeads],
  ['console.compliance.leads', console_.compliance.leads],
  ['console.desk.leads', console_.desk.leads],
  ['console.landing.blurb', console_.landing.blurb],
  ['console.gates.lead', console_.gates.lead],
  ['console.signoff.lead', console_.signoff.lead],
  ['console.aiProviders.blurb', console_.aiProviders.blurb],
  ['console.infraProviders.blurb', console_.infraProviders.blurb],
  ['console.connections.permits.blurb', console_.connections.permits.blurb],
  ['console.eventLog.lead', console_.eventLog.lead],
  ['console.changeLog.lead', console_.changeLog.lead],
  ['console.changeLog.leadReadOnly', console_.changeLog.leadReadOnly],
  ['console.approvals.lead', console_.approvals.lead],
  ['console.publishFlow.lead', console_.publishFlow.lead],
  ['console.publishFlow.leadFirst', console_.publishFlow.leadFirst],
  ...Object.entries(console_.desk.settings)
    .filter(([, tab]) => tab?.lead)
    .map(([key, tab]) => [`console.desk.settings.${key}.lead`, tab.lead]),
].flatMap(([path, node]) => leaves(node, path))

describe('page header descriptions', () => {
  it('are read from the locale', () => {
    expect(HEADER_LEADS.length).toBeGreaterThan(60)
  })

  it(`fit one line of ${MAX} characters`, () => {
    const long = HEADER_LEADS.flatMap(([path, text]) =>
      text
        .split(' | ')
        .map(rendered)
        .filter(form => form.length > MAX)
        .map(form => `${path} (${form.length}): ${form}`),
    )
    expect(long).toEqual([])
  })
})
