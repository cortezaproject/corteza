<template>
  <div
    class="border border-surface rounded-lg p-3 flex flex-col gap-3"
    :class="faded && 'opacity-80'"
    :data-test-id="`gate-request-${request.id}`"
    :data-status="state"
  >
    <div class="flex items-center gap-2 flex-wrap">
      <i class="pi pi-send text-xs text-muted-color" aria-hidden="true" />
      <span class="text-xs text-muted-color">{{ requestedLine }}</span>
      <StatusPill class="ms-auto" :tone="TONE[state]" :icon="ICON[state]">
        {{ statusLabel }}
      </StatusPill>
    </div>
    <MarkdownText v-if="request.note" class="text-sm text-color" :source="request.note" />
    <div v-for="s in request.signatures || []" :key="s.role" class="flex items-start gap-2">
      <i class="pi pi-check-circle text-xs mt-1 shrink-0" :class="OK" aria-hidden="true" />
      <div class="min-w-0 flex flex-col gap-0.5">
        <span class="flex items-center gap-1.5 flex-wrap text-xs text-muted-color">
          <CTypeChip :icon="roleLook(s.role).icon">{{ roleName(s.role) }}</CTypeChip>
          {{ byLine('signature', s.by, s.at) }}
        </span>
        <MarkdownText v-if="s.note" class="text-sm text-color" :source="s.note" />
      </div>
    </div>
    <div v-if="request.status === 'sent-back'" class="flex items-start gap-2">
      <i class="pi pi-reply text-xs mt-1 shrink-0" :class="WARN" aria-hidden="true" />
      <div class="min-w-0 flex flex-col gap-0.5">
        <span class="text-xs font-medium" :class="WARN">
          {{ byLine('sentBack', request.sentBackBy, request.sentBackAt) }}
        </span>
        <MarkdownText
          v-if="request.sentBackNote"
          class="text-sm text-color"
          :source="request.sentBackNote"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import { changeTypeOf } from '../../config/approvals'
import { namedLine } from '../../config/people'
import { roleLook } from '../../config/projectRoles'
import { useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import StatusPill from '../StatusPill.vue'
import MarkdownText from '@/components/MarkdownText.vue'

// One sign-off request: who raised it and why, each role's signature with its
// note, and what came back when it was sent back. `state` is the request's
// standing as shown (open, signed, sent-back, lapsed or closed); `needed` is
// how many signatures open it.
const props = defineProps({
  request: { type: Object, required: true },
  state: { type: String, default: '' },
  needed: { type: Number, default: 0 },
  faded: { type: Boolean, default: false },
})

const BASE = 'project.console.gates'

const TONE = {
  open: 'governance',
  signed: 'live',
  'sent-back': 'blocked',
  lapsed: 'blocked',
  closed: 'neutral',
}
const ICON = {
  open: 'pi pi-clock',
  signed: 'pi pi-check-circle',
  'sent-back': 'pi pi-reply',
  lapsed: 'pi pi-history',
  closed: 'pi pi-minus-circle',
}

const { CTypeChip } = components
const { t, locale } = useI18n()
const { roleName } = useRoleText()
const store = useConsoleStore()

const OK = hue('green').text
const WARN = hue('red').text

const state = computed(() => props.state || props.request.status)

const when = iso => formatDate(iso, locale.value)

// "signed by Ana · 3 Dec", or "signed · 3 Dec" for someone the reader cannot see.
const byLine = (key, id, at) => {
  const line = namedLine(key, `${key}Nameless`, id, store.userById)
  return t(`${BASE}.requests.${line.key}`, { name: line.name, when: when(at) })
}

const requestedLine = computed(() =>
  byLine(
    changeTypeOf(props.request) === 'emergency' ? 'byEmergency' : 'by',
    props.request.requestedBy,
    props.request.requestedAt,
  ),
)

const statusLabel = computed(() =>
  state.value === 'open'
    ? t(`${BASE}.requests.progress`, {
        n: (props.request.signatures || []).length,
        of: props.needed,
      })
    : t(`${BASE}.requests.status.${state.value}`),
)
</script>
