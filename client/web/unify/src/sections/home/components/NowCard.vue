<template>
  <section class="home-now flex flex-col gap-3 px-4 pb-4" data-test-id="home-now">
    <div class="flex h-10 items-center gap-2">
      <span class="text-xs font-semibold uppercase tracking-widest text-muted-color">
        {{ $t('home.today.now') }}
      </span>
      <Button
        v-if="openTo"
        size="small"
        class="ml-auto !p-0"
        :label="$t('home.today.open')"
        variant="link"
        data-test-id="home-now-open"
        @click="$emit('go', item)"
      />
    </div>

    <div class="flex items-start gap-3">
      <CIconTile :icon="chip.icon" :hue="chip.hue" tile="soft" />
      <div class="flex min-w-0 flex-col gap-1">
        <h2
          class="m-0 whitespace-normal break-words text-xl font-semibold leading-snug text-color"
          data-test-id="home-now-title"
        >
          {{ title }}
        </h2>
        <span
          class="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-caption"
          data-test-id="home-now-kind"
        >
          <span>{{ chip.label }}</span>
          <template v-if="project">
            <span aria-hidden="true">·</span>
            <CEntityTag
              :name="project.name"
              :icon="project.icon"
              :hue="project.hue"
              data-test-id="home-now-project"
            />
          </template>
          <template v-if="rest">
            <span aria-hidden="true">·</span>
            <span>{{ rest }}</span>
          </template>
        </span>
      </div>
    </div>

    <!-- A request: its latest message and its clock -->
    <div v-if="item.kind === 'request'" class="flex flex-col gap-3">
      <div v-if="latest" class="rounded-xl bg-emphasis p-3" data-test-id="home-now-latest">
        <div class="text-xs font-semibold uppercase tracking-wide text-muted-color">
          {{ latest.when ? $t('home.today.latest', { when: latest.when }) : chip.label }}
        </div>
        <p class="home-quote m-0 mt-1 whitespace-normal break-words">“{{ latest.text }}”</p>
      </div>
      <div v-if="request.sla" class="flex flex-col gap-2 rounded-xl bg-emphasis p-3">
        <RequestSlaClock
          :request="request"
          :now="now"
          bar
          :test-id="`home-now-sla-${request.requestID}`"
        />
      </div>
    </div>

    <!-- An approval: how far its signatures are -->
    <div
      v-else-if="item.kind === 'approval'"
      class="rounded-xl bg-emphasis p-3 text-body"
      data-test-id="home-now-signatures"
    >
      {{
        $t('home.today.signatures', {
          signed: (approval.signatures || []).length,
          needed: approval.needed || (approval.signatories || []).length,
        })
      }}
    </div>

    <NowActions :item="item" :messages="messages" @later="$emit('later', $event)" @done="done" />
  </section>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { typeSection } from '../../project/config/requests'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'
import RequestSlaClock from '../../project/components/requests/RequestSlaClock.vue'
import { firstName } from '../greeting'
import { projectOf } from '../today'
import { itemRoute } from '../yourWork'
import NowActions from './NowActions.vue'

const { CEntityTag, CIconTile } = components

// The one thing first on Today, with what the person needs to act on it: a
// request's latest message and clock, an approval's signatures, a reminder's
// time; and what they can do about it in place (NowActions).
const props = defineProps({
  item: { type: Object, required: true },
  names: { type: Object, default: () => ({}) },
  // Projects by chain root, as useToday reads them.
  projects: { type: Object, default: () => ({}) },
  now: { type: Number, required: true },
})

const emit = defineEmits(['go', 'later', 'done'])

const $SystemAPI = inject('$SystemAPI')
const { t, locale } = useI18n()
const { stageName } = useRoleText()

const T = 'project.console.requests'
const request = computed(() => props.item.row?.request || {})
const approval = computed(() => props.item.approval || {})
const reminder = computed(() => props.item.reminder || {})

const time = at =>
  new Date(at).toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' })
const day = at =>
  new Date(at).toLocaleDateString(locale.value, {
    weekday: 'long',
    hour: 'numeric',
    minute: '2-digit',
  })

const MANAGE = stageByKey('manage').sections
const chip = computed(() => {
  if (props.item.kind === 'request') {
    const cat = MANAGE.find(s => s.key === typeSection(request.value.type))
    return {
      icon: cat?.icon || resourceKind('system:project-request')?.icon,
      hue: cat?.hue || 'gray',
      label: t(`${T}.kinds.${request.value.type}`),
    }
  }
  if (props.item.kind === 'approval')
    return {
      icon: resourceKind('system:project')?.icon,
      hue: 'violet',
      label: stageName(approval.value.gate),
    }
  return {
    icon: resourceKind('system:reminder')?.icon || 'pi pi-clock',
    hue: 'amber',
    label: t('home.today.reminder'),
  }
})

const title = computed(() => {
  if (props.item.kind === 'request') return request.value.title
  if (props.item.kind === 'approval')
    return (
      markdownLine(approval.value.note) ||
      t('project.console.gates.line.title', { gate: stageName(approval.value.gate) })
    )
  return (
    reminder.value.payload?.title ||
    reminder.value.payload?.link?.label ||
    t('home.today.reminderUntitled')
  )
})

// After the kind: a request's status and priority (and its due time when no
// clock shows it), who asked for an approval and when, a reminder's time.
const subtitle = computed(() => {
  const { kind, at } = props.item
  if (kind === 'request') {
    const r = request.value
    return [
      t(`${T}.statuses.${r.status}`),
      t(`${T}.priorities.${r.priority}`),
      !r.sla && at ? t('home.today.reason.due', { time: time(at) }) : '',
    ]
      .filter(Boolean)
      .join(' · ')
  }
  if (kind === 'approval') {
    const name = firstName(props.names[String(approval.value.requestedBy)])
    const when = day(approval.value.requestedAt)
    return name
      ? t('home.today.reason.approval', { name, when })
      : t('home.today.reason.approvalNoName', { when })
  }
  return time(at)
})

// The newest message on a request, else its description.
const messages = ref([])
async function loadMessages(id) {
  if (!id) return
  try {
    const list = await $SystemAPI.projectRequestMessages({
      projectID: request.value.projectID,
      requestID: id,
    })
    messages.value = Array.isArray(list) ? list : list?.set || []
  } catch {
    // the description stands in
  }
}
watch(
  () => props.item.kind === 'request' && request.value.requestID,
  id => {
    messages.value = []
    loadMessages(id)
  },
  { immediate: true },
)

const project = computed(() => projectOf(props.item, props.projects))

// After the kind and project: a request's reference, then the rest.
const rest = computed(() =>
  [props.item.kind === 'request' && request.value.ref, subtitle.value].filter(Boolean).join(' · '),
)

// Where the item is worked, opened from the card's corner.
const openTo = computed(() => itemRoute(props.item))

// A note just posted shows as the latest message.
async function done(item) {
  if (item.kind === 'request') await loadMessages(request.value.requestID)
  emit('done', item)
}
const latest = computed(() => {
  const newest = [...messages.value].sort(
    (a, b) => new Date(b.createdAt) - new Date(a.createdAt),
  )[0]
  if (newest?.body) return { text: markdownLine(newest.body), when: day(newest.createdAt) }
  const d = markdownLine(request.value.description || '')
  return d ? { text: d, when: '' } : null
})
</script>

<style scoped>
.home-now {
  background-color: var(--p-content-background);
  border-radius: var(--p-border-radius-xl);
  box-shadow: 0 22px 44px -30px color-mix(in srgb, var(--p-primary-color) 60%, transparent);
}
.home-quote {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 1.05rem;
  line-height: 1.45;
}
</style>
