import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CTypeChip from './CTypeChip.vue'

describe('CTypeChip', () => {
  it('draws a square chip with its icon and label', () => {
    const w = mount(CTypeChip, { props: { icon: 'pi pi-database', label: 'Leads · Record page' } })
    expect(w.classes()).toEqual(
      expect.arrayContaining(['rounded-md', 'border', 'px-2', 'py-1', 'text-xs']),
    )
    expect(w.classes()).not.toContain('rounded-full')
    expect(w.find('i.pi-database').exists()).toBe(true)
    expect(w.text()).toBe('Leads · Record page')
  })

  it('takes its label from the slot too, and needs no icon', () => {
    const w = mount(CTypeChip, { slots: { default: () => 'Text' } })
    expect(w.find('i').exists()).toBe(false)
    expect(w.text()).toBe('Text')
  })

  it("draws a resource kind with its kind's glyph, muted", () => {
    const w = mount(CTypeChip, { props: { resource: 'corteza::system:agent/1', label: 'Helper' } })
    expect(w.find('i').classes()).toEqual(
      expect.arrayContaining(['pi-sparkles', 'text-muted-color']),
    )
  })

  it('lets an icon and hue override the kind, and stays muted without a hue', () => {
    const w = mount(CTypeChip, {
      props: { resource: 'compose:module', icon: 'pi pi-users', hue: 'rose' },
    })
    expect(w.find('i').classes()).toEqual(expect.arrayContaining(['pi-users', 'text-rose-700']))
    const plain = mount(CTypeChip, { props: { icon: 'pi pi-code' } })
    expect(plain.find('i').classes()).toContain('text-muted-color')
  })

  it("fills a brand chip in the theme's primary, its glyph with it", () => {
    const w = mount(CTypeChip, {
      props: { brand: true, icon: 'pi pi-verified', label: 'By @Human' },
    })
    expect(w.classes()).toEqual(expect.arrayContaining(['bg-primary/10', 'text-primary']))
    expect(w.find('i').classes()).not.toContain('text-muted-color')
    expect(mount(CTypeChip, { props: { label: 'Plain' } }).classes()).not.toContain('bg-primary/10')
  })
})
