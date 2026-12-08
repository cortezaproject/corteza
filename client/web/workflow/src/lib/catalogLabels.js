import { camelToTitle } from './string'
import { getConstraintNameLabel as formatConstraint } from './constraint'

export default {
  methods: {
    getFunctionLabel ({ ref, meta } = {}) {
      if (!meta || !meta.short) return ''
      return this.$t(`catalog:functions.${ref}`, { defaultValue: meta.short })
    },

    getResourceTypeLabel (resourceType) {
      if (!resourceType) return ''
      const label = resourceType.split(':').map(part => part.split('-').map(camelToTitle).join(' ')).join(' - ')
      return this.$t(`steps:eventLabels.resources.${resourceType.replace(/:/g, '-')}`, { defaultValue: label })
    },

    getEventTypeLabel ({ eventType } = {}) {
      if (!eventType) return ''
      return this.$t(`steps:eventLabels.events.${eventType}`, { defaultValue: camelToTitle(eventType.replace(/^on(?=[A-Z])/, '')) })
    },

    getConstraintNameLabel (name) {
      if (!name) return ''
      return this.$t(`steps:eventLabels.constraints.${name.replace(/\./g, '-')}`, { defaultValue: formatConstraint(name) })
    },
  },
}
