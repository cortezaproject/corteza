import { expect } from 'chai'
import { createLocalVue, shallowMount } from '@vue/test-utils'
import BootstrapVue from 'bootstrap-vue'
import FunctionConfigurator from '../../../../src/components/Configurator/Function'

const localVue = createLocalVue()
localVue.use(BootstrapVue)

const labels = {
  'catalog:functions.apigwBodyReadFile': 'Lire un fichier',
  'catalog:parameterOverrides.apigwBodyReadFile.name': 'Champ du formulaire',
}
const functions = [
  {
    ref: 'apigwBodyReadFile',
    meta: { short: 'Read uploaded file' },
    parameters: [{ name: 'name', types: ['String'], meta: { label: 'Name' } }],
  },
  { ref: 'customAction', meta: { short: 'Custom action' } },
]

async function openStep (config) {
  const wrapper = shallowMount(FunctionConfigurator, {
    localVue,
    propsData: { item: { config, node: {} } },
    mocks: {
      $t: (key, { defaultValue } = {}) => labels[key] || defaultValue || key,
      $AutomationAPI: {
        functionList: async () => ({ set: functions }),
        typeList: async () => ({ set: [] }),
      },
      toastErrorHandler: () => err => { throw err },
    },
    stubs: ['c-input-select', 'font-awesome-icon', 'portal'],
  })
  await new Promise(resolve => wrapper.vm.$watch('processing', resolve))
  return wrapper
}

describe('Workflow function labels', () => {
  it('reopens a saved step with translated labels and preserves the function and argument identifiers', async () => {
    const argument = { target: 'name', type: 'String', value: 'attachment' }
    const config = { stepID: '1', ref: 'apigwBodyReadFile', arguments: [{ ...argument }] }
    const wrapper = await openStep(config)

    expect(wrapper.vm.functionTypes).to.deep.include({
      value: 'apigwBodyReadFile',
      text: 'Lire un fichier',
      originalLabel: 'Read uploaded file',
      disabled: false,
    })
    expect(wrapper.vm.args[0].label).to.equal('Champ du formulaire')
    expect(config.ref).to.equal('apigwBodyReadFile')
    expect(config.arguments).to.deep.equal([argument])
  })

  it('uses the supplied label when a custom function has no translation', async () => {
    const config = { stepID: '1' }
    const wrapper = await openStep(config)
    wrapper.vm.functionChanged('customAction')

    expect(config.ref).to.equal('customAction')
    expect(wrapper.emitted('update-default-value')[0][0].value).to.equal('Custom action')
  })
})
