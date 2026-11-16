import { expect } from 'chai'
import { RecordFeed } from './feed-record'
import { Module } from '../../module'
import { Namespace } from '../../namespace'

describe('calendar record feed', () => {
  const module = new Module({
    moduleID: '301',
    namespaceID: '201',
    fields: [
      { name: 'title', kind: 'String' },
      { name: 'start', kind: 'DateTime' },
      { name: 'end', kind: 'DateTime' },
    ],
  })

  const feed = {
    startField: 'start',
    endField: 'end',
    titleField: 'title',
    allDay: false,
    options: { moduleID: '301', color: '#E56B5B', prefilter: '' },
  }

  const range = { start: new Date('2026-10-01'), end: new Date('2026-11-01') }

  async function eventsFor(record: object) {
    const api = {
      recordList: () =>
        Promise.resolve({
          set: [
            {
              recordID: '401',
              moduleID: '301',
              values: [
                { name: 'title', value: 'Visit' },
                { name: 'start', value: '2026-10-15T10:00:00Z' },
              ],
              ...record,
            },
          ],
        }),
    }

    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    return RecordFeed(api as any, module, new Namespace({ namespaceID: '201' }), feed as any, range)
  }

  it('colours the event with its feed colour', async () => {
    const [event] = await eventsFor({})
    expect(event).to.include({ color: 'rgba(229,107,91,1)', contrastColor: '#000' })
  })

  it('marks a start with no end as a moment, and a span as not one', async () => {
    const [point] = await eventsFor({})
    expect(point.className).to.include('event-point')

    const [span] = await eventsFor({
      values: [
        { name: 'title', value: 'Visit' },
        { name: 'start', value: '2026-10-15T10:00:00Z' },
        { name: 'end', value: '2026-10-15T11:00:00Z' },
      ],
    })
    expect(span.className).to.not.include('event-point')
  })

  it('tells the event whether its record may be edited', async () => {
    const [editable] = await eventsFor({ canUpdateRecord: true })
    expect(editable.extendedProps).to.include({ recordID: '401', canUpdateRecord: true })

    const [readOnly] = await eventsFor({ canUpdateRecord: false })
    expect(readOnly.extendedProps).to.include({ recordID: '401', canUpdateRecord: false })
  })
})
