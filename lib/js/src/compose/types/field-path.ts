import { NoID } from '../../cast'
import type { Module } from './module'
import { ModuleField, ModuleFieldMaker } from './module-field'

/**
 * A reference path: "<source>.<target>", a field of the record a Record field
 * points at ("account.industry") or a property of the user a User field points
 * at ("ownedBy.email"). One level deep.
 */
export interface FieldPath {
  name: string
  // The Record or User field on the listed module
  source: ModuleField
  // The field of the referenced module, or a user property as a field
  target: ModuleField
  // The referenced module; unset for a user reference
  targetModule?: Module
  // Whether one record can reach more than one value through the path
  isMulti: boolean
  // The target, multi-valued when the path is, for rendering the values
  viewField: ModuleField
}

export type ModuleLookup = (moduleID: string) => Module | undefined

// The record's own user references a path can start from
export const systemUserPathSources: readonly string[] = Object.freeze([
  'ownedBy',
  'createdBy',
  'updatedBy',
])

// The user properties a user reference exposes, with the kind each is shown as
const userPathTargetKinds: Readonly<{ [name: string]: string }> = Object.freeze({
  name: 'String',
  email: 'Email',
  handle: 'String',
})

export const userPathTargets: readonly string[] = Object.freeze(Object.keys(userPathTargetKinds))

// The user properties a filter can match through a user reference, with '=' only
export const userPathFilterTargets: readonly string[] = Object.freeze(['email', 'handle'])

// What a filter can compare a Record reference's target field with, per target kind
const recordPathFilterOperators: Readonly<{ [kind: string]: readonly string[] }> = Object.freeze({
  String: ['=', 'LIKE'],
  Url: ['=', 'LIKE'],
  Email: ['=', 'LIKE'],
  Select: ['='],
  Number: ['='],
  Record: ['='],
  User: ['='],
})

// A name the server's path filter recognises on either side of the dot
const filterablePathSegment = /^[A-Za-z_][A-Za-z0-9_]*$/

export function isFieldPath(name: unknown): name is string {
  return typeof name === 'string' && /^[^.\s]+\.[^.\s]+$/.test(name)
}

function userTargetField(name: string): ModuleField {
  return ModuleFieldMaker({
    name,
    kind: userPathTargetKinds[name],
    label: name.charAt(0).toUpperCase() + name.slice(1),
    canReadRecordValue: true,
  } as Partial<ModuleField>)
}

function pathSource(module: Module, name: string): ModuleField | undefined {
  if (systemUserPathSources.includes(name)) {
    return module.systemFields().find(f => f.name === name)
  }

  const f = (module.fields || []).find(f => f.name === name)
  if (!f || f.canReadRecordValue === false) return undefined
  return ['Record', 'User'].includes(f.kind) ? f : undefined
}

function referencedModuleID(source: ModuleField): string | undefined {
  const moduleID = (source.options as { moduleID?: string }).moduleID
  return moduleID && moduleID !== NoID ? moduleID : undefined
}

function viewFieldFor(target: ModuleField, isMulti: boolean): ModuleField {
  if (!isMulti || target.isMulti) return target
  return ModuleFieldMaker({ ...JSON.parse(JSON.stringify(target)), isMulti: true })
}

function makePath(
  name: string,
  source: ModuleField,
  target: ModuleField,
  targetModule?: Module,
): FieldPath {
  const isMulti = source.isMulti || target.isMulti
  return { name, source, target, targetModule, isMulti, viewField: viewFieldFor(target, isMulti) }
}

/**
 * Resolves "<source>.<target>" against a module; undefined when the source is
 * not a readable Record or User field, the referenced module is not known, or
 * the target does not exist there (or cannot be read)
 */
export function resolveFieldPath(
  module: Module,
  name: string,
  findModule: ModuleLookup,
): FieldPath | undefined {
  if (!module || !isFieldPath(name)) return undefined

  const [sourceName, targetName] = name.split('.')
  const source = pathSource(module, sourceName)
  if (!source) return undefined

  if (source.kind === 'User') {
    if (!userPathTargets.includes(targetName)) return undefined
    return makePath(name, source, userTargetField(targetName))
  }

  const moduleID = referencedModuleID(source)
  const targetModule = moduleID ? findModule(moduleID) : undefined
  const target = (targetModule?.fields || []).find(f => f.name === targetName)
  if (!target || target.canReadRecordValue === false) return undefined

  return makePath(name, source, target, targetModule)
}

/**
 * Every path a module offers: each Record field's referenced module's fields,
 * then each User field's and system user field's properties
 */
export function fieldPaths(module: Module, findModule: ModuleLookup): FieldPath[] {
  if (!module) return []

  const sources = [
    ...(module.fields || []).filter(f => ['Record', 'User'].includes(f.kind)),
    ...module.systemFields().filter(f => systemUserPathSources.includes(f.name)),
  ]

  const out: FieldPath[] = []
  for (const source of sources) {
    let targets: string[] = []
    if (source.kind === 'User') {
      targets = [...userPathTargets]
    } else {
      const moduleID = referencedModuleID(source)
      const targetModule = moduleID ? findModule(moduleID) : undefined
      targets = (targetModule?.fields || []).map(f => f.name)
    }

    for (const target of targets) {
      const p = resolveFieldPath(module, `${source.name}.${target}`, findModule)
      if (p) out.push(p)
    }
  }

  return out
}

/**
 * The operators a filter can use on a path: '=' and LIKE through a Record
 * reference where the target kind takes them, '=' on a user's email or handle,
 * none on a multi-value target (the server compares its first value only)
 */
export function fieldPathFilterOperators(path?: FieldPath): string[] {
  if (!path) return []

  const [sourceName, targetName] = path.name.split('.')
  if (!filterablePathSegment.test(sourceName) || !filterablePathSegment.test(targetName)) {
    return []
  }

  if (!path.targetModule) {
    return userPathFilterTargets.includes(targetName) ? ['='] : []
  }

  if (path.target.isMulti) return []
  return [...(recordPathFilterOperators[path.target.kind] || [])]
}
