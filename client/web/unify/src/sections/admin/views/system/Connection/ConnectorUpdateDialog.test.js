import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import ConnectorUpdateDialog from './ConnectorUpdateDialog.vue'

const CDialogStub = {
  name: 'CDialog',
  props: ['visible', 'title', 'size'],
  emits: ['update:visible'],
  template: '<div v-if="visible" :data-title="title"><slot /><slot name="footer" /></div>',
}

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\')">{{ label }}</button>',
}

const mountDialog = connector =>
  mountWithContext(
    ConnectorUpdateDialog,
    {},
    { props: { connector }, global: { stubs: { CDialog: CDialogStub, Button: ButtonStub } } },
  )

const drive = updateChanges => ({
  connectionID: '7',
  meta: { short: 'Google Drive' },
  updateChanges,
})

describe('ConnectorUpdateDialog', () => {
  it('lists what is new, changed and removed, each in its own section', () => {
    const w = mountDialog(
      drive([
        { change: 'added', part: 'setup' },
        { change: 'changed', part: 'triggers', names: ['File Created'] },
        { change: 'removed', part: 'operations', names: ['Search Files'] },
        { change: 'added', part: 'operations', names: ['Copy File', 'Find Files'] },
        { change: 'changed', part: 'operations', names: ['Upload File'] },
        { change: 'renamed', part: 'details' },
      ]),
    )

    const sections = w.findAll('section').map(s => s.attributes('data-test-id'))
    expect(sections).toEqual([
      'connector-update-added',
      'connector-update-changed',
      'connector-update-removed',
    ])
    const items = change =>
      w.findAll(`[data-test-id="connector-update-${change}"] li`).map(li => li.text())
    expect(items('added')).toEqual(['Copy File', 'Find Files', 'setup'])
    expect(items('changed')).toEqual(['Upload File', 'File Created'])
    expect(items('removed')).toEqual(['Search Files'])
    expect(w.find('[data-test-id="connector-update-added"]').text()).toMatch(
      /(New|system\.connections\.update\.changes\.added)\s*3/,
    )
  })

  it('leaves out a section with nothing in it', () => {
    const w = mountDialog(drive([{ change: 'changed', part: 'address' }]))

    expect(w.findAll('section').map(s => s.attributes('data-test-id'))).toEqual([
      'connector-update-changed',
    ])
  })

  it('asks to update or cancel, and shows nothing without a connector', async () => {
    const w = mountDialog(drive([]))
    await w.find('[data-test-id="connector-update-accept"]').trigger('click')
    await w.find('[data-test-id="connector-update-cancel"]').trigger('click')
    expect(Object.keys(w.emitted())).toEqual(expect.arrayContaining(['accept', 'cancel']))

    expect(mountDialog(null).find('[data-test-id="connector-update-message"]').exists()).toBe(false)
  })
})
