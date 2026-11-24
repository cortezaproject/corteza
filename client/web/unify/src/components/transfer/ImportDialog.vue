<template>
  <CDialog
    :visible="visible"
    :title="t(`${P}.title`)"
    size="lg"
    :closable="!applying"
    data-test-id="import-dialog"
    @update:visible="onVisible"
  >
    <!-- The file -->
    <div v-if="step === 'file'" class="flex flex-col gap-4" data-test-id="import-file-step">
      <p class="text-description">{{ t(`${P}.lead`) }}</p>
      <CFileDropZone
        :accept="ACCEPT"
        :uploading="uploading || taking"
        :error="uploadError"
        :drop-label="t(`${P}.drop`)"
        data-test-id="import-file"
        @select="onFiles"
      />
    </div>

    <!-- What the import would do here -->
    <div v-else-if="step === 'plan'" class="flex flex-col gap-5" data-test-id="import-plan-step">
      <div
        class="flex items-start gap-3 rounded-lg border border-surface p-3"
        data-test-id="import-file-card"
      >
        <i class="pi pi-file text-muted-color mt-1 shrink-0" aria-hidden="true" />
        <div class="flex-1 min-w-0 flex flex-col gap-1">
          <span class="text-item-title" data-part="file-name">
            {{ session.name }}
          </span>
          <span
            v-for="line in fileLines"
            :key="line"
            class="text-description"
            data-part="file-line"
          >
            {{ line }}
          </span>
          <div v-if="fileCounts.length" class="flex flex-wrap gap-1.5 mt-1">
            <CTypeChip
              v-for="c in fileCounts"
              :key="c.kind"
              :resource="c.resource"
              :hue="c.hue"
              :label="c.label"
              :data-test-id="`import-file-count-${c.kind}`"
            />
          </div>
        </div>
        <Button
          :label="t(`${P}.chooseAnother`)"
          icon="pi pi-replay"
          severity="secondary"
          text
          size="small"
          class="shrink-0"
          :disabled="applying"
          data-test-id="import-choose-another"
          @click="chooseAnother"
        />
      </div>

      <CInputChoices
        v-model="onExisting"
        :label="t(`${P}.onExisting.label`)"
        :options="onExistingOptions"
        input-id="import-on-existing"
        cards
        layout="column"
        :disabled="applying"
        data-test-id="import-on-existing"
      />

      <div v-if="leftovers.length" class="flex flex-col gap-2" data-test-id="import-leftovers">
        <CCheckbox
          v-model="prune"
          input-id="import-prune"
          :label="t(`${P}.prune.label`)"
          :hint="prune ? t(`${P}.prune.removed`) : t(`${P}.prune.kept`)"
          :disabled="applying"
          data-test-id="import-prune"
        />
        <ul class="m-0 p-0 list-none flex flex-col max-h-40 overflow-y-auto">
          <li
            v-for="l in leftovers"
            :key="l"
            class="text-body border-b border-surface py-1 shrink-0"
          >
            {{ l }}
          </li>
        </ul>
      </div>

      <CNotice v-if="unresolvedShown" tone="attention" data-test-id="import-unresolved">
        <div class="flex flex-col gap-2">
          <span class="whitespace-normal break-words">{{ t(`${P}.unresolved.hint`) }}</span>
          <CCheckbox
            v-model="allowUnresolved"
            input-id="import-allow-unresolved"
            :label="t(`${P}.unresolved.allow`)"
            :disabled="applying"
            data-test-id="import-allow-unresolved"
          />
        </div>
      </CNotice>

      <CNotice v-if="refusals.length" tone="negative" data-test-id="import-refusals">
        <div class="flex flex-col gap-2">
          <span class="font-semibold whitespace-normal break-words">
            {{ t(`${P}.refusals`, { count: refusals.length }, refusals.length) }}
          </span>
          <ul class="m-0 p-0 list-none flex flex-col gap-1">
            <li
              v-for="(r, i) in refusals"
              :key="i"
              class="whitespace-pre-line break-words"
              data-part="refusal"
            >
              {{ r }}
            </li>
          </ul>
        </div>
      </CNotice>

      <CNotice v-if="planError" tone="negative" data-test-id="import-plan-error">
        {{ planError }}
      </CNotice>
      <CNotice v-if="applyError" tone="negative" data-test-id="import-apply-error">
        <span class="whitespace-pre-line break-words">{{ applyError }}</span>
      </CNotice>

      <CNotice v-if="unanswered.length" tone="attention" data-test-id="import-name-matches">
        <div class="flex flex-col gap-1">
          <span class="font-semibold whitespace-normal break-words">
            {{ t(`${P}.nameMatch.title`, { count: unanswered.length }, unanswered.length) }}
          </span>
          <span class="whitespace-normal break-words">
            {{ t(`${P}.nameMatch.hint`, unanswered.length) }}
          </span>
        </div>
      </CNotice>

      <div class="flex flex-col gap-2" data-test-id="import-items">
        <span class="text-caption">
          {{ t(`${P}.items`, { count: items.length }) }}
          <i v-if="planning" class="pi pi-spin pi-spinner ms-2" aria-hidden="true" />
        </span>
        <ul
          v-if="items.length"
          class="m-0 p-0 list-none flex flex-col max-h-96 overflow-y-auto border-t border-surface"
        >
          <TransferItemRow
            v-for="item in items"
            :key="`${item.kind}:${item.handle}`"
            :item="shownItem(item)"
            :note="noteOf(item)"
            data-part="item"
          >
            <template #end>
              <CSegmented
                v-if="item.matchedByName"
                :model-value="nameMatches[item.ref]"
                :options="nameMatchOptions"
                :disabled="applying"
                class="shrink-0"
                :test-id="`import-name-match-${item.kind}`"
                :data-test-id="`import-name-match-${item.kind}`"
                @update:model-value="answer(item.ref, $event)"
              />
              <CPill v-else :tone="ACTION_TONES[item.action] || 'neutral'" class="shrink-0">
                {{ actionLabel(item.action) }}
              </CPill>
            </template>
          </TransferItemRow>
        </ul>
        <p v-else-if="!planning" class="m-0 text-sm text-muted-color">
          {{ t(`${P}.nothing`) }}
        </p>
      </div>

      <div v-if="requires.length" class="flex flex-col gap-2" data-test-id="import-requires">
        <span class="text-caption">{{ t(`${P}.requires`, { count: requires.length }) }}</span>
        <ul class="m-0 p-0 list-none flex flex-col border-t border-surface">
          <TransferItemRow
            v-for="item in requires"
            :key="`${item.kind}:${item.handle}`"
            :item="item"
          />
        </ul>
      </div>
    </div>

    <!-- What the import did -->
    <div v-else class="flex flex-col gap-5" data-test-id="import-result-step">
      <CNotice tone="positive">
        <span class="whitespace-normal break-words">{{ t(`${P}.result.done`) }}</span>
      </CNotice>

      <div
        v-if="resultCounts.length"
        class="flex flex-wrap gap-2"
        data-test-id="import-result-counts"
      >
        <CPill
          v-for="c in resultCounts"
          :key="c.action"
          :tone="ACTION_TONES[c.action] || 'neutral'"
          :data-test-id="`import-result-${c.action}`"
        >
          {{ t(`${P}.result.counts.${c.action}`, { count: c.count }, c.count) }}
        </CPill>
      </div>

      <p v-if="result.pruned" class="m-0 whitespace-normal break-words">
        {{ t(`${P}.result.pruned`) }}
      </p>

      <ul
        v-if="resultItems.length"
        class="m-0 p-0 list-none flex flex-col max-h-96 overflow-y-auto border-t border-surface"
      >
        <TransferItemRow
          v-for="item in resultItems"
          :key="`${item.kind}:${item.handle}`"
          :item="item"
          :note="noteOf(item)"
        >
          <template #end>
            <CPill :tone="ACTION_TONES[item.action] || 'neutral'" class="shrink-0">
              {{ actionLabel(item.action) }}
            </CPill>
          </template>
        </TransferItemRow>
      </ul>

      <div v-if="installed.length" class="flex flex-col gap-2" data-test-id="import-installed">
        <span class="text-caption">
          {{ t(`${P}.result.installed`, { count: installed.length }) }}
        </span>
        <ul class="m-0 p-0 list-none flex flex-col border-t border-surface">
          <TransferItemRow v-for="p in installed" :key="p.handle" :item="p">
            <template #end>
              <CPill tone="info" class="shrink-0">{{ t(`${P}.result.draft`) }}</CPill>
            </template>
          </TransferItemRow>
        </ul>
      </div>
    </div>

    <template #footer>
      <template v-if="step === 'result'">
        <Button :label="t(`${P}.done`)" size="small" data-test-id="import-done" @click="close" />
      </template>
      <template v-else>
        <span
          v-if="step === 'plan' && unanswered.length"
          class="text-description me-auto whitespace-normal break-words"
          data-test-id="import-name-match-pending"
        >
          {{ t(`${P}.nameMatch.pending`, { count: unanswered.length }, unanswered.length) }}
        </span>
        <Button
          :label="t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          :disabled="applying"
          data-test-id="import-cancel"
          @click="close"
        />
        <Button
          v-if="step === 'plan'"
          :label="t(`${P}.submit`, { count: writes }, writes)"
          icon="pi pi-download"
          size="small"
          :disabled="!canApply"
          :loading="applying"
          data-test-id="import-apply"
          @click="apply"
        />
      </template>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, filters, useFileUpload } from '@planetcrust/human-vue'
import TransferItemRow from './TransferItemRow.vue'
import { sortTransferItems, transferKind } from './transferKinds'

// The one import: a file an export wrote (a bundle, a project package, YAML)
// is uploaded into an import session, the plan of what it would do here is
// shown and re-asked whenever a choice changes, and Import applies it. Closing
// or choosing another file discards the session. `takeFile` lets a host claim
// a file of its own before it is uploaded: it resolves true when it did.
const { CCheckbox, CDialog, CFileDropZone, CInputChoices, CNotice, CPill, CSegmented, CTypeChip } =
  components

const props = defineProps({
  visible: { type: Boolean, default: false },
  takeFile: { type: Function, default: null },
})

const emit = defineEmits(['update:visible', 'imported'])

const P = 'general.transfer.import'
const ACCEPT = '.zip,.json,.yaml,.yml'
const ACCEPTED = /\.(zip|json|ya?ml)$/i

// What a plan line's action means, as a pill's tone
const ACTION_TONES = {
  create: 'positive',
  update: 'info',
  copy: 'info',
  skip: 'neutral',
  refuse: 'negative',
}

// The refusal the server words for references neither the file nor this
// instance holds; importing anyway lets them through
const UNRESOLVED = 'references not found in the import or on this instance'

const $SystemAPI = inject('$SystemAPI')
const { t, te } = useI18n()
const { uploading, uploadError, uploadFileRaw, reset: resetUpload } = useFileUpload()

const step = ref('file')
const taking = ref(false)
const session = ref(null)
const onExisting = ref('update')
const prune = ref(false)
const allowUnresolved = ref(false)
// What happens to each resource found here by its name alone, by its plan
// line's ref: update or skip
const nameMatches = ref({})
const plan = ref(null)
const planning = ref(false)
const planError = ref('')
const unresolvedSeen = ref(false)
const applying = ref(false)
const applyError = ref('')
const result = ref(null)

const onExistingOptions = computed(() =>
  ['update', 'skip', 'copy'].map(value => ({
    value,
    label: t(`${P}.onExisting.${value}`),
    hint: t(`${P}.onExisting.${value}Hint`),
    testId: `import-on-existing-${value}`,
  })),
)

const items = computed(() => sortTransferItems(plan.value?.items))
const refusals = computed(() => plan.value?.refusals || [])
const leftovers = computed(() => plan.value?.leftovers || [])
const requires = computed(() => sortTransferItems(plan.value?.requires))
const unresolvedShown = computed(() => unresolvedSeen.value || allowUnresolved.value)

const nameMatchOptions = computed(() =>
  ['update', 'skip'].map(value => ({ value, label: t(`${P}.nameMatch.${value}`) })),
)
const unanswered = computed(() =>
  items.value.filter(i => i.matchedByName && !nameMatches.value[i.ref]),
)

// A resource found by its name has no handle; what stands in for one is an ID
const shownItem = item => (item.matchedByName ? { ...item, handle: '' } : item)

function answer(ref, value) {
  nameMatches.value = { ...nameMatches.value, [ref]: value }
}

const nameMatchList = () => Object.entries(nameMatches.value).map(([ref, v]) => `${ref}=${v}`)

// What the import writes: everything it neither leaves nor refuses
const writes = computed(
  () => items.value.filter(i => i.action !== 'skip' && i.action !== 'refuse').length,
)

const canApply = computed(
  () =>
    !!plan.value &&
    !planning.value &&
    !applying.value &&
    !planError.value &&
    !refusals.value.length &&
    !unanswered.value.length &&
    (writes.value > 0 || (prune.value && leftovers.value.length > 0)),
)

// What a plan line says beside its action: the server's reason, worded here
// for a built-in role the import leaves to this instance
const BUILTIN_REASON = 'built in'
function noteOf(item) {
  const m = item.matchedByName && item.matched
  if (m && m.members != null) {
    return t(`${P}.nameMatch.matchedRole`, { name: m.name, count: m.members }, m.members)
  }
  if (m && m.namespace) {
    return t(`${P}.nameMatch.matchedIn`, { name: m.name, namespace: m.namespace })
  }
  if (m) {
    return t(`${P}.nameMatch.matched`, { name: m.name, date: filters.locDate(m.createdAt) })
  }
  if (
    item.kind === 'role' &&
    item.action === 'skip' &&
    String(item.reason || '').startsWith(BUILTIN_REASON)
  ) {
    return t(`${P}.builtinRole`)
  }
  return item.reason || ''
}

const actionLabel = action => (te(`${P}.actions.${action}`) ? t(`${P}.actions.${action}`) : action)

// What the file is and where it came from, from its manifest
const fileLines = computed(() => {
  const m = session.value?.manifest
  if (!m?.format) return []
  const parts = m.parts || []
  const lines = []
  for (const p of parts) {
    if (p.kind === 'project') {
      lines.push(t(`${P}.file.project`, { name: p.name || p.handle || p.path }))
    } else if (p.kind === 'resources') {
      lines.push(t(p.partial ? `${P}.file.selection` : `${P}.file.instance`))
    }
  }
  if (m.exportedAt && !String(m.exportedAt).startsWith('0001')) {
    lines.push(t(`${P}.file.exportedAt`, { date: filters.locDateTime(m.exportedAt) }))
  }
  return [...new Set(lines)]
})

// How many of each kind the file holds
const fileCounts = computed(() => {
  const counts = {}
  const add = (kind, n) => (counts[kind] = (counts[kind] || 0) + n)
  for (const p of session.value?.manifest?.parts || []) {
    if (p.kind === 'project') add('project', 1)
    for (const it of p.holds || []) add(it.kind, 1)
    if (p.kind === 'resources') {
      for (const [kind, n] of Object.entries(p.counts || {})) if (n > 0) add(kind, n)
    }
  }
  return Object.entries(counts).map(([kind, n]) => {
    const look = transferKind(kind, { t, te }, n)
    return { kind, ...look, label: `${n} ${look.label}` }
  })
})

const resultItems = computed(() => sortTransferItems(result.value?.items))
const resultCounts = computed(() =>
  ['create', 'update', 'copy', 'skip'].reduce((out, action) => {
    const count = resultItems.value.filter(i => i.action === action).length
    return count ? [...out, { action, count }] : out
  }, []),
)
const installed = computed(() =>
  (result.value?.installed || []).map(r => ({
    kind: 'project',
    handle: r.project?.handle || String(r.project?.projectID || ''),
    name: r.project?.meta?.name || r.project?.meta?.short || '',
  })),
)

function errorText(err) {
  return err?.message || String(err || '')
}

function reset() {
  step.value = 'file'
  session.value = null
  onExisting.value = 'update'
  prune.value = false
  allowUnresolved.value = false
  nameMatches.value = {}
  plan.value = null
  planning.value = false
  planError.value = ''
  unresolvedSeen.value = false
  applying.value = false
  applyError.value = ''
  result.value = null
  resetUpload()
}

// The session the server still holds open for this dialog; an apply closes it
let liveSession = ''

// Closes the session on the server; what it held is gone
function discard() {
  const sessionID = liveSession
  liveSession = ''
  if (sessionID) $SystemAPI.bundleImportDiscard({ sessionID }).catch(() => {})
}

async function onFiles(files = []) {
  const file = files[0]
  if (!file) return
  uploadError.value = ''

  if (props.takeFile) {
    taking.value = true
    try {
      if (await props.takeFile(file)) {
        close()
        return
      }
    } catch (err) {
      uploadError.value = errorText(err)
      return
    } finally {
      taking.value = false
    }
  }

  if (!ACCEPTED.test(file.name || '')) {
    uploadError.value = t(`${P}.invalidFile`)
    return
  }

  try {
    const url = $SystemAPI.baseURL + $SystemAPI.bundleImportUploadEndpoint()
    const token = $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : ''
    const data = await uploadFileRaw(file, { url, token })
    if (!data?.sessionID) {
      uploadError.value = t(`${P}.invalidResponse`)
      return
    }
    session.value = data
    liveSession = data.sessionID
    step.value = 'plan'
    await requestPlan()
  } catch {
    // uploadError is set by the composable
  }
}

// Only the latest request's answer is shown
let asked = 0

async function requestPlan() {
  const sessionID = session.value?.sessionID
  if (!sessionID) return
  const n = ++asked
  planning.value = true
  planError.value = ''
  applyError.value = ''
  try {
    const out = await $SystemAPI.bundleImportPlan({
      sessionID,
      onExisting: onExisting.value,
      prune: prune.value,
      allowUnresolved: allowUnresolved.value,
      nameMatches: nameMatchList(),
    })
    if (n !== asked) return
    plan.value = out
    if ((out?.refusals || []).some(r => String(r).includes(UNRESOLVED))) unresolvedSeen.value = true
  } catch (err) {
    if (n !== asked) return
    planError.value = errorText(err)
  } finally {
    if (n === asked) planning.value = false
  }
}

watch([onExisting, prune, allowUnresolved, nameMatches], () => {
  if (step.value === 'plan') requestPlan()
})

function chooseAnother() {
  discard()
  reset()
}

async function apply() {
  if (!canApply.value) return
  applying.value = true
  applyError.value = ''
  try {
    const out = await $SystemAPI.bundleImportApply({
      sessionID: session.value.sessionID,
      onExisting: onExisting.value,
      prune: prune.value,
      allowUnresolved: allowUnresolved.value,
      nameMatches: nameMatchList(),
    })
    liveSession = ''
    result.value = out || {}
    step.value = 'result'
    emit('imported', result.value)
  } catch (err) {
    applyError.value = errorText(err)
  } finally {
    applying.value = false
  }
}

function close() {
  discard()
  emit('update:visible', false)
}

function onVisible(open) {
  if (!open) close()
}

watch(
  () => props.visible,
  open => {
    if (open) reset()
    else discard()
  },
)

onBeforeUnmount(discard)
</script>
