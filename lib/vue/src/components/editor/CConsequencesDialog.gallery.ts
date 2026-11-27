import { defineComponent, h, ref, resolveComponent, type Component } from 'vue'
import type { GalleryEntry } from '../gallery'
import CConsequencesDialog from './CConsequencesDialog.vue'
import type { ModuleConsequence } from './CConsequencesDialog.vue'

const amount: ModuleConsequence = {
  kind: 'fieldDeleted',
  fieldID: '11',
  field: 'amount',
  label: 'Amount',
  records: 0,
  liveRecords: 1248,
  uses: [
    {
      resourceType: 'corteza::compose:page',
      resourceID: '1',
      name: 'Invoices',
      path: 'Blocks.0.Options.fields.0',
      form: 'setting',
      fixable: true,
    },
    {
      resourceType: 'corteza::compose:chart',
      resourceID: '2',
      name: 'Revenue by month',
      path: 'Config.Reports.0.Metrics.0.field',
      form: 'setting',
    },
    {
      resourceType: 'corteza::automation:ng-automation',
      resourceID: '3',
      name: 'Flag large invoices',
      path: 'Paths.0.Condition',
      form: 'expression',
    },
    { resourceType: 'corteza::system:agent', resourceID: '4', name: 'Clerk', form: 'mention' },
  ],
}

const note: ModuleConsequence = {
  kind: 'fieldDeleted',
  fieldID: '12',
  field: 'note',
  label: 'Note',
  records: 3,
  liveRecords: 0,
  uses: [],
}

const hold: ModuleConsequence = {
  kind: 'optionRemoved',
  fieldID: '21',
  field: 'status',
  label: 'Status',
  option: 'hold',
  optionLabel: 'On hold',
  remaining: [
    { value: 'open', text: 'Open' },
    { value: 'closed', text: 'Closed' },
  ],
  records: 0,
  liveRecords: 37,
  uses: [
    {
      resourceType: 'corteza::compose:page',
      resourceID: '5',
      name: 'Tickets on hold',
      path: 'Blocks.0.Options.prefilter',
      form: 'filter',
    },
  ],
}

// A button that opens the dialog with the given changes.
const opener = (label: string, props: Record<string, unknown>) =>
  defineComponent(() => {
    const open = ref(false)
    const close = () => (open.value = false)
    return () =>
      h('div', [
        h(resolveComponent('Button'), {
          label,
          size: 'small',
          severity: 'secondary',
          onClick: () => (open.value = true),
        }),
        // Each example passes its own title and changes through `props`.
        h(CConsequencesDialog as Component, {
          visible: open.value,
          linkOf: (u: { resourceID: string }) => `#${u.resourceID}`,
          onDiscard: close,
          onConfirm: close,
          ...props,
        }),
      ])
  })

export default {
  name: 'CConsequencesDialog',
  family: 'editor',
  summary:
    'What deleting a field or module, or saving one that drops fields or Select options, costs: records whose values go or move and every configuration using what goes.',
  variants: [
    {
      name: 'Deleting a used field',
      render: () =>
        h(opener('Delete the field', { title: 'Delete the field "Amount"?', changes: [amount] })),
    },
    {
      name: 'Saving a module that drops two fields',
      render: () =>
        h(
          opener('Save the module', {
            title: 'Save the module "Invoice"?',
            changes: [amount, note],
            keepable: true,
            action: 'save',
          }),
        ),
    },
    {
      name: 'Removing an option live records hold',
      render: () =>
        h(
          opener('Apply the field', {
            title: 'Apply the changes to "Status"?',
            changes: [hold],
            action: 'apply',
          }),
        ),
    },
  ],
} satisfies GalleryEntry
