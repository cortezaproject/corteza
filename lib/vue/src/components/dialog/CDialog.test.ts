import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import Dialog from 'primevue/dialog'
import CDialog from './CDialog.vue'

const dialogOf = (props: Record<string, unknown>) =>
  mount(CDialog, { props: { visible: false, ...props }, slots: { default: 'body' } }).findComponent(
    Dialog,
  )

const styleOf = (props: Record<string, unknown>) =>
  dialogOf(props).vm.$attrs.style as Record<string, string>

describe('CDialog', () => {
  it('is a modal titled by its title', () => {
    const d = dialogOf({ title: 'Import records' })
    expect(d.props('header')).toBe('Import records')
    expect(d.props('modal')).toBe(true)
  })

  it('cannot be dragged', () => {
    expect(dialogOf({}).props('draggable')).toBe(false)
  })

  it.each([
    ['sm', '32rem'],
    ['md', '42rem'],
    ['lg', '56rem'],
    ['xl', '72rem'],
  ])('caps size %s at %s and the screen', (size, width) => {
    expect(styleOf({ size })).toEqual({ width: `min(${width}, 95vw)` })
  })

  it('defaults to md and fills 90% of the screen when full', () => {
    expect(styleOf({})).toEqual({ width: 'min(42rem, 95vw)' })
    expect(styleOf({ size: 'full' })).toEqual({ width: '90vw', height: '90vh' })
  })

  it('is as wide as its content when fit, from 32rem up to 95% of the screen each way', () => {
    expect(styleOf({ size: 'fit' })).toEqual({
      width: 'fit-content',
      minWidth: 'min(32rem, 95vw)',
      maxWidth: '95vw',
      maxHeight: '95vh',
    })
  })

  it('passes visibility and the other Dialog options through', () => {
    const w = mount(CDialog, { props: { visible: true, title: 'T' }, attrs: { closable: false } })
    expect(w.findComponent(Dialog).props('visible')).toBe(true)
    expect(w.findComponent(Dialog).props('closable')).toBe(false)
  })
})
