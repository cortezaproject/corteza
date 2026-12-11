<template>
  <span class="c-keys inline-flex flex-wrap items-center gap-0.5 align-middle" data-testid="keys">
    <kbd
      v-for="(key, at) in shown"
      :key="at"
      class="c-key inline-flex items-center justify-center gap-[3px] h-5 min-w-5 px-1.5 rounded-[5px] border border-b-2 border-surface-300 dark:border-surface-600 bg-surface-50 dark:bg-surface-800 text-[11px] font-medium leading-none text-color whitespace-nowrap [font-family:inherit]"
    >
      <svg
        v-if="key.symbol"
        class="block size-2.5 shrink-0 opacity-75"
        viewBox="0 0 12 12"
        fill="none"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
        :data-symbol="key.symbol"
      >
        <path :d="SYMBOLS[key.symbol]" />
      </svg>
      <span v-if="key.symbolOnly" class="sr-only">{{ key.label }}</span>
      <span v-else>{{ key.label }}</span>
    </kbd>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isMac, parseKeys, type KeySymbol } from './keys'

// One keyboard combination, a keycap per key: a named key shows its symbol
// beside its name (↵ Enter), an arrow its symbol alone, and on a Mac Ctrl and
// Alt are Cmd and Option. `keys` joins the keys with "+": "Ctrl+Shift+Z".
defineOptions({ name: 'CKeys' })

const props = withDefaults(defineProps<{ keys: string; mac?: boolean }>(), {
  mac: undefined,
})

const { t, te } = useI18n()

const shown = computed(() =>
  parseKeys(props.keys, props.mac ?? isMac()).map(k => ({
    ...k,
    label: k.name && te(`general.keys.${k.name}`) ? t(`general.keys.${k.name}`) : k.word,
  })),
)

// Each symbol drawn on a 12-unit square, centred on it, so it sits on the
// name's centre line whatever font the page uses.
const SYMBOLS: Record<KeySymbol, string> = {
  enter: 'M10 2.5V7H2.5M4.5 5L2.5 7L4.5 9',
  esc: 'M2.6 5.2A3.8 3.8 0 1 0 5.2 2.6M1.8 1.8L5 5M1.8 4.2V1.8H4.2',
  tab: 'M1.5 6H9M6.5 3.5L9 6L6.5 8.5M10.5 2.5V9.5',
  shift: 'M6 1.5L10.5 6.5H8V10.5H4V6.5H1.5Z',
  backspace: 'M4 2.5H10.5V9.5H4L1 6ZM6 4.5L8.5 7M8.5 4.5L6 7',
  delete: 'M1.5 2.5H8L11 6L8 9.5H1.5ZM3.5 4.5L6 7M6 4.5L3.5 7',
  cmd: 'M4.5 4.5V3.2A1.3 1.3 0 1 0 3.2 4.5H8.8A1.3 1.3 0 1 0 7.5 3.2V8.8A1.3 1.3 0 1 0 8.8 7.5H3.2A1.3 1.3 0 1 0 4.5 8.8Z',
  option: 'M1 3H4L8 9H11M7.5 3H11',
  up: 'M6 10.5V1.5M2.5 5L6 1.5L9.5 5',
  down: 'M6 1.5V10.5M2.5 7L6 10.5L9.5 7',
  left: 'M10.5 6H1.5M5 2.5L1.5 6L5 9.5',
  right: 'M1.5 6H10.5M7 2.5L10.5 6L7 9.5',
}
</script>
