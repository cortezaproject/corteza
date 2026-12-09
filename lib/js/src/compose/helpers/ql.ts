import { interpolateTemplate, InterpolationVariables } from './interpolate'

/**
 * Escapes special characters for @Human QL string literals
 *
 * @Human QL uses backslash-based escaping within string literals (delimited by single quotes).
 * The QL lexer recognizes only two escape sequences:
 * - \' for single quote
 * - \\ for backslash
 *
 * For LIKE patterns, additional characters need escaping:
 * - Backslashes need double escaping (once for QL, once for SQL LIKE)
 * - % and _ are SQL LIKE wildcards and must be escaped to match literally
 */
export function escapeQlString(str: unknown, isLikePattern = false): string {
  let result = String(str)
    // Escape backslashes first (must be done before quotes)
    .replace(/\\/g, isLikePattern ? '\\\\\\\\' : '\\\\')
    // Escape single quotes with backslash (QL syntax, not SQL's '')
    .replace(/'/g, "\\'")

  if (isLikePattern) {
    result = result
      // Escape % → \\% (the \\ becomes \ in QL, then \% in SQL means literal %)
      .replace(/%/g, '\\\\%')
      // Escape _ → \\_ (the \\ becomes \ in QL, then \_ in SQL means literal _)
      .replace(/_/g, '\\\\_')
  }

  return result
}

/**
 * A prefilter with its ${...} expressions evaluated against the variables;
 * the prefilter as written when evaluating it throws.
 */
export function resolvePrefilter(
  prefilter: string | undefined,
  variables: InterpolationVariables,
): string {
  if (!prefilter) return ''

  try {
    return interpolateTemplate(prefilter, variables)
  } catch {
    return prefilter
  }
}

/** The fields a record picker's search matches: the query fields, else the label field */
export function recordSearchFields(
  queryFields: Array<string> = [],
  labelField = '',
): Array<string> {
  const fields = queryFields.filter(Boolean)
  return fields.length || !labelField ? fields : [labelField]
}

export interface RecordPickerQueryOptions {
  prefilter?: string
  search?: string
  queryFields?: Array<string>
  labelField?: string
}

/**
 * The QL query a record picker lists its options with: the prefilter, AND the
 * search text matched against the query fields, or against the label field
 * when no query fields are picked.
 */
export function recordPickerQuery({
  prefilter = '',
  search = '',
  queryFields = [],
  labelField = '',
}: RecordPickerQueryOptions): string {
  const fields = recordSearchFields(queryFields, labelField)

  const parts: Array<string> = []
  if (prefilter) parts.push(`(${prefilter})`)

  if (search && fields.length) {
    const pattern = escapeQlString(search, true)
    parts.push(`(${fields.map(f => `${f} LIKE '%${pattern}%'`).join(' OR ')})`)
  }

  return parts.join(' AND ')
}
