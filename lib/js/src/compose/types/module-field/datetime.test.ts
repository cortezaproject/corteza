import { expect } from 'chai'
import moment, { Moment } from 'moment'
import { ModuleFieldDateTime, loadMoment, momentLoaded } from './datetime'
import * as fmt from '../../../formatting'
import { LANGUAGES, ZONES, inLanguage, inZone } from '../../../formatting/datetime.test'

// A DateTime field reads its stored values without moment and loads moment
// only for a stored format string, relative output or an unusual value.
// These tests hold every option to what the field printed when it always
// read through moment.

moment.suppressDeprecationWarnings = true

const VALUES: unknown[] = [
  '2021-09-08T09:41:00Z',
  '2021-09-08T09:41:00+02:00',
  '2021-09-08T09:41:00+0200',
  '2021-09-08T09:41:00+02',
  '2021-09-08T09:41:00.123Z',
  '2021-09-08T09:41:00.123456789-05:00',
  '2021-09-08T24:00:00Z',
  '2021-09-08T23:59:59Z',
  '2021-02-30T10:00:00Z',
  '2021-03-28T02:30:00+01:00',
  '2021-09-08T09:41',
  '2021-09-08T09:41:00',
  '2021-09-08 09:41',
  '2021-09-08 09:41:30',
  '2021-03-28 02:30',
  '2021-09-08',
  '2021-02-30',
  '2020-02-29',
  '0050-03-01',
  '09:41',
  '09:41:00',
  '23:59:59',
  '24:00',
  '9:41',
  'Invalid date',
  'garbage',
  ' 2021-09-08',
  '',
  undefined,
  new Date(Date.UTC(2021, 8, 8, 9, 41)),
  new Date(NaN),
  moment('2021-09-08T09:41:00Z'),
]

const OPTIONS: Array<Partial<ModuleFieldDateTime['options']>> = [
  {},
  { onlyDate: true },
  { onlyTime: true },
  { onlyDate: true, onlyTime: true },
  { format: 'DD.MM.YYYY HH:mm' },
  { format: 'LLLL' },
  { onlyDate: true, format: 'dddd Do MMMM' },
  { outputRelative: true },
]

// The field's formatValue as it was, reading every value through moment.
function legacyFormat(
  o: ModuleFieldDateTime['options'],
  value: string | Moment | Date,
): string | null {
  if (value === 'Invalid date') return null
  const m = moment(value, ['YYYY-MM-DDTHH:mm:ssZ', 'YYYY-MM-DD HH:mm', 'YYYY-MM-DD', 'HH:mm'])
  if (o.outputRelative) return m.fromNow()
  if (o.format.length > 0) return m.format(o.format)
  if (o.onlyTime) return fmt.time(m)
  if (o.onlyDate) return fmt.date(moment(value, 'YYYY-MM-DD'))
  return fmt.fullDateTime(m)
}

function outcome(run: () => string | null): string {
  try {
    return String(run())
  } catch (e) {
    return `throws ${(e as Error).name}`
  }
}

const label = (v: unknown): string =>
  v instanceof Date ? `Date(${v.getTime()})` : moment.isMoment(v) ? 'moment' : JSON.stringify(v)

const field = (options: Partial<ModuleFieldDateTime['options']>): ModuleFieldDateTime =>
  new ModuleFieldDateTime({ name: 'when', options } as Partial<ModuleFieldDateTime>)

describe('compose/types/module-field/datetime', () => {
  describe('before moment has loaded', () => {
    it('formats every stored shape without it', () => {
      expect(momentLoaded()).to.equal(false)
      const stored: Array<[object, string[]]> = [
        [{}, ['2021-09-08T09:41:00Z', '2021-09-08T09:41:00.5+02:00', '2021-09-08', '09:41:00']],
        [{ onlyDate: true }, ['2021-09-08', '2021-09-08T09:41:00Z']],
        [{ onlyTime: true }, ['09:41:00', '2021-09-08T09:41:00Z']],
      ]
      for (const [o, values] of stored) {
        for (const v of values) {
          const f = field(o)
          expect(f.needsMoment(v), `${JSON.stringify(o)} ${v}`).to.equal(false)
          expect(f.formatValue(v), `${JSON.stringify(o)} ${v}`).to.be.a('string')
        }
      }
      expect(momentLoaded()).to.equal(false)
    })

    it('returns nothing for a value that needs moment, and starts loading it', async () => {
      const f = field({ format: 'DD.MM.YYYY' })
      expect(f.needsMoment('2021-09-08')).to.equal(true)
      expect(f.formatValue('2021-09-08')).to.equal(null)
      expect(field({}).needsMoment('September 8, 2021')).to.equal(true)
      await loadMoment()
      expect(momentLoaded()).to.equal(true)
      expect(f.formatValue('2021-09-08')).to.equal('08.09.2021')
    })
  })

  describe('prints what it printed when every value went through moment', () => {
    before(() => loadMoment())

    for (const zone of ZONES) {
      for (const lang of LANGUAGES) {
        it(`in ${zone}, ${lang}`, () => {
          inZone(zone, () =>
            inLanguage(lang, () => {
              const diffs: string[] = []
              for (const options of OPTIONS) {
                const f = field(options)
                for (const v of VALUES) {
                  const got = outcome(() => f.formatValue(v as string))
                  const want = outcome(() => legacyFormat(f.options, v as string))
                  if (got !== want) {
                    diffs.push(`${JSON.stringify(options)} ${label(v)}: "${got}" ≠ "${want}"`)
                  }
                }
              }
              expect(diffs).to.deep.equal([])
            }),
          )
        })
      }
    }
  })

  describe('future and past checks', () => {
    const now = new Date(Date.UTC(2021, 8, 8, 12, 0))
    const values = [
      '2021-09-08T09:41:00Z',
      '2021-09-09',
      '2021-09-08T12:00:01+00:00',
      'garbage',
      '2030-01-01',
    ]

    for (const zone of ZONES) {
      it(`agree with moment in ${zone}`, () => {
        inZone(zone, () => {
          const future = field({ onlyFutureValues: true })
          const past = field({ onlyPastValues: true })
          for (const v of values) {
            const legacyFuture =
              moment(v) < moment(now) ? 'notification.field-datetime.valueNotFuture' : undefined
            const legacyPast =
              moment(v) > moment(now) ? 'notification.field-datetime.valueNotPast' : undefined
            expect(future.checkFuture(v, now), v).to.equal(legacyFuture)
            expect(past.checkPast(v, moment(now)), v).to.equal(legacyPast)
          }
          expect(future.validate(['2021-09-08T09:41:00Z'], now)).to.deep.equal([
            'notification.field-datetime.valueNotFuture',
          ])
        })
      })
    }
  })
})
