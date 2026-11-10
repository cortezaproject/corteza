import { useI18n } from 'vue-i18n'
import {
  capLabelKey,
  listCaps,
  roleBlurbKey,
  roleLabelKey,
  stageChip,
  stageLines,
  STAGE_KEYS,
} from '../config/projectRoles'
import { stageByKey } from '../config/stages'

// Words for project roles: names and blurbs of roles, names of stages,
// sections and capabilities, a stage chip's text and tooltip, and what a
// role's matrix grants, as text.
export function useRoleText() {
  const { t, te } = useI18n()

  const roleName = role =>
    te(roleLabelKey(role)) ? t(roleLabelKey(role)) : t('project.roles.fallback.label')

  const roleBlurb = role => (te(roleBlurbKey(role)) ? t(roleBlurbKey(role)) : '')

  const stageName = stage => t(stageByKey(stage)?.labelKey || stage)
  const sectionName = section => t(`project.console.sections.${section}`)
  // A gate by what it is on: a stage, or "Stage › Section".
  const gateName = key => {
    const [stage, section] = String(key).split('.')
    return section ? `${stageName(stage)} › ${sectionName(section)}` : stageName(stage)
  }
  const capName = cap => t(capLabelKey(cap))
  const capsText = caps => listCaps(caps, capName, t('project.console.roles.nothing'))

  const chipText = chip =>
    chip.full
      ? t('project.console.roles.full')
      : chip.none
        ? t('project.console.roles.none')
        : chip.abbr.join(' ')

  const chipTooltip = (capabilities, stage) =>
    stageLines(capabilities, stage)
      .map(line =>
        line.section
          ? t('project.console.roles.tooltip.section', {
              section: sectionName(line.section),
              caps: capsText(line.caps),
            })
          : t('project.console.roles.tooltip.stage', {
              area: stageName(stage),
              caps: capsText(line.caps),
            }),
      )
      .join('. ')

  const chipFor = (capabilities, stage) => stageChip(capabilities, stage)

  // "Setup: Read · Build: Read, Edit · Data Layer: Read"; empty when the
  // matrix grants nothing anywhere.
  const matrixText = capabilities =>
    STAGE_KEYS.flatMap(stage =>
      stageLines(capabilities, stage)
        .filter(line => line.caps.length || line.section)
        .map(line =>
          t('project.console.roles.matrix.part', {
            area: line.section ? sectionName(line.section) : stageName(stage),
            caps: capsText(line.caps),
          }),
        ),
    ).join(' · ')

  return {
    roleName,
    roleBlurb,
    stageName,
    sectionName,
    gateName,
    capName,
    chipText,
    chipTooltip,
    chipFor,
    matrixText,
  }
}
