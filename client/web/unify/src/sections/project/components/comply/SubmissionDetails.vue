<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-details">
    <section :class="CARD" data-test-id="comply-facts">
      <span :class="LABEL">{{ w(`details.title`) }}</span>
      <dl class="flex flex-col">
        <div
          v-for="f in facts"
          :key="f.key"
          class="flex flex-wrap items-start gap-x-3 gap-y-1 py-2 border-b border-surface last:border-b-0"
          :data-test-id="`comply-fact-${f.key}`"
        >
          <dt class="flex-[0_0_150px] text-description">
            {{ w(`details.facts.${f.key}`) }}
          </dt>
          <dd class="flex-1 min-w-0 text-body whitespace-normal break-words">
            {{ f.value }}
          </dd>
        </div>
      </dl>
    </section>

    <section :class="CARD" data-test-id="comply-linked">
      <span :class="LABEL">{{ w(`details.linked`) }}</span>
      <RouterLink
        v-if="request"
        :to="requestRoute"
        class="group flex items-center gap-3 rounded-lg border border-surface bg-emphasis px-3 py-2.5 transition-colors hover:border-primary"
        data-test-id="comply-linked-request"
      >
        <CIconTile :icon="requestIcon" hue="rose" tile="soft" lift size="sm" />
        <span class="flex-1 min-w-0 flex flex-col">
          <span class="text-item-title">
            {{ request.title }}
          </span>
          <span class="text-caption">
            {{ $t(`project.console.requests.kinds.${request.type}`) }} · {{ request.ref }}
          </span>
        </span>
        <CPill :tone="REQUEST_TONE[request.status]">
          {{ $t(`project.console.requests.statuses.${request.status}`) }}
        </CPill>
      </RouterLink>
      <p v-else-if="submission.requestID && requestGone" class="text-description">
        {{ w(`details.linkedGone`) }}
      </p>
      <p
        v-else-if="!submission.requestID"
        class="text-description"
        data-test-id="comply-linked-none"
      >
        {{ w(`details.linkedNone`) }}
      </p>
    </section>

    <section :class="CARD" data-test-id="comply-documents">
      <span :class="LABEL">{{ w(`details.documents`) }}</span>
      <div class="flex items-center gap-3 rounded-lg border border-surface bg-emphasis px-3 py-2.5">
        <span class="flex-1 min-w-0 flex flex-col">
          <span class="text-item-title">{{ submission.ref }}.pdf</span>
          <span class="text-caption">
            {{
              w(`details.documentMeta`, {
                when: formatDate(submission.generatedAt, locale),
                filled: submission.coverage.filled,
                total: submission.coverage.total,
              })
            }}
          </span>
        </span>
        <Button
          :label="w(`details.download`)"
          icon="pi pi-download"
          severity="secondary"
          size="small"
          :loading="busy === 'export'"
          data-test-id="comply-download"
          @click="$emit('export')"
        />
      </div>
    </section>
  </div>
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { requestFromApi, STATUS_TONE as REQUEST_TONE, typeSection } from '../../config/requests'
import { stageByKey } from '../../config/stages'
import { formatDate, formatDay } from '../../utils/time'

const { CIconTile, CPill } = components

// A submission's filing: who it goes to and how, its deadline, the Manage
// ticket that opened it, and the PDF.
const props = defineProps({
  submission: { type: Object, required: true },
  obligation: { type: Object, required: true },
  project: { type: Object, required: true },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
  busy: { type: String, default: '' },
})

defineEmits(['export'])

const { w } = useComplyWords()
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'

const { locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const day = at => formatDay(at, locale.value)

const facts = computed(() => {
  const s = props.submission
  const o = props.obligation
  return [
    { key: 'recipient', value: o.recipient },
    { key: 'channel', value: o.channel },
    { key: 'legalBasis', value: o.art },
    { key: 'cadence', value: o.cadence },
    { key: 'reference', value: s.ref },
    {
      key: 'deadline',
      value: s.dueAt
        ? [day(s.dueAt), s.dueNote].filter(Boolean).join(' · ')
        : s.dueNote || w(`details.noDeadline`),
    },
    {
      key: 'submittedOn',
      value: s.submittedAt ? day(s.submittedAt) : w(`details.notSubmitted`),
    },
    {
      key: 'system',
      value: [
        s.aiSystemID ? props.systemName(s.aiSystemID) : w(`noSystem`),
        props.versionName(s.revisionID),
      ]
        .filter(Boolean)
        .join(' · '),
    },
  ]
})

// The Manage ticket that opened the submission, while it is readable.
const request = ref(null)
const requestGone = ref(false)

watch(
  () => props.submission.requestID,
  async id => {
    request.value = null
    requestGone.value = false
    if (!id) return
    try {
      request.value = requestFromApi(
        await $SystemAPI.projectRequestRead({
          projectID: String(props.project.projectID),
          requestID: id,
        }),
      )
    } catch {
      requestGone.value = true
    }
  },
  { immediate: true },
)

// The ticket in the Service Desk, where a chain's live requests are worked.
const requestRoute = computed(() => ({
  name: 'desk',
  params: { section: typeSection(request.value.type) },
  query: { project: request.value.projectID, panel: request.value.id },
}))

const requestIcon = computed(
  () =>
    stageByKey('manage')?.sections.find(s => s.key === typeSection(request.value?.type))?.icon ||
    'pi pi-inbox',
)
</script>
