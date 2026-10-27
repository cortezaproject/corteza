import { PageBlock, PageBlockInput, Registry } from './base'
import { Apply } from '../../../cast'

const kind = 'Record'

interface FieldCondition {
  field: string
  condition: string
  clearOnHide?: boolean
}

interface Options {
  fields: unknown[]
  fieldConditions: FieldCondition[]
  clearConditionalFieldsOnHide: boolean
  recordSelectorShowAddRecordButton: boolean
  magnifyOption: string
  recordSelectorDisplayOption: string
  recordSelectorAddRecordDisplayOption: string
  openRecordInEditMode: boolean
  referenceField?: string
  referenceModuleID?: string
  inlineRecordEditEnabled: boolean
  inlineRecordEditAllowAddField: boolean
  inlineRecordCopyEnabled: boolean
  horizontalFieldLayoutEnabled: boolean
  recordFieldLayoutOption: string
}

const defaults: Readonly<Options> = Object.freeze({
  fields: [],
  fieldConditions: [],
  clearConditionalFieldsOnHide: false,
  recordSelectorShowAddRecordButton: false,
  magnifyOption: '',
  recordSelectorDisplayOption: 'sameTab',
  recordSelectorAddRecordDisplayOption: 'sameTab',
  openRecordInEditMode: false,
  referenceField: '',
  referenceModuleID: undefined,
  inlineRecordEditEnabled: false,
  inlineRecordEditAllowAddField: false,
  inlineRecordCopyEnabled: false,
  horizontalFieldLayoutEnabled: false,
  recordFieldLayoutOption: 'default',
})

export class PageBlockRecord extends PageBlock {
  readonly kind = kind

  options: Options = { ...defaults }

  constructor(i?: PageBlockInput) {
    super(i)
    this.applyOptions(i?.options as Partial<Options>)
  }

  applyOptions(o?: Partial<Options>): void {
    if (!o) return

    Apply(
      this.options,
      o,
      String,
      'magnifyOption',
      'recordSelectorDisplayOption',
      'recordSelectorAddRecordDisplayOption',
      'referenceField',
      'referenceModuleID',
      'recordFieldLayoutOption',
    )
    Apply(
      this.options,
      o,
      Boolean,
      'recordSelectorShowAddRecordButton',
      'openRecordInEditMode',
      'inlineRecordEditEnabled',
      'inlineRecordEditAllowAddField',
      'inlineRecordCopyEnabled',
      'horizontalFieldLayoutEnabled',
      'clearConditionalFieldsOnHide',
    )

    if (o.fields) {
      this.options.fields = o.fields
    }

    if (o.fieldConditions) {
      this.options.fieldConditions = o.fieldConditions
    }
  }
}

Registry.set(kind, PageBlockRecord)
