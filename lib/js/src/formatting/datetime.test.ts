import { expect } from 'chai'
import moment from 'moment'
import { date, fullDateTime, time } from './datetime'
import { parseDateTime } from './parse'

// The formatters read dates without moment. These tests hold them to what
// moment read before, for a fixed set of values, in several time zones and
// languages: every string a person sees must come out the same.

moment.suppressDeprecationWarnings = true

export const ZONES = ['UTC', 'Europe/Ljubljana', 'America/New_York', 'Asia/Kolkata']
export const LANGUAGES = ['en-US', 'sl-SI', 'hr-HR', 'de-DE', 'ja-JP']

export const VALUES: unknown[] = [
  '2021-09-08T09:41:00Z',
  '2021-09-08T09:41:00+02:00',
  '2021-09-08T09:41:00-0530',
  '2021-09-08T09:41:00+05',
  '2021-09-08T09:41:00.123Z',
  '2021-09-08T09:41:00,5Z',
  '2021-09-08T09:41:00.1239Z',
  '2021-09-08T09:41:59.999+01:00',
  '2021-09-08T09:41',
  '2021-09-08 09:41:30',
  '2021-09-08T09',
  '2021-09-08',
  '2021-09',
  '2021',
  '20210908',
  '20210908T094100',
  '20210908T094100Z',
  '202109',
  '2021-251',
  '2021251',
  '2021-W36-3',
  '2021W363',
  '2021-W36',
  '2020-W53-7',
  '2021-W53-1',
  '2021-W01-1',
  '2021-W36-8',
  '2021-W36T10:00',
  '2021-09T10:00',
  '2021-366',
  '2020-366',
  '2021-02-29',
  '2020-02-29',
  '2021-13-01',
  '2021-00-10',
  '2021-09-08T24:00:00',
  '2021-09-08T24:00:01',
  '2021-09-08T23:60',
  '2021-12-31T24:00Z',
  '0050-03-01',
  '0000-01-01T00:00:00Z',
  '+002021-09-08',
  '-000050-01-01T00:00:00Z',
  '  2021-09-08T09:41:00Z',
  '2021-09-08T09:41:00 Z',
  '2021-03-28T02:30',
  '2021-10-31T02:30',
  '2021-03-14T02:30',
  '2021-11-07T01:30',
  'Tue, 01 Nov 2016 01:23:45 +0100',
  'Wed, 01 Nov 2016 01:23:45 GMT',
  '01 Nov 16 01:23 EST',
  '01 Nov 99 01:23 PDT',
  'Tue, 01 Nov 2016 01:23:45 (a comment) PST',
  '1 Nov 2016 01:23:45 Z',
  '31 Feb 2016 01:23:45 +0000',
  '/Date(1631094060000)/',
  '/Date(-1000)/',
  'Date(5)',
  'September 8, 2021 09:41',
  '2021/09/08',
  '09:41:00',
  '09:41',
  'Invalid date',
  'garbage',
  '',
  null,
  1631094060000,
  0,
  -1,
  new Date(Date.UTC(2021, 8, 8, 9, 41)),
  new Date(NaN),
  moment('2021-09-08T09:41:00Z'),
  moment('nope'),
  [2021, 8, 8, 9, 41],
  [2021],
  ['2021', '8', '30'],
  [2021, 1, 30],
  {},
  { year: 2021, month: 8, day: 8, hour: 9 },
  { y: 2021, M: 8, D: 8, h: 9, m: 41 },
  { Year: 2021, months: 1, date: 30 },
  { year: 2021, date: 3, day: 9 },
  true,
]

const label = (v: unknown): string =>
  v instanceof Date ? `Date(${v.getTime()})` : moment.isMoment(v) ? 'moment' : JSON.stringify(v)

// What a formatter returns, or the error it throws, as one comparable string.
function outcome(run: () => string): string {
  try {
    return run()
  } catch (e) {
    return `throws ${(e as Error).name}`
  }
}

const momentMs = (v: unknown): number =>
  moment(v as moment.MomentInput)
    .toDate()
    .getTime()

// The formatters as they were, reading through moment.
const legacy = (v: unknown, lang: string, options: Intl.DateTimeFormatOptions): string =>
  outcome(() =>
    new Intl.DateTimeFormat(lang, options).format(moment(v as moment.MomentInput).toDate()),
  )

export function inZone(zone: string, body: () => void): void {
  const before = process.env.TZ
  process.env.TZ = zone
  try {
    body()
  } finally {
    if (before === undefined) delete process.env.TZ
    else process.env.TZ = before
  }
}

export function inLanguage(language: string, body: () => void): void {
  const before = Object.getOwnPropertyDescriptor(globalThis, 'navigator')
  Object.defineProperty(globalThis, 'navigator', {
    value: { language, languages: [language] },
    configurable: true,
    writable: true,
  })
  try {
    body()
  } finally {
    if (before) Object.defineProperty(globalThis, 'navigator', before)
    else delete (globalThis as { navigator?: unknown }).navigator
  }
}

describe('formatting/datetime', () => {
  describe('parseDateTime reads every value as moment did', () => {
    for (const zone of ZONES) {
      it(`in ${zone}`, () => {
        inZone(zone, () => {
          const diffs = VALUES.map(v => [label(v), parseDateTime(v).getTime(), momentMs(v)])
            .filter(([, got, want]) => !Object.is(got, want))
            .map(([l, got, want]) => `${l}: got ${got}, moment ${want}`)
          expect(diffs).to.deep.equal([])
        })
      })
    }

    it('reads nothing as now', () => {
      const ms = parseDateTime(undefined).getTime()
      expect(Math.abs(ms - Date.now())).to.be.below(1000)
    })
  })

  describe('every formatter prints what it printed before', () => {
    const formatters: Array<[string, (v: unknown) => string, Intl.DateTimeFormatOptions]> = [
      ['fullDateTime', v => fullDateTime(v), { dateStyle: 'full', timeStyle: 'short' }],
      [
        'fullDateTime medium',
        v => fullDateTime(v, { dateStyle: 'medium', timeStyle: 'short' }),
        { dateStyle: 'medium', timeStyle: 'short' },
      ],
      ['date', v => date(v), { dateStyle: 'short' }],
      ['time', v => time(v), { timeStyle: 'short' }],
      [
        'time with seconds',
        v => time(v, { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
        { hour: '2-digit', minute: '2-digit', second: '2-digit' },
      ],
    ]

    for (const zone of ZONES) {
      for (const lang of LANGUAGES) {
        it(`in ${zone}, ${lang}`, () => {
          inZone(zone, () =>
            inLanguage(lang, () => {
              const diffs: string[] = []
              for (const [name, run, options] of formatters) {
                for (const v of VALUES) {
                  const got = outcome(() => run(v))
                  const want = legacy(v, lang, options)
                  if (got !== want) diffs.push(`${name}(${label(v)}): "${got}" ≠ "${want}"`)
                }
              }
              expect(diffs).to.deep.equal([])
            }),
          )
        })
      }
    }
  })
})
