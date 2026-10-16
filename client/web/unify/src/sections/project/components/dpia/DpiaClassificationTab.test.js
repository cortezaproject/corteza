import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import DpiaClassificationTab from './DpiaClassificationTab.vue'

const T = 'project.console.dpia.classification'

const mountTab = props => mountWithContext(DpiaClassificationTab, {}, { props })

const byTestId = (w, id) => w.find(`[data-test-id="${id}"]`)

describe('DpiaClassificationTab', () => {
  it('emits the answers a pick makes, with "none" standing alone', async () => {
    const w = mountTab({ modelValue: { pdCats: ['identity'] }, editable: true })
    await byTestId(w, 'dpia-cls-pdCats-none').trigger('click')
    expect(w.emitted('update:modelValue')[0][0]).toEqual({ pdCats: ['none'] })
  })

  it('picks nothing when read-only', async () => {
    const w = mountTab({ modelValue: {}, editable: false })
    expect(byTestId(w, 'dpia-cls-list-yes').attributes('disabled')).toBeDefined()
    await byTestId(w, 'dpia-cls-list-yes').trigger('click')
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('shows the result, the skipped exemptions as a preview and the duties', () => {
    const w = mountTab({
      modelValue: { pdCats: ['identity'], mand: ['a'], list: 'no', crit: ['none'] },
      hasAgent: true,
      editable: true,
    })
    expect(byTestId(w, 'dpia-cls-result-label').text()).toBe(`${T}.results.required`)
    expect(byTestId(w, 'dpia-cls-skip-exempt').text()).toBe(`${T}.skip.mandatory`)
    expect(byTestId(w, 'dpia-cls-preview-exempt').text()).toContain(`${T}.steps.exempt.details.law`)
    expect(byTestId(w, 'dpia-cls-preview-exempt').text()).not.toContain(
      `${T}.steps.exempt.options.none`,
    )
    expect(byTestId(w, 'dpia-cls-hint-crit').text()).toContain(`${T}.steps.crit.hintAgent`)
    expect(byTestId(w, 'dpia-cls-duty-friaReuse').exists()).toBe(true)
  })

  it('skips the later steps without personal data', () => {
    const w = mountTab({ modelValue: { pdCats: ['none'] }, editable: true })
    expect(byTestId(w, 'dpia-cls-result-label').text()).toBe(`${T}.results.out-of-scope`)
    for (const id of ['mand', 'list', 'crit', 'exempt'])
      expect(byTestId(w, `dpia-cls-skip-${id}`).text()).toBe(`${T}.skip.noPersonalData`)
    expect(byTestId(w, 'dpia-cls-preview-exempt').exists()).toBe(false)
    expect(byTestId(w, 'dpia-cls-duties').exists()).toBe(false)
  })
})
