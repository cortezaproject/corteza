<template>
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 text-sm" data-test-id="event-details">
    <CPanel :title="$t('system.actionlog.list.details.who')">
      <dl :class="FACTS">
        <template v-for="row in who" :key="row.key">
          <dt class="text-muted-color">{{ $t(row.label) }}</dt>
          <dd class="whitespace-normal break-words" v-tooltip.top="row.id">{{ row.value }}</dd>
        </template>
      </dl>
    </CPanel>

    <CPanel :title="$t('system.actionlog.list.details.what')">
      <div>
        <div class="flex flex-wrap items-center gap-2 mb-2">
          <CTypeChip :resource="entry.resource" :label="resourceTypeLabel(entry.resource)" />
          <span class="font-medium">{{ actionLabel(entry.action) }}</span>
          <CPill :tone="pillTone(severity.severity)" variant="outline">
            {{ $t('system.actionlog.list.severity.' + severity.label) }}
          </CPill>
        </div>
        <p class="whitespace-normal break-words">{{ entry.description }}</p>
        <p v-if="entry.error" class="whitespace-normal break-words text-red-500 mt-1">
          {{ entry.error }}
        </p>
        <p class="text-muted-color font-mono text-xs mt-1 break-all">
          {{ plainKeys(entry.resource) }}
        </p>

        <template v-if="changes.length">
          <p class="font-semibold mt-4 mb-2">{{ $t('system.actionlog.list.details.changes') }}</p>
          <ul class="flex flex-col gap-1" data-test-id="event-changes">
            <li v-for="c in changes" :key="c.key" class="whitespace-normal break-words">
              <span class="font-mono text-xs">{{ c.key }}</span>
              <template v-if="c.field === 'added'">
                — {{ $t('system.actionlog.list.details.fieldAdded') }}
              </template>
              <template v-else-if="c.field === 'removed'">
                — {{ $t('system.actionlog.list.details.fieldRemoved') }}
              </template>
              <template v-else-if="!c.long">
                :
                <span class="text-muted-color line-through">{{ c.before || '∅' }}</span>
                →
                <span>{{ c.after || '∅' }}</span>
              </template>
              <template v-else>— {{ $t('system.actionlog.list.details.longValue') }}</template>
            </li>
          </ul>
        </template>

        <details v-if="entry.oldState" class="mt-4">
          <summary class="cursor-pointer font-semibold">
            {{ $t('system.actionlog.list.details.oldState') }}
          </summary>
          <pre
            class="mt-2 p-2 rounded bg-surface-100 dark:bg-surface-800 text-xs overflow-auto max-h-80"
            >{{ oldState }}</pre
          >
        </details>
      </div>
    </CPanel>

    <CPanel :title="$t('system.actionlog.list.details.where')">
      <dl :class="FACTS">
        <template v-for="row in where" :key="row.key">
          <dt class="text-muted-color">{{ $t(row.label) }}</dt>
          <dd class="whitespace-normal break-words font-mono text-xs" v-if="row.mono">
            {{ row.value }}
          </dd>
          <dd class="whitespace-normal break-words" v-tooltip.top="row.id" v-else>
            {{ row.value }}
          </dd>
        </template>
      </dl>
    </CPanel>

    <CPanel v-if="meta.length" :title="$t('system.actionlog.list.details.meta')">
      <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-0.5 font-mono text-xs">
        <template v-for="[key, val] in meta" :key="key">
          <dt class="text-muted-color whitespace-nowrap">{{ key }}</dt>
          <dd class="whitespace-normal break-all">{{ plainKeys(val) }}</dd>
        </template>
      </dl>
    </CPanel>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { components, filters, plainKeys } from '@planetcrust/human-vue'
import { pillTone } from '@/sections/admin/components/pillTone'
import { deltaLines } from '@/sections/project/config/changelog'
import { SEVERITY_MAP, actionLabel, originLabel, resourceTypeLabel } from './vocab'

const { CPanel, CPill, CTypeChip } = components
const { locFullDateTime } = filters

const props = defineProps({
  entry: { type: Object, required: true },
  // name(kind, id) from useNames
  name: { type: Function, required: true },
})

// A fact list: one label column wide enough for the longest label, shared by every card.
const FACTS = 'grid grid-cols-[8rem_minmax(0,1fr)] gap-x-4 gap-y-0.5'

// Meta keys the panel words itself.
const SHOWN_META = ['actorRoleIDs', 'impersonatorID']

const given = id => id && id !== '0'

const severity = computed(() => SEVERITY_MAP[props.entry.severity] ?? SEVERITY_MAP[6])

const who = computed(() => {
  const e = props.entry
  const rows = [
    {
      key: 'actor',
      label: 'system.actionlog.list.details.actor',
      value: (given(e.actorID) && props.name('user', e.actorID)) || e.actor || '—',
      id: e.actorID,
    },
  ]
  if (given(e.invokerID)) {
    rows.push({
      key: 'invoker',
      label: 'system.actionlog.list.details.invoker',
      value: props.name('user', e.invokerID),
      id: e.invokerID,
    })
  }
  if (given(e.agentID)) {
    rows.push({
      key: 'agent',
      label: 'system.actionlog.list.details.agent',
      value: props.name('agent', e.agentID),
      id: e.agentID,
    })
  }
  if (given(e.authClientID)) {
    rows.push({
      key: 'client',
      label: 'system.actionlog.list.details.client',
      value: props.name('client', e.authClientID),
      id: e.authClientID,
    })
  }
  const impersonator = e.meta?.impersonatorID
  if (given(impersonator)) {
    rows.push({
      key: 'impersonator',
      label: 'system.actionlog.list.details.impersonator',
      value: props.name('user', impersonator),
      id: impersonator,
    })
  }
  const roles = e.meta?.actorRoleIDs
  if (Array.isArray(roles) && roles.length) {
    rows.push({
      key: 'roles',
      label: 'system.actionlog.list.details.roles',
      value: roles.map(id => props.name('role', id)).join(', '),
    })
  }
  return rows
})

const where = computed(() => {
  const e = props.entry
  const rows = [
    {
      key: 'time',
      label: 'system.actionlog.list.details.timestamp',
      value: locFullDateTime(e.timestamp),
    },
    {
      key: 'origin',
      label: 'system.actionlog.list.details.requestOrigin',
      value: originLabel(e.requestOrigin) || '—',
      id: e.requestOrigin,
    },
  ]
  if (given(e.projectID)) {
    rows.push({
      key: 'project',
      label: 'system.actionlog.list.details.project',
      value: props.name('project', e.projectID),
      id: e.projectID,
    })
  }
  for (const [key, value] of [
    ['actorIPAddr', e.actorIPAddr],
    ['requestID', e.requestID],
    ['traceID', e.traceID],
    ['id', e.actionID],
  ]) {
    if (value) rows.push({ key, label: `system.actionlog.list.details.${key}`, value, mono: true })
  }
  return rows
})

const changes = computed(() => deltaLines(props.entry))

const oldState = computed(() => plainKeys(JSON.stringify(props.entry.oldState, null, 2)))

const meta = computed(() =>
  Object.entries(props.entry.meta || {}).filter(([k]) => !SHOWN_META.includes(k)),
)
</script>
