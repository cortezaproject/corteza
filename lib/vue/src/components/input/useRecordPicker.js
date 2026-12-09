import { computed, inject } from 'vue'
import { compose } from '@planetcrust/human-js'
import { useModuleStore } from '../../stores/useModuleStore'
import { useRecordStore } from '../../stores/useRecordStore'

/**
 * What a record picker shares whichever control draws it: the query it lists
 * its options with, and each option's label.
 *
 * `source` returns the picker's current { namespaceID, moduleID, labelField,
 * recordLabelField, prefilter, queryFields }.
 */
export function useRecordPicker(source) {
  // The record being shown, under a record block; elsewhere (workflow prompt
  // inputs, TAQ forms) the record variables fall back to '0'.
  const $recordContext = inject('$recordContext', null)
  const $Auth = inject('$Auth', null)
  const moduleStore = useModuleStore()
  const recordStore = useRecordStore()

  function query(search = '') {
    const { prefilter, queryFields, labelField } = source()
    const record = $recordContext?.value || null
    const user = $Auth?.user || {}

    return compose.recordPickerQuery({
      prefilter: compose.resolvePrefilter(prefilter, {
        record,
        user,
        recordID: record?.recordID || '0',
        ownerID: record?.ownedBy || '0',
        userID: user?.userID || '0',
      }),
      search,
      queryFields: queryFields || [],
      labelField,
    })
  }

  // When the label field is itself a Record field, labels come from the
  // nested module's recordLabelField instead of the raw nested recordID
  const nestedModuleID = computed(() => {
    const { moduleID, labelField, recordLabelField } = source()
    if (!moduleID || !labelField || !recordLabelField) return ''
    const lf = moduleStore.getByID(moduleID)?.fields?.find(f => f.name === labelField)
    return lf?.kind === 'Record' ? lf.options?.moduleID || '' : ''
  })

  function nestedRecordLabel(nestedID) {
    if (!nestedModuleID.value || !nestedID) return ''
    const rec = recordStore.getByID(nestedID)
    if (!rec) return ''
    const { recordLabelField } = source()
    const v = Array.isArray(rec.values)
      ? rec.values.find(v => v.name === recordLabelField)?.value
      : rec.values?.[recordLabelField]
    return (Array.isArray(v) ? v.filter(Boolean).join(', ') : v) || ''
  }

  async function resolveNestedLabels(records) {
    if (!nestedModuleID.value || !records.length) return
    const { namespaceID, labelField } = source()
    const recordIDs = records
      .map(r => r.values?.find?.(v => v.name === labelField)?.value)
      .filter(Boolean)
    if (!recordIDs.length) return
    await recordStore.resolveRecordLabels({
      namespaceID,
      moduleID: nestedModuleID.value,
      recordIDs,
    })
  }

  // The label field's value, else the first value set, else the record's ID
  function optionLabel(record) {
    if (!record) return ''
    const { labelField } = source()

    if (labelField && record.values) {
      const value = record.values.find(v => v.name === labelField)
      if (value?.value) return nestedRecordLabel(value.value) || value.value
    }

    if (record.values?.length) {
      const first = record.values.find(v => v.value)
      if (first?.value) return first.value
    }

    return `Record ${record.recordID}`
  }

  return { query, optionLabel, resolveNestedLabels }
}
