import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputSelect from './CInputSelect.vue'

const PLACES = [
  { value: 'db', label: 'Database field', icon: 'pi pi-database', count: 4 },
  { value: 'file', label: 'Uploaded file', icon: 'pi pi-file', count: 1 },
  {
    value: 'third',
    label: 'Third-party processor outside the European Economic Area',
    icon: 'pi pi-globe',
  },
]

const KINDS = [
  { value: 'String', label: 'Text', icon: 'pi pi-align-left' },
  { value: 'Number', label: 'Number', icon: 'pi pi-hashtag' },
  { value: 'Record', label: 'Relation', icon: 'pi pi-link' },
]

const MODULES = [
  { value: '1', label: 'Customer', icon: 'pi pi-users', hue: 'teal' },
  { value: '2', label: 'Invoice', icon: 'pi pi-file', hue: 'amber' },
]

const STATUSES = [
  { value: 'draft', label: 'Draft' },
  { value: 'review', label: 'Under review', tone: 'attention' },
  { value: 'active', label: 'Active', tone: 'positive' },
  { value: 'retired', label: 'Retired', tone: 'negative' },
]

// A select holding its own value, in one look.
const Picker = (look: string, options: unknown[], start: string, extra = {}) =>
  defineComponent(() => {
    const v = ref<unknown>(start)
    return () =>
      h(CInputSelect, {
        options,
        optionValue: 'value',
        optionLook: look,
        modelValue: v.value,
        'onUpdate:modelValue': (x: unknown) => (v.value = x),
        ...extra,
      })
  })

export default {
  name: 'CInputSelect',
  family: 'input',
  summary:
    'One value from a list, each option and the chosen value drawn the way the item looks elsewhere: plain glyph, icon tile, type chip or status pill.',
  variants: [
    {
      name: 'Plain: glyph and label, counts in the list',
      render: () => h(Picker('plain', PLACES, 'db')),
    },
    {
      name: 'Plain, a long label wrapping',
      render: () => h('div', { class: 'max-w-xs' }, [h(Picker('plain', PLACES, 'third'))]),
    },
    {
      name: 'Tile: an icon tile in the hue, as a row names it',
      render: () => h(Picker('tile', MODULES, '1')),
    },
    { name: 'Chip: a type chip, for a kind', render: () => h(Picker('chip', KINDS, 'Record')) },
    {
      name: 'Chip, its glyph in the hue',
      render: () => h(Picker('chip', MODULES, '2')),
    },
    {
      name: 'Pill: a status pill in its tone',
      render: () => h(Picker('pill', STATUSES, 'review')),
    },
    {
      name: 'Placeholder, nothing chosen',
      render: () => h(Picker('tile', MODULES, '', { placeholder: 'Pick a module' })),
    },
  ],
} satisfies GalleryEntry
