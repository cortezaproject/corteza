import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import StarterButtons from './StarterButtons.vue'

const repo = join(__dirname, '../../../../../../..')
const home = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/home.yaml'), 'utf8'))
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { home } } })

const label = count =>
  mount(StarterButtons, {
    props: { starters: [{ kind: 'attention', count }] },
    global: { plugins: [i18n] },
  })
    .find('[data-test-id="home-welcome-starter"] span')
    .text()

describe('StarterButtons', () => {
  it('counts what needs the person in the singular and the plural', () => {
    expect(label(1)).toBe('One thing needs you')
    expect(label(3)).toBe('3 things need you')
  })
})
