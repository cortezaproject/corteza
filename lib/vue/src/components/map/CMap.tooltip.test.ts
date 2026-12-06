import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import type { Map as LeafletMap, Marker } from 'leaflet'
import CMap from './CMap.vue'

describe('CMap marker tooltip', () => {
  it('shows a marker title as text, never as markup', async () => {
    const title = 'Acme <b id="xssprobe">BOLD</b>'
    const wrapper = mount(CMap, {
      props: { center: [46, 14], zoom: 8, markers: [{ value: [46, 14], title }] },
      attachTo: document.body,
    })
    const map = wrapper.emitted('ready')?.[0]?.[0] as LeafletMap
    await flushPromises()

    let opened = 0
    map.eachLayer(layer => {
      const l = layer as unknown as { getTooltip?: () => unknown; openTooltip?: () => void }
      // The marker on the real world; the other two copies carry the same tooltip.
      const lng = (layer as Marker).getLatLng?.().lng ?? 0
      if (l.getTooltip?.() && Math.abs(lng) <= 180) {
        l.openTooltip!()
        opened++
      }
    })
    expect(opened).toBe(1)

    const tip = document.querySelector('.leaflet-tooltip')
    expect(tip?.textContent).toBe(title)
    expect(document.querySelector('.leaflet-tooltip #xssprobe')).toBeNull()

    wrapper.unmount()
  })
})
