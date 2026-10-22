/* eslint-disable no-unused-expressions */
/* global jest */
import { expect } from 'chai'
import { shallowMount, createLocalVue } from '@vue/test-utils'
import BootstrapVue from 'bootstrap-vue'
import CProfilerRouteHits from 'corteza-webapp-admin/src/components/Apigw/Profiler/CProfilerRouteHits'

jest.mock('@cortezaproject/corteza-js', () => ({ fmt: {} }), { virtual: true })

describe('components/Apigw/Profiler/CProfilerRouteHits.vue', () => {
  let localVue

  beforeEach(() => {
    localVue = createLocalVue()
    localVue.use(BootstrapVue)
  })

  it('purges hits by the route IDs they were captured on, not by the route path key', async () => {
    const apigwProfilerPurge = jest.fn(() => Promise.resolve())

    const wrapper = shallowMount(CProfilerRouteHits, {
      localVue,
      mocks: {
        $t: (key) => key,
        $SystemAPI: { apigwProfilerPurge },
        $route: { query: {} },
        $router: { replace: jest.fn() },
      },
      stubs: ['c-input-confirm', 'font-awesome-icon'],
    })

    wrapper.vm.loadItems = jest.fn()
    wrapper.vm.toastSuccess = jest.fn()
    wrapper.vm.toastErrorHandler = () => () => {}

    await wrapper.setData({
      filter: { routeID: 'L3Byb2ZpbGVk' },
      items: [{ route: '11' }, { route: '11' }, { route: '0' }, { route: '22' }],
    })

    expect(wrapper.vm.routeIDs).to.deep.equal(['11', '22'])

    wrapper.vm.purgeRequests()
    expect(wrapper.vm.processingPurge).to.be.true

    await new Promise(resolve => setTimeout(resolve))

    expect(apigwProfilerPurge.mock.calls.map(([{ routeID }]) => routeID)).to.deep.equal(['11', '22'])
    expect(wrapper.vm.processingPurge).to.be.false

    wrapper.destroy()
  })
})
