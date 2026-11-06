<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="ap-register">
    <SectionLead :text="$t(`${BASE}.blurb`)">
      <CPill
        v-if="!loading && !failed"
        :tone="counts.permitted ? 'purple' : 'red'"
        class="whitespace-nowrap"
        data-test-id="ap-count"
      >
        {{ $t(`${BASE}.count`, counts) }}
      </CPill>
    </SectionLead>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <div
        class="flex items-center gap-2 empty:hidden"
        :class="{ 'border-t border-surface px-3 py-3 lg:px-5': paneToolbar }"
        data-test-id="ap-toolbar"
      >
        <CompanionLauncher
          v-if="!loading && !failed && entries.length"
          :flow="FLOW"
          :project="project"
          :editable="canEdit"
        />
      </div>
    </Teleport>

    <CompanionBanner :flow="FLOW" :project="project" />

    <p
      v-if="!loading && !failed && entries.length && !canEdit"
      class="flex items-start gap-2 text-description"
      data-test-id="ap-read-only"
    >
      <i class="pi pi-lock mt-0.5" />
      <span>
        {{ $t(`${BASE}.${project.status === 'draft' ? 'readOnly' : 'readOnlyPublished'}`) }}
      </span>
    </p>

    <CCardGrid v-if="loading" :max-columns="1" loading :skeletons="2" data-test-id="ap-loading" />

    <CEmptyState v-else-if="failed" data-test-id="ap-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!entries.length" data-test-id="ap-empty">
      <span class="whitespace-normal break-words">{{ $t(`${BASE}.none`) }}</span>
    </CEmptyState>

    <PanelBody v-else class="flex flex-col gap-3 lg:gap-4">
      <CCard :title="$t(`${BASE}.title`)" :subtitle="$t(`${BASE}.lead`)" data-test-id="ap-list">
        <div class="flex flex-col gap-2">
          <CChoiceCard
            v-for="p in entries"
            :key="aiProviderID(p)"
            :model-value="!!p.permitted"
            :disabled="checkDisabled(p)"
            :input-id="`ap-check-${aiProviderID(p)}`"
            :hint="p.missing ? '' : metaOf(p)"
            :data-test-id="`ap-row-${aiProviderID(p)}`"
            @update:model-value="toggle(p, $event)"
          >
            <span class="inline-flex items-center gap-2">
              <ItemTile :icon="p.icon" :color="p.color" kind="system:llm-provider" />
              <span data-test-id="ap-name">
                {{ p.missing ? $t(`${BASE}.missingName`) : p.name }}
              </span>
            </span>
            <template v-if="noteOf(p)" #note>
              <span
                class="text-xs whitespace-normal break-words"
                :class="p.missing ? 'text-amber-700 dark:text-amber-400' : 'text-muted-color'"
                :data-test-id="`ap-${noteOf(p).id}-${aiProviderID(p)}`"
              >
                {{ noteOf(p).text }}
              </span>
            </template>
            <template v-if="p.default" #end>
              <CPill tone="purple" :data-test-id="`ap-default-tag-${aiProviderID(p)}`">
                {{ $t(`${BASE}.defaultTag`) }}
              </CPill>
            </template>
          </CChoiceCard>
        </div>
      </CCard>

      <CCard
        :title="$t(`${BASE}.defaultTitle`)"
        :subtitle="$t(`${BASE}.defaultLead`)"
        data-test-id="ap-default"
      >
        <div class="flex flex-col gap-3">
          <p
            v-if="!permitted.length"
            class="whitespace-normal break-words"
            data-test-id="ap-default-none"
          >
            {{ $t(`${BASE}.defaultNoneToPick`) }}
          </p>

          <CInputChoices
            v-else
            :model-value="defaultID"
            :options="defaultOptions"
            :disabled="!canEdit || saving"
            input-id="ap-default"
            cards
            @update:model-value="chooseDefault"
          />

          <p class="text-xs whitespace-normal break-words" data-test-id="ap-default-note">
            {{ defaultNote }}
          </p>
        </div>
      </CCard>
    </PanelBody>
  </div>
</template>

<script setup>
import ItemTile from '@/components/ItemTile.vue'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import {
  aiProviderCounts,
  aiProviderID,
  defaultAfter,
  defaultAiProviderID,
  permittedAiProviders,
  sortAiProviders,
  toggleAiPermit,
} from '../../config/aiProviders'
import CompanionBanner from '../../companion/CompanionBanner.vue'
import CompanionLauncher from '../../companion/CompanionLauncher.vue'
import { useCompanionStore } from '../../stores/companion'
import PanelBody from '../shared/PanelBody.vue'
import SectionLead from '../shared/SectionLead.vue'

// Setup › AI Providers: every active LLM provider the project can reach, with
// whether its agents may run on it, and the one a new agent starts on (the
// Project AI). Ticking or unticking saves the whole list at once. Changing it
// takes a draft and Edit on Setup › AI Providers; a provider an agent of the
// version runs on stays ticked.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.aiProviders'
const FLOW = '1.5'

const { CCard, CCardGrid, CEmptyState, CPill } = components

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const paneToolbar = inject('projectPaneToolbar', null)
const companion = useCompanionStore()

const list = ref([])
const loading = ref(true)
const failed = ref(false)
const saving = ref(false)

const projectID = computed(() => String(props.project.projectID))
const mayEdit = useAreaCapability(() => props.project, 'setup.aiProviders', 'edit')
const canEdit = computed(() => props.editable && mayEdit.value)

const entries = computed(() => sortAiProviders(list.value))
const permitted = computed(() => permittedAiProviders(list.value))
const counts = computed(() => aiProviderCounts(list.value))
const defaultID = computed(() => defaultAiProviderID(list.value))

const lockedOn = p => p.permitted && p.agents > 0

const checkDisabled = p =>
  !canEdit.value || saving.value || (p.missing && !p.permitted) || lockedOn(p)

const metaOf = p => p.description || ''

// The permitted providers as the choices for the Project AI
const defaultOptions = computed(() =>
  permitted.value.map(p => ({
    value: aiProviderID(p),
    label: p.missing ? t(`${BASE}.missingName`) : p.name,
    hint: p.missing ? '' : metaOf(p),
    disabled: !!p.missing,
    testId: `ap-default-option-${aiProviderID(p)}`,
  })),
)

const noteOf = p => {
  if (p.missing) return { id: 'missing', text: t(`${BASE}.missing`) }
  if (lockedOn(p)) return { id: 'in-use', text: t(`${BASE}.inUse`, { count: p.agents }, p.agents) }
  return null
}

const defaultNote = computed(() => {
  const p = permitted.value.find(x => aiProviderID(x) === defaultID.value)
  return p ? t(`${BASE}.defaultNote`, { name: p.name }) : t(`${BASE}.defaultNoteNone`)
})

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const { set = [] } = await $SystemAPI.projectListAiProviders({ projectID: projectID.value })
    list.value = set || []
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

watch(
  () => companion.applying,
  (now, was) => {
    if (was && !now) load()
  },
)

const save = async (providers, defaultProvider) => {
  if (!canEdit.value || saving.value) return
  saving.value = true
  try {
    const { set = [] } = await $SystemAPI.projectSetAiProviders({
      projectID: projectID.value,
      providers,
      defaultProvider,
    })
    list.value = set || []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  } finally {
    saving.value = false
  }
}

const toggle = (p, on) => {
  const permits = toggleAiPermit(list.value, aiProviderID(p), on)
  return save(permits, defaultAfter(permits, defaultID.value))
}

const chooseDefault = id => save(permitted.value.map(aiProviderID), String(id || ''))
</script>
