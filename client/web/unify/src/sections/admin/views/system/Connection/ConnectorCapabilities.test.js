import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import ConnectorCapabilities from './ConnectorCapabilities.vue'

const mountCaps = connection =>
  mountWithContext(
    ConnectorCapabilities,
    {},
    { props: { connection }, global: { directives: { tooltip: {} } } },
  )

const chips = (w, key) =>
  w
    .find(`[data-test-id="connector-capabilities-${key}"]`)
    .findAll('[data-test-id="connector-capability"] > span:first-child')
    .map(c => c.text())

describe('ConnectorCapabilities', () => {
  it('lists functions, triggers and the resources that allow calls', () => {
    const w = mountCaps({
      operations: [
        { handle: 'send-email', meta: { short: 'Send Email' } },
        { handle: 'find-email' },
      ],
      resources: [
        {
          handle: 'emails',
          meta: { short: 'Emails' },
          operations: { list: {}, read: {} },
          webhooks: [{ event: 'emailReceived', meta: { short: 'Email Received' } }],
        },
        { handle: 'channels', operations: {}, webhooks: [{ event: 'fileCreated' }] },
      ],
    })

    expect(chips(w, 'functions')).toEqual(['Send Email', 'Find email'])
    expect(chips(w, 'triggers')).toEqual(['Email Received', 'File Created'])
    expect(chips(w, 'resources')).toEqual(['Emails'])
    const calls = w
      .find('[data-test-id="connector-capabilities-resources"]')
      .findAllComponents({ name: 'CTypeChip' })
      .map(c => c.text())
    expect(calls).toHaveLength(2)
  })

  it('leaves out empty groups and renders nothing for a bare connector', () => {
    const w = mountCaps({ operations: [{ handle: 'ping' }], resources: [] })
    expect(w.find('[data-test-id="connector-capabilities-triggers"]').exists()).toBe(false)
    expect(chips(w, 'functions')).toEqual(['Ping'])

    expect(mountCaps({}).find('[data-test-id="connector-capabilities"]').exists()).toBe(false)
  })

  it('shows the first sentence of a description and the rest on More', async () => {
    const w = mountCaps({
      operations: [
        { handle: 'find', meta: { short: 'Find', description: 'Finds mail. Note: ids only.' } },
        { handle: 'send', meta: { short: 'Send', description: 'Sends mail.' } },
      ],
    })
    const texts = () =>
      w.findAll('[data-test-id="connector-capability-description"]').map(n => n.text())

    expect(texts()[0]).toBe('Finds mail. system.connections.capabilities.more')
    expect(texts()[1]).toBe('Sends mail.')
    expect(w.findAll('[data-test-id="connector-capability-more"]')).toHaveLength(1)

    await w.find('[data-test-id="connector-capability-more"]').trigger('click')
    expect(texts()[0]).toBe('Finds mail. Note: ids only. system.connections.capabilities.less')
  })
})
