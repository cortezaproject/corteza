// The operators a condition row offers, chosen by what the checked value is.

const TEXT = ['String', 'Email', 'Url', 'Text', 'Html']
const NUMBER = ['Number', 'Integer', 'Float', 'UnsignedInteger', 'Currency']
const DATE = ['DateTime', 'Date', 'Time']
const YES_NO = ['Boolean', 'Bool']
const CHOICE = ['Select', 'Record', 'User', 'UserSelector', 'ID', 'File']
const LIST = ['Array', 'KV', 'KVV']

const EMPTY = ['isNull', 'isNotNull']
const ORDER = ['lt', 'lte', 'gt', 'gte']
const ONE_OF = ['in', 'notIn']
const CONTAINS = ['contains', 'notContains']

export const ALL_OPERATORS = ['eq', 'ne', ...ORDER, ...CONTAINS, ...ONE_OF, ...EMPTY]

const BY_GROUP = {
  text: ['eq', 'ne', ...CONTAINS, ...ONE_OF, ...EMPTY],
  number: ['eq', 'ne', ...ORDER, ...ONE_OF, ...EMPTY],
  date: ['eq', 'ne', ...ORDER, ...EMPTY],
  yesNo: ['eq', 'ne', ...EMPTY],
  choice: ['eq', 'ne', ...ONE_OF, ...EMPTY],
  list: [...CONTAINS, ...EMPTY],
  unknown: ALL_OPERATORS,
}

// The group of a checked value: { kind, isList, known } as the row resolved it
export function operatorGroup({ kind, isList = false, known = true } = {}) {
  if (!known) return 'unknown'
  if (isList || LIST.includes(kind)) return 'list'
  if (TEXT.includes(kind)) return 'text'
  if (NUMBER.includes(kind)) return 'number'
  if (DATE.includes(kind)) return 'date'
  if (YES_NO.includes(kind)) return 'yesNo'
  if (CHOICE.includes(kind)) return 'choice'
  return 'unknown'
}

// The operators a group offers; a saved operator it does not offer stays, last
export function operatorsFor(group, current) {
  const ops = BY_GROUP[group] || ALL_OPERATORS
  return current && !ops.includes(current) ? [...ops, current] : ops
}

export function offers(group, op) {
  return (BY_GROUP[group] || ALL_OPERATORS).includes(op)
}

// The locale key naming an operator; dates read before and after
export function operatorLabelKey(op, group) {
  if (group === 'date' && ORDER.includes(op)) return `builder.condition.operators.date.${op}`
  return `builder.condition.operators.${op}`
}

export const isEmptyCheck = op => EMPTY.includes(op)
export const isOneOf = op => ONE_OF.includes(op)
