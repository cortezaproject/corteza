<template>
  <CDialog
    :visible="visible"
    :title="w(`new.title`)"
    size="lg"
    data-test-id="comply-new-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <form class="flex flex-col gap-4" @submit.prevent="create">
      <p class="text-description">{{ w(`new.lead`) }}</p>

      <div class="flex flex-col gap-2">
        <span :class="LABEL">{{ w(`new.obligation`) }}</span>
        <div
          class="flex flex-col gap-2 max-h-72 overflow-y-auto pr-1"
          ref="list"
          role="radiogroup"
          data-test-id="comply-new-obligations"
        >
          <button
            v-for="o in obligations"
            :key="o.key"
            type="button"
            role="radio"
            :aria-checked="o.key === draft.obligation"
            class="group flex items-start gap-3 rounded-lg border px-3 py-2.5 text-left transition-colors"
            :class="
              o.key === draft.obligation
                ? 'border-primary bg-emphasis'
                : 'border-surface hover:bg-emphasis'
            "
            :data-test-id="`comply-new-obl-${o.key}`"
            @click="pick(o.key)"
          >
            <CIconTile
              :icon="obligationIcon(o)"
              :hue="obligationHue(o)"
              :tile="o.key === draft.obligation ? 'solid' : 'soft'"
              :lift="o.key !== draft.obligation"
              size="sm"
            />
            <span class="flex-1 min-w-0 flex flex-col gap-1">
              <span class="text-item-title">
                {{ o.name }}
              </span>
              <span class="flex flex-wrap items-center gap-1.5">
                <span :class="LEGAL_REF">{{ o.art }}</span>
                <CTypeChip>{{ o.role }}</CTypeChip>
                <CPill :tone="riskTone(o.risk)">{{ o.risk }}</CPill>
              </span>
            </span>
            <i
              class="pi text-sm mt-1"
              :class="
                o.key === draft.obligation
                  ? 'pi-check-circle text-primary'
                  : 'pi-circle text-muted-color'
              "
            />
          </button>
        </div>
      </div>

      <div
        v-if="chosen"
        class="rounded-lg border border-surface bg-emphasis px-3 py-2 text-sm flex flex-col gap-1"
      >
        <span class="text-color">{{ chosen.blurb }}</span>
        <span class="text-caption">{{ chosen.recipient }}</span>
        <span class="text-caption" data-test-id="comply-new-sources">
          {{
            w(
              `new.sources`,
              {
                sourced: chosen.sourced,
                rows: chosen.rows,
                gaps: chosen.rows - chosen.sourced,
              },
              chosen.rows - chosen.sourced,
            )
          }}
        </span>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <CFormGroup input-id="comply-new-version" :label="w(`new.version`)">
          <CInputSelect
            v-model="draft.revisionID"
            input-id="comply-new-version"
            :options="versionOptions"
            option-label="label"
            option-value="value"
            data-test-id="comply-new-version"
          />
        </CFormGroup>
        <CFormGroup input-id="comply-new-system" :label="w(`new.system`)">
          <CInputSelect
            v-model="draft.aiSystemID"
            input-id="comply-new-system"
            :options="systemOptions"
            option-label="label"
            option-value="value"
            data-test-id="comply-new-system"
          />
        </CFormGroup>
      </div>

      <p
        v-if="duplicate"
        class="text-xs text-amber-700 dark:text-amber-400"
        data-test-id="comply-new-duplicate"
      >
        {{
          w(`new.duplicate`, {
            name: systemName(draft.aiSystemID) || w(`noSystem`),
            version: versionName(draft.revisionID),
          })
        }}
      </p>

      <CFormGroup
        input-id="comply-new-scope"
        :label="w(`new.scope`)"
        :description="w(`new.scopeHint`)"
      >
        <InputText
          id="comply-new-scope"
          v-model="draft.scope"
          :placeholder="w(`new.scopePlaceholder`)"
          data-test-id="comply-new-scope"
        />
      </CFormGroup>

      <div class="grid gap-4 sm:grid-cols-2">
        <CFormGroup :label="w(`new.due`)" :description="chosen?.cadence || ''">
          <CInputDateTime v-model="draft.due" only-date data-test-id="comply-new-due" />
        </CFormGroup>
        <CFormGroup input-id="comply-new-due-note" :label="w(`new.dueNote`)">
          <InputText
            id="comply-new-due-note"
            v-model="draft.dueNote"
            :placeholder="w(`new.dueNotePlaceholder`)"
            data-test-id="comply-new-due-note"
          />
        </CFormGroup>
      </div>
    </form>
    <template #footer>
      <Button
        size="small"
        :label="$t('project.console.newItem.cancel')"
        severity="secondary"
        variant="text"
        data-test-id="comply-new-cancel"
        @click="$emit('update:visible', false)"
      />
      <Button
        size="small"
        :label="w(`new.create`)"
        icon="pi pi-bolt"
        :disabled="!draft.obligation || !draft.revisionID"
        :loading="busy"
        data-test-id="comply-new-create"
        @click="create"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'
import { components } from '@planetcrust/human-vue'
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { LEGAL_REF, obligationHue, obligationIcon, riskTone } from '../../config/comply'

const { CDialog, CIconTile, CInputDateTime, CInputSelect, CPill, CTypeChip } = components

// What a new submission is generated for: one obligation, for one AI system
// at one version, with what it covers and when it is due. The rest is read
// from the project when it is generated.
const props = defineProps({
  visible: { type: Boolean, default: false },
  obligations: { type: Array, required: true },
  obligation: { type: String, default: '' },
  submissions: { type: Array, default: () => [] },
  systems: { type: Array, default: () => [] },
  versions: { type: Array, default: () => [] },
  currentVersion: { type: String, required: true },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
  busy: { type: Boolean, default: false },
})

const emit = defineEmits(['update:visible', 'create'])

const { w } = useComplyWords()
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const { t } = useI18n()

const blank = () => ({
  obligation: props.obligation,
  revisionID: props.currentVersion,
  aiSystemID: '',
  scope: '',
  due: '',
  dueNote: '',
})

const draft = ref(blank())

const systemsOn = id => props.systems.filter(s => s.versionID === String(id))

const firstSystem = () => systemsOn(draft.value.revisionID)[0]?.id || ''

// The obligation it was opened on, in view in the list.
const list = ref(null)

watch(
  () => props.visible,
  async open => {
    if (!open) return
    draft.value = blank()
    draft.value.aiSystemID = firstSystem()
    await nextTick()
    list.value?.querySelector('[aria-checked="true"]')?.scrollIntoView({ block: 'nearest' })
  },
)

watch(
  () => draft.value.revisionID,
  () => {
    if (!systemsOn(draft.value.revisionID).some(s => s.id === draft.value.aiSystemID))
      draft.value.aiSystemID = firstSystem()
  },
)

const pick = key => (draft.value.obligation = key)

const chosen = computed(() => props.obligations.find(o => o.key === draft.value.obligation))

const versionOptions = computed(() =>
  props.versions.map(v => ({
    value: v.id,
    label: `${v.label} · ${t(`project.console.version.${v.state}`)}`,
  })),
)

const systemOptions = computed(() => [
  ...systemsOn(draft.value.revisionID).map(s => ({
    value: s.id,
    label: s.name || w(`untitledSystem`),
  })),
  { value: '', label: w(`noSystem`) },
])

const duplicate = computed(() =>
  props.submissions.some(
    s =>
      s.obligation === draft.value.obligation &&
      s.revisionID === draft.value.revisionID &&
      s.aiSystemID === draft.value.aiSystemID,
  ),
)

// A due day is due by its end, local time.
const dueAt = day => (day ? new Date(`${day}T23:59:59`).toISOString() : '')

const create = () => {
  const d = draft.value
  if (!d.obligation || !d.revisionID || props.busy) return
  emit('create', {
    obligation: d.obligation,
    revisionID: d.revisionID,
    aiSystemID: d.aiSystemID,
    scope: d.scope.trim(),
    dueAt: dueAt(d.due),
    dueNote: d.dueNote.trim(),
  })
}
</script>
