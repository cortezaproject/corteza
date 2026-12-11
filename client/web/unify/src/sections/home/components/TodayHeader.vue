<template>
  <div class="flex flex-col gap-4" data-test-id="home-today-header">
    <div class="flex flex-col gap-1">
      <span class="text-caption" data-test-id="home-today-when">{{ when }}</span>
      <h1
        class="m-0 max-w-4xl whitespace-normal break-words text-2xl font-normal leading-snug text-color md:text-[1.7rem]"
        data-test-id="home-greeting"
      >
        <span>{{ $t(`home.today.opening.${sentence.opening}`, { name: first }) }}</span>
        {{ ' ' }}
        <template v-if="sentence.nothing">
          <span class="text-muted-color" data-test-id="home-today-nothing">
            {{
              sentence.opening === 'clear'
                ? $t('home.today.doneCount', { count: word(doneCount) }, doneCount)
                : $t('home.today.nothing')
            }}
          </span>
        </template>
        <template v-else>
          <template v-for="(piece, i) in pieces" :key="i">
            <RouterLink
              v-if="piece.part && itemRoute(piece.part.to)"
              :to="itemRoute(piece.part.to)"
              class="today-link no-underline"
              :class="
                piece.part.key === 'late'
                  ? 'text-[var(--p-orange-700)] dark:text-[var(--p-orange-400)]'
                  : 'text-color'
              "
              :data-test-id="`home-today-part-${piece.part.key}`"
            >
              {{ piece.text }}
            </RouterLink>
            <span v-else>{{ piece.text }}</span>
          </template>
        </template>
      </h1>
    </div>

    <!-- The day, from half an hour before its first thing to half an hour
         after its last: hours above the line; under it what is late,
         what has a time today and what was done today, each where it falls -->
    <div
      v-if="!sentence.nothing || line.pins.length"
      class="relative h-[86px] min-w-0"
      data-test-id="home-today-line"
    >
      <!-- The track runs past the span's ends so a dot there sits on it -->
      <div
        class="absolute inset-x-0 top-[29px] h-[3px] rounded bg-surface-200 dark:bg-surface-700"
      />
      <div
        class="absolute start-0 top-[29px] h-[3px] rounded bg-surface-300 dark:bg-surface-600"
        :style="{ width: `calc(${INSET}px + ${line.now} * (100% - ${2 * INSET}px))` }"
      />
      <div
        ref="lineEl"
        class="absolute inset-y-0"
        :style="{ left: `${INSET}px`, right: `${INSET}px` }"
      >
        <template v-for="h in hours" :key="h.label">
          <span
            class="absolute top-0 whitespace-nowrap text-[11px] tabular-nums text-muted-color"
            :class="h.share === 0 ? '' : h.share === 1 ? '-translate-x-full' : '-translate-x-1/2'"
            :style="{ left: pct(h.share) }"
          >
            {{ h.label }}
          </span>
          <span
            class="absolute top-[22px] h-1.5 w-px -translate-x-1/2 bg-surface-300 dark:bg-surface-600"
            :style="{ left: pct(h.share) }"
          />
        </template>
        <span
          class="absolute top-[18px] h-6 w-0.5 -translate-x-1/2 rounded bg-primary"
          :style="{ left: pct(line.now) }"
          data-test-id="home-today-now"
        />
        <template v-for="(pin, i) in line.pins" :key="pin.key">
          <button
            v-tooltip.top="pinLabel(pin)"
            type="button"
            class="absolute top-[18.5px] -translate-x-1/2 cursor-pointer rounded-md border-0 bg-transparent p-0 transition-transform"
            :class="[
              pin.state === 'due' && pin.at < now && hovered !== pin.key ? 'opacity-50' : '',
              hovered === pin.key ? 'z-10 scale-125' : '',
            ]"
            :aria-label="pinLabel(pin)"
            :data-state="pin.state"
            data-test-id="home-today-pin"
            :style="{ left: pct(pin.pos) }"
            @click="$emit('go', pin.item)"
            @mouseenter="hovered = pin.key"
            @mouseleave="hovered = ''"
          >
            <CIconTile
              v-if="pin.state === 'done'"
              icon="pi pi-check"
              hue="green"
              tile="solid"
              size="xs"
              class="!h-6 !w-6 [&_i]:!text-[0.75rem]"
            />
            <CIconTile
              v-else
              :icon="tileOf(pin.item).icon"
              :hue="tileOf(pin.item).hue"
              :tile="hovered === pin.key ? 'solid' : 'soft'"
              size="xs"
              class="!h-6 !w-6 [&_i]:!text-[0.75rem]"
            />
          </button>
          <!-- The label opens the same item as its dot; the dot names it for a
             screen reader, so the label is for the pointer only -->
          <span
            :ref="el => (labelEls[i] = el)"
            class="absolute hidden cursor-pointer whitespace-nowrap text-xs sm:block"
            :class="[
              lanes[i] === 1 ? 'top-[66px]' : 'top-[48px]',
              hovered === pin.key ? 'underline underline-offset-2' : '',
              lanes[i] === undefined || lanes[i] < 0 ? 'invisible' : '',
              pin.state === 'late'
                ? 'text-[var(--p-orange-700)] dark:text-[var(--p-orange-400)]'
                : pin.state === 'done'
                  ? 'text-muted-color'
                  : 'text-color',
            ]"
            :style="labelStyle(pin)"
            aria-hidden="true"
            data-test-id="home-today-pin-label"
            @click="$emit('go', pin.item)"
            @mouseenter="hovered = pin.key"
            @mouseleave="hovered = ''"
          >
            <span v-if="pin.state !== 'late'" class="tabular-nums text-muted-color">
              {{ time(pin.at) }}
            </span>
            {{ pinName(pin.item) }}
          </span>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../project/composables/useRoleText'
import { useItemTile } from '../composables/useItemTile'
import { firstName } from '../greeting'
import { labelLanes } from '../today'
import { itemRoute } from '../yourWork'

// The top of Today: the date, the sentence about the day with each thing it
// names a link to it, and the day line with what is late, due
// and done on it.
const props = defineProps({
  sentence: { type: Object, required: true },
  line: { type: Object, required: true },
  done: { type: Array, default: () => [] },
  name: { type: String, default: '' },
  now: { type: Number, required: true },
})

defineEmits(['go'])

const { t, locale } = useI18n()
const { stageName } = useRoleText()
const { CIconTile } = components

const first = computed(() => firstName(props.name))
const doneCount = computed(() => props.done.length)

const when = computed(() =>
  new Date(props.now).toLocaleString(locale.value, {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    hour: 'numeric',
    minute: '2-digit',
  }),
)

const time = at =>
  new Date(at).toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' })

// Up to ten in words, as the sentence reads.
const word = n => (n >= 0 && n <= 10 ? t(`home.today.number.${n}`) : String(n))

function partText(part) {
  if (part.key === 'waitingOn') return t('home.today.parts.waitingOn', { name: part.name })
  if (part.key === 'dueOne')
    return t(part.at < props.now ? 'home.today.parts.wasDue' : 'home.today.parts.dueOne', {
      label: part.label,
      time: time(part.at),
    })
  return t(`home.today.parts.${part.key}`, { count: word(part.count) }, part.count)
}

// The parts joined the way the language lists things ("a, b, and c."), the
// first one capitalised, each part a link.
const pieces = computed(() => {
  const parts = props.sentence.parts
  if (!parts.length) return []
  const texts = parts.map(partText)
  texts[0] = texts[0].charAt(0).toLocaleUpperCase(locale.value) + texts[0].slice(1)
  const list = new Intl.ListFormat(locale.value, { type: 'conjunction' })
  let n = 0
  const out = list
    .formatToParts(texts.map((_, i) => `\u0000${i}`))
    .map(p => (p.type === 'element' ? { text: texts[n], part: parts[n++] } : { text: p.value }))
  out.push({ text: '.' })
  return out
})

const pct = share => `${Math.round(share * 1000) / 10}%`
// The whole hours inside the line's span, every second, third or fourth as
// the span is long, as the locale writes a time ("3:00 PM", "15:00").
const hours = computed(() => {
  const { start, end } = props.line
  const span = end - start
  const step = span <= 10 ? 2 : span <= 16 ? 3 : 4
  const out = []
  for (let h = Math.floor(start) + 1; h < end; h++) {
    if (h % step) continue
    const d = new Date(props.now)
    d.setHours(h, 0, 0, 0)
    out.push({ label: time(d), share: (h - start) / span })
  }
  return out
})

// Where a label sits against its pin, in pixels from the pin's centre: under
// the middle of it, or near either end of the line flush with the tile's
// outer edge so the text lines up with the icon.
const TILE = 24
const labelShift = (pin, w) => (pin.pos < 0.08 ? -TILE / 2 : pin.pos > 0.92 ? TILE / 2 - w : -w / 2)
const labelStyle = pin => ({
  left: pct(pin.pos),
  transform: `translateX(${
    pin.pos < 0.08 ? `-${TILE / 2}px` : pin.pos > 0.92 ? `calc(-100% + ${TILE / 2}px)` : '-50%'
  })`,
})

// Each label's lane under the line, from where it actually spans: one that
// fits in neither lane is left out, and its pin keeps its tooltip.
// How far the span's ends sit in from the track's ends, in pixels.
const INSET = 16
const lineEl = ref(null)
const labelEls = []
const lanes = ref([])
// The pin under the pointer, by key: its dot grows and its label underlines,
// whichever of the two the pointer is on.
const hovered = ref('')
function placeLabels() {
  const width = lineEl.value?.clientWidth || 0
  lanes.value = labelLanes(
    props.line.pins.map((pin, i) => {
      const w = labelEls[i]?.offsetWidth || 0
      const x = pin.pos * width
      const left = x + labelShift(pin, w)
      return { left, right: left + w }
    }),
  )
}
watch(
  () => props.line.pins,
  () => nextTick(placeLabels),
  { immediate: true },
)
const resize = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(placeLabels)
watch(lineEl, (el, was) => {
  if (was) resize?.unobserve(was)
  if (el) resize?.observe(el)
})
onBeforeUnmount(() => resize?.disconnect())

const tileOf = useItemTile()

const pinName = item => {
  if (item.kind === 'request') return item.row.request.ref
  if (item.kind === 'approval') return stageName(item.approval.gate)
  return item.reminder?.payload?.title || t('home.today.reminderUntitled')
}
const pinLabel = pin =>
  t(`home.today.pin.${pin.state}`, { name: pinName(pin.item), time: time(pin.at) })
</script>

<style scoped>
.today-link {
  font-weight: 500;
  text-decoration: none;
  text-underline-offset: 0.2em;
  text-decoration-thickness: 1px;
}
.today-link:hover,
.today-link:focus-visible {
  text-decoration: underline;
  outline: none;
}
</style>
