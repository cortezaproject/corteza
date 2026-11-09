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

  it('offers only the exemptions that can lift a mandatory case', () => {
    const w = mountTab({
      modelValue: { pdCats: ['identity'], mand: ['a'], list: 'no', crit: ['none'] },
      editable: true,
    })
    expect(byTestId(w, 'dpia-cls-result-label').text()).toBe(`${T}.results.required`)
    expect(byTestId(w, 'dpia-cls-exempt-law').exists()).toBe(true)
    expect(byTestId(w, 'dpia-cls-exempt-similar').exists()).toBe(true)
    expect(byTestId(w, 'dpia-cls-exempt-list5').exists()).toBe(false)
    expect(byTestId(w, 'dpia-cls-duty-priorConsultation').exists()).toBe(true)
  })

  it('shows the result, the skipped exemptions as a preview and the duties', () => {
    const nr = mountTab({
      modelValue: { pdCats: ['identity'], mand: ['none'], list: 'no', crit: ['none'] },
      editable: true,
    })
    expect(byTestId(nr, 'dpia-cls-skip-exempt').text()).toBe(`${T}.skip.notRequired`)
    expect(byTestId(nr, 'dpia-cls-preview-exempt').text()).toContain(
      `${T}.steps.exempt.details.law`,
    )
    expect(byTestId(nr, 'dpia-cls-preview-exempt').text()).not.toContain(
      `${T}.steps.exempt.options.none`,
    )
    const w = mountTab({
      modelValue: { pdCats: ['identity'], mand: ['a'], list: 'no', crit: ['none'] },
      hasAgent: true,
      editable: true,
    })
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

  it('answers a single choice as a radio button and clears it on a second press', async () => {
    const w = mountTab({ modelValue: { pdCats: ['identity'], list: 'yes' }, editable: true })
    const yes = byTestId(w, 'dpia-cls-list-yes')
    expect(yes.attributes('role')).toBe('radio')
    expect(yes.attributes('aria-checked')).toBe('true')
    expect(byTestId(w, 'dpia-cls-list-no').attributes('aria-checked')).toBe('false')
    await yes.trigger('click')
    await byTestId(w, 'dpia-cls-list-no').trigger('click')
    const [[cleared], [picked]] = w.emitted('update:modelValue')
    expect(cleared).toEqual({ pdCats: ['identity'], list: undefined })
    expect(picked).toEqual({ pdCats: ['identity'], list: 'no' })
  })

  it('stacks the exemptions with their radio icon and line of explanation', () => {
    const w = mountTab({
      modelValue: { pdCats: ['identity'], mand: ['none'], list: 'no', crit: ['3', '8'] },
      editable: true,
    })
    const law = byTestId(w, 'dpia-cls-exempt-law')
    expect(law.find('i').classes()).toContain('pi-circle')
    expect(law.text()).toContain(`${T}.steps.exempt.details.law`)
    expect(byTestId(w, 'dpia-cls-exempt-none').text()).not.toContain('details')
  })

  it('ticks a multi choice as checkbox buttons, each press toggling one value', async () => {
    const w = mountTab({ modelValue: { pdCats: ['identity'], crit: ['3'] }, editable: true })
    const eight = byTestId(w, 'dpia-cls-crit-8')
    expect(eight.attributes('role')).toBe('checkbox')
    expect(byTestId(w, 'dpia-cls-crit-3').attributes('aria-checked')).toBe('true')
    expect(byTestId(w, 'dpia-cls-crit-3').find('i').classes()).toContain('pi-check-square')
    await eight.trigger('click')
    await byTestId(w, 'dpia-cls-crit-3').trigger('click')
    const [[added], [removed]] = w.emitted('update:modelValue')
    expect(added.crit).toEqual(['3', '8'])
    expect(removed.crit).toEqual([])
  })
})
