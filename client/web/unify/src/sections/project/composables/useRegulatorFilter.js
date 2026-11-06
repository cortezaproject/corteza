import { watch } from 'vue'

// Keeps a list's `regulator` filter and its `regulator` prop as one value: a
// pick in the Filter popover is emitted, a pick on the band is taken in.
export const useRegulatorFilter = (filter, props, emit) => {
  const take = value => {
    if ((filter.value.regulator || '') !== value)
      filter.value = { ...filter.value, regulator: value }
  }
  take(props.regulator)
  watch(() => props.regulator, take)
  watch(
    () => filter.value.regulator || '',
    value => {
      if (value !== props.regulator) emit('update:regulator', value)
    },
  )
}
