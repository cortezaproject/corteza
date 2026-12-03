import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { mount } from '@vue/test-utils'
import { load } from 'js-yaml'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import CChatViews from './CChatViews.vue'
import { VIEW_PROJECT_STATUS } from './chatViews'
import { sectionWords } from './projectStatus'

const stage = (key: string, label: string, extra: object = {}) => ({
  stage: key,
  label,
  url: `https://human.example/projects/1/${key}`,
  available: true,
  items: {},
  missing: [],
  ...extra,
})

// Clinic Intake Desk's version 2 as the dev server reported it.
const status = (extra: object = {}) => ({
  project: {
    projectID: '1',
    name: 'Clinic Intake Desk',
    status: 'draft',
    version: 2,
    icon: 'pi pi-heart',
    color: 'teal',
  },
  stages: [
    stage('setup', 'Setup', { items: { members: 7 }, gate: 'signed' }),
    stage('context', 'Policies and Risk', {
      items: { policies: 1, sensitiveData: 1, riskScenarios: 0, harmScenarios: 0 },
      missing: ['No risk scenario yet'],
      next: 'write harm and benefit scenarios with system_project_risk_scenario_create',
      gate: 'lapsed',
    }),
    stage('build', 'Build', {
      items: { modules: 4, pages: 1, agents: 1, endUsers: 0 },
      missing: ['No end-user'],
      gate: 'lapsed',
      sectionGates: [{ section: 'dataLayer', state: 'awaiting' }],
    }),
    stage('govern', 'Govern', { items: { aiSystems: 0 }, missing: ['No AI system registered'] }),
    stage('manage', 'Manage', { items: { incidents: 2, features: 1, tasks: 1, reviews: 0 } }),
    stage('comply', 'Comply', { available: false, items: undefined, gate: 'not-requested' }),
  ],
  gates: { ready: false, signed: 1, total: 4 },
  next: 'Policies and Risk: write harm and benefit scenarios with system_project_risk_scenario_create',
  url: 'https://human.example/projects/1',
  ...extra,
})

// The strings the view reads, as the webapp and the MCP App bundle load them.
const mcpApp = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/mcpApp.yaml'), 'utf8'),
) as Record<string, unknown>
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { mcpApp } } })

const view = (result: object) => ({
  resource: VIEW_PROJECT_STATUS,
  data: {},
  result: JSON.stringify(result),
})

const draw = (result: object) =>
  mount(CChatViews, {
    props: { views: [view(result)] },
    global: { plugins: [i18n, [PrimeVue, { unstyled: true }]] },
  })

describe('CProjectStatusView', () => {
  // TL;DR: the track marks each stage done, with its gap count, or not
  // tracked, and the Next line names the first gap, never a tool.
  it('draws the stage track and the next gap', () => {
    const w = draw(status())
    const mark = (k: string) => w.find(`[data-test-id="chat-view-stage-mark-${k}"]`)

    expect(mark('setup').attributes('data-state')).toBe('done')
    expect(mark('setup').find('.pi-check').exists()).toBe(true)
    expect(mark('context').attributes('data-state')).toBe('gap')
    expect(mark('context').text()).toBe('1')
    expect(mark('manage').attributes('data-state')).toBe('done')
    expect(mark('comply').attributes('data-state')).toBe('off')

    const next = w.find('[data-test-id="chat-view-next"]').text()
    expect(next).toContain('Policies and Risk · No risk scenario yet')
    expect(w.text()).not.toContain('system_project_')
  })

  // TL;DR: each stage row reads its counts in words, its gaps, and its gate
  // as the console words it; a section gate gets a line of its own.
  it('reads each stage in words with its gate', () => {
    const w = draw(status())
    const row = (k: string) => w.find(`[data-test-id="chat-view-stage-${k}"]`)

    expect(row('setup').text()).toContain('7 members')
    expect(row('setup').text()).toContain('Signed')
    expect(row('context').text()).toContain('1 policy · 1 sensitive data entry')
    expect(row('context').text()).not.toContain('risk scenario ·')
    expect(row('context').text()).toContain('Changed since requested')
    expect(row('build').text()).toContain('Data layer gate')
    expect(row('build').text()).toContain('Awaiting sign-off')
    expect(row('govern').text()).toContain('Nothing yet')
    expect(row('govern').text()).toContain('No gate')
    expect(row('manage').text()).toContain('4 open items: 2 incidents · 1 feature · 1 task')
    expect(row('comply').text()).toContain('Not tracked yet')
    expect(row('comply').text()).toContain('Not requested')

    expect(w.find('[data-test-id="chat-view-version"]').text()).toBe('Version 2 · Draft')
    expect(w.find('[data-test-id="chat-view-ready"]').text()).toBe(
      'Not ready to publish · 1 of 4 gates signed',
    )
    expect(row('setup').find('a').attributes('href')).toBe('https://human.example/projects/1/setup')
  })

  // TL;DR: without gates the person may read, no gate pill and no publish
  // tally is drawn; a stage they can't read says so instead of counts.
  it('leaves gates out when they are not readable', () => {
    const s = status({ gates: undefined })
    s.stages[0] = stage('setup', 'Setup', {
      items: {},
      unreadable: { members: 'restricted for your project role' },
    })
    const w = draw(s)

    expect(w.find('[data-test-id="chat-view-gate"]').exists()).toBe(false)
    expect(w.find('[data-test-id="chat-view-ready"]').exists()).toBe(false)
    expect(w.text()).not.toContain('Data layer gate')
    expect(w.find('[data-test-id="chat-view-stage-mark-setup"]').attributes('data-state')).toBe(
      'hidden',
    )
    expect(w.find('[data-test-id="chat-view-stage-setup"]').text()).toContain(
      'does not let you read this stage',
    )
  })

  // TL;DR: a result with no stages draws nothing.
  it('draws nothing without stages', () => {
    const w = draw(status({ stages: [] }))
    expect(w.find('[data-test-id="chat-view-project"]').exists()).toBe(false)
  })

  it('words a section key', () => {
    expect(sectionWords('dataLayer')).toBe('Data layer')
    expect(sectionWords('agents')).toBe('Agents')
  })
})
