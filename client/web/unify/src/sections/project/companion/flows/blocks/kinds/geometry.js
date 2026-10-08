import { fieldChoices, moduleField, textField, titleText } from '../engine'

// Flow 6.11, Geometry: a module's records on a map, from a Geometry field of
// theirs, as markers or as areas. It reads a module that has one and never
// makes one.

const K = 'project.console.companion.blocks.kinds.Geometry'

// The field kinds a marker's name can be read from, as Compose's map editor
// offers them.
export const TITLE_KINDS = ['String', 'Email', 'Url']

export const NO_FIELD = '-'

// The colour Human gives a feed it is not told one for.
export const FEED_COLOR = '#09344E'

const places = r => fieldChoices(r.module, ['Geometry'])
const names = r => fieldChoices(r.module, TITLE_KINDS)

const kept = (choices, name) => choices.find(f => f.value === name)?.value || ''

const place = r => kept(places(r), r.a.geometryField) || places(r)[0]?.value || ''
const name = r =>
  r.a.titleField === NO_FIELD ? '' : kept(names(r), r.a.titleField) || names(r)[0]?.value || ''

export default {
  kind: 'Geometry',
  key: '6.11',
  module: 'pick',
  moduleFits: m => m.fields.some(f => f.kind === 'Geometry'),
  intents: [
    { key: 'where', tag: 'common', seeds: { marker: true, polygon: false } },
    { key: 'coverage', seeds: { marker: false, polygon: true } },
    { key: 'one' },
  ],
  switches: [
    { key: 'marker', on: true },
    { key: 'polygon', on: false },
    { key: 'search', on: true },
  ],
  deps: ['modules'],
  defaults: r => ({
    title: r.module ? r.t(`${K}.defaultTitle`, { module: r.module.name }) : '',
  }),
  fields: r => [
    moduleField(r),
    {
      key: 'geometryField',
      type: 'select',
      label: r.t(`${K}.fields.geometryField.label`),
      value: place(r),
      options: places(r),
      placeholder: r.t(`${K}.fields.geometryField.placeholder`),
      hint: r.t(`${K}.fields.geometryField.hint`),
    },
    {
      key: 'titleField',
      type: 'select',
      label: r.t(`${K}.fields.titleField.label`),
      value: name(r) || NO_FIELD,
      options: [{ value: NO_FIELD, label: r.t(`${K}.noName`) }, ...names(r)],
      hint: r.t(`${K}.fields.titleField.hint`),
    },
    textField(r, 'title'),
  ],
  problems: r =>
    r.a.marker || r.a.polygon
      ? []
      : [{ key: 'marker', step: 4, text: r.t(`${K}.problems.nothingDrawn`) }],
  options: r => ({
    defaultView: '',
    center: [35, -30],
    feeds: [
      {
        resource: 'compose:record',
        titleField: name(r),
        geometryField: place(r),
        displayMarker: !!r.a.marker,
        displayPolygon: !!r.a.polygon,
        options: { moduleID: r.module.moduleID, color: FEED_COLOR, prefilter: '' },
      },
    ],
    zoomStarting: 2,
    zoomMin: 1,
    zoomMax: 18,
    bounds: null,
    lockBounds: false,
    refreshRate: 0,
    showRefresh: false,
    magnifyOption: '',
    displayOption: 'sameTab',
    hideGeoSearch: !r.a.search,
  }),
  summary: r =>
    r.t(`${K}.summary`, {
      module: r.module.name,
      field: places(r).find(f => f.value === place(r))?.label || '—',
      title: titleText(r),
    }),
}
