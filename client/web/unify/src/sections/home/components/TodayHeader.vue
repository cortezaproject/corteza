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
              v-if="piece.part"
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

    <!-- The day: late work before the line, what has a time today on it -->
    <div
      v-if="!sentence.nothing || line.pins.length"
      class="grid grid-cols-[auto_1fr_auto] items-center gap-4"
      data-test-id="home-today-line"
    >
      <CPill :tone="line.late ? 'orange' : 'neutral'" data-test-id="home-today-late">
        {{ $t('home.today.late', { n: line.late }) }}
      </CPill>
      <div class="relative h-12 min-w-0">
        <div
          class="absolute inset-x-0 top-[23px] h-0.5 rounded bg-surface-200 dark:bg-surface-700"
        />
        <div
          class="absolute left-0 top-[23px] h-0.5 rounded bg-primary opacity-60"
          :style="{ width: pct(line.now) }"
        />
        <span
          v-for="h in hours"
          :key="h.label"
          class="absolute top-8 -translate-x-1/2 text-[10px] tabular-nums text-muted-color"
          :style="{ left: pct(h.share) }"
        >
          {{ h.label }}
        </span>
        <template v-for="pin in pins" :key="pin.key">
          <button
            type="button"
            class="absolute top-[19px] h-2.5 w-2.5 -translate-x-1/2 cursor-pointer rounded-full border-2 border-surface-500 bg-[var(--p-content-background)] p-0"
            :aria-label="pinLabel(pin)"
            data-test-id="home-today-pin"
            :style="{ left: pct(pin.share) }"
            @click="$emit('go', pin.item)"
          />
          <span
            v-if="pin.labelled"
            class="pointer-events-none absolute top-0 whitespace-nowrap text-[11px] text-color"
            :class="
              pin.share > 0.85 ? '-translate-x-full' : pin.share < 0.15 ? '' : '-translate-x-1/2'
            "
            :style="{ left: pct(pin.share) }"
          >
            <span class="text-muted-color">{{ time(pin.at) }}</span>
            {{ pinName(pin.item) }}
          </span>
        </template>
        <span
          class="absolute top-[16px] h-4 w-4 -translate-x-1/2 rounded-full bg-primary ring-4 ring-primary-100 dark:ring-primary-900"
          :style="{ left: pct(line.now) }"
          data-test-id="home-today-now"
        />
      </div>
      <span class="flex items-center gap-2 text-caption" data-test-id="home-today-done">
        {{ $t('home.today.doneToday') }}
        <span class="flex gap-0.5">
          <i
            v-for="d in done.slice(0, 6)"
            :key="d.key"
            class="pi pi-check grid h-3.5 w-3.5 place-items-center rounded-full bg-green-600 text-[8px] text-white"
            aria-hidden="true"
          />
        </span>
        <span class="tabular-nums">{{ done.length }}</span>
      </span>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { firstName } from '../greeting'
import { itemRoute } from '../yourWork'

const { CPill } = components

// The top of Today: the date, the sentence about the day with each thing it
// names a link to it, and the day line from 08 to 18.
const props = defineProps({
  sentence: { type: Object, required: true },
  line: { type: Object, required: true },
  done: { type: Array, default: () => [] },
  name: { type: String, default: '' },
  now: { type: Number, required: true },
})

defineEmits(['go'])

const { t, locale } = useI18n()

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
const hours = [8, 10, 12, 14, 16, 18].map(h => ({
  label: String(h).padStart(2, '0'),
  share: (h - 8) / 10,
}))

// A pin's label shows when it has room: one too close to the last labelled
// pin keeps only its dot.
const pins = computed(() => {
  let last = -1
  return props.line.pins.map(pin => {
    const labelled = last < 0 || pin.share - last >= 0.14
    if (labelled) last = pin.share
    return { ...pin, labelled }
  })
})

const pinName = item =>
  item.kind === 'request'
    ? item.row.request.ref
    : item.reminder?.payload?.title || t('home.today.reminderUntitled')
const pinLabel = pin => `${time(pin.at)} ${pinName(pin.item)}`
</script>

<style scoped>
.today-link {
  font-weight: 500;
  background-image: linear-gradient(
    transparent 62%,
    color-mix(in srgb, var(--p-primary-color) 22%, transparent) 62%
  );
}
.today-link:hover,
.today-link:focus-visible {
  background-image: linear-gradient(
    transparent 62%,
    color-mix(in srgb, var(--p-primary-color) 40%, transparent) 62%
  );
  outline: none;
}
</style>
