import { choiceField, fieldChoices, moduleField, textField, titleText } from '../engine'

// Flow 6.5, Calendar: a module's records on a month, week or day calendar,
// from a date field of theirs. It reads a module that has one and never
// makes one.

const K = 'project.console.companion.blocks.kinds.Calendar'

export const VIEWS = ['month', 'week', 'day']

// The calendar view each choice opens on.
export const VIEW_NAMES = { month: 'dayGridMonth', week: 'timeGridWeek', day: 'timeGridDay' }

// The field kinds an event's title can be read from, as Compose's calendar
// editor offers them.
export const TITLE_KINDS = ['String', 'Email', 'Url']

// The choice of no end date, or of no title field.
export const NO_FIELD = '-'

// The colour @Human gives a feed it is not told one for.
export const FEED_COLOR = '#09344E'

const dates = r => fieldChoices(r.module, ['DateTime'])
const titles = r => fieldChoices(r.module, TITLE_KINDS)

// A field of `choices` picked, while it is still one of them.
const kept = (choices, name) => choices.find(f => f.value === name)?.value || ''

// The start and the title fall back to the module's first fitting field when
// the one picked is not a field of the module picked now.
const start = r => kept(dates(r), r.a.startField) || dates(r)[0]?.value || ''
const end = r => (r.a.endField === start(r) ? '' : kept(dates(r), r.a.endField))
const eventTitle = r =>
  r.a.titleField === NO_FIELD ? '' : kept(titles(r), r.a.titleField) || titles(r)[0]?.value || ''

const view = r => (VIEWS.includes(r.a.view) ? r.a.view : 'month')

const none = r => ({ value: NO_FIELD, label: r.t(`${K}.none`) })

export default {
  kind: 'Calendar',
  key: '6.5',
  module: 'pick',
  moduleFits: m => m.fields.some(f => f.kind === 'DateTime'),
  intents: [
    { key: 'schedule', tag: 'common', seeds: { view: 'month' } },
    { key: 'load', seeds: { view: 'week' } },
    { key: 'deadlines' },
  ],
  switches: [
    { key: 'prevnext', on: true },
    { key: 'today', on: true },
  ],
  deps: ['modules'],
  defaults: r => ({
    title: r.module ? r.t(`${K}.defaultTitle`, { module: r.module.name }) : '',
    view: 'month',
  }),
  fields: r => [
    moduleField(r),
    {
      key: 'startField',
      type: 'select',
      label: r.t(`${K}.fields.startField.label`),
      value: start(r),
      options: dates(r),
      placeholder: r.t(`${K}.fields.startField.placeholder`),
      hint: r.t(`${K}.fields.startField.hint`),
      error: r.problems.find(p => p.key === 'startField')?.text || '',
    },
    {
      key: 'endField',
      type: 'select',
      label: r.t(`${K}.fields.endField.label`),
      value: end(r) || NO_FIELD,
      options: [none(r), ...dates(r).filter(f => f.value !== start(r))],
      hint: r.t(`${K}.fields.endField.hint`),
    },
    {
      key: 'titleField',
      type: 'select',
      label: r.t(`${K}.fields.titleField.label`),
      value: eventTitle(r) || NO_FIELD,
      options: [none(r), ...titles(r)],
      hint: r.t(`${K}.fields.titleField.hint`),
    },
    choiceField(r, 'view', VIEWS, { value: view(r) }),
    textField(r, 'title'),
  ],
  problems: r =>
    start(r) ? [] : [{ key: 'startField', step: 3, text: r.t(`${K}.problems.startField`) }],
  options: r => ({
    defaultView: VIEW_NAMES[view(r)],
    feeds: [
      {
        resource: 'compose:record',
        startField: start(r),
        endField: end(r),
        titleField: eventTitle(r),
        allDay: !!r.module.fields.find(f => f.name === start(r))?.dateOnly,
        options: { moduleID: r.module.moduleID, color: FEED_COLOR, prefilter: '' },
      },
    ],
    header: {
      hide: false,
      hidePrevNext: !r.a.prevnext,
      hideToday: !r.a.today,
      hideTitle: false,
      views: ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'],
    },
    locale: 'en-gb',
    refreshRate: 0,
    showRefresh: false,
    magnifyOption: '',
    eventDisplayOption: 'sameTab',
  }),
  summary: r =>
    r.t(`${K}.summary`, {
      module: r.module.name,
      start: dates(r).find(f => f.value === start(r))?.label || '—',
      view: r.t(`${K}.fields.view.options.${view(r)}`),
      title: titleText(r),
    }),
}
