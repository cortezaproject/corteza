import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CSegmented from './CSegmented.vue'

const VIEWS = [
  { label: 'Cards', value: 'cards', icon: 'pi pi-th-large' },
  { label: 'List', value: 'list', count: 4 },
]

describe('CSegmented', () => {
  it('is as wide as its options unless fluid', () => {
    const w = mount(CSegmented, { props: { options: VIEWS } })
    expect(w.classes()).toContain('w-fit')
    const f = mount(CSegmented, { props: { options: VIEWS, fluid: true } })
    expect(f.classes()).toContain('w-full')
    expect(f.classes()).not.toContain('w-fit')
  })

  // TL;DR: three heights: small 20px, medium 28px, the usual 32px.
  it('is small, medium or the usual height', () => {
    const heightOf = (size?: string) =>
      mount(CSegmented, { props: { options: VIEWS, size } as never })
        .find('button')
        .classes()
        .find(c => /^h-\d$/.test(c))
    expect([heightOf('small'), heightOf('medium'), heightOf()]).toEqual(['h-5', 'h-7', 'h-8'])
  })

  it('emits the picked value, and nothing when the chosen one is clicked again', async () => {
    const w = mount(CSegmented, { props: { modelValue: 'cards', options: VIEWS } })
    await w.get('[data-test-id="segment-cards"]').trigger('click')
    expect(w.emitted('update:modelValue')).toBeUndefined()
    await w.get('[data-test-id="segment-list"]').trigger('click')
    expect(w.emitted('update:modelValue')).toEqual([['list']])
  })

  it('takes any value type, read through optionLabel and optionValue', async () => {
    const w = mount(CSegmented, {
      props: {
        modelValue: false,
        options: [
          { text: 'Once', on: false },
          { text: 'Every time', on: true },
        ],
        optionLabel: 'text',
        optionValue: 'on',
        testId: 'repeat',
      },
    })
    expect(w.findAll('button').map(b => b.text())).toEqual(['Once', 'Every time'])
    expect(w.get('[data-test-id="repeat-false"]').attributes('aria-checked')).toBe('true')
    await w.get('[data-test-id="repeat-true"]').trigger('click')
    expect(w.emitted('update:modelValue')).toEqual([[true]])

    const n = mount(CSegmented, {
      props: {
        modelValue: 15,
        options: [
          { label: '15 min', value: 15 },
          { label: '1 h', value: 60 },
        ],
      },
    })
    await n.get('[data-test-id="segment-60"]').trigger('click')
    expect(n.emitted('update:modelValue')).toEqual([[60]])
  })

  it("tests an option valued '' or null as -all", () => {
    const w = mount(CSegmented, {
      props: {
        modelValue: '',
        testId: 'scope',
        options: [
          { label: 'All', value: '' },
          { label: 'None', value: null },
          { label: 'Mine', value: 'mine' },
        ],
      },
    })
    expect(w.findAll('button').map(b => b.attributes('data-test-id'))).toEqual([
      'scope-all',
      'scope-all',
      'scope-mine',
    ])
  })

  it('is a radio group whose chosen option is checked', async () => {
    const w = mount(CSegmented, { props: { modelValue: 'list', options: VIEWS } })
    expect(w.get('[data-segmented]').attributes('role')).toBe('radiogroup')
    const radios = w.findAll('[role="radio"]')
    expect(radios.map(r => r.attributes('aria-checked'))).toEqual(['false', 'true'])
    expect(radios.map(r => r.attributes('tabindex'))).toEqual(['-1', '0'])
    expect(radios[0].find('i').classes()).toContain('pi-th-large')
    expect(radios[1].text()).toBe('List 4')
    await w.get('[data-segmented]').trigger('keydown', { key: 'ArrowLeft' })
    expect(w.emitted('update:modelValue')).toEqual([['cards']])
  })

  it('takes no clicks when disabled, as a whole or per option', async () => {
    const w = mount(CSegmented, { props: { modelValue: 'cards', options: VIEWS, disabled: true } })
    expect(w.findAll('button').every(b => b.attributes('disabled') !== undefined)).toBe(true)
    await w.get('[data-test-id="segment-list"]').trigger('click')
    expect(w.emitted('update:modelValue')).toBeUndefined()

    const one = mount(CSegmented, {
      props: {
        modelValue: 'cards',
        options: [VIEWS[0], { ...VIEWS[1], disabled: true }],
      },
    })
    expect(one.get('[data-test-id="segment-cards"]').attributes('disabled')).toBeUndefined()
    expect(one.get('[data-test-id="segment-list"]').attributes('disabled')).toBeDefined()
  })

  it("draws an option's content through the option slot", () => {
    const w = mount(CSegmented, {
      props: { modelValue: 'list', options: VIEWS },
      slots: {
        option: `<template #option="{ option, selected }"><b>{{ option.label }}{{ selected ? '!' : '' }}</b></template>`,
      },
    })
    expect(w.findAll('b').map(b => b.text())).toEqual(['Cards', 'List!'])
  })
})
