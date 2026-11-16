<template>
  <section class="text-sm" data-test-id="event-chain">
    <p v-if="titled" class="font-semibold mb-1">{{ $t('general.eventChain.title') }}</p>

    <p v-if="loading" class="text-muted-color">
      {{ $t('general.eventChain.loading') }}
    </p>
    <p v-else-if="failed" class="text-red-500">{{ $t('general.eventChain.failed') }}</p>
    <p v-else-if="!traced" class="text-muted-color" data-test-id="chain-untraced">
      {{ $t('general.eventChain.untraced') }}
    </p>

    <template v-else>
      <p v-if="!lone" class="text-muted-color mb-2">
        {{ $t('general.eventChain.lead') }}
        <template v-if="selectable">{{ $t('general.eventChain.pick') }}</template>
      </p>

      <ol
        :class="{ 'before:hidden': lone }"
        class="relative flex flex-col gap-1 ps-6 before:absolute before:start-[0.4375rem] before:top-3 before:bottom-3 before:border-s-2 before:border-surface-200 dark:before:border-surface-700"
      >
        <li
          v-for="row in visible"
          :key="row.key"
          :data-test-id="`chain-${row.kind}`"
          :data-action-id="row.entry?.actionID"
          :data-depth="row.depth"
          :data-hidden="row.kind === 'hidden' ? 'true' : undefined"
          :class="[
            'relative flex flex-col rounded px-2 py-1',
            row.kind === 'entry' && row.entry.actionID === selectedID
              ? 'bg-primary-50 dark:bg-primary-950'
              : '',
          ]"
        >
          <span
            aria-hidden="true"
            :class="[
              'absolute -start-[1.3125rem] top-2.5 size-2.5 rounded-full border-2',
              row.focus
                ? 'bg-primary border-primary'
                : 'bg-surface-0 dark:bg-surface-900 border-surface-300 dark:border-surface-600',
              row.kind === 'hidden' ? 'border-dashed' : '',
            ]"
          />

          <div v-if="row.kind === 'hidden'" class="flex items-start gap-2">
            <span class="text-muted-color whitespace-normal break-words">
              {{
                $t('general.eventChain.hidden', { count: row.entries.length }, row.entries.length)
              }}
            </span>
            <span
              class="ms-auto font-mono text-xs text-muted-color shrink-0 whitespace-nowrap pt-0.5"
            >
              {{
                row.offsetMs === 0 ? clock(row.entries[0].timestamp) : formatOffset(row.offsetMs)
              }}
            </span>
          </div>

          <div v-else-if="row.kind === 'entry'" class="flex items-start gap-2">
            <button
              v-if="selectable"
              type="button"
              class="text-start whitespace-normal break-words hover:underline"
              @click="$emit('select', row.entry)"
            >
              <i
                v-if="Number(row.entry.severity) <= 3"
                class="pi pi-times-circle text-red-500 me-1"
              />
              <i
                v-else-if="Number(row.entry.severity) === 4"
                class="pi pi-exclamation-triangle text-orange-500 me-1"
              />
              <span class="font-medium">{{ label(row.entry) }}</span>
              <span v-if="detail(row.entry)" class="text-muted-color">
                · {{ detail(row.entry) }}
              </span>
            </button>
            <span v-else class="text-start whitespace-normal break-words">
              <i
                v-if="Number(row.entry.severity) <= 3"
                class="pi pi-times-circle text-red-500 me-1"
              />
              <i
                v-else-if="Number(row.entry.severity) === 4"
                class="pi pi-exclamation-triangle text-orange-500 me-1"
              />
              <span class="font-medium">{{ label(row.entry) }}</span>
              <span v-if="detail(row.entry)" class="text-muted-color">
                · {{ detail(row.entry) }}
              </span>
            </span>

            <CPill v-if="row.focus" tone="blue" variant="outline" class="shrink-0">
              {{ $t('general.eventChain.thisEvent') }}
            </CPill>

            <span
              class="ms-auto font-mono text-xs text-muted-color shrink-0 whitespace-nowrap pt-0.5"
            >
              {{ row.offsetMs === 0 ? clock(row.entry.timestamp) : formatOffset(row.offsetMs) }}
            </span>
          </div>

          <button
            v-else
            type="button"
            class="text-start text-muted-color hover:underline"
            @click="unfold(row.key)"
          >
            {{ $t('general.eventChain.folded', { count: row.entries.length }, row.entries.length) }}
          </button>

          <span v-if="row.kind === 'hidden'" class="text-caption" data-test-id="chain-hidden-why">
            {{ $t('general.eventChain.hiddenWhy') }}
          </span>
          <span v-else-if="lone" class="text-xs text-muted-color" data-test-id="chain-alone">
            {{ $t('general.eventChain.alone') }}
          </span>
          <span v-else-if="row.cause" class="text-xs text-muted-color" data-test-id="chain-cause">
            {{ $t('general.eventChain.causedBy', { cause: causeLabel(row.cause) }) }}
          </span>
        </li>
      </ol>
    </template>

    <p v-if="truncated" class="text-muted-color mt-2">
      {{ $t('general.eventChain.truncated', { limit }) }}
    </p>
  </section>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { buildTimeline, formatOffset } from './chain'

const { CPill } = components

// An event's chain of cause and effect as a timeline. The screen says how
// the chain is read and how an event is worded; entries with `hidden` are
// links the reader may not see, shown together by when the first happened.
const props = defineProps({
  // the event the chain is read for
  focusID: { type: String, required: true },
  // load() resolves to { entries, traced, truncated }
  load: { type: Function, required: true },
  // label(entry) is the event in words; detail(entry) what sets it apart
  label: { type: Function, required: true },
  detail: { type: Function, default: () => '' },
  // whether an entry can be picked, emitting `select`
  selectable: { type: Boolean, default: false },
  // the entry whose details are open beside the timeline
  selectedID: { type: String, default: '' },
  // the most entries one load returns
  limit: { type: Number, default: 1000 },
  // whether the timeline heads itself; off when a panel around it carries the title
  titled: { type: Boolean, default: true },
})

defineEmits(['select'])

const { t } = useI18n()

const entries = ref([])
const traced = ref(true)
const truncated = ref(false)
const loading = ref(false)
const failed = ref(false)
const unfolded = ref(new Set())

async function reload() {
  entries.value = []
  failed.value = false
  truncated.value = false
  unfolded.value = new Set()
  loading.value = true
  try {
    const out = await props.load()
    entries.value = out.entries ?? []
    traced.value = out.traced !== false
    truncated.value = !!out.truncated
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.focusID, reload, { immediate: true })

// The chain in the order it happened, the folded groups picked spelled out.
const visible = computed(() =>
  buildTimeline(entries.value, props.focusID, unfolded.value).map(row => ({
    ...row,
    key: row.kind === 'entry' ? row.entry.actionID : row.key,
  })),
)

// An event logged with nothing before or after it in its chain.
const lone = computed(() => entries.value.length === 1)

const causeLabel = e => (e.hidden ? t('general.eventChain.hiddenCause') : props.label(e))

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
</script>
