<template>
  <section class="text-sm" data-test-id="event-chain">
    <p class="font-semibold mb-1">{{ $t('system.actionlog.list.chain.title') }}</p>
    <p class="text-muted-color mb-2">{{ $t('system.actionlog.list.chain.lead') }}</p>

    <p v-if="!entry.traceID" class="text-muted-color">
      {{ $t('system.actionlog.list.chain.untraced') }}
    </p>
    <p v-else-if="loading" class="text-muted-color">
      {{ $t('system.actionlog.list.chain.loading') }}
    </p>
    <p v-else-if="failed" class="text-red-500">{{ $t('system.actionlog.list.chain.failed') }}</p>

    <ul v-else class="flex flex-col">
      <li
        v-for="row in visible"
        :key="row.key"
        :style="{ paddingLeft: `${row.depth * 1.25}rem` }"
        :data-test-id="row.kind === 'entry' ? 'chain-entry' : 'chain-folded'"
        :data-action-id="row.entry?.actionID"
        :data-depth="row.depth"
        :class="[
          'flex items-start gap-2 py-0.5 rounded',
          row.kind === 'entry' && row.entry.actionID === selectedID
            ? 'bg-primary-50 dark:bg-primary-950'
            : '',
        ]"
      >
        <template v-if="row.kind === 'entry'">
          <button
            v-if="row.children"
            type="button"
            class="w-4 shrink-0 text-muted-color"
            :aria-label="$t('system.actionlog.list.chain.toggle')"
            @click="toggle(row.entry.actionID)"
          >
            <i
              :class="[
                'pi text-xs',
                collapsed.has(row.entry.actionID) ? 'pi-chevron-right' : 'pi-chevron-down',
              ]"
            />
          </button>
          <span v-else class="w-4 shrink-0" />

          <span class="font-mono text-xs text-muted-color shrink-0 w-24 whitespace-nowrap pt-0.5">
            {{ row.offsetMs === 0 ? clock(row.entry.timestamp) : formatOffset(row.offsetMs) }}
          </span>

          <button
            type="button"
            class="text-left whitespace-normal break-words hover:underline"
            @click="$emit('select', row.entry)"
          >
            <i
              v-if="Number(row.entry.severity) <= 3"
              class="pi pi-times-circle text-red-500 mr-1"
            />
            <i
              v-else-if="Number(row.entry.severity) === 4"
              class="pi pi-exclamation-triangle text-orange-500 mr-1"
            />
            <span class="font-medium">
              {{ describeEvent(row.entry.resource, row.entry.action) }}
            </span>
            <span v-if="detail(row.entry)" class="text-muted-color">· {{ detail(row.entry) }}</span>
          </button>

          <CPill v-if="row.focus" tone="blue" variant="outline" class="shrink-0">
            {{ $t('system.actionlog.list.chain.thisEvent') }}
          </CPill>
        </template>

        <template v-else>
          <span class="w-4 shrink-0" />
          <button
            type="button"
            class="text-left text-muted-color hover:underline"
            @click="unfold(row.key)"
          >
            {{
              $t(
                'system.actionlog.list.chain.folded',
                { count: row.entries.length },
                row.entries.length,
              )
            }}
          </button>
        </template>
      </li>
    </ul>

    <p v-if="truncated" class="text-muted-color mt-2">
      {{ $t('system.actionlog.list.chain.truncated', { limit: LIMIT }) }}
    </p>
  </section>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { components } from '@planetcrust/human-vue'
import { describeEvent } from '@/sections/admin/components/Dashboard/eventLabel'
import { buildChain, formatOffset } from './chain'

const { CPill } = components

const props = defineProps({
  entry: { type: Object, required: true },
  // the entry whose details are open beside the tree
  selectedID: { type: String, default: '' },
  // name(kind, id) and resolve(entries) from useNames
  name: { type: Function, required: true },
  resolve: { type: Function, required: true },
})

defineEmits(['select'])

const $SystemAPI = inject('$SystemAPI')

// The store's own ceiling on one page.
const LIMIT = 1000

const entries = ref([])
const loading = ref(false)
const failed = ref(false)
const collapsed = ref(new Set())
const unfolded = ref(new Set())

const truncated = computed(() => entries.value.length >= LIMIT)

async function load() {
  entries.value = []
  failed.value = false
  collapsed.value = new Set()
  unfolded.value = new Set()
  if (!props.entry.traceID) return

  loading.value = true
  try {
    const { set } = await $SystemAPI.actionlogList({ traceID: props.entry.traceID, limit: LIMIT })
    entries.value = set ?? []
    props.resolve(entries.value)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.entry.actionID, load, { immediate: true })

// The tree's rows, less those under a collapsed entry, with unfolded reads
// spelled out one by one.
const visible = computed(() => {
  const out = []
  let hiddenBelow = null
  for (const row of buildChain(entries.value, props.entry.actionID)) {
    if (hiddenBelow !== null && row.depth > hiddenBelow) continue
    hiddenBelow = null

    if (row.kind === 'folded') {
      if (unfolded.value.has(row.key)) {
        for (const e of row.entries) {
          out.push({
            ...row,
            kind: 'entry',
            key: e.actionID,
            entry: e,
            offsetMs: offset(e),
            children: 0,
          })
        }
      } else {
        out.push(row)
      }
      continue
    }

    out.push({ ...row, key: row.entry.actionID })
    if (collapsed.value.has(row.entry.actionID)) hiddenBelow = row.depth
  }
  return out
})

const start = computed(() => {
  const first = buildChain(entries.value, props.entry.actionID).find(r => r.kind === 'entry')
  return first ? new Date(first.entry.timestamp).getTime() - first.offsetMs : 0
})

const offset = e => new Date(e.timestamp).getTime() - start.value

function toggle(id) {
  const next = new Set(collapsed.value)
  next.has(id) ? next.delete(id) : next.add(id)
  collapsed.value = next
}

function unfold(key) {
  unfolded.value = new Set(unfolded.value).add(key)
}

const clock = ts =>
  new Date(ts).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
    fractionalSecondDigits: 3,
  })

// detail is what sets a row apart from others of its kind: who acted at the
// top of the chain, the tool and its risk, the agent's model.
function detail(e) {
  const m = e.meta || {}
  if (m.tool) return m.risk ? `${m.tool} (${m.risk})` : m.tool
  if (m.model) return m.model
  if (m['ngAutomation.handle']) return m['ngAutomation.handle']
  if (!e.parentActionID || e.parentActionID === '0') return props.name('user', e.actorID) || e.actor
  return ''
}
</script>
