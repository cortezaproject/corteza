import { useI18n } from 'vue-i18n'
import {
  capLabelKey,
  listCaps,
  roleLabelKey,
  stageChip,
  stageLines,
  STAGE_KEYS,
} from '../config/projectRoles'
import { stageByKey } from '../config/stages'

// Words for project roles: names of roles, stages, sections and
// capabilities, a stage chip's text and tooltip, and the sentence saying what
// a role may do.
export function useRoleText() {
  const { t, te } = useI18n()

  const roleName = role =>
    te(roleLabelKey(role)) ? t(roleLabelKey(role)) : t('project.roles.fallback.label')

  const stageName = stage => t(stageByKey(stage)?.labelKey || stage)
  const sectionName = section => t(`project.console.sections.${section}`)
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

  // "Builder may — Setup: Read · Build: Read, Edit · Data Layer: Read".
  const sentence = (role, capabilities) => {
    const parts = STAGE_KEYS.flatMap(stage =>
      stageLines(capabilities, stage)
        .filter(line => line.caps.length || line.section)
        .map(line =>
          t('project.console.roles.dialog.sentencePart', {
            area: line.section ? sectionName(line.section) : stageName(stage),
            caps: capsText(line.caps),
          }),
        ),
    )
    return parts.length
      ? t('project.console.roles.dialog.sentence', {
          role: roleName(role),
          parts: parts.join(' · '),
        })
      : t('project.console.roles.dialog.sentenceNothing', { role: roleName(role) })
  }

  return { roleName, stageName, sectionName, capName, chipText, chipTooltip, chipFor, sentence }
}
