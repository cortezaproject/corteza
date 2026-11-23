import type { Component } from 'vue'
import InputText from 'primevue/inputtext'
import {
  CInputSelect,
  CInputUser,
  CInputNamespace,
  CInputModule,
  CInputRecord,
  CInputDateTime,
  CInputAgent,
  CInputSwitch,
  CInputSchedule,
  CInputWorkflow,
  CInputTemplate,
  CInputDocumentType,
  CInputRenderOptions,
  CInputKeyValueMap,
  CInputTemplateVariables,
  CInputAttachmentUpload,
  CInputAttachmentUploadSingle,
  CInputFileField,
  CRichTextInput,
  CInputCorredorScript,
} from '@planetcrust/human-vue/src/components/input'
import CInputFieldValueMap from './CInputFieldValueMap.vue'
import CInputWorkflowInputMap from './CInputWorkflowInputMap.vue'
import CInputArray from './CInputArray.vue'
import CInputSheetRow from './CInputSheetRow.vue'
import CInputSheetGrid from './CInputSheetGrid.vue'
import CInputWorksheet from './CInputWorksheet.vue'
import CInputWorksheetName from './CInputWorksheetName.vue'
import CInputCalendarEvent from './CInputCalendarEvent.vue'
import CInputTimezone from './CInputTimezone.vue'
import CInputCalendarLocation from './CInputCalendarLocation.vue'
import CInputCalendarDateTime from './CInputCalendarDateTime.vue'
import CInputScript from './CInputScript.vue'
import CInputDocumentReference from './CInputDocumentReference.vue'

/**
 * Maps input.type (from API function definition segments) to Vue component.
 * Used by DynamicInput to resolve automation step config inputs.
 */
export const INPUT_REGISTRY: Record<string, Component> = {
  // Agent selectors
  AgentSelector: CInputAgent,
  Agent: CInputAgent,

  // User selectors
  UserSelector: CInputUser,
  User: CInputUser,

  // Namespace selectors
  NamespaceSelector: CInputNamespace,
  Namespace: CInputNamespace,

  // Module selectors
  ModuleSelector: CInputModule,
  Module: CInputModule,

  // Record selectors
  RecordSelector: CInputRecord,
  Record: CInputRecord,

  // Workflow selectors
  WorkflowSelector: CInputWorkflow,
  Workflow: CInputWorkflow,

  // Template selectors
  TemplateSelector: CInputTemplate,
  Template: CInputTemplate,

  // Template render: output-format dropdown (driver-aware) + PDF options editor
  DocumentType: CInputDocumentType,
  RenderOptions: CInputRenderOptions,

  // Generic key→value map
  KeyValueMap: CInputKeyValueMap,

  // Template variables — key→value with names suggested from the chosen template
  TemplateVariables: CInputTemplateVariables,

  // Rich-text (WYSIWYG) editor — e.g. the Send Email body
  RichText: CRichTextInput,

  // Browse/upload a file from the device — e.g. a Send Email attachment
  AttachmentUpload: CInputAttachmentUpload,

  // Single-file variant — e.g. Create Attachment, which outputs one attachment
  AttachmentUploadSingle: CInputAttachmentUploadSingle,

  // A document made by an earlier step, picked from the reference panel — e.g. a
  // Send Email attachment
  DocumentReference: CInputDocumentReference,

  // Pick one of a module's file fields by name
  FileFieldSelector: CInputFileField,

  // Corredor script selectors (value is the script name)
  CorredorScriptSelector: CInputCorredorScript,
  CorredorScript: CInputCorredorScript,

  // Script source run by the step, edited in the script editor dialog
  Script: CInputScript,

  // Typed values — a plain text box, which is also where an unmapped type lands
  Text: InputText,
  String: InputText,
  Number: InputText,
  Expression: InputText,

  // Array/List inputs
  Array: CInputArray,

  // Google Sheets row: one labeled input per column (header-driven)
  SheetRow: CInputSheetRow,

  // Google Sheets grid: a table of rows, columns are the sheet headers
  SheetGrid: CInputSheetGrid,

  // Google Sheets worksheet picker (name → numeric sheet id)
  Worksheet: CInputWorksheet,

  // Google Sheets worksheet picker that emits the tab name
  WorksheetName: CInputWorksheetName,

  // Google Calendar event picker scoped to the chosen calendar (value = event id)
  CalendarEvent: CInputCalendarEvent,

  // IANA time-zone picker (value = zone name, e.g. "Asia/Dhaka")
  Timezone: CInputTimezone,

  // Google Calendar location: place/address search emitting plain text
  CalendarLocation: CInputCalendarLocation,

  // Google Calendar date-time: native datetime-local, typeable, wall-clock value
  CalendarDateTime: CInputCalendarDateTime,

  // Booleans
  Boolean: CInputSwitch,

  // Select/dropdown
  Select: CInputSelect,
  Dropdown: CInputSelect,

  // Date/Time/Cron
  DateTime: CInputDateTime,
  Cron: CInputSchedule,
  Interval: CInputSchedule,

  // Field-value map (for aggregate record values)
  FieldValueMap: CInputFieldValueMap,

  // Workflow input map (one referenceable field per declared workflow input)
  WorkflowInputMap: CInputWorkflowInputMap,
}

/**
 * Resolves an input type string to its corresponding Vue component.
 * Falls back to InputText if type is not found.
 */
export function resolveInputComponent(type: string): Component {
  return INPUT_REGISTRY[type] || InputText
}

/**
 * Whether a type's value is typed in rather than picked from a list — true for
 * every type whose editor is a plain text box, unmapped ones included.
 */
export function isTypedValueInput(type: string): boolean {
  return resolveInputComponent(type) === InputText
}
