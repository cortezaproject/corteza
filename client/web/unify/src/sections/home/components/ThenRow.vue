<template>
  <button
    type="button"
    class="flex cursor-pointer items-center gap-3 border-0 border-t border-surface bg-transparent px-4 py-2.5 text-left text-color hover:bg-emphasis"
    :data-test-id="testId"
    @click="$emit('go', item)"
  >
    <CIconTile :icon="tile.icon" :hue="tile.hue" tile="soft" size="sm" />
    <span class="flex min-w-0 flex-1 flex-col gap-0.5">
      <span class="whitespace-normal break-words text-item-title">{{ title }}</span>
      <span class="flex flex-wrap items-center gap-x-1.5 gap-y-1 text-caption">
        <span>{{ tile.label }}</span>
        <template v-if="project">
          <span aria-hidden="true">·</span>
          <CEntityTag
            :name="project.name"
            :icon="project.icon"
            :hue="project.hue"
            :data-test-id="`${testId}-project`"
          />
        </template>
        <template v-if="sub">
          <span aria-hidden="true">·</span>
          <span>{{ sub }}</span>
        </template>
        <CPill v-if="pill" class="ml-0.5" :tone="pill.tone">{{ pill.text }}</CPill>
      </span>
    </span>
  </button>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { typeSection } from '../../project/config/requests'
import { firstName } from '../greeting'
import { projectOf } from '../today'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'
import { useSlaText } from '../../project/components/requests/useSla'

const { CEntityTag, CIconTile, CPill } = components

// One item of Today's queue as a row: its kind's soft icon tile and title,
// and under the title the kind, its project, a request's reference with its
// status or who asked for an approval, and its time or priority in a pill.
const props = defineProps({
  item: { type: Object, required: true },
  names: { type: Object, default: () => ({}) },
  // Projects by chain root, as useToday reads them.
  projects: { type: Object, default: () => ({}) },
  testId: { type: String, default: 'home-then-item' },
})

defineEmits(['go'])

const { t, locale } = useI18n()
const { stageName } = useRoleText()
const { duration } = useSlaText()

const T = 'project.console.requests'
const MANAGE = stageByKey('manage').sections

const time = at =>
  new Date(at).toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' })
const day = at => new Date(at).toLocaleDateString(locale.value, { weekday: 'long' })

// The kind's icon and hue, as its Service Desk section or stage shows it,
// and its name.
function tileOf(item) {
  if (item.kind === 'request') {
    const r = item.row.request
    const cat = MANAGE.find(s => s.key === typeSection(r.type))
    return {
      icon: cat?.icon || resourceKind('system:project-request')?.icon,
      hue: cat?.hue || 'gray',
      label: t(`${T}.kinds.${r.type}`),
    }
  }
  if (item.kind === 'approval')
    return {
      icon: resourceKind('system:project')?.icon,
      hue: 'violet',
      label: stageName(item.approval.gate),
    }
  return {
    icon: resourceKind('system:reminder')?.icon || 'pi pi-clock',
    hue: 'amber',
    label: t('home.today.reminder'),
  }
}

function titleOf(item) {
  if (item.kind === 'request') return item.row.request.title
  if (item.kind === 'approval')
    return (
      markdownLine(item.approval.note) ||
      t('project.console.gates.line.title', { gate: stageName(item.approval.gate) })
    )
  return (
    item.reminder.payload?.title ||
    item.reminder.payload?.link?.label ||
    t('home.today.reminderUntitled')
  )
}

// After the kind and project: a request's reference and status, or who asked.
function subOf(item) {
  if (item.kind === 'request') {
    const r = item.row.request
    return [r.ref, t(`${T}.statuses.${r.status}`)].filter(Boolean).join(' · ')
  }
  if (item.kind === 'approval') {
    const name = firstName(props.names[String(item.approval.requestedBy)])
    const when = day(item.approval.requestedAt)
    const asked = name
      ? t('home.today.reason.approval', { name, when })
      : t('home.today.reason.approvalNoName', { when })
    return asked
  }
  return ''
}

function pillOf(item) {
  if (item.kind === 'request') {
    const c = item.row.clock
    if (c?.state === 'breached')
      return {
        tone: 'negative',
        text: t('home.today.reason.breached', { time: duration(c.minutes) }),
      }
    if (c?.state === 'near')
      return { tone: 'attention', text: t('home.today.reason.near', { time: duration(c.minutes) }) }
    if (item.at && item.tier === 3) return { tone: 'attention', text: time(item.at) }
    return { tone: 'neutral', text: t(`${T}.priorities.${item.row.request.priority}`) }
  }
  if (item.kind === 'reminder') return { tone: 'neutral', text: time(item.at) }
  return null
}

const tile = computed(() => tileOf(props.item))
const title = computed(() => titleOf(props.item))
const sub = computed(() => subOf(props.item))
const pill = computed(() => pillOf(props.item))
const project = computed(() => projectOf(props.item, props.projects))
</script>
