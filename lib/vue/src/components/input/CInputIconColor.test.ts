import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CInputIconColor from './CInputIconColor.vue'

const ICONS = ['pi pi-file', 'pi pi-home']

const mountDuo = (props: Record<string, unknown> = {}) =>
  mount(CInputIconColor, {
    props: { icons: ICONS, iconTestId: 'pg-icon', colorTestId: 'pg-color', ...props },
  })

const at = (w: ReturnType<typeof mountDuo>, id: string) => w.find(`[data-test-id="${id}"]`)

describe('CInputIconColor', () => {
  it('emits the icon and the hue picked', async () => {
    const w = mountDuo()
    await at(w, 'pg-icon-home').trigger('click')
    await at(w, 'pg-color-teal').trigger('click')
    expect(w.emitted('update:icon')).toEqual([['pi pi-home']])
    expect(w.emitted('update:color')).toEqual([['teal']])
  })

  it('draws the picked icon on its hue tile', () => {
    const w = mountDuo({ icon: 'pi pi-home', color: 'teal' })
    expect(at(w, 'pg-icon-home').classes()).toContain('bg-teal-600')
    expect(at(w, 'pg-icon-home').attributes('aria-pressed')).toBe('true')
    expect(at(w, 'pg-icon-file').classes()).not.toContain('bg-teal-600')
    expect(at(w, 'pg-color-teal').classes()).toContain('ring-2')
  })

  it('draws the picked icon bare when no hue is picked, with the plain swatch on', () => {
    const w = mountDuo({ icon: 'pi pi-home' })
    const picked = at(w, 'pg-icon-home').classes()
    expect(picked).toContain('border-primary')
    expect(picked.some(c => c.startsWith('bg-'))).toBe(false)
    expect(at(w, 'pg-color-none').attributes('aria-pressed')).toBe('true')
  })

  it('offers no icon only when allowed, and it reads as empty', async () => {
    expect(at(mountDuo(), 'pg-icon-none').exists()).toBe(false)
    const w = mountDuo({ icon: 'pi pi-home', allowNoneIcon: true, noneIconLabel: 'No icon' })
    expect(at(w, 'pg-icon-none').attributes('aria-label')).toBe('No icon')
    await at(w, 'pg-icon-none').trigger('click')
    expect(w.emitted('update:icon')).toEqual([['']])
  })

  it("draws the no-colour swatch as the no-icon button's crossed circle, titled", () => {
    const w = mountDuo({ noneColorLabel: 'No colour: icon only', allowNoneIcon: true })
    const none = at(w, 'pg-color-none')
    expect(none.find('i').classes()).toContain('pi-ban')
    expect(at(w, 'pg-icon-none').find('i').classes()).toContain('pi-ban')
    expect(none.attributes('title')).toBe('No colour: icon only')
    expect(at(w, 'pg-color-teal').find('i').exists()).toBe(false)
  })

  it('draws the picked no-colour swatch in the selection colour, else muted', () => {
    const picked = at(mountDuo(), 'pg-color-none').classes()
    expect(picked).toContain('text-primary')
    expect(picked).not.toContain('ring-2')
    const other = at(mountDuo({ color: 'teal' }), 'pg-color-none').classes()
    expect(other).toContain('text-muted-color')
    expect(other).not.toContain('text-primary')
  })

  it('draws the no-icon choice as an icon box holding a crossed circle', () => {
    const picked = at(mountDuo({ allowNoneIcon: true }), 'pg-icon-none')
    expect(picked.classes()).toEqual(
      expect.arrayContaining(['border', 'border-primary', 'text-primary']),
    )
    expect(picked.classes()).not.toContain('border-dashed')
    expect(picked.find('i').classes()).toEqual(['pi', 'pi-ban'])
    const other = at(mountDuo({ allowNoneIcon: true, icon: 'pi pi-home' }), 'pg-icon-none')
    expect(other.classes()).toContain('text-muted-color')
  })

  it('lifts icons and swatches 2px with a shadow on hover only, with room for it in the row', () => {
    const w = mountDuo({ icon: 'pi pi-home', color: 'teal', allowNoneIcon: true })
    for (const id of [
      'pg-icon-none',
      'pg-icon-home',
      'pg-icon-file',
      'pg-color-teal',
      'pg-color-none',
    ]) {
      const c = at(w, id).classes()
      expect(c).toEqual(
        expect.arrayContaining(['motion-safe:hover:-translate-y-0.5', 'hover:shadow-sm']),
      )
      expect(c.some(x => x.includes('scale'))).toBe(false)
    }
    for (const id of ['pg-icons', 'pg-colors']) {
      expect(at(w, id).classes()).toContain('p-0.5')
      // a negative margin would push the row past its column and scroll the pane
      expect(at(w, id).classes()).not.toContain('-m-0.5')
    }
  })

  it('leaves the plain swatch out when a hue is required', () => {
    expect(at(mountDuo(), 'pg-color-none').exists()).toBe(true)
    expect(at(mountDuo({ allowNoneColor: false }), 'pg-color-none').exists()).toBe(false)
  })

  it('locks only the hues when the colour is disabled, and says why', () => {
    const w = mountDuo({ colorDisabled: true, colorDisabledHint: 'Pick an icon first' })
    expect(at(w, 'pg-color-teal').attributes('disabled')).toBeDefined()
    expect(at(w, 'pg-icon-home').attributes('disabled')).toBeUndefined()
    expect(w.text()).toContain('Pick an icon first')
  })

  it('locks both when disabled', () => {
    const w = mountDuo({ disabled: true })
    expect(at(w, 'pg-icon-home').attributes('disabled')).toBeDefined()
    expect(at(w, 'pg-color-teal').attributes('disabled')).toBeDefined()
  })
})
