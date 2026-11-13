import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'
import { createI18n } from 'vue-i18n'

const here = dirname(fileURLToPath(import.meta.url))
const chart = yaml.load(
  readFileSync(join(here, '../../../../../../../../../locale/en/human-webapp/chart.yaml'), 'utf8'),
)

describe('tooltip formatting help', () => {
  it("shows ECharts' {a}/{b}/{c}/{d} tokens rather than blanks", () => {
    const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { chart } } })
    const { t } = i18n.global
    expect(t('chart.edit.additionalConfig.tooltip.formatting.placeholder')).toBe(
      '{a}<br />{b} : {c} ({d}%)',
    )
    expect(t('chart.edit.additionalConfig.tooltip.formatting.description')).toBe(
      '{a} - metrics label, {b} - dimension value, {c} - metric value, {d} - metric value percentage',
    )
  })
})
