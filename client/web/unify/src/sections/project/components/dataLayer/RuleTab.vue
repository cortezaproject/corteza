<template>
  <div class="flex flex-col" :data-test-id="`dl-rules-${tab}`">
    <div class="flex flex-col gap-3 px-4 py-4">
      <ol class="flex items-center gap-1.5 flex-wrap" data-test-id="dl-rules-flow">
        <li v-for="(step, i) in flow" :key="step.key" class="flex items-center gap-1.5">
          <span
            class="inline-flex items-center gap-1.5 h-7 px-2.5 rounded-full text-xs font-semibold"
            :class="step.on ? 'bg-primary text-primary-contrast' : 'bg-emphasis text-muted-color'"
          >
            <i :class="step.icon" class="text-xs" />
            {{ $t(`project.console.dataLayer.rules.flow.${step.key}`) }}
          </span>
          <i v-if="i < flow.length - 1" class="pi pi-angle-right text-xs text-muted-color" />
        </li>
      </ol>
      <p class="text-sm text-muted-color whitespace-normal break-words">
        {{ $t(`project.console.dataLayer.rules.${tab}.intro`) }}
      </p>
    </div>

    <div
      class="hidden md:grid gap-x-4 px-4 py-3 border-y border-surface bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.8fr)_minmax(16rem,3fr)]"
      data-test-id="dl-rules-header"
    >
      <span>{{ $t('project.console.dataLayer.field.columns.field') }}</span>
      <span>{{ $t('project.console.dataLayer.field.columns.kind') }}</span>
      <span>{{ $t(`project.console.dataLayer.rules.${tab}.title`) }}</span>
    </div>

    <div
      v-for="row in rows"
      :key="row.field.name"
      :role="editable ? 'button' : undefined"
      :tabindex="editable ? 0 : undefined"
      class="grid gap-x-4 gap-y-2 px-4 py-4 min-h-16 items-start border-b border-surface last:border-b-0 md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.8fr)_minmax(16rem,3fr)]"
      :class="
        editable
          ? 'cursor-pointer hover:bg-emphasis focus-visible:outline-none focus-visible:bg-emphasis'
          : ''
      "
      :aria-label="
        editable
          ? $t('project.console.dataLayer.field.edit', { label: label(row.field) })
          : undefined
      "
      :data-test-id="`dl-rules-row-${row.field.name}`"
      @click="editable && $emit('open', row.field)"
      @keydown.enter.self.prevent="editable && $emit('open', row.field)"
      @keydown.space.self.prevent="editable && $emit('open', row.field)"
    >
      <span class="min-w-0 flex flex-col">
        <span class="text-sm font-semibold text-color whitespace-normal break-words">
          {{ label(row.field) }}
          <span v-if="row.field.isRequired" class="text-red-500" data-test-id="dl-rules-required">
            *
          </span>
        </span>
        <span class="text-xs text-muted-color font-mono whitespace-normal break-words">
          {{ row.field.name }}
        </span>
      </span>
      <span><KindChip :kind="row.field.kind" /></span>
      <span class="min-w-0 flex flex-wrap items-center gap-1.5" data-test-id="dl-rules-chain">
        <template v-for="(r, i) in row.rules" :key="r.required ? 'required' : r.index">
          <i
            v-if="i > 0 && chained"
            class="pi pi-angle-right text-xs text-muted-color"
            aria-hidden="true"
          />
          <CPill
            v-tooltip.bottom="tooltipOf(r)"
            :tone="r.preset ? 'violet' : 'orange'"
            :icon="r.preset ? '' : 'pi pi-code'"
            data-test-id="dl-rules-chip"
          >
            {{ chipOf(r) }}
          </CPill>
        </template>
        <i
          v-if="editable && row.rules.length && chained"
          class="pi pi-angle-right text-xs text-muted-color"
          aria-hidden="true"
        />
        <Button
          v-if="editable"
          :label="$t('project.console.dataLayer.rules.addShort')"
          icon="pi pi-plus"
          size="small"
          severity="secondary"
          variant="outlined"
          aria-haspopup="true"
          data-test-id="dl-rules-row-add"
          @click.stop="openMenu($event, row.field)"
          @keydown.stop
        />
        <span v-else-if="!row.rules.length" class="text-sm text-muted-color">—</span>
      </span>
    </div>
    <Menu ref="menu" :model="menuItems" popup data-test-id="dl-rules-menu" />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userFields } from '../../config/dataLayer'
import {
  addRule,
  fieldRules,
  presetOther,
  presetParams,
  presetsFor,
  transformExpr,
  validatorTest,
} from '../../config/dataLayerRules'
import KindChip from './KindChip.vue'

// One rule tab of a module: where the step sits between entry and storage,
// what it does, and every field as a row with its rules of this step as
// chips. A row's Add menu adds a preset that needs nothing more straight to
// the field; one with parameters, or a custom expression, opens a dialog
// asking for just that rule. A row opens the field's own dialog.
const props = defineProps({
  module: { type: Object, required: true },
  tab: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['open', 'add-rule'])

const { CPill } = components
const { t } = useI18n()

// One path a value takes on every tab, so the steps stay put and only the
// tab's own step is highlighted.
const FLOW = ['entered', 'sanitize', 'validate', 'stored', 'format', 'shown']
const ICONS = {
  entered: 'pi pi-pencil',
  sanitize: 'pi pi-eraser',
  validate: 'pi pi-shield',
  stored: 'pi pi-database',
  format: 'pi pi-pen-to-square',
  shown: 'pi pi-eye',
}
const ACTIVE = { sanitization: 'sanitize', validation: 'validate', formatting: 'format' }

const flow = computed(() =>
  FLOW.map(key => ({ key, icon: ICONS[key], on: key === ACTIVE[props.tab] })),
)

const label = f => f.label || f.name

// Sanitizers and formatters run one after another, each on what the last
// gave; validators each check the value on their own.
const chained = computed(() => props.tab !== 'validation')

const rows = computed(() =>
  userFields(props.module).map(field => ({ field, rules: fieldRules(field, props.tab) })),
)

// A rule's chip names its preset without the ellipsis its Add button carries.
const chipOf = r =>
  (r.preset
    ? t(`project.console.dataLayer.rules.${props.tab}.presets.${r.preset}`)
    : t('project.console.dataLayer.rules.custom')
  ).replace(/…$/, '')

// A custom rule's expression, and a validator's message, on hover.
const tooltipOf = r =>
  [r.preset ? '' : r.expr, r.required ? '' : r.error].filter(Boolean).join(' — ') || null

const menu = ref(null)
const menuField = ref(null)

// The menu's items follow `menuField`. It opens once the click is done: an
// open menu closes itself on that same click as an outside one, so Add on
// another row moves the menu rather than only closing it.
const openMenu = (event, field) => {
  const target = event.currentTarget
  menuField.value = field
  setTimeout(() => menu.value?.show(event, target))
}

// Whether `preset` of this tab needs more than the field to be added.
const needsMore = p => props.tab === 'validation' && (presetParams(p).length || presetOther(p))

const addNow = (field, p) => {
  if (props.tab !== 'validation') {
    addRule(field, props.tab, transformExpr(p))
    return
  }
  addRule(field, 'validation', {
    test: validatorTest(p, field, {}),
    error: t(`project.console.dataLayer.rules.validation.errors.${p}`, { label: label(field) }),
  })
}

// A menu item that asks for more ends in an ellipsis, once.
const withEllipsis = (text, more) => (more && !text.endsWith('…') ? `${text}…` : text)

const menuItems = computed(() => {
  const f = menuField.value
  if (!f) return []
  const presetItem = p => ({
    label: withEllipsis(
      t(`project.console.dataLayer.rules.${props.tab}.presets.${p}`),
      needsMore(p),
    ),
    command: () =>
      needsMore(p) ? emit('add-rule', f, { tab: props.tab, preset: p }) : addNow(f, p),
  })
  return [
    ...(props.tab === 'validation' && !f.isRequired
      ? [
          {
            label: t('project.console.dataLayer.rules.validation.presets.required'),
            command: () => (f.isRequired = true),
          },
        ]
      : []),
    ...presetsFor(props.tab, f).map(presetItem),
    {
      label: t('project.console.dataLayer.rules.addCustom'),
      icon: 'pi pi-code',
      command: () => emit('add-rule', f, { tab: props.tab, preset: 'custom' }),
    },
  ]
})
</script>
