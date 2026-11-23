import { CHANGELOG, readsSectionOf, sectionOf, stageByKey } from './stages'

// The project pages the topbar's More options menu opens, each [stage,
// section] in its group; the change log is a page of one section, named by
// its stage alone.
const PAGES = [
  [
    ['setup', 'members'],
    ['setup', 'labels'],
  ],
  [[CHANGELOG.key], ['manage', 'eventLog']],
]

const page = (stageKey, sectionKey, reads) => {
  const stage = stageByKey(stageKey)
  const section = stage && sectionOf(stage, sectionKey)
  if (!section || !readsSectionOf(stage, section, reads)) return null
  return {
    key: sectionKey || stageKey,
    stage: stageKey,
    section: sectionKey,
    icon: section.icon,
    labelKey: sectionKey ? section.labelKey : stage.labelKey,
  }
}

// The More options menu of the open version, in groups: its export; its
// permissions for whoever may grant them, then the project pages the
// viewer's roles let them read; the logs. `reads` is the shell's role
// matrix check. A group left empty is dropped.
export const moreMenuItems = ({ version, canGrant, reads }) => {
  const [settings, logs] = PAGES.map(group =>
    group.map(([stageKey, sectionKey]) => page(stageKey, sectionKey, reads)).filter(Boolean),
  )
  return [
    version ? [{ key: 'export', icon: 'pi pi-download', version }] : [],
    [...(canGrant ? [{ key: 'permissions', icon: 'pi pi-lock' }] : []), ...settings],
    logs,
  ].filter(g => g.length)
}
