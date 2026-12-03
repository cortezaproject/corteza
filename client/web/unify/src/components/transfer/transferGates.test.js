import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

// Every Import and Export button of a screen without a mounting test, held to
// the permission the server checks for it: the button's v-if names a computed,
// and that computed reads the operation (or the item flag) the server checks.
const SRC = join(dirname(fileURLToPath(import.meta.url)), '..', '..')
const read = file => readFileSync(join(SRC, file), 'utf8')

// The opening tag of each element carrying `marker`, whole
const tagsWith = (source, marker) => {
  const out = []
  for (let at = source.indexOf(marker); at >= 0; at = source.indexOf(marker, at + 1)) {
    const start = source.lastIndexOf('<', at)
    const end = source.indexOf('>', at)
    out.push(source.slice(start, end + 1))
  }
  return out
}

const vIf = tag => (tag.match(/v-if="([^"]*)"/) || [])[1]?.replace(/\s+/g, ' ').trim()

const BUTTONS = [
  // [file, marker, v-if, computed definition]
  [
    'sections/admin/views/system/Role/List.vue',
    'data-test-id="button-import-role"',
    'canImport',
    "const canImport = computed(() => rbac.can('system/', 'roles.import'))",
  ],
  [
    'sections/admin/views/system/Application/List.vue',
    'data-test-id="button-import-application"',
    'canImport',
    "const canImport = computed(() => rbac.can('system/', 'applications.import'))",
  ],
  [
    'sections/admin/views/system/Template/List.vue',
    'data-test-id="button-import-template"',
    'canImport',
    "const canImport = computed(() => rbac.can('system/', 'templates.import'))",
  ],
  [
    'sections/taq/views/List.vue',
    'data-test-id="button-import-taq"',
    'canImport',
    "const canImport = computed(() => rbac.can('automation/', 'ng-automations.import'))",
  ],
  [
    'sections/workflow/views/Home.vue',
    'data-test-id="button-import-workflow"',
    'canImport',
    "const canImport = computed(() => rbacStore.can('automation/', 'workflows.import'))",
  ],
  [
    'sections/compose/views/Namespace/List.vue',
    'data-test-id="namespace-import"',
    'canImport',
    "const canImport = computed(() => rbac.can('compose/', 'namespaces.import'))",
  ],
  [
    'sections/admin/views/system/User/List.vue',
    'data-test-id="user-export"',
    'canExport',
    "const canExport = computed(() => rbac.can('system/', 'users.export'))",
  ],
  [
    'sections/admin/views/system/User/List.vue',
    '<UserImporter',
    'canImport',
    "rbac.can('system/', 'users.import')",
  ],
  [
    'sections/project/views/ProjectList.vue',
    'data-test-id="landing-install"',
    'canImportProject',
    "const canImportProject = computed(() => rbac.can('system/', 'projects.import'))",
  ],
  [
    'sections/compose/components/PageBlocks/Blocks/RecordListBlock.vue',
    '<RecordImporter',
    '!options.hideImportButton && recordListModule?.canImportRecords && recordListModule?.canCreateRecord',
    '',
  ],
  [
    'sections/compose/components/PageBlocks/Blocks/RecordListBlock.vue',
    '<RecordExporter',
    'options.allowExport && recordListModule?.canExportRecords',
    '',
  ],
]

describe('Import and Export buttons follow their permission', () => {
  it.each(BUTTONS)('%s: %s', (file, marker, condition, definition) => {
    const source = read(file)
    const tags = tagsWith(source, marker)
    expect(tags.length, marker).toBeGreaterThan(0)
    tags.forEach(tag => expect(vIf(tag), tag).toBe(condition))
    if (definition) expect(source.replace(/\s+/g, ' ')).toContain(definition.replace(/\s+/g, ' '))
  })
})
