import { useRoleText } from '../../composables/useRoleText'
import { areaOf } from '../../config/mcpHistory'
import { stageByKey } from '../../config/stages'

// The sections an MCP session touched as chips: the section's name and icon,
// or the stage's for a tool that spans a stage.
export const useSectionChips = () => {
  const { stageName, sectionName } = useRoleText()

  return keys =>
    (keys || []).map(key => {
      const { stage, section } = areaOf(key)
      const s = stageByKey(stage)
      return {
        key,
        label: section ? sectionName(section) : stageName(stage),
        icon: s?.sections.find(x => x.key === section)?.icon || s?.icon || 'pi pi-circle',
      }
    })
}
