import { resourceTypeLabel } from './vocab'

// The two parts of an event row's second line: the subject the event acted on
// and the details its description adds.

// Actions whose description reads "<verb> <the resource's name>".
const NAMING_ACTIONS = ['create', 'update', 'delete', 'undelete']

const FAILED = /^failed: /

// A description worth showing: not empty, and not only a verb and an ID.
export const telling = d => !!d && !/^[a-z]+ \d+$/i.test(String(d).trim())

const given = id => !!id && id !== '0' && id !== '*'

// The name an event's description carries, for a resource that can no longer
// be read: "deleted Ticket" names Ticket.
export function describedName(e) {
  if (!String(e.resource || '').includes('/')) return ''
  if (!NAMING_ACTIONS.includes(e.action)) return ''
  const d = String(e.description || '').trim()
  if (FAILED.test(d) || !telling(d)) return ''
  const space = d.indexOf(' ')
  return space > 0 ? d.slice(space + 1).trim() : ''
}

// The ID of the resource itself, the last in its path; '' for none.
const ownID = e => {
  const id = String(e.resource || '')
    .split('/')
    .slice(1)
    .pop()
  return given(id) ? id : ''
}

// The kind and the tail of the ID, for a resource nothing names: "Record …4012".
export function shortRef(e) {
  const id = ownID(e)
  if (!id) return ''
  return `${resourceTypeLabel(e.resource)} …${id.slice(-4)}`
}

// The subject: its name as read, else the one its description carries, else
// its kind and ID; '' for an event about no resource in particular.
export const subjectOf = (e, readName = '') => readName || describedName(e) || shortRef(e)

// The details: the description, unless it only restates the subject; a
// failure keeps its reason without naming the subject again.
export function detailOf(e, subject = '') {
  let d = String(e.description || '').trim()
  if (!telling(d)) return ''
  if (!subject) return d
  const id = ownID(e)
  if (id && d.endsWith(` ${id}`)) d = d.slice(0, -(id.length + 1))
  if (FAILED.test(d)) {
    for (const joint of [' on ', ' for ', ' of ']) {
      if (d.endsWith(joint + subject)) return d.slice(0, -(joint + subject).length)
    }
    return d
  }
  const space = d.indexOf(' ')
  return space > 0 && d.slice(space + 1).trim() === subject ? '' : d
}
