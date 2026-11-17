import { CONCERN_HUES } from '@planetcrust/human-vue'
import {
  areaCaps,
  CAPS,
  orderRoles,
  resetSection,
  sameCapabilities,
  sectionArea,
  sectionCaps,
  sectionsOf,
  STAGE_KEYS,
  roleLook,
  sortRoles,
  stageSummary,
  toggleCap,
} from '../../config/projectRoles'

// Flow 1.1, Project roles and members: duties decide the role set, people
// fill it, each role gets its capabilities, and applying writes the
// difference against the project's live roles.

const BASE = 'project.console.companion.roles'

// Duties in the order they are offered, each with the role that carries it.
// The required ones cannot be switched off; duties themselves are not stored.
export const DUTIES = [
  { key: 'executive', role: 'executive-authority', required: true },
  { key: 'governance', role: 'governance-owner', required: true },
  { key: 'ownership', role: 'project-owner', required: true },
  { key: 'building', role: 'builder', required: true },
  { key: 'personalData', role: 'data-protection-officer', required: false },
]

export const REQUIRED_DUTIES = DUTIES.filter(d => d.required).map(d => d.key)
export const REQUIRED_ROLES = DUTIES.filter(d => d.required).map(d => d.role)

// Optional duties ticked when the flow first opens.
export const DEFAULT_DUTIES = ['personalData']

const unique = list => list.filter((v, i) => list.indexOf(v) === i)

// Ticked duties: the required ones, then the optional ones picked.
export const dutiesOf = draft =>
  unique([
    ...REQUIRED_DUTIES,
    ...DUTIES.filter(d => !d.required && (draft.duties || []).includes(d.key)).map(d => d.key),
  ])

// Roles step 2 offers, in the order the role cards are listed: those the
// ticked duties imply and any other role somebody already holds on the
// project.
export const offeredRoles = draft => {
  const duties = dutiesOf(draft)
  const implied = DUTIES.filter(d => duties.includes(d.key)).map(d => d.role)
  const held = DUTIES.map(d => d.role).filter(r => (draft.live?.holders?.[r] || []).length)
  return sortRoles(unique([...implied, ...held]))
}

// The role set: every offered role unless step 2 left it out; required
// roles always stay in.
export const roleSet = draft => {
  const offered = offeredRoles(draft)
  const picked = draft.roles || offered
  return offered.filter(r => REQUIRED_ROLES.includes(r) || picked.includes(r))
}

export const isRequiredRole = role => REQUIRED_ROLES.includes(role)

const holdersOf = (draft, role) => draft.holders?.[role] || []

const clone = v => JSON.parse(JSON.stringify(v ?? {}))

// The draft as it opens: earlier choices kept, people and capabilities read
// fresh from the project's roles.
export const seedDraft = (roles, previous = {}) => {
  const assignable = orderRoles(roles).filter(r => !r.implicit)
  const holders = Object.fromEntries(assignable.map(r => [r.role, [...(r.userIDs || [])]]))
  const matrices = Object.fromEntries(assignable.map(r => [r.role, clone(r.capabilities)]))
  const defaults = Object.fromEntries(assignable.map(r => [r.role, clone(r.defaults)]))
  return {
    duties: previous.duties || [...DEFAULT_DUTIES],
    roles: previous.roles || null,
    permRole: previous.permRole || '',
    permOpen: previous.permOpen || [],
    holders: clone(holders),
    matrices: clone(matrices),
    defaults,
    live: { holders, matrices },
  }
}

// The draft after a partial apply: its choices kept, measured against the
// project's roles as they now stand.
export const rebaseDraft = (draft, roles) => {
  const fresh = seedDraft(roles, draft)
  return { ...draft, live: fresh.live, defaults: fresh.defaults }
}

// --- edits ---------------------------------------------------------------------

export const toggleDuty = (draft, key) => {
  const duty = DUTIES.find(d => d.key === key)
  if (!duty || duty.required) return {}
  const on = (draft.duties || []).includes(key)
  return {
    duties: on ? draft.duties.filter(d => d !== key) : [...(draft.duties || []), key],
    roles: null,
  }
}

export const toggleRole = (draft, role) => {
  if (isRequiredRole(role)) return {}
  const set = roleSet(draft)
  return { roles: set.includes(role) ? set.filter(r => r !== role) : [...set, role] }
}

export const addHolder = (draft, role, userID) => {
  const ids = holdersOf(draft, role)
  if (ids.includes(String(userID))) return {}
  return { holders: { ...draft.holders, [role]: [...ids, String(userID)] } }
}

export const removeHolder = (draft, role, userID) => ({
  holders: {
    ...draft.holders,
    [role]: holdersOf(draft, role).filter(id => id !== String(userID)),
  },
})

export const toggleMatrixCap = (draft, role, area, cap) => ({
  matrices: { ...draft.matrices, [role]: toggleCap(draft.matrices?.[role], area, cap) },
})

export const resetMatrixSection = (draft, role, area) => ({
  matrices: { ...draft.matrices, [role]: resetSection(draft.matrices?.[role], area) },
})

// --- apply ---------------------------------------------------------------------

// What applying changes, against the live roles: member rows to add and
// remove, then capability maps to save. Roles outside the set are left alone;
// a map equal to the role's defaults is a reset.
export const applyPlan = draft => {
  const set = roleSet(draft)
  const adds = []
  const removes = []
  const matrices = []
  for (const role of set) {
    const live = draft.live?.holders?.[role] || []
    const next = holdersOf(draft, role)
    next
      .filter(id => !live.includes(id))
      .forEach(userID => adds.push({ type: 'add', role, userID }))
    live
      .filter(id => !next.includes(id))
      .forEach(userID => removes.push({ type: 'remove', role, userID }))
    const caps = draft.matrices?.[role] || {}
    if (!sameCapabilities(caps, draft.live?.matrices?.[role])) {
      matrices.push(
        sameCapabilities(caps, draft.defaults?.[role])
          ? { type: 'reset', role }
          : { type: 'update', role, capabilities: caps },
      )
    }
  }
  return [...adds, ...removes, ...matrices]
}

// --- steps ---------------------------------------------------------------------

export const STEPS = ['duties', 'roles', 'people', 'permissions', 'review']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const dutyCard = (t, draft, duty) => ({
  key: duty.key,
  label: t(`${BASE}.duties.${duty.key}.label`),
  note: `${t(`${BASE}.duties.${duty.key}.note`)} ${t(`${BASE}.duties.${duty.key}.framework`)}`,
  tag: duty.required ? t(`${BASE}.tags.required`) : t(`${BASE}.tags.roles`, { count: 1 }, 1),
  tone: duty.required ? 'required' : 'neutral',
  on: dutiesOf(draft).includes(duty.key),
  locked: duty.required,
})

const roleCard = (t, words, draft, role) => ({
  key: role,
  label: words.roleName(role),
  note: words.roleBlurb(role),
  tag: isRequiredRole(role) ? t(`${BASE}.tags.required`) : '',
  tone: isRequiredRole(role) ? 'required' : 'neutral',
  on: roleSet(draft).includes(role),
  locked: isRequiredRole(role),
})

const peopleNote = (t, words, draft) => {
  const set = roleSet(draft)
  const names = list => list.map(words.roleName).join(', ')
  const filled = set.filter(r => holdersOf(draft, r).length)
  const gap = set.filter(r => !filled.includes(r) && isRequiredRole(r))
  const empty = set.filter(r => !filled.includes(r) && !isRequiredRole(r))
  if (gap.length)
    return [
      t(`${BASE}.people.gap`, { roles: names(gap) }),
      empty.length ? t(`${BASE}.people.alsoEmpty`, { roles: names(empty) }) : '',
    ]
      .filter(Boolean)
      .join(' ')
  if (empty.length) return t(`${BASE}.people.stillEmpty`, { roles: names(empty) })
  return t(`${BASE}.people.allHeld`)
}

// Stages with anything granted on them.
export const areaCount = capabilities =>
  STAGE_KEYS.filter(stage => (capabilities?.[stage] || []).length).length

const permFocus = draft => {
  const set = roleSet(draft)
  return set.includes(draft.permRole) ? draft.permRole : set[0] || ''
}

export const permRows = (words, t, capabilities, open) =>
  STAGE_KEYS.map(stage => {
    const { total, own } = stageSummary(capabilities, stage)
    return {
      area: stage,
      label: words.stageName(stage),
      note: own ? t(`${BASE}.perms.someOwn`, { total, own }, own) : '',
      open: open.includes(stage),
      caps: areaCaps(capabilities, stage).caps,
      sections: sectionsOf(stage).map(section => {
        const { caps, own: isOwn } = sectionCaps(capabilities, stage, section)
        return {
          area: sectionArea(stage, section),
          label: words.sectionName(section),
          caps,
          own: isOwn,
        }
      }),
    }
  })

export const permNote = (t, words, role, capabilities) => {
  if (!role) return t(`${BASE}.perms.noRoles`)
  const text = words.matrixText(capabilities)
  return text
    ? t(`${BASE}.perms.may`, { role: words.roleName(role), parts: text })
    : t(`${BASE}.perms.noAccess`, { role: words.roleName(role) })
}

const reviewRows = (t, words, draft) => {
  const set = roleSet(draft)
  const none = t(`${BASE}.review.none`)
  const optional = dutiesOf(draft).filter(d => !REQUIRED_DUTIES.includes(d))
  const dutyNames = keys => keys.map(k => t(`${BASE}.duties.${k}.label`)).join(', ')
  return [
    { label: t(`${BASE}.review.required`), value: dutyNames(REQUIRED_DUTIES), step: 1 },
    { label: t(`${BASE}.review.other`), value: dutyNames(optional) || none, step: 1 },
    {
      label: t(`${BASE}.review.roleSet`),
      value: set.map(words.roleName).join(', ') || none,
      step: 2,
    },
    ...set
      .filter(r => holdersOf(draft, r).length || isRequiredRole(r))
      .map(r => {
        const nobody = !holdersOf(draft, r).length
        return {
          key: `holders-${r}`,
          label: words.roleName(r),
          value: nobody
            ? t(`${BASE}.review.nobodyRequired`)
            : holdersOf(draft, r).map(words.userName).join(', '),
          step: 3,
          warn: nobody,
        }
      }),
    ...set.map(r => ({
      key: `may-${r}`,
      label: t(`${BASE}.review.may`, { role: words.roleName(r) }),
      value: words.matrixText(draft.matrices?.[r]) || t(`${BASE}.review.noAccess`),
      step: 4,
    })),
  ]
}

// One step as the shell renders it. `ctx` carries the draft, `set` to
// change it, `t` and the role words.
export const buildStep = (n, { draft, set, t, words }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }

  if (step === 'duties')
    return {
      ...base,
      kind: 'cards',
      props: { cards: DUTIES.map(d => dutyCard(t, draft, d)) },
      on: { toggle: key => set(toggleDuty(draft, key)) },
    }

  if (step === 'roles')
    return {
      ...base,
      kind: 'cards',
      props: {
        cards: offeredRoles(draft).map(r => roleCard(t, words, draft, r)),
        note: t(`${BASE}.roleSetNote`, { role: words.roleName('organisation-owner') }),
      },
      on: { toggle: role => set(toggleRole(draft, role)) },
    }

  if (step === 'people')
    return {
      ...base,
      kind: 'roleAssign',
      props: {
        roles: roleSet(draft).map(role => ({
          role,
          name: words.roleName(role),
          blurb: words.roleBlurb(role),
          required: isRequiredRole(role),
          holders: holdersOf(draft, role),
        })),
        note: peopleNote(t, words, draft),
      },
      on: {
        add: (role, userID) => set(addHolder(draft, role, userID)),
        remove: (role, userID) => set(removeHolder(draft, role, userID)),
      },
    }

  if (step === 'permissions') {
    const focus = permFocus(draft)
    const capabilities = draft.matrices?.[focus] || {}
    const open = draft.permOpen || []
    return {
      ...base,
      title: focus ? base.title : t(`${BASE}.perms.noRolesTitle`),
      kind: 'permMatrix',
      props: {
        tabs: roleSet(draft).map(role => ({
          key: role,
          label: words.roleName(role),
          icon: roleLook(role).icon,
          areas: areaCount(draft.matrices?.[role]),
        })),
        current: focus,
        caps: CAPS,
        rows: focus ? permRows(words, t, capabilities, open) : [],
        note: permNote(t, words, focus, capabilities),
      },
      on: {
        select: role => set({ permRole: role }),
        expand: stage =>
          set({
            permOpen: open.includes(stage) ? open.filter(s => s !== stage) : [...open, stage],
          }),
        toggle: (area, cap) => set(toggleMatrixCap(draft, focus, area, cap)),
        reset: area => set(resetMatrixSection(draft, focus, area)),
      },
    }
  }

  return {
    ...base,
    kind: 'review',
    props: { rows: reviewRows(t, words, draft), empties: [t(`${BASE}.review.none`)] },
    on: {},
  }
}

// The words an apply step is reported with.
const stepLabel = (t, words, op) =>
  t(`${BASE}.apply.${op.type}`, {
    role: words.roleName(op.role),
    name: op.userID ? words.userName(op.userID) : '',
  })

export default {
  key: '1.1',
  stage: 'setup',
  section: 'members',
  icon: 'pi pi-address-book',
  hue: CONCERN_HUES.access,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: `${BASE}.result`,

  // Offered to people who may manage members, on a version that can be edited.
  available: ({ project, editable }) => !!project?.canManageMembers && !!editable,

  async seed({ project, consoleStore }, previous) {
    const roles = await consoleStore.loadRoles(project)
    return seedDraft(roles, previous)
  },

  build: buildStep,

  // After a partial apply: the same choices against what is now live.
  rebase(draft, { project, consoleStore }) {
    return rebaseDraft(draft, consoleStore.rolesFor(project))
  },

  // Apply steps for the shell to run in order, each with the step that puts
  // back what it changed: a holder added is removed again, a holder removed
  // added again, and a capability map restored to what was live (a reset
  // when that was the role's defaults).
  applySteps(draft, { project, consoleStore, t, words }) {
    const run = {
      add: op => consoleStore.addMember(project, op.userID, op.role),
      remove: op => consoleStore.removeMember(project, op.userID, op.role),
      update: op => consoleStore.updateRole(project, op.role, op.capabilities),
      reset: op => consoleStore.resetRole(project, op.role),
    }
    const restore = op => {
      const live = draft.live?.matrices?.[op.role] || {}
      return sameCapabilities(live, draft.defaults?.[op.role])
        ? run.reset(op)
        : run.update({ ...op, capabilities: live })
    }
    const undo = {
      add: op => run.remove(op),
      remove: op => run.add(op),
      update: restore,
      reset: restore,
    }
    return applyPlan(draft).map(op => ({
      label: stepLabel(t, words, op),
      run: () => run[op.type](op),
      undo: () => undo[op.type](op),
    }))
  },
}
