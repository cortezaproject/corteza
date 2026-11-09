import { computed, ref } from 'vue'
import { OPEN_STATUSES } from '../../project/config/requests'
import { projectColor, projectIcon } from '../../project/config/projects'
import { doneToday, queue } from '../today'
import { dueReminders, waitingApprovals, workRequests } from '../yourWork'

// What Today on Home shows for one person, read fresh on each visit: the open
// requests they work and the gate requests waiting on them (both only when
// they can open the Service Desk), their reminders, and what of these they
// finished today, with the projects their requests and approvals belong to.
// Each source loads on its own; one that fails stays empty.
// What the person put off ("Not now") stays at the end of the queue for the
// browser session.
export function useToday({ $SystemAPI, userID, canDesk }) {
  const rawRequests = ref([])
  const resolved = ref([])
  const approvals = ref([])
  const signable = ref([])
  const reminders = ref([])
  const names = ref({})
  const projects = ref({})
  const loaded = ref(false)
  const now = ref(Date.now())
  const later = ref(readLater())

  const startOfToday = () => {
    const d = new Date()
    d.setHours(0, 0, 0, 0)
    return d
  }
  const endOfToday = () => {
    const d = new Date()
    d.setHours(23, 59, 59, 999)
    return d
  }

  const rows = computed(() => workRequests(rawRequests.value, { now: now.value }))
  const due = computed(() => dueReminders(reminders.value.filter(r => !r.dismissedAt)))
  const work = computed(() =>
    queue({
      rows: rows.value,
      approvals: signable.value,
      reminders: due.value,
      later: later.value,
      now: now.value,
    }),
  )
  const done = computed(() =>
    doneToday({
      resolved: resolved.value,
      approvals: approvals.value,
      reminders: reminders.value,
      userID: userID(),
      now: now.value,
    }),
  )

  async function loadRequests() {
    const [open, finished] = await Promise.all([
      $SystemAPI.projectRequestDeskList({ workerID: userID(), status: OPEN_STATUSES, limit: 50 }),
      $SystemAPI.projectRequestDeskList({
        workerID: userID(),
        status: ['resolved', 'closed'],
        resolvedAfter: startOfToday().toISOString(),
        limit: 50,
      }),
    ])
    rawRequests.value = open.set || []
    resolved.value = finished.set || []
  }

  // Every gate request the person may see, to tell which wait on a role they
  // hold (from each project's roles) and which they signed today; and the
  // names of who asked.
  async function loadApprovals() {
    const { set = [] } = await $SystemAPI.projectRequestDeskApprovals()
    approvals.value = set
    const open = set.filter(i => i.state === 'open')
    const projectIDs = [...new Set(open.map(i => String(i.projectID)))]
    const roles = await Promise.all(
      projectIDs.map(projectID =>
        $SystemAPI
          .projectListRoles({ projectID })
          .then(({ set: list = [] }) => list)
          .catch(() => []),
      ),
    )
    const rolesByProject = Object.fromEntries(projectIDs.map((id, i) => [id, roles[i]]))
    signable.value = waitingApprovals(open, userID(), rolesByProject)
    await loadNames(signable.value.map(a => a.requestedBy))
  }

  async function loadNames(ids) {
    const missing = [...new Set(ids.map(String))].filter(id => id && id !== '0' && !names.value[id])
    if (!missing.length) return
    const { set = [] } = await $SystemAPI
      .userList({ userID: missing, limit: missing.length })
      .catch(() => ({ set: [] }))
    names.value = {
      ...names.value,
      ...Object.fromEntries(set.map(u => [String(u.userID), u.name || u.handle || u.email])),
    }
  }

  // Each project's chain head by its root, as the Service Desk names it.
  async function loadProjects() {
    const { set = [] } = await $SystemAPI.projectList({ headsOnly: true, limit: 0 })
    projects.value = Object.fromEntries(
      set.map(p => [
        String(p.rootProjectID && p.rootProjectID !== '0' ? p.rootProjectID : p.projectID),
        { name: p.name || p.handle || '', icon: projectIcon(p), hue: projectColor(p) },
      ]),
    )
  }

  async function loadReminders() {
    const { set = [] } = await $SystemAPI.reminderList({
      assignedTo: userID(),
      scheduledUntil: endOfToday().toISOString(),
      limit: 0,
    })
    reminders.value = set
  }

  async function load() {
    now.value = Date.now()
    const jobs = [loadReminders()]
    if (canDesk()) jobs.push(loadRequests(), loadApprovals(), loadProjects())
    await Promise.allSettled(jobs)
    loaded.value = true
  }

  function putOff(item) {
    later.value = [...later.value.filter(k => k !== item.key), item.key]
    try {
      sessionStorage.setItem(LATER_KEY, JSON.stringify(later.value))
    } catch {
      // kept for this visit only
    }
  }

  return { rows, work, done, names, projects, loaded, now, load, putOff }
}

const LATER_KEY = 'home.today.later'

function readLater() {
  try {
    const list = JSON.parse(sessionStorage.getItem(LATER_KEY) || '[]')
    return Array.isArray(list) ? list.map(String) : []
  } catch {
    return []
  }
}
