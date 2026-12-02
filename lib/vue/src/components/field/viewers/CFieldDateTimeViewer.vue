<template>
  <div>
    <span v-if="formatted">{{ formatted }}</span>
  </div>
</template>

<script setup>
import { computed, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  record: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  valueOnly: {
    type: Boolean,
    default: false,
  },
  extraOptions: {
    type: Object,
    default: () => ({}),
  },
  disableClick: {
    type: Boolean,
    default: false,
  },
})

const value = computed(() => {
  if (props.field.isSystem) {
    return props.record[props.field.name]
  }
  return props.record?.values?.[props.field.name]
})

// Bumped once moment has loaded for a value that needs it (a stored format,
// relative output); the field formats such a value as null until then.
const momentReady = ref(0)

watchEffect(() => {
  const f = props.field
  const v = value.value
  if (!f.needsMoment || (!v && v !== 0)) return
  const values = f.isMulti && Array.isArray(v) ? v : [v]
  if (values.some(val => f.needsMoment(val))) {
    f.loadMoment().then(() => momentReady.value++)
  }
})

const formatted = computed(() => {
  momentReady.value
  const v = value.value
  if (!v && v !== 0) return null

  const delimiter = props.field.options?.multiDelimiter || ', '

  // Delegate to field.formatValue if available
  if (props.field.formatValue) {
    if (props.field.isMulti && Array.isArray(v)) {
      return v.map(val => props.field.formatValue(val)).join(delimiter)
    }
    return props.field.formatValue(v)
  }

  // Fallback: use browser's locale formatting
  if (props.field.isMulti && Array.isArray(v)) {
    return v
      .map(val => formatDate(val))
      .filter(Boolean)
      .join(delimiter)
  }

  return formatDate(v)
})

function formatDate(val) {
  if (!val) return null

  try {
    // A date with no time is that day wherever it is read.
    const dateOnly = typeof val === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(val)
    const date = new Date(dateOnly ? `${val}T00:00:00Z` : val)
    if (isNaN(date.getTime())) return String(val)

    const opts = props.field.options || {}

    if (opts.outputRelative) {
      return formatRelative(date)
    }

    if (dateOnly) {
      return date.toLocaleDateString(undefined, { timeZone: 'UTC' })
    }

    if (opts.onlyTime) {
      return date.toLocaleTimeString()
    }

    if (opts.onlyDate) {
      return date.toLocaleDateString()
    }

    return date.toLocaleString()
  } catch {
    return String(val)
  }
}

function formatRelative(date) {
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffSecs = Math.floor(Math.abs(diffMs) / 1000)
  const diffMins = Math.floor(diffSecs / 60)
  const diffHours = Math.floor(diffMins / 60)
  const diffDays = Math.floor(diffHours / 24)

  const isFuture = diffMs < 0

  if (diffSecs < 60)
    return isFuture
      ? t('field.kind.dateTime.relative.inFewSeconds')
      : t('field.kind.dateTime.relative.fewSecondsAgo')
  if (diffMins < 60)
    return isFuture
      ? t('field.kind.dateTime.relative.inMinutes', { n: diffMins })
      : t('field.kind.dateTime.relative.minutesAgo', { n: diffMins })
  if (diffHours < 24)
    return isFuture
      ? t('field.kind.dateTime.relative.inHours', { n: diffHours })
      : t('field.kind.dateTime.relative.hoursAgo', { n: diffHours })
  if (diffDays < 30)
    return isFuture
      ? t('field.kind.dateTime.relative.inDays', { n: diffDays })
      : t('field.kind.dateTime.relative.daysAgo', { n: diffDays })

  return date.toLocaleDateString()
}
</script>
