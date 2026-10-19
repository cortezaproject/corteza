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
})
