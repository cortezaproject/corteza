<template>
  <CDialog
    :visible="visible"
    :title="t(`${P}.title`, { name })"
    size="lg"
    data-test-id="export-dialog"
    @update:visible="onVisible"
  >
    <div class="flex flex-col gap-5">
      <p
        v-if="unsaved"
        class="m-0 text-description whitespace-normal break-words"
        data-test-id="export-unsaved"
      >
        {{ t(`${P}.unsaved`) }}
      </p>
      <CInputChoices
        v-if="depthOptions.length > 1"
        v-model="depth"
        :label="t(`${P}.depth.label`)"
        :options="depthOptions"
        input-id="export-depth"
        cards
        layout="column"
        data-test-id="export-depth"
      />
      <p
        v-else-if="ONLY.includes(kind)"
        class="m-0 text-description whitespace-normal break-words"
        data-test-id="export-only"
      >
        {{ t(`${P}.only.${kind}`, select.length) }}
      </p>
      <p
        v-if="SECRETS.includes(kind)"
        class="m-0 text-description whitespace-normal break-words"
        data-test-id="export-secrets"
      >
        {{ t(`${P}.secrets.${kind}`) }}
      </p>

      <CNotice v-if="error" tone="negative" data-test-id="export-error">
        <span class="whitespace-normal break-words">{{ error }}</span>
      </CNotice>

      <CNotice v-if="unportable.length" tone="attention" data-test-id="export-unportable">
        <div class="flex flex-col gap-1">
          <span class="whitespace-normal break-words">
            {{ t(`${P}.unportable`, { count: unportable.length }, unportable.length) }}
          </span>
          <span
            v-for="(u, i) in unportable"
            :key="i"
            class="text-description whitespace-normal break-words"
            data-part="unportable"
          >
            {{ t(`${P}.unportableItem`, { kind: u.kind, id: u.handle, where: u.name }) }}
          </span>
        </div>
      </CNotice>

      <div class="flex flex-col gap-2" data-test-id="export-holds">
        <span class="text-caption">
          {{ t(`${P}.holds`, { n: holds.length, m: rows.length }) }}
          <i v-if="loading" class="pi pi-spin pi-spinner ms-2" aria-hidden="true" />
        </span>
        <ul
          v-if="rows.length"
          class="m-0 p-0 list-none flex flex-col max-h-96 overflow-y-auto border-t border-surface"
        >
          <TransferItemRow
            v-for="row in rows"
            :key="row.selector"
            :item="row.item"
            :note="row.included ? '' : t(`${P}.leftOut`)"
            :data-included="row.included ? 'true' : 'false'"
            data-part="hold"
          >
            <template #start>
              <CCheckbox
                :model-value="row.included"
                :input-id="`export-hold-${row.selector}`"
                :disabled="row.root || loading"
                :aria-label="row.item.name || row.item.handle"
                class="shrink-0 mt-1"
                data-part="hold-check"
                @update:model-value="toggle(row, $event)"
              />
            </template>
          </TransferItemRow>
        </ul>
      </div>

      <div v-if="requires.length" class="flex flex-col gap-2" data-test-id="export-requires">
        <span class="text-caption">{{ t(`${P}.requires`, { count: requires.length }) }}</span>
        <ul class="m-0 p-0 list-none flex flex-col border-t border-surface">
          <TransferItemRow
            v-for="item in requires"
            :key="itemSelector(item)"
            :item="item"
            data-part="require"
          />
        </ul>
      </div>

      <div v-if="usedBy.length" class="flex flex-col gap-2" data-test-id="export-used-by">
        <span class="text-caption">{{ t(`${P}.usedBy`, { count: usedBy.length }) }}</span>
        <ul class="m-0 p-0 list-none flex flex-col border-t border-surface">
          <TransferItemRow
            v-for="item in usedBy"
            :key="itemSelector(item)"
            :item="item"
            data-part="used-by"
          >
            <template #end>
              <Button
                :label="t(`${P}.add`)"
                icon="pi pi-plus"
                severity="secondary"
                outlined
                size="small"
                class="shrink-0"
                :disabled="loading"
                data-part="add"
                @click="add(item)"
              />
            </template>
          </TransferItemRow>
        </ul>
      </div>
    </div>

    <template #footer>
      <Button
        :label="t('general.label.cancel')"
        severity="secondary"
        text
        size="small"
        data-test-id="export-cancel"
        @click="close"
      />
      <Button
        :label="t(`${P}.submit`, { count: holds.length }, holds.length)"
        icon="pi pi-download"
        size="small"
        :disabled="!canExport"
        data-test-id="export-submit"
        @click="download"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import TransferItemRow from './TransferItemRow.vue'
import { compareTransferItems, itemSelector, sortTransferItems } from './transferKinds'

// The one export: what goes into the file is asked of the server for the
// chosen resources (`select`, selectors such as "module:crm/lead") at the
// chosen depth, and re-asked whenever a choice changes. An item unticked is
// left out and stays listed, so it can be ticked again; one that uses the
// chosen resources can be added. `kind` is what was chosen, for the depths
// that mean something for it; `name` titles the dialog.
const { CCheckbox, CDialog, CInputChoices, CNotice } = components

const props = defineProps({
  visible: { type: Boolean, default: false },
  kind: { type: String, required: true },
  select: { type: Array, default: () => [] },
  name: { type: String, default: '' },
  // The editor it is opened from holds changes not yet saved
  unsaved: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible'])

const P = 'general.transfer.export'

// The depths each kind is offered. A namespace has one of its own, itself
// with nothing in it; a workflow, a TAQ, an application and a template have
// no namespace to take whole. A role brings nothing more with what it needs,
// so it is offered no choice, and ONLY says in one line what is exported.
const DEPTHS = {
  namespace: ['bare', 'alone', 'related'],
  workflow: ['alone', 'related'],
  taq: ['alone', 'related'],
  application: ['alone', 'related'],
  template: ['alone', 'related'],
  role: ['related'],
  module: ['alone', 'related', 'everything'],
  page: ['alone', 'related', 'everything'],
  chart: ['alone', 'related', 'everything'],
}
const ONLY = ['role']

// The kinds whose credentials and sharing an export leaves behind, said once
const SECRETS = ['application', 'taq', 'workflow']

const $ComposeAPI = inject('$ComposeAPI')
const { t, te } = useI18n()

const depth = ref('related')
const chosen = ref([])
const without = ref([])
// Items left out, by selector, so they stay listed
const dropped = ref({})
const plan = ref(null)
const loading = ref(false)
const error = ref('')

// A depth is worded for the kind it is offered to, and falls back to the
// wording every kind shares
const depthText = (value, part) => {
  const own = `${P}.depth.${value}.${props.kind}.${part}`
  const n = props.select.length
  return te(own) ? t(own, n) : t(`${P}.depth.${value}.any.${part}`, n)
}

const depthOptions = computed(() =>
  (DEPTHS[props.kind] || ['alone', 'related']).map(value => ({
    value,
    label: depthText(value, 'label'),
    hint: depthText(value, 'hint'),
    testId: `export-depth-${value}`,
  })),
)

const holds = computed(() => sortTransferItems(plan.value?.holds))
const requires = computed(() => sortTransferItems(plan.value?.requires))
const usedBy = computed(() => sortTransferItems(plan.value?.usedBy))
// IDs the file keeps because they could not be written by name: kind is what
// the ID names, handle the ID, name where it sits
const unportable = computed(() => plan.value?.unportable || [])

// What the file holds, with what was left out beside it, in the order of kinds
const rows = computed(() => {
  const roots = new Set(chosen.value)
  const out = holds.value.map(item => ({
    item,
    selector: itemSelector(item),
    included: true,
  }))
  const listed = new Set(out.map(r => r.selector))
  for (const [selector, item] of Object.entries(dropped.value)) {
    if (!listed.has(selector)) out.push({ item, selector, included: false })
  }
  out.sort((a, b) => compareTransferItems(a.item, b.item))
  return out.map(r => ({ ...r, root: roots.has(r.selector) }))
})

const canExport = computed(
  () => !!plan.value && !loading.value && !error.value && holds.value.length > 0,
)

const params = () => ({
  select: chosen.value,
  depth: depth.value,
  without: without.value,
})

let asked = 0

async function requestPlan() {
  if (!chosen.value.length) return
  const n = ++asked
  loading.value = true
  error.value = ''
  try {
    const out = await $ComposeAPI.namespaceExportPlan(params())
    if (n !== asked) return
    plan.value = out
  } catch (err) {
    if (n !== asked) return
    plan.value = null
    error.value = err?.message || String(err || '')
  } finally {
    if (n === asked) loading.value = false
  }
}

function toggle(row, on) {
  if (row.root) return
  if (on) {
    without.value = without.value.filter(s => s !== row.selector)
    dropped.value = Object.fromEntries(
      Object.entries(dropped.value).filter(([s]) => s !== row.selector),
    )
  } else {
    without.value = [...without.value, row.selector]
    dropped.value = { ...dropped.value, [row.selector]: row.item }
  }
}

function add(item) {
  const selector = itemSelector(item)
  if (!chosen.value.includes(selector)) chosen.value = [...chosen.value, selector]
  without.value = without.value.filter(s => s !== selector)
}

// The file, downloaded as the namespace export always was: the browser opens
// the bundle's address with the token in it
function download() {
  if (!canExport.value) return
  const query = new URLSearchParams()
  chosen.value.forEach(s => query.append('select', s))
  query.append('depth', depth.value)
  without.value.forEach(s => query.append('without', s))
  const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''
  query.append('jwt', token)
  window.open(`${$ComposeAPI.baseURL}${$ComposeAPI.namespaceExportBundleEndpoint()}?${query}`)
  close()
}

function close() {
  emit('update:visible', false)
}

function onVisible(open) {
  if (!open) close()
}

watch([depth, chosen, without], requestPlan)

watch(
  () => props.visible,
  open => {
    if (!open) return
    asked++
    depth.value = 'related'
    without.value = []
    dropped.value = {}
    plan.value = null
    error.value = ''
    chosen.value = [...props.select]
  },
  { immediate: true },
)
</script>
