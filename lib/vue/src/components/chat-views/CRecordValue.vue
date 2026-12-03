<template>
  <span v-if="isRefKind(field.kind)">{{ refLabel(row.values[field.name], refs) }}</span>
  <span v-else-if="field.kind === 'Geometry'" class="tabular-nums">
    {{ [row.values[field.name]].flat().filter(Boolean).map(pointText).join('; ') }}
  </span>
  <span v-else-if="field.kind === 'File'">
    {{ [row.values[field.name]].flat().filter(Boolean).length || '' }}
  </span>
  <component
    :is="viewers[field.kind]"
    v-else-if="viewers[field.kind]"
    :field="viewerField"
    :record="row"
    value-only
  />
  <span v-else>{{ [row.values[field.name]].flat().join(', ') }}</span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CFieldBoolViewer from '../field/viewers/CFieldBoolViewer.vue'
import CFieldDateTimeViewer from '../field/viewers/CFieldDateTimeViewer.vue'
import CFieldEmailViewer from '../field/viewers/CFieldEmailViewer.vue'
import CFieldNumberViewer from '../field/viewers/CFieldNumberViewer.vue'
import CFieldSelectViewer from '../field/viewers/CFieldSelectViewer.vue'
import CFieldStringViewer from '../field/viewers/CFieldStringViewer.vue'
import CFieldUrlViewer from '../field/viewers/CFieldUrlViewer.vue'
import { type Row, type ViewField, isRefKind, refLabel } from './recordLookup'
import { pointText } from './recordMap'

// One value of a looked-up record, drawn by the webapp's viewer for its kind.
// Only the kinds that render without reaching @Human's API have one: an MCP
// Apps page has no access to it. A Record or User value shows the name the
// result's refs give it, and a location its latitude and longitude.
defineOptions({ name: 'CRecordValue' })

const props = defineProps<{
  field: ViewField
  row: Row
  refs: Record<string, string>
}>()

const viewers: Record<string, unknown> = {
  Bool: CFieldBoolViewer,
  DateTime: CFieldDateTimeViewer,
  Email: CFieldEmailViewer,
  Number: CFieldNumberViewer,
  Select: CFieldSelectViewer,
  String: CFieldStringViewer,
  Url: CFieldUrlViewer,
}

// The shape the webapp's viewers read a field in: a Select's options as its
// options list, any other kind's (a date-only DateTime, a Number's prefix) as
// they are.
const viewerField = computed(() => ({
  name: props.field.name,
  kind: props.field.kind,
  isMulti: !!props.field.multi,
  options:
    props.field.kind === 'Select'
      ? { options: props.field.options ?? [] }
      : ((props.field.options as Record<string, unknown> | undefined) ?? {}),
}))
</script>
