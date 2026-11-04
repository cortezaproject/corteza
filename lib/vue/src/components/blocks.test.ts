import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CNotice from './CNotice.vue'
import CEntityLabel from './card/CEntityLabel.vue'
import CCount from './chip/CCount.vue'
import CStepNumber from './chip/CStepNumber.vue'
import CFormSection from './input/CFormSection.vue'
import CValueUnset from './CValueUnset.vue'
import CFieldMessage from './input/CFieldMessage.vue'
import CIconTile from './card/CIconTile.vue'
import CTypeChip from './chip/CTypeChip.vue'

describe('CNotice', () => {
  it('draws a meaning in its pill hue with the meaning icon', () => {
    const w = mount(CNotice, { props: { tone: 'attention' }, slots: { default: () => 'Careful' } })
    expect(w.attributes('role')).toBe('note')
    expect(w.attributes('data-tone')).toBe('attention')
    expect(w.classes()).toEqual(
      expect.arrayContaining(['bg-amber-50', 'border-amber-200', 'text-sm']),
    )
    expect(w.find('i').classes()).toContain('pi-exclamation-triangle')
    expect(w.find('[data-notice-part="message"]').text()).toBe('Careful')
  })

  it('reads an unknown tone as info and takes an icon and an action', () => {
    const w = mount(CNotice, {
      props: { tone: 'warn' as never, icon: 'pi pi-lock' },
      slots: { default: () => 'x', action: () => 'Open' },
    })
    expect(w.attributes('data-tone')).toBe('info')
    expect(w.find('i').classes()).toContain('pi-lock')
    expect(w.find('[data-notice-part="action"]').text()).toBe('Open')
  })

  it('draws neutral in the surface colours', () => {
    const w = mount(CNotice, { props: { tone: 'neutral' }, slots: { default: () => 'x' } })
    expect(w.classes()).toEqual(expect.arrayContaining(['bg-emphasis', 'border-surface']))
  })
})

describe('CEntityLabel', () => {
  it('names a thing with a solid tile, a title and a caption', () => {
    const w = mount(CEntityLabel, {
      props: { icon: 'pi pi-database', hue: 'blue', title: 'Cases', subtitle: 'Module' },
    })
    const tile = w.find('[data-entity-part="tile"]')
    expect(tile.classes()).toEqual(expect.arrayContaining(['w-10', 'bg-blue-600']))
    expect(w.find('[data-entity-part="title"]').text()).toBe('Cases')
    expect(w.find('[data-entity-part="subtitle"]').text()).toBe('Module')
  })

  it('draws a soft small tile and no caption when it has none', () => {
    const w = mount(CEntityLabel, {
      props: { icon: 'pi pi-bolt', hue: 'orange', tile: 'soft', size: 'sm', title: 'Escalate' },
    })
    const tile = w.find('[data-entity-part="tile"]')
    expect(tile.classes()).toEqual(expect.arrayContaining(['w-8', 'bg-orange-100']))
    expect(w.find('[data-entity-part="subtitle"]').exists()).toBe(false)
  })

  it('draws no tile without an icon', () => {
    const w = mount(CEntityLabel, { props: { title: 'Plain' } })
    expect(w.find('[data-entity-part="tile"]').exists()).toBe(false)
  })
})

describe('CCount and CStepNumber', () => {
  it('shows a count as a neutral pill unless toned', () => {
    expect(mount(CCount, { props: { value: 12 } }).attributes('data-tone')).toBe('neutral')
    const w = mount(CCount, { props: { value: 3, tone: 'negative' } })
    expect(w.text()).toBe('3')
    expect(w.attributes('data-tone')).toBe('rose')
  })

  it('numbers a step and ticks a done one', () => {
    const cur = mount(CStepNumber, { props: { n: 2, state: 'current' } })
    expect(cur.text()).toBe('2')
    expect(cur.classes()).toContain('bg-primary')
    const done = mount(CStepNumber, { props: { n: 1, state: 'done' } })
    expect(done.text()).toBe('')
    expect(done.find('i').classes()).toContain('pi-check')
  })
})

describe('CFormSection columns', () => {
  it('lays the body out two to a row from the md width', () => {
    const body = (columns?: number) =>
      mount(CFormSection, { props: { columns }, slots: { default: () => 'x' } }).find(
        '[data-section-part="body"]',
      )
    expect(body(2).classes()).toEqual(expect.arrayContaining(['grid', 'md:grid-cols-2', 'gap-4']))
    expect(body().classes()).toEqual(expect.arrayContaining(['flex', 'flex-col']))
  })
})

describe('CValueUnset, CFieldMessage and CIconTile', () => {
  it('draws a missing value muted and upright', () => {
    const w = mount(CValueUnset, { slots: { default: () => 'Not set' } })
    expect(w.classes()).toContain('text-muted-color')
    expect(w.classes()).not.toContain('italic')
    expect(w.text()).toBe('Not set')
  })

  it('draws a field message in its meaning hue, alerting only when refused', () => {
    const bad = mount(CFieldMessage, { slots: { default: () => 'Required' } })
    expect(bad.attributes('role')).toBe('alert')
    expect(bad.classes()).toContain('text-rose-700')
    expect(bad.find('i').classes()).toContain('pi-times-circle')
    const hint = mount(CFieldMessage, { props: { tone: 'info' }, slots: { default: () => 'x' } })
    expect(hint.attributes('role')).toBeUndefined()
    expect(hint.attributes('data-tone')).toBe('info')
  })

  it('draws a tile solid or soft at two sizes', () => {
    expect(mount(CIconTile, { props: { icon: 'pi pi-bolt', hue: 'blue' } }).classes()).toEqual(
      expect.arrayContaining(['w-10', 'bg-blue-600']),
    )
    expect(
      mount(CIconTile, { props: { hue: 'orange', tile: 'soft', size: 'sm' } }).classes(),
    ).toEqual(expect.arrayContaining(['w-8', 'bg-orange-100']))
  })
})

describe('CStepNumber care and CTypeChip filled', () => {
  it('draws a step that needs care in amber with its number', () => {
    const w = mount(CStepNumber, { props: { n: 2, state: 'care' } })
    expect(w.classes()).toContain('bg-amber-700')
    expect(w.text()).toBe('2')
  })

  it('tints a filled chip in its hue and leaves a plain one bordered', () => {
    const filled = mount(CTypeChip, { props: { label: 'Account', hue: 'blue', filled: true } })
    expect(filled.classes()).toEqual(expect.arrayContaining(['bg-blue-50', 'text-blue-600']))
    const plain = mount(CTypeChip, { props: { label: 'Name', hue: 'blue' } })
    expect(plain.classes()).toContain('border-surface')
  })
})
