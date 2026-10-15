import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CInputColorPicker from './CInputColorPicker.vue'

// PrimeVue's ColorPicker has no hue for an achromatic value (black, white,
// grey, transparent): a click on its colour square then writes black and the
// picker never emits. The wrapper seeds the hue when its popover opens, and
// emits a picked colour exactly once however many internals changed.

const openPicker = async (modelValue: string) => {
  const w = mount(CInputColorPicker, {
    props: { modelValue },
    attachTo: document.body,
    // Popover emits `show` from its enter hook; the stubbed transition never runs it.
    global: { stubs: { transition: false } },
  })
  await flushPromises()
  ;(w.vm as any).toggle({ currentTarget: w.find('button').element })
  await flushPromises()
  // Tests run PrimeVue unstyled, so the square has no class; take the picker's own ref to it.
  const square = (w.vm as any).colorPicker?.colorSelector
  expect(square, 'colour square rendered').toBeTruthy()
  return { w, square: square as HTMLElement }
}

// jsdom reports the square at (0,0), so page coordinates are square coordinates.
const clickSquare = async (square: HTMLElement, x: number, y: number) => {
  const ev = new MouseEvent('mousedown', { bubbles: true, clientX: x, clientY: y })
  Object.defineProperty(ev, 'pageX', { value: x })
  Object.defineProperty(ev, 'pageY', { value: y })
  square.dispatchEvent(ev)
  document.dispatchEvent(new MouseEvent('mouseup', { bubbles: true }))
  await flushPromises()
}

describe('CInputColorPicker', () => {
  it('picks a colour from the square when opened on black', async () => {
    const { w, square } = await openPicker('#000000FF')
    await clickSquare(square, 140, 10)

    const emitted = w.emitted('update:modelValue') ?? []
    expect(emitted.length).toBe(1)
    const [value] = emitted[0] as string[]
    expect(value).toMatch(/^#[0-9A-F]{8}$/)
    expect(value).not.toBe('#000000FF')
  })

  it('emits a pick from transparent once, with full opacity', async () => {
    const { w, square } = await openPicker('transparent')
    await clickSquare(square, 140, 10)

    const emitted = w.emitted('update:modelValue') ?? []
    expect(emitted.length).toBe(1)
    expect((emitted[0] as string[])[0]).toMatch(/^#[0-9A-F]{6}FF$/)
  })

  it('leaves a chromatic value its own hue', async () => {
    const { w, square } = await openPicker('#0000FFFF')
    // PrimeVue reads `pageY || touches`, so a coordinate of 0 is read as a touch.
    await clickSquare(square, 150, 1)

    const [[value]] = w.emitted('update:modelValue') as string[][]
    expect(value).toMatch(/^#0000[0-9A-F]{2}FF$/)
  })
})
