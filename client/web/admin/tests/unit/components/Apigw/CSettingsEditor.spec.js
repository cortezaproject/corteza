import { expect } from 'chai'
import { createLocalVue, mount } from '@vue/test-utils'
import BootstrapVue from 'bootstrap-vue'
import CSettingsEditor from 'corteza-webapp-admin/src/components/Apigw/CSettingsEditor'

const localVue = createLocalVue()
localVue.use(BootstrapVue)

const labels = {
  'profiler.scope.disabled': 'Désactivé',
  'profiler.scope.filter': 'Par route',
  'profiler.scope.global': 'Toutes les routes',
  'profiler.filterHint': 'Activer le filtre sur chaque route.',
}

function mountSettings (settings) {
  return mount(CSettingsEditor, {
    localVue,
    propsData: { settings },
    mocks: { $t: key => labels[key] || key },
    stubs: ['c-button-submit'],
  })
}

describe('Gateway tracing settings', () => {
  it('opens with the saved mode selected and a translated hint for individual routes', () => {
    const wrapper = mountSettings({ 'apigw.profiler.enabled': true, 'apigw.profiler.global': false })
    expect(wrapper.find('input[value="filter"]').element.checked).to.equal(true)
    expect(wrapper.text()).to.include(labels['profiler.scope.filter'])
    expect(wrapper.text()).to.include(labels['profiler.filterHint'])
  })

  it('submits the profiler flags for each mode when the settings were initially absent', async () => {
    const wrapper = mountSettings({})
    for (const [index, [mode, enabled, global]] of [
      ['filter', true, false],
      ['global', true, true],
      ['disabled', false, false],
    ].entries()) {
      await wrapper.find(`input[value="${mode}"]`).setChecked()
      wrapper.find('c-button-submit-stub').vm.$emit('submit')
      const [settings] = wrapper.emitted('submit')[index]
      expect(settings['apigw.profiler.enabled']).to.equal(enabled)
      expect(settings['apigw.profiler.global']).to.equal(global)
      expect(wrapper.text().includes(labels['profiler.filterHint'])).to.equal(mode === 'filter')
    }
  })
})
