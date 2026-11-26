<template>
  <span
    class="event-row block w-full px-4 py-2.5 text-start min-w-0"
    data-dashboard-part="row"
    :data-failed="failed || undefined"
  >
    <span class="event-row-grid gap-x-3 gap-y-1">
      <span class="relative shrink-0 mt-0.5" data-dashboard-part="row-tile">
        <CIconTile :icon="icon" :hue="hue" tile="soft" size="sm" />
        <span
          v-if="failed"
          class="absolute -end-1 -bottom-1 w-4 h-4 rounded-full grid place-items-center text-white ring-2 ring-surface-0 dark:ring-surface-900 bg-red-600"
          data-dashboard-part="row-failed"
        >
          <i class="pi pi-times text-[0.5rem]" aria-hidden="true" />
          <span class="sr-only">{{ $t('dashboard.runs.failed') }}</span>
        </span>
      </span>

      <span class="flex flex-col min-w-0">
        <span class="self-start font-medium text-color whitespace-normal [overflow-wrap:anywhere]">
          <slot name="title">{{ title }}</slot>
        </span>
        <span
          v-if="subject || detail"
          class="text-description whitespace-normal [overflow-wrap:anywhere]"
        >
          <span v-if="subject" class="text-primary-500">{{ subject }}</span>
          {{ subject && detail ? `· ${detail}` : detail }}
        </span>
      </span>

      <span class="event-row-aside min-w-0">
        <slot name="aside" />
      </span>

      <span
        v-if="at"
        class="event-row-time flex flex-wrap items-baseline gap-x-2 whitespace-nowrap"
        v-tooltip.top="full"
        data-dashboard-part="row-time"
      >
        <span>{{ relativeTime(at, locale) }}</span>
        <span class="text-xs text-muted-color">{{ formatDate(at, locale) }}</span>
      </span>
    </span>
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, filters } from '@planetcrust/human-vue'
import { formatDate, relativeTime } from '@/sections/project/utils/time'

const { CIconTile } = components
const { locFullDateTime } = filters

// One row of the dashboard's event lists, drawn as an Event log row: the
// kind's tile (a red badge when it failed), the title over its subject and
// details, `#aside` for who acted or a status, and when, relative over exact.
// Spans only, so a list can wrap it in a button. Laid out by its own width:
// in a narrow panel who and when go under the event.
const props = defineProps({
  icon: { type: String, default: '' },
  hue: { type: String, default: 'gray' },
  failed: { type: Boolean, default: false },
  title: { type: String, default: '' },
  subject: { type: String, default: '' },
  detail: { type: String, default: '' },
  at: { type: String, default: '' },
})

const { locale } = useI18n()
const full = computed(() => (props.at ? locFullDateTime(props.at) : ''))
</script>

<style scoped>
.event-row {
  container-type: inline-size;
}
.event-row-grid {
  display: grid;
  grid-template-columns: 2rem minmax(0, 1fr);
  align-items: start;
}
.event-row-aside,
.event-row-time {
  grid-column: 2;
}
.event-row-aside:empty {
  display: none;
}
@container (min-width: 46rem) {
  .event-row-grid {
    grid-template-columns: 2rem minmax(0, 1fr) minmax(0, 12rem) 10rem;
  }
  .event-row-aside,
  .event-row-time {
    grid-column: auto;
  }
  .event-row-aside,
  .event-row-aside:empty {
    display: block;
    padding-top: 0.25rem;
  }
  .event-row-time {
    flex-direction: column;
    align-items: flex-end;
  }
}
</style>
