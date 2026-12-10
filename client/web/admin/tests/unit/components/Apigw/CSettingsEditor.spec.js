import { expect } from 'chai'
import { mount, createLocalVue } from '@vue/test-utils'
import BootstrapVue from 'bootstrap-vue'
import CSettingsEditor from 'corteza-webapp-admin/src/components/Apigw/CSettingsEditor'

describe('components/Apigw/CSettingsEditor.vue', () => {
  it('labels the profiler modes from the translation catalog', () => {
    const localVue = createLocalVue()
    localVue.use(BootstrapVue)

    const wrapper = mount(CSettingsEditor, {
      localVue,
      propsData: { settings: {} },
      mocks: { $t: (key) => `t:${key}` },
      stubs: ['c-button-submit'],
    })

    const labels = wrapper.findAll('label.btn').wrappers.map(w => w.text())

    expect(labels).to.deep.equal([
      't:profiler.disabled',
      't:profiler.enabled',
      't:profiler.global',
    ])
  })
})
