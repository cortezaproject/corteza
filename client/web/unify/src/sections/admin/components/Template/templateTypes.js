// The template types an editor offers, with the label key and icon a type
// chip shows for each
export const TEMPLATE_TYPES = [
  {
    value: 'text/html',
    labelKey: 'system.templates.editor.info.contentType.text_html',
    icon: 'pi pi-code',
  },
  {
    value: 'text/plain',
    labelKey: 'system.templates.editor.info.contentType.text_plain',
    icon: 'pi pi-align-left',
  },
  {
    value: 'text/pdf',
    labelKey: 'system.templates.editor.info.contentType.text_pdf',
    icon: 'pi pi-file-pdf',
  },
]

export function templateType(value) {
  return TEMPLATE_TYPES.find(t => t.value === value)
}
