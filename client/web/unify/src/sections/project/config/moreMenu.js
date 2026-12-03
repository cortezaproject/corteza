import { CHANGELOG, readsSectionOf, sectionOf, stageByKey } from './stages'

// The logs the topbar's More options menu opens, each [stage, section]; the
// change log is a page of one section, named by its stage alone.
const LOGS = [[CHANGELOG.key], ['manage', 'eventLog']]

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

// The More options menu of the open version, in groups: its export, for
// whoever may export the project (`canExport`); its
// permissions for whoever may grant them; the logs the viewer's roles let
// them read; its delete, where `deletes` is 'version' (a draft) or 'project'
// (the chain's only version). `reads` is the shell's role matrix check. A
// group left empty is dropped.
export const moreMenuItems = ({ version, canExport, canGrant, reads, deletes = '' }) =>
  [
    version && canExport ? [{ key: 'export', icon: 'pi pi-download', version }] : [],
    canGrant ? [{ key: 'permissions', icon: 'pi pi-lock' }] : [],
    LOGS.map(([stageKey, sectionKey]) => page(stageKey, sectionKey, reads)).filter(Boolean),
    deletes
      ? [
          {
            key: 'delete',
            icon: 'pi pi-trash',
            version,
            project: deletes === 'project',
            danger: true,
          },
        ]
      : [],
  ].filter(g => g.length)
