import { describe, it, expect } from 'vitest'
import { readFileSync, writeFileSync } from 'node:fs'
import { resolve } from 'node:path'
import yaml from 'js-yaml'
import { compose } from '@planetcrust/human-js'
import { customChartStarters, customChartStarterFamilies, starterPreview } from './custom-chart'

// The chart_building skill carries every template the editor offers, as the
// option it builds over example columns, so an agent working through MCP
// starts from the same ones. HUMAN_UPDATE_DOCS=1 rewrites the block instead of
// comparing.

const SKILL = resolve(
  __dirname,
  '../../../../../../../server/system/agentic/skills/library/chart_building/chart_templates.md',
)
const LOCALE = resolve(__dirname, '../../../../../../../locale/en/human-webapp/chart.yaml')
const START =
  '<!-- Generated from customChartStarters (custom-chart.js): edit there, then run custom-chart.skill.test.js with HUMAN_UPDATE_DOCS=1. -->'
const END = '<!-- End of generated templates. -->'

const fields = { amount: 'Amount', units: 'Units', margin: 'Margin', cost: 'Cost' }

// A column as the editor names it for readers: `sum_amount` is "Total of Amount".
const label = c => {
  if (c === 'count') return 'Number of records'
  const m = /^sum_(\w+)$/.exec(c)
  return m ? `Total of ${fields[m[1]] || m[1]}` : c
}

function needs(s) {
  const dims =
    s.maxDimensions === 0
      ? 'no dimensions'
      : s.maxDimensions === s.dimensions
        ? `${s.dimensions} dimension${s.dimensions === 1 ? '' : 's'}`
        : `${s.dimensions}${s.maxDimensions === undefined ? ' or more' : ` to ${s.maxDimensions}`} dimensions`
  const values = s.values > 1 ? `, ${s.values} value columns (metrics)` : ''
  return dims + values
}

function templatesMarkdown() {
  const text = yaml.load(readFileSync(LOCALE, 'utf8')).edit.custom.starter
  const out = [START, '']

  for (const family of customChartStarterFamilies) {
    out.push(`### ${text.family[family]}`, '')
    for (const s of customChartStarters.filter(s => s.family === family)) {
      const { report } = starterPreview(s)
      const option = s.build(compose.customChartColumns(report), label)
      out.push(
        `- **${text[s.id].label}** (\`${s.id}\`, needs ${needs(s)}). ${text[s.id].description}`,
        '',
        '  ```',
        `  ${JSON.stringify(option)}`,
        '  ```',
        '',
      )
    }
  }

  out.push(END)
  return out.join('\n')
}

describe('the chart_building skill', () => {
  it('carries every custom chart template as the editor builds it', () => {
    const skill = readFileSync(SKILL, 'utf8')
    const from = skill.indexOf(START)
    const to = skill.indexOf(END)
    expect(from, 'the skill has the generated block').toBeGreaterThan(-1)
    expect(to).toBeGreaterThan(from)

    const block = templatesMarkdown()
    if (process.env.HUMAN_UPDATE_DOCS === '1') {
      writeFileSync(SKILL, skill.slice(0, from) + block + skill.slice(to + END.length))
      return
    }

    expect(skill.slice(from, to + END.length)).toBe(block)
  })
})
