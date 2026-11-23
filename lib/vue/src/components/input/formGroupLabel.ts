import { inject, type ComputedRef } from 'vue'

// The injection key under which a CFormGroup gives the id of its label.
export const FORM_GROUP_LABEL = Symbol('c-form-group-label')

// The id of the label of the form group a control sits in, undefined outside
// one or in one without a label: what a dropdown's aria-labelledby takes.
export function useGroupLabel(): ComputedRef<string | undefined> | undefined {
  return inject<ComputedRef<string | undefined> | undefined>(FORM_GROUP_LABEL, undefined)
}
