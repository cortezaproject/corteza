<template>
  <section class="home-panel flex min-w-0 flex-col overflow-hidden" data-test-id="home-then">
    <div class="flex items-center gap-2 px-4 pb-2 pt-3">
      <span class="text-xs font-semibold uppercase tracking-widest text-muted-color">
        {{ $t('home.today.then') }}
      </span>
      <span class="flex-1" />
      <span class="text-caption">{{ $t('home.today.thenHint') }}</span>
    </div>

    <button
      v-for="item in items"
      :key="item.key"
      type="button"
      class="grid cursor-pointer grid-cols-[auto_1fr] items-center gap-x-3 gap-y-1 border-0 border-t border-surface bg-transparent px-4 py-2.5 text-left text-color hover:bg-emphasis sm:grid-cols-[auto_1fr_auto]"
      data-test-id="home-then-item"
      @click="$emit('go', item)"
    >
      <CIconTile :icon="tileOf(item).icon" :hue="tileOf(item).hue" tile="soft" size="sm" />
      <span class="flex min-w-0 flex-col">
        <span class="whitespace-normal break-words text-item-title">{{ titleOf(item) }}</span>
        <span class="text-caption">{{ subOf(item) }}</span>
      </span>
      <CPill
        v-if="pillOf(item)"
        class="col-start-2 justify-self-start sm:col-start-auto sm:justify-self-end"
        :tone="pillOf(item).tone"
      >
        {{ pillOf(item).text }}
      </CPill>
    </button>

    <!-- What waits on someone else, folded away -->
    <div
      v-if="waiting.length"
      class="flex flex-col border-t border-surface bg-emphasis/50"
      data-test-id="home-then-waiting"
    >
      <div class="flex items-center gap-2 px-4 py-2.5 text-caption">
        <span class="flex-1">
          {{ $t('home.today.waiting', { count: waiting.length }, waiting.length) }}
        </span>
        <Button
          :label="showWaiting ? $t('home.today.waitingHide') : $t('home.today.waitingShow')"
          variant="link"
          size="small"
          class="!p-0"
          data-test-id="home-then-waiting-toggle"
          @click="showWaiting = !showWaiting"
        />
      </div>
      <template v-if="showWaiting">
        <button
          v-for="item in waiting"
          :key="item.key"
          type="button"
          class="flex cursor-pointer items-center gap-3 border-0 border-t border-surface bg-transparent px-4 py-2 text-left text-color hover:bg-emphasis"
          @click="$emit('go', item)"
        >
          <CIconTile :icon="tileOf(item).icon" :hue="tileOf(item).hue" tile="soft" size="xs" />
          <span class="min-w-0 flex-1 whitespace-normal break-words text-body">
            {{ titleOf(item) }}
          </span>
          <span class="text-caption">{{ subOf(item) }}</span>
        </button>
      </template>
    </div>
  </section>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { components, resourceKind } from '@planetcrust/human-vue'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { typeSection } from '../../project/config/requests'
import { firstName } from '../greeting'
import { stageByKey } from '../../project/config/stages'
import { useRoleText } from '../../project/composables/useRoleText'
import { useSlaText } from '../../project/components/requests/useSla'

const { CIconTile, CPill } = components

// What comes after Now, in Home's order, and what waits on someone else
// under it, folded.
const props = defineProps({
  items: { type: Array, default: () => [] },
  waiting: { type: Array, default: () => [] },
  names: { type: Object, default: () => ({}) },
})

defineEmits(['go'])

const { t, locale } = useI18n()
const { stageName } = useRoleText()
const { duration } = useSlaText()
const showWaiting = ref(false)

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
  if (item.kind === 'request') return `${item.row.request.ref} · ${item.row.request.title}`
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

// The kind by name, then its status or who asked.
function subOf(item) {
  const kind = tileOf(item).label
  if (item.kind === 'request') return `${kind} · ${t(`${T}.statuses.${item.row.request.status}`)}`
  if (item.kind === 'approval') {
    const name = firstName(props.names[String(item.approval.requestedBy)])
    const when = day(item.approval.requestedAt)
    const asked = name
      ? t('home.today.reason.approval', { name, when })
      : t('home.today.reason.approvalNoName', { when })
    return `${kind} · ${asked}`
  }
  return kind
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
</script>
