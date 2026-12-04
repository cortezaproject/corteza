import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CPill from './CPill.vue'

const pill = (props: Record<string, unknown> = {}) =>
  mount(CPill, { props, slots: { default: () => '3 fields' } })

describe('CPill', () => {
  it('renders its label, and its icon when given one', () => {
    const bare = pill()
    expect(bare.text()).toBe('3 fields')
    expect(bare.find('i').exists()).toBe(false)
    expect(pill({ icon: 'pi pi-users' }).find('i').classes()).toEqual(
      expect.arrayContaining(['pi', 'pi-users']),
    )
  })

  it('is a soft neutral pill by default', () => {
    const w = pill()
    expect(w.attributes('data-tone')).toBe('neutral')
    expect(w.classes()).toEqual(
      expect.arrayContaining(['font-bold', 'px-2', 'bg-emphasis', 'text-muted-color']),
    )
    expect(w.classes()).not.toContain('border')
  })

  it('tints a soft pill with the named hue', () => {
    const w = pill({ tone: 'green' })
    expect(w.classes()).toEqual(
      expect.arrayContaining(['bg-green-50', 'text-green-700', 'dark:text-green-300']),
    )
  })

  it('borders an outline pill, in the hue or in the surface colour', () => {
    const blue = pill({ tone: 'blue', variant: 'outline' })
    expect(blue.classes()).toEqual(
      expect.arrayContaining([
        'border',
        'font-semibold',
        'px-2.5',
        'bg-blue-50',
        'border-blue-200',
      ]),
    )
    const neutral = pill({ variant: 'outline' })
    expect(neutral.classes()).toEqual(
      expect.arrayContaining(['border', 'bg-emphasis', 'border-surface', 'text-color']),
    )
    const plain = pill({ tone: 'plain', variant: 'outline' })
    expect(plain.classes()).toEqual(expect.arrayContaining(['border-surface', 'text-muted-color']))
    expect(plain.classes()).not.toContain('bg-emphasis')
  })

  it('colours each meaning with its one hue', () => {
    const tones = ['positive', 'info', 'attention', 'negative'].map(tone =>
      pill({ tone }).attributes('data-tone'),
    )
    expect(tones).toEqual(['green', 'blue', 'amber', 'rose'])
    expect(pill({ tone: 'positive' }).classes()).toContain('text-green-700')
  })

  it('draws a primary pill solid in the app colour', () => {
    const w = pill({ tone: 'primary' })
    expect(w.attributes('data-tone')).toBe('primary')
    expect(w.classes()).toEqual(expect.arrayContaining(['bg-primary', 'text-primary-contrast']))
    expect(pill({ tone: 'primary', variant: 'outline' }).classes()).toEqual(
      expect.arrayContaining(['border-primary', 'text-primary']),
    )
  })

  it('falls back to neutral for a tone it does not know', () => {
    const w = pill({ tone: 'draft' })
    expect(w.attributes('data-tone')).toBe('neutral')
    expect(w.classes()).toContain('bg-emphasis')
  })

  it('passes attributes such as data-test-id through', () => {
    const w = mount(CPill, { attrs: { 'data-test-id': 'dl-card-count' } })
    expect(w.attributes('data-test-id')).toBe('dl-card-count')
  })

  it('wraps a label too wide for its container inside it', () => {
    const w = mount(CPill, {
      slots: { default: 'Supporters, sponsors and donors in the UK and Kenya' },
    })
    const label = w.find('[data-pill-part="label"]')
    expect(label.classes()).toEqual(expect.arrayContaining(['whitespace-normal', 'break-words']))
    expect(label.classes()).not.toContain('truncate')
    expect(w.classes()).toContain('max-w-full')
    expect(w.classes()).not.toContain('whitespace-nowrap')
    expect(w.attributes('title')).toBeUndefined()
  })
})
