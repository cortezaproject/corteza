// The i18n key naming a resource's kind by its RBAC path:
// "corteza::compose:module/1/2" → "general.editor.conflict.subject.module".
export function resourceSubjectKey(resource: string): string {
  const type = resource.split('/')[0]?.split(':').pop() ?? ''
  const name = type.replace(/-(\w)/g, (_, c) => c.toUpperCase())
  return `general.editor.conflict.subject.${name === 'ngAutomation' ? 'taq' : name}`
}
