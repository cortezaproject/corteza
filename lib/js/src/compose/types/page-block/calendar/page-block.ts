import lodash from 'lodash-es'
import { Apply } from '../../../../cast'
import { PageBlock, Registry, BlockIssue, isUnsetID } from '../base'
import Feed, { FeedInput } from './feed'
import { RecordFeed } from './feed-record'
import { ReminderFeed } from './feed-reminder'
import { makeColors } from './shared'
const { merge } = lodash

const kind = 'Calendar'

// Map of < V4 view names to >= V4 view names
const legacyViewMapping: { [old: string]: string } = {
  month: 'dayGridMonth',
  agendaMonth: 'dayGridMonth',
  agendaWeek: 'timeGridWeek',
  agendaDay: 'timeGridDay',
  listMonth: 'listMonth',
}

interface Header {
  left: string
  center: string
  right: string
}

interface CalendarOptionsHeader {
  hide: boolean
  views: string[]
  hidePrevNext: boolean
  hideToday: boolean
  hideTitle: boolean
}

interface Options {
  defaultView: string
  feeds: Array<Feed>
  header: Partial<CalendarOptionsHeader>
  locale: string
  refreshRate: number
  showRefresh: boolean
  magnifyOption: string
  eventDisplayOption: string
  openRecordInEditMode: boolean
  enableRecordPageNavigation: boolean
}

const defaults: Readonly<Options> = Object.freeze({
  defaultView: '',
  feeds: [],
  header: {},
  locale: 'en-gb',
  refreshRate: 0,
  showRefresh: false,
  magnifyOption: '',
  eventDisplayOption: 'sameTab',
  openRecordInEditMode: false,
  enableRecordPageNavigation: true,
})

/**
 * Helper class to help define calendar's functionality
 */
export class PageBlockCalendar extends PageBlock {
  readonly kind = kind
  public options: Options = { ...defaults }

  static feedResources = Object.freeze({
    record: 'compose:record',
    reminder: 'system:reminder',
  })

  constructor(i?: PageBlock | Partial<PageBlock>) {
    super(i)
    this.applyOptions(i?.options as Partial<Options>)
  }

  applyOptions(o?: Partial<Options>): void {
    if (!o) return
    Apply(this.options, o, Number, 'refreshRate')

    Apply(
      this.options,
      o,
      Boolean,
      'showRefresh',
      'openRecordInEditMode',
      'enableRecordPageNavigation',
    )

    Apply(this.options, o, String, 'magnifyOption', 'eventDisplayOption')

    this.options.defaultView = PageBlockCalendar.handleLegacyView(o.defaultView) || 'dayGridMonth'
    this.options.feeds = (o.feeds || []).map(f => new Feed(f))
    this.options.header = merge({}, this.options.header, o.header, {
      views: PageBlockCalendar.handleLegacyViews(
        o.header?.views || ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'],
      ),
    })

    this.options.locale = o.locale || 'en-gb'
  }

  /**
   * Generates a header object of fullcalendar
   * @returns {Object}
   */
  getHeader(): Header | undefined {
    const h = this.options.header
    if (h.hide) {
      return
    }

    // Show view buttons only when 2 or more are selected
    let right = ''

    if (h.views && h.views.length >= 2) {
      right = this.reorderViews(h.views).join(',')
    }

    return {
      left: `${h.hidePrevNext ? '' : 'prev,next'} ${h.hideToday ? '' : 'today'}`.trim(),
      center: `${h.hideTitle ? '' : 'title'}`,
      right,
    }
  }

  /**
   * Provides a list of available views.
   * @note When adding new ones, make sure included plugins support it.
   * @returns {Array}
   */
  static availableViews(): Array<string> {
    return ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth']
  }

  /**
   * Reorder views according to available views array order.
   * @param {Array} views Array of views to filter & sort
   */
  reorderViews(views: string[] = []): Array<string> {
    return PageBlockCalendar.availableViews()
      .filter(v => views.find(fv => fv === v))
      .map(v => v)
  }

  /**
   * Converts old < V4 view names to >= V4 view names.
   * @note It wil preserve fields that don't need to/can't be converted
   * @param {string} views converted view name
   */
  static handleLegacyView(views = 'dayGridMonth'): string {
    return legacyViewMapping[views] || views
  }

  /**
   * Converts old < V4 view names to >= V4 view names.
   * @note It wil preserve fields that don't need to/can't be converted
   * @param {string[]} views converted view names
   */
  static handleLegacyViews(views: string[]): string[] {
    return views.map(v => legacyViewMapping[v] || v)
  }

  static makeFeed(f?: FeedInput): Feed {
    return new Feed(f)
  }

  static ReminderFeed = ReminderFeed
  static RecordFeed = RecordFeed
  static makeColors = makeColors

  validate(): Array<BlockIssue> {
    const ee = super.validate()

    if (!this.options.feeds.length) {
      ee.push({ option: 'feeds', labelKey: 'block.issue.noFeeds' })
      return ee
    }

    // Only a record feed is mapped onto a module; a reminder feed carries its
    // own dates and title.
    this.options.feeds.forEach((f, i) => {
      if (f.resource && f.resource !== PageBlockCalendar.feedResources.record) return

      if (isUnsetID(f.options?.moduleID)) {
        ee.push({ option: `feeds.${i}.moduleID`, labelKey: 'block.issue.feedModule' })
      }
      if (!f.startField) {
        ee.push({ option: `feeds.${i}.startField`, labelKey: 'block.issue.feedStartField' })
      }
    })

    return ee
  }
}

Registry.set(kind, PageBlockCalendar)
