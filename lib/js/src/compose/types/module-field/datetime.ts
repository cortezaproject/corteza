// @todo option to allow only time entry
// @todo option to allow multiple entries
// @todo option to allow duplicates
import type { Moment } from 'moment'
import { ModuleField, Registry, Options, defaultOptions } from './base'
import { Apply } from '../../../cast'
import * as fmt from '../../../formatting'
import { parseDateTime } from '../../../formatting/parse'

type MomentFn = typeof import('moment')

// Moment, loaded on demand: only a stored format string, relative output
// and a value in none of the stored shapes need it.
let momentFn: MomentFn | null = null
let momentLoading: Promise<void> | null = null

export function momentLoaded(): boolean {
  return momentFn !== null
}

export function loadMoment(): Promise<void> {
  if (!momentLoading) {
    momentLoading = import('moment').then(m => {
      momentFn = ((m as unknown as { default?: MomentFn }).default || m) as MomentFn
    })
  }
  return momentLoading
}

const valid = (d: Date): Date | null => (isNaN(d.getTime()) ? null : d)

// The shapes the server stores (RFC 3339, a date, a time) and the form's
// date and time, read as moment reads them with the field's formats:
// fractions of a second dropped, a time alone placed on today.
const FULL = /^(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.\d+)?(Z|[+-]\d\d:?\d\d)$/
const DATE_TIME = /^(\d{4})-(\d\d)-(\d\d) (\d\d):(\d\d)(?::\d\d)?$/
const DATE = /^(\d{4})-(\d\d)-(\d\d)$/
const TIME = /^(\d\d):(\d\d)(?::\d\d)?$/

function readStored(value: unknown): Date | null {
  if (value instanceof Date) return value
  if (typeof value !== 'string') return null

  let m = FULL.exec(value)
  if (m) {
    return valid(parseDateTime(`${m[1]}-${m[2]}-${m[3]}T${m[4]}:${m[5]}:${m[6]}${m[7]}`))
  }
  m = DATE_TIME.exec(value) || DATE.exec(value)
  if (m) {
    return valid(parseDateTime(`${m[1]}-${m[2]}-${m[3]}${m[4] ? `T${m[4]}:${m[5]}` : ''}`))
  }
  m = TIME.exec(value)
  if (m && +m[1] < 24 && +m[2] < 60) {
    const d = new Date()
    d.setHours(+m[1], +m[2], 0, 0)
    return d
  }
  return null
}

// moment(value, 'YYYY-MM-DD'): the leading date, at local midnight.
function readStoredDate(value: unknown): Date | null {
  if (value instanceof Date) return value
  if (typeof value !== 'string') return null
  const m = /^(\d{4})-(\d\d)-(\d\d)/.exec(value)
  return m ? valid(parseDateTime(`${m[1]}-${m[2]}-${m[3]}`)) : null
}

const isMoment = (v: unknown): v is Moment =>
  !!v && typeof v === 'object' && (v as { _isAMomentObject?: boolean })._isAMomentObject === true

const kind = 'DateTime'

interface DateTimeOptions extends Options {
  format: string
  onlyDate: boolean
  onlyTime: boolean
  onlyPastValues: boolean
  onlyFutureValues: boolean
  outputRelative: boolean
  multiDelimiter: string
}

const defaults = (): Readonly<DateTimeOptions> =>
  Object.freeze({
    ...defaultOptions(),
    format: '',
    multiDelimiter: '\n',
    onlyDate: false,
    onlyFutureValues: false,
    onlyPastValues: false,
    onlyTime: false,
    outputRelative: false,
  })

export class ModuleFieldDateTime extends ModuleField {
  readonly kind = kind

  options: DateTimeOptions = { ...defaults() }

  constructor(i?: Partial<ModuleFieldDateTime>) {
    super(i)
    this.applyOptions(i?.options)
  }

  applyOptions(o?: Partial<DateTimeOptions>): void {
    if (!o) return
    super.applyOptions(o)

    Apply(this.options, o, String, 'format', 'multiDelimiter')
    Apply(
      this.options,
      o,
      Boolean,
      'onlyDate',
      'onlyTime',
      'onlyPastValues',
      'onlyFutureValues',
      'outputRelative',
    )
  }

  /**
   * Loads moment for the values that need it; resolves once it is there.
   */
  loadMoment(): Promise<void> {
    return loadMoment()
  }

  /**
   * Whether formatting this value takes moment, which loadMoment() brings in.
   */
  needsMoment(value: unknown): boolean {
    if (value === 'Invalid date') return false
    const o = this.options
    if (o.outputRelative || o.format.length > 0) return true
    if (isMoment(value)) return false
    if (o.onlyDate && !o.onlyTime) return readStoredDate(value) === null
    return readStored(value) === null
  }

  /**
   * The value as people read it; null while moment is still loading for a
   * value that needs it (see needsMoment).
   */
  formatValue(value: string | Moment | Date): string | null {
    if (value === 'Invalid date') {
      return null
    }

    if (this.needsMoment(value)) {
      if (!momentFn) {
        void loadMoment()
        return null
      }
      return this.formatWithMoment(value, momentFn)
    }

    const o = this.options
    const at = isMoment(value) ? value.toDate() : value

    if (o.onlyTime) {
      return fmt.time(readStored(at))
    } else if (o.onlyDate) {
      return fmt.date(readStoredDate(at))
    } else {
      return fmt.fullDateTime(readStored(at))
    }
  }

  private formatWithMoment(value: string | Moment | Date, moment: MomentFn): string {
    const o = this.options
    const m = moment(value, ['YYYY-MM-DDTHH:mm:ssZ', 'YYYY-MM-DD HH:mm', 'YYYY-MM-DD', 'HH:mm'])

    if (o.outputRelative) {
      return m.fromNow()
    } else if (o.format.length > 0) {
      return m.format(o.format)
    } else if (o.onlyTime) {
      return fmt.time(m)
    } else if (o.onlyDate) {
      return fmt.date(moment(value, 'YYYY-MM-DD'))
    } else {
      return fmt.fullDateTime(m)
    }
  }

  /**
   * Checks if given value is in the future
   * @param {String|Array<String>} v Value (in DateTime) to check
   * @param {Moment} now Time reference
   * @returns {undefined|String} undefined if valid, Error string if invalid
   */
  checkFuture(v: string | string[], now: Date | Moment = new Date()): undefined | string {
    if (!this.options.onlyFutureValues) {
      return undefined
    }

    if (!Array.isArray(v)) {
      v = [v]
    }
    if (v.find(v => parseDateTime(v).getTime() < now.valueOf())) {
      return 'notification.field-datetime.valueNotFuture'
    }
    return undefined
  }

  /**
   * Checks if given value is in the past
   * @param {String|Array<String>} v Value (in DateTime) to check
   * @param {Moment} now Time reference
   * @returns {undefined|String} undefined if valid, Error string if invalid
   */
  checkPast(v: string | string[], now: Date | Moment = new Date()): undefined | string {
    if (!this.options.onlyPastValues) {
      return undefined
    }

    if (!Array.isArray(v)) {
      v = [v]
    }
    if (v.find(v => parseDateTime(v).getTime() > now.valueOf())) {
      return 'notification.field-datetime.valueNotPast'
    }
  }

  /**
   * Checks if given value is valid for this field
   * @param {String} v Value (in DateTime) to check
   * @param {Moment} now Reference time used to compare
   * @returns {Array<>} Array of issues; empty if none
   */
  validate(v: string | string[], now: Date | Moment = new Date()): string[] {
    let err = this.checkFuture(v, now)
    err = err || this.checkPast(v, now)

    if (err) {
      return [err]
    }

    return []
  }
}

Registry.set(kind, ModuleFieldDateTime)
