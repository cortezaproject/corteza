<template>
  <section :class="CARD" data-test-id="request-timeline">
    <PartHeading :title="$t(`${T}.title`)" />
    <p v-if="failed" class="text-sm text-muted-color" data-test-id="request-timeline-failed">
      {{ $t(`${T}.failed`) }}
    </p>
    <p
      v-else-if="loaded && !lines.length"
      class="text-sm text-muted-color"
      data-test-id="request-timeline-empty"
    >
      {{ $t(`${T}.empty`) }}
    </p>
    <ol v-else class="flex flex-col">
      <li
        v-for="l in lines"
        :key="l.id"
        class="grid grid-cols-[12px_minmax(0,1fr)] gap-2.5"
        data-test-id="request-timeline-entry"
      >
        <div class="flex flex-col items-center">
          <span class="mt-[5px] size-[9px] shrink-0 rounded-full border-2 border-surface-400" />
          <span class="flex-1 w-px bg-surface-200 dark:bg-surface-700" />
        </div>
        <div class="flex flex-col gap-0.5 pb-3 min-w-0">
          <span class="text-body" data-test-id="request-timeline-what">
            {{ l.what }}
            <Button
              v-if="l.evidence"
              :label="$t(`${T}.evidence`)"
              link
              size="small"
              class="p-0 align-baseline"
              data-test-id="request-timeline-evidence"
              @click="$emit('evidence', l.evidence)"
            />
          </span>
          <span class="text-xs text-muted-color" data-test-id="request-timeline-who">
            {{ l.who }} · {{ l.when }}
          </span>
        </div>
      </li>
    </ol>
    <p v-if="truncated" class="text-xs text-muted-color" data-test-id="request-timeline-truncated">
      {{ $t(`${T}.truncated`) }}
    </p>
  </section>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { timelineLines } from '../../config/requestTimeline'
import { queuesOf, stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { formatStamp } from '../../utils/time'
import PartHeading from '../shared/PartHeading.vue'

// The ticket's timeline: what was logged about the request, newest first —
// when it was raised, each save in the words of what it changed, each
// carry-over to a new version, each later firing of the rule that filed it,
// whose evidence it asks the panel to open. Read again whenever the request
// is saved.
const props = defineProps({
  project: { type: Object, required: true },
  request: { type: Object, required: true },
  ruleName: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  // Changes when something the timeline shows changed without a save of the
  // request: a collaborator or watcher added or taken off.
  refresh: { type: Number, default: 0 },
})

defineEmits(['evidence'])

const R = 'project.console.requests'
const T = `${R}.timeline`
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'

const { t, locale } = useI18n()

const queueNames = Object.fromEntries(
  stageByKey('manage')
    .sections.filter(s => s.group === 'categories')
    .flatMap(c => queuesOf(c.key).map(q => [q.value, t(q.labelKey)])),
)
const $SystemAPI = inject('$SystemAPI')
const store = useConsoleStore()

const timeline = ref(null)
const loaded = ref(false)
const failed = ref(false)

const load = async () => {
  failed.value = false
  try {
    timeline.value = await $SystemAPI.projectRequestTimeline({
      projectID: String(props.project.projectID),
      requestID: props.request.id,
    })
  } catch {
    failed.value = true
  }
  loaded.value = true
}

watch(
  () => props.request.id && `${props.request.id}:${props.request.updatedAt}:${props.refresh}`,
  key => key && load(),
  { immediate: true },
)

const truncated = computed(() => !!timeline.value?.truncated)

const versions = computed(() => store.versionsFor(props.project))
const versionLabel = id => versions.value.find(v => v.id === String(id))?.label || id

const userName = id =>
  timeline.value?.users?.[id] || props.members.find(m => m.id === id)?.name || t(`${T}.someone`)

const part = p => {
  switch (p.key) {
    case 'openedByRule':
      return t(`${T}.openedByRule`, {
        rule: props.ruleName || t('project.console.monitoringRules.untitled'),
      })
    case 'raisedFromRule':
      return t(`${T}.raisedFromRule`, {
        rule: props.ruleName || t('project.console.monitoringRules.untitled'),
      })
    case 'resolved':
      return t(`${T}.resolved`, { note: p.note })
    case 'status':
      return t(`${T}.status`, { status: t(`${R}.statuses.${p.status}`) })
    case 'assigned':
      return t(`${T}.assigned`, { name: userName(p.userID) })
    case 'priority':
    case 'now':
      return t(`${T}.${p.key}`, { priority: t(`${R}.priorities.${p.priority}`) })
    case 'impact':
    case 'urgency':
      return t(`${T}.${p.key}`, { level: t(`${R}.levels.${p.level}`) })
    case 'edited':
      return t(`${T}.edited`, { fields: p.labels.map(l => t(`${R}.${l}`)).join(', ') })
    case 'carriedOver':
      return t(`${T}.carriedOver`, { from: versionLabel(p.from), to: versionLabel(p.to) })
    case 'refired':
      return t(`${T}.refired`, { count: p.events }, p.events)
    case 'carriedOverTo':
      return t(`${T}.carriedOverTo`, { to: versionLabel(p.to) })
    case 'slaWarned':
    case 'slaEscalated': {
      const clock = t(`${R}.serviceLevel.clocks.${p.clock}`)
      const names = p.userIDs.map(userName).join(', ')
      return names
        ? t(`${T}.sla.${p.key}`, { clock, names })
        : t(`${T}.sla.${p.key}Nobody`, { clock })
    }
    case 'advised':
      return t(p.userID ? `${T}.advisedFor` : `${T}.advised`, {
        priority: t(`${R}.priorities.${p.priority}`),
        queue: queueNames[p.queue] || p.queue,
        name: p.userID ? userName(p.userID) : '',
      })
    case 'adviceFailed':
      return t(`${T}.adviceFailed.${p.error}`)
    case 'triageReason':
      return t(`${T}.triageReason`, { note: p.note })
    case 'person':
      return t(`${T}.people.${p.change}${p.self ? 'Self' : ''}.${p.kind}`, {
        name: userName(p.userID),
      })
    default:
      return t(`${T}.${p.key}`)
  }
}

const lines = computed(() =>
  timelineLines(timeline.value, props.request).map(l => ({
    id: l.id,
    what: l.parts.map(part).join(' · '),
    who: l.byRule
      ? t(`${T}.rule`)
      : l.bySla
        ? t(`${R}.serviceLevel.title`)
        : l.byAdvisor
          ? t(`${T}.advisor`)
          : userName(l.actorID),
    evidence: l.evidence,
    when: formatStamp(l.at, locale.value),
  })),
)
</script>
