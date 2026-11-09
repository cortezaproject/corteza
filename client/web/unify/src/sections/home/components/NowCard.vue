<template>
  <section class="home-now flex flex-col gap-4 p-5 md:p-6" data-test-id="home-now">
    <div class="flex flex-wrap items-center gap-2">
      <span class="text-xs font-semibold uppercase tracking-widest text-primary">
        {{ $t('home.today.now') }}
      </span>
      <CPill :tone="reason.tone" data-test-id="home-now-reason">{{ reason.text }}</CPill>
      <Button
        v-if="openTo"
        size="small"
        class="ml-auto"
        :label="openLabel"
        severity="secondary"
        variant="text"
        icon="pi pi-arrow-up-right"
        icon-pos="right"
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
        <span class="text-caption" data-test-id="home-now-kind">
          {{ [chip.label, subtitle].filter(Boolean).join(' · ') }}
        </span>
      </div>
    </div>

    <!-- A request: its latest message and its clock -->
    <div v-if="item.kind === 'request'" class="grid items-start gap-3 md:grid-cols-[1.3fr_1fr]">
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
import { PRIORITY_TONE, typeSection } from '../../project/config/requests'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'
import RequestSlaClock from '../../project/components/requests/RequestSlaClock.vue'
import { useSlaText } from '../../project/components/requests/useSla'
import { firstName } from '../greeting'
import { itemRoute } from '../yourWork'
import NowActions from './NowActions.vue'

const { CIconTile, CPill } = components

// The one thing first on Today, with what the person needs to act on it: a
// request's latest message and clock, an approval's signatures, a reminder's
// time; and what they can do about it in place (NowActions).
const props = defineProps({
  item: { type: Object, required: true },
  names: { type: Object, default: () => ({}) },
  now: { type: Number, required: true },
})

const emit = defineEmits(['go', 'later', 'done'])

const $SystemAPI = inject('$SystemAPI')
const { t, locale } = useI18n()
const { stageName } = useRoleText()
const { duration } = useSlaText()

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
  if (props.item.kind === 'request') return `${request.value.ref} · ${request.value.title}`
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

const subtitle = computed(() => {
  if (props.item.kind !== 'request') return ''
  const r = request.value
  return [t(`${T}.statuses.${r.status}`), t(`${T}.priorities.${r.priority}`)].join(' · ')
})

// Why it is first, in the words and colour of its state.
const reason = computed(() => {
  const { kind, row, at } = props.item
  if (kind === 'request') {
    const c = row.clock
    if (c?.state === 'breached')
      return {
        tone: 'negative',
        text: t('home.today.reason.breached', { time: duration(c.minutes) }),
      }
    if (c?.state === 'near')
      return { tone: 'attention', text: t('home.today.reason.near', { time: duration(c.minutes) }) }
    if (at) return { tone: 'attention', text: t('home.today.reason.due', { time: time(at) }) }
    return {
      tone: PRIORITY_TONE[request.value.priority] || 'neutral',
      text: t('home.today.reason.open', {
        priority: t(`${T}.priorities.${request.value.priority}`),
      }),
    }
  }
  if (kind === 'approval') {
    const name = firstName(props.names[String(approval.value.requestedBy)])
    const when = day(approval.value.requestedAt)
    return {
      tone: 'violet',
      text: name
        ? t('home.today.reason.approval', { name, when })
        : t('home.today.reason.approvalNoName', { when }),
    }
  }
  return { tone: 'attention', text: t('home.today.reason.reminder', { time: time(at) }) }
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

// Where the item is worked, opened from the card's corner.
const openTo = computed(() => itemRoute(props.item))
const openLabel = computed(() =>
  t(
    {
      request: 'home.today.openRequest',
      approval: 'home.today.openApproval',
      reminder: 'home.today.openReminder',
    }[props.item.kind],
  ),
)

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
  border: 1.5px solid color-mix(in srgb, var(--p-primary-color) 45%, var(--p-content-border-color));
  border-radius: var(--p-border-radius-xl);
  box-shadow: 0 22px 44px -30px color-mix(in srgb, var(--p-primary-color) 60%, transparent);
}
.home-quote {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 1.05rem;
  line-height: 1.45;
}
</style>
