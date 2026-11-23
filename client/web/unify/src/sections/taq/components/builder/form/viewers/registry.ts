import type { Component } from 'vue'
import CViewText from './CViewText.vue'
import CViewNamespace from './CViewNamespace.vue'
import CViewModule from './CViewModule.vue'
import CViewUser from './CViewUser.vue'
import CViewAgent from './CViewAgent.vue'
import CViewSelect from './CViewSelect.vue'
import CViewFieldValueMap from './CViewFieldValueMap.vue'
import CViewCorredorScript from './CViewCorredorScript.vue'
import CViewTemplate from './CViewTemplate.vue'
import CViewScript from './CViewScript.vue'
import CViewDocumentReference from './CViewDocumentReference.vue'

/**
 * Maps input.type (from API function definition segments) to a read-only viewer component.
 * Mirrors inputs/registry.ts but for preview display instead of editing.
 */
export const VIEWER_REGISTRY: Record<string, Component> = {
  // Agent viewers
  AgentSelector: CViewAgent,
  Agent: CViewAgent,

  // User viewers
  UserSelector: CViewUser,
  User: CViewUser,

  // Namespace viewers
  NamespaceSelector: CViewNamespace,
  Namespace: CViewNamespace,

  // Module viewers
  ModuleSelector: CViewModule,
  Module: CViewModule,

  // Template viewers
  TemplateSelector: CViewTemplate,
  Template: CViewTemplate,

  // Corredor script viewers — the script's own label over the stored name
  CorredorScriptSelector: CViewCorredorScript,
  CorredorScript: CViewCorredorScript,

  // Script source — its first line
  Script: CViewScript,

  // Document attachment — typed content as its length, never its raw text
  DocumentReference: CViewDocumentReference,

  // File field picker — shows the stored field name
  FileFieldSelector: CViewText,

  // Text viewers (default)
  Text: CViewText,
  String: CViewText,
  Number: CViewText,
  Expression: CViewText,

  // Select/dropdown — handled specially (needs options prop)
  Select: CViewSelect,
  Dropdown: CViewSelect,

  // DateTime — show as text for now
  DateTime: CViewText,

  // Field-value map (aggregate record values)
  FieldValueMap: CViewFieldValueMap,
}

/**
 * Resolves an input type string to its corresponding viewer component.
 * Falls back to CViewText if type is not found.
 */
export function resolveViewerComponent(type: string): Component {
  return VIEWER_REGISTRY[type] || CViewText
}
