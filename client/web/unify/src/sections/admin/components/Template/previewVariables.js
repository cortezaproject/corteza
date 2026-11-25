// The template-variable scan is shared with the TAQ Render step's Variables
// input; it lives in lib/vue. The preview drops the variables the server fills
// in itself, and adds `fillMissing` to seed each remaining one with its name.
import {
  templateVariables as scanTemplateVariables,
  getPath,
  loadIncludes,
  serverFilled,
  setPath,
  withoutServerFilled,
} from '@planetcrust/human-vue/src/components/input/templateVariables'

export { getPath, loadIncludes, serverFilled, setPath }

// The fields the server sets on `.System` on every render
export const SYSTEM_VARIABLES = ['Name', 'Email', 'URL', 'Logo', 'Icon', 'PrimaryColor']

// The snippet that includes a partial, passing it the template's data
export function partialSnippet(handle) {
  return `{{template "${handle}" .}}`
}

// Scan a template and what it includes, dropping the variables the server
// fills itself.
export function templateVariables(source = '', { partials = {}, header = '', footer = '' } = {}) {
  return withoutServerFilled(scanTemplateVariables([source, header, footer], { partials }))
}

// Fills every detected variable that has no value yet with its own name, so
// the preview shows where each one lands; returns whether anything changed.
export function fillMissing(variables, { fields, lists }) {
  let changed = false
  for (const path of fields) {
    if (getPath(variables, path) === undefined) {
      setPath(variables, path, path.split('.').pop())
      changed = true
    }
  }
  for (const [path, inner] of Object.entries(lists)) {
    if (getPath(variables, path) === undefined) {
      const item = {}
      for (const f of inner) setPath(item, f, f.split('.').pop())
      setPath(variables, path, [item])
      changed = true
    }
  }
  return changed
}
