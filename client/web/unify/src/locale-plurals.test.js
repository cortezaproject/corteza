import yaml from 'js-yaml'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'

const dir = join(__dirname, '../../../../locale/en/human-webapp')
const messages = Object.fromEntries(
  readdirSync(dir)
    .filter(f => f.endsWith('.yaml'))
    .map(f => [f.slice(0, -5), yaml.load(readFileSync(join(dir, f), 'utf8'))]),
)
const { t } = createI18n({ legacy: false, locale: 'en', messages: { en: messages } }).global

// Counted messages, called the way their components call them: one count and
// many, each read in its own form.
const cases = [
  [
    'home.welcome.starters.attention',
    n => [{ count: n }, n],
    'One thing needs you',
    '3 things need you',
  ],
  ['notifications.markGroupAsRead', n => [{ count: n }, n], 'Mark as read', 'Mark all 3 as read'],
  ['notifications.deleteGroup', n => [{ count: n }, n], 'Delete', 'Delete all 3'],
  ['agent.editor.tools.dialog.chosen', n => [{ n }], 'One tool chosen', '3 tools chosen'],
  [
    'block.recordList.export.recordCount',
    n => [{ count: n }],
    'One record ready for export',
    '3 records ready for export',
  ],
  [
    'block.recordList.selected',
    n => [{ selected: 1, total: n }, n],
    '1 of 1 record selected',
    '1 of 3 records selected',
  ],
  ['block.recordRevisions.viewer.show-changes', n => [{ count: n }], '1 change', '3 changes'],
  [
    'builder.documentReference.typed',
    n => [{ count: n }],
    'Typed content · one character',
    'Typed content · 3 characters',
  ],
  ['chart.colorLabel', n => [{ count: n }], 'One color', '3 colors'],
  [
    'chart.edit.custom.columns.sample',
    n => [{ shown: 1, total: n }, n],
    'The one row, as the chart receives it.',
    'The first 1 of 3 rows, as the chart receives them.',
  ],
  [
    'chart.edit.custom.starter.needsDimensions',
    n => [{ count: n }],
    'It needs report 1 to have one dimension.',
    'It needs report 1 to have 3 dimensions.',
  ],
  ['dashboard.runs.subtitle', n => [{ n, failed: 0 }], 'One run, 0 failed', '3 runs, 0 failed'],
  [
    'dashboard.signins.userCount',
    n => [{ count: n.toLocaleString('en') }, n],
    'One distinct user',
    '3 distinct users',
  ],
  ['field.kind.dateTime.relative.minutesAgo', n => [{ n }], '1 minute ago', '3 minutes ago'],
  ['field.kind.dateTime.relative.inDays', n => [{ n }], 'in 1 day', 'in 3 days'],
  [
    'project.console.gates.counts',
    n => [{ signed: 0, total: n }, n],
    '0 of 1 gate signed',
    '0 of 3 gates signed',
  ],
  [
    'project.console.comply.list.coverage',
    n => [{ filled: 9, total: 9 + n, gaps: n }, n],
    '9 of 10 items sourced · one needs a human',
    '9 of 12 items sourced · 3 need a human',
  ],
  ['project.console.requests.provenance.fired', n => [{ count: n }], 'Fired once', 'Fired 3 times'],
  [
    'project.console.companion.agents.review.values.tokens',
    n => [{ n: n.toLocaleString('en') }, n],
    '1 token',
    '3 tokens',
  ],
  [
    'project.console.companion.blocks.kinds.Tabs.fields.count.tooMany',
    n => [{ tabs: 4, have: n }, n],
    '4 tabs — the page has only one block to put in them',
    '4 tabs — the page has only 3 blocks to put in them',
  ],
  [
    'project.console.pwa.cardGate.sec.plain',
    n => [{ plain: 1, total: n }, n],
    '1 of 1 store unencrypted',
    '1 of 3 stores unencrypted',
  ],
  [
    'system.apigw.profiler.hit.body.description',
    n => [{ size: n }, n],
    'One byte, as received.',
    '3 bytes, as received.',
  ],
]

describe('counted messages', () => {
  it.each(cases)('%s reads one and many', (key, args, one, many) => {
    expect(t(key, ...args(1))).toBe(one)
    expect(t(key, ...args(3))).toBe(many)
  })

  it('says none where a count of zero has its own words', () => {
    const lost = { module: 'Leads', field: 'Phone', records: 0 }
    expect(t('project.console.publishFlow.data.lostField', lost, 0)).toBe(
      'The field "Phone" in "Leads" is gone from this version. No record holds a value in it.',
    )
    expect(t('project.console.publishFlow.data.lostField', { ...lost, records: 1 }, 1)).toMatch(
      /One record holds/,
    )
    expect(t('project.console.publishFlow.data.lostField', { ...lost, records: 4 }, 4)).toMatch(
      /4 records hold/,
    )
    expect(t('dashboard.activity.errorCount', { count: '0' }, 0)).toBe('none of them an error')
    expect(
      t(
        'project.console.companion.blocks.kinds.Tabs.fields.count.tooMany',
        { tabs: 2, have: 0 },
        0,
      ),
    ).toBe('2 tabs — the page has no blocks to put in them')
  })
})
