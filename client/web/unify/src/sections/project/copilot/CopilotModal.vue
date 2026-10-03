<template>
  <Dialog
    :visible="!!flow"
    modal
    dismissable-mask
    :show-header="false"
    :pt="PT"
    data-test-id="copilot"
    @update:visible="$event || copilot.close()"
  >
    <template v-if="flow && built">
      <header class="shrink-0 flex items-center gap-3 px-4 py-3 border-b border-surface">
        <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="TILE">
          <i :class="flow.icon" class="text-sm" />
        </span>
        <span class="flex-1 min-w-0 flex flex-col">
          <span class="text-base font-semibold text-color">
            {{ $t('project.console.copilot.title') }}
          </span>
          <span
            class="text-xs font-bold uppercase tracking-wider whitespace-normal break-words"
            :class="ACCENT"
            data-test-id="copilot-stage"
          >
            {{ $t('project.console.copilot.stage', { n: flow.key, section: stageLabel }) }}
          </span>
        </span>

        <div v-if="neighbours" class="flex items-center gap-2" data-test-id="copilot-neighbours">
          <Button
            v-tooltip.bottom="sectionName(neighbours.prev)"
            :aria-label="sectionName(neighbours.prev)"
            icon="pi pi-chevron-left"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="copilot-prev-section"
            @click="goNeighbour(neighbours.prev)"
          />
          <span class="max-w-48 whitespace-normal break-words text-xs text-muted-color">
            {{ sectionName(neighbours.next) }}
          </span>
          <Button
            v-tooltip.bottom="sectionName(neighbours.next)"
            :aria-label="sectionName(neighbours.next)"
            icon="pi pi-chevron-right"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="copilot-next-section"
            @click="goNeighbour(neighbours.next)"
          />
        </div>

        <ScopeSegment
          :model-value="copilot.depth"
          :options="depthOptions"
          :aria-label="$t('project.console.copilot.depth.label')"
          test-id="copilot-depth"
          @update:model-value="copilot.setDepth"
        />
        <Button
          v-tooltip.bottom="$t('project.console.copilot.close')"
          :aria-label="$t('project.console.copilot.close')"
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          rounded
          data-test-id="copilot-close"
          @click="copilot.close()"
        />
      </header>

      <div class="flex-1 min-h-0 flex">
        <nav
          class="w-60 shrink-0 flex flex-col gap-1 p-3 border-r border-surface bg-emphasis overflow-auto"
          :aria-label="$t('project.console.copilot.steps')"
        >
          <button
            v-for="s in rail"
            :key="s.n"
            type="button"
            class="flex items-start gap-2.5 p-2.5 rounded-lg text-left transition-colors"
            :class="
              s.state === 'current'
                ? 'bg-surface shadow-sm'
                : s.locked
                  ? 'cursor-not-allowed opacity-60'
                  : 'hover:bg-surface'
            "
            :aria-current="s.state === 'current' ? 'step' : undefined"
            :aria-disabled="s.locked || undefined"
            :data-test-id="`copilot-step-${s.n}`"
            :data-state="s.state"
            @click="goRail(s)"
          >
            <span
              class="w-6 h-6 rounded-full grid place-items-center shrink-0 text-xs font-bold"
              :class="NUM[s.state]"
            >
              {{ s.mark }}
            </span>
            <span class="flex-1 min-w-0">
              <span
                class="block text-sm"
                :class="
                  s.state === 'current'
                    ? 'font-semibold text-color'
                    : 'font-medium text-muted-color'
                "
              >
                {{ $t(flow.steps[s.n - 1].label) }}
              </span>
              <span class="block text-xs text-muted-color">
                {{ $t(flow.steps[s.n - 1].subtitle) }}
              </span>
            </span>
          </button>
          <div class="flex-1" />
          <p
            class="px-2 pt-3 border-t border-surface text-xs text-muted-color"
            data-test-id="copilot-rail-note"
          >
            {{ $t('project.console.copilot.railNote', { section: sectionLabel }) }}
          </p>
        </nav>

        <main class="flex-1 min-w-0 overflow-auto p-5 flex flex-col gap-4">
          <div class="shrink-0">
            <h2 class="text-lg font-semibold text-color" data-test-id="copilot-title">
              {{ built.title }}
            </h2>
            <p class="mt-1 max-w-2xl text-sm text-muted-color" data-test-id="copilot-blurb">
              {{ built.blurb }}
            </p>
          </div>

          <component
            :is="VISUALS[built.visual.kind]"
            v-if="built.visual"
            class="shrink-0"
            v-bind="built.visual.props"
          />

          <component
            :is="KINDS[built.kind]"
            class="shrink-0"
            v-bind="built.props"
            v-on="handlers"
          />

          <div class="shrink-0 border border-surface rounded-lg overflow-hidden">
            <button
              type="button"
              class="w-full flex items-center gap-2.5 px-3 py-2.5 text-left"
              :class="copilot.whyOpen ? WHY_OPEN : 'bg-surface'"
              :aria-expanded="copilot.whyOpen"
              data-test-id="copilot-why"
              @click="copilot.toggleWhy()"
            >
              <i class="pi pi-graduation-cap" :class="ACCENT" />
              <span class="flex-1 min-w-0 text-sm font-semibold text-color">
                {{ built.why.title }}
              </span>
              <i
                class="pi text-xs text-muted-color"
                :class="copilot.whyOpen ? 'pi-chevron-up' : 'pi-chevron-down'"
              />
            </button>
            <div
              v-if="copilot.whyOpen"
              class="flex flex-col gap-2 px-3 pb-3"
              :class="WHY_OPEN"
              data-test-id="copilot-why-body"
            >
              <p class="text-sm text-color" data-test-id="copilot-why-text">{{ why.body }}</p>
              <p v-if="why.extra" class="text-sm text-muted-color" data-test-id="copilot-why-extra">
                {{ why.extra }}
              </p>
            </div>
          </div>
        </main>
      </div>

      <footer
        class="shrink-0 flex items-center gap-2.5 px-4 py-3 border-t border-surface bg-emphasis"
      >
        <button
          type="button"
          class="shrink-0 h-9 px-3 text-sm font-semibold text-color hover:underline"
          data-test-id="copilot-manual"
          @click="copilot.close()"
        >
          {{ $t('project.console.copilot.manual') }}
        </button>
        <span class="flex-1 min-w-0">
          <span
            v-if="copilot.hint"
            class="text-sm font-medium"
            :class="HINT"
            role="alert"
            data-test-id="copilot-hint"
          >
            {{ copilot.hint }}
          </span>
          <span
            v-else-if="built.gate && built.gateNote"
            class="text-sm text-muted-color"
            data-test-id="copilot-gate-note"
          >
            {{ built.gateNote }}
          </span>
        </span>
        <span class="shrink-0 text-xs text-muted-color" data-test-id="copilot-step-count">
          {{ $t('project.console.copilot.stepCount', { n: copilot.step, total: copilot.total }) }}
        </span>
        <button
          v-if="copilot.step > 1"
          type="button"
          class="shrink-0 h-9 px-3 rounded-lg border border-surface bg-surface text-sm font-medium text-color hover:bg-emphasis"
          data-test-id="copilot-back"
          @click="copilot.goStep(copilot.step - 1)"
        >
          {{ $t('project.console.copilot.back') }}
        </button>
        <button
          v-if="!last"
          type="button"
          class="shrink-0 inline-flex items-center gap-2 h-9 px-4 rounded-lg text-sm font-semibold"
          :class="built.gate ? GATED : TILE"
          :aria-disabled="built.gate || undefined"
          data-test-id="copilot-continue"
          @click="next"
        >
          {{ $t('project.console.copilot.continue') }}
          <i class="pi pi-arrow-right text-xs" />
        </button>
        <button
          v-else
          type="button"
          class="shrink-0 inline-flex items-center gap-2 h-9 px-4 rounded-lg text-sm font-semibold"
          :class="built.gate ? GATED : APPLY"
          :aria-disabled="built.gate || copilot.applying || undefined"
          data-test-id="copilot-apply"
          @click="next"
        >
          <i class="pi text-xs" :class="copilot.applying ? 'pi-spin pi-spinner' : 'pi-check'" />
          {{ $t(flow.applyLabel) }}
        </button>
      </footer>
    </template>
  </Dialog>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { hue } from '@planetcrust/human-vue'
import ScopeSegment from '../components/ScopeSegment.vue'
import { useRoleText } from '../composables/useRoleText'
import { useConsoleStore } from '../stores/console'
import { useCopilotStore } from '../stores/copilot'
import { neighboursOf } from './flows'
import BlockGridVisual from './kinds/BlockGridVisual.vue'
import CardsKind from './kinds/CardsKind.vue'
import ChecksKind from './kinds/ChecksKind.vue'
import DraftKind from './kinds/DraftKind.vue'
import FieldsKind from './kinds/FieldsKind.vue'
import FilesKind from './kinds/FilesKind.vue'
import JourneyKind from './kinds/JourneyKind.vue'
import PageTreeVisual from './kinds/PageTreeVisual.vue'
import PermMatrixKind from './kinds/PermMatrixKind.vue'
import PromptKind from './kinds/PromptKind.vue'
import ReviewKind from './kinds/ReviewKind.vue'
import RoleAssignKind from './kinds/RoleAssignKind.vue'
import RowsKind from './kinds/RowsKind.vue'
import SwitchesKind from './kinds/SwitchesKind.vue'
import { advance, firstGate, isLastStep, railSteps, readableError, whyText } from './shell'

// The co-pilot: a flow's steps on a rail, the current step's content by
// kind under an optional visual, a Why panel at Plain or Technical depth,
// and a footer that moves through the steps and applies the flow from the
// last one.
const props = defineProps({
  project: { type: Object, required: true },
})

const KINDS = {
  cards: CardsKind,
  roleAssign: RoleAssignKind,
  permMatrix: PermMatrixKind,
  prompt: PromptKind,
  rows: RowsKind,
  review: ReviewKind,
  fields: FieldsKind,
  draft: DraftKind,
  journey: JourneyKind,
  checks: ChecksKind,
  switches: SwitchesKind,
  files: FilesKind,
}

// What a step may show above its content, by `visual.kind`.
const VISUALS = {
  pageTree: PageTreeVisual,
  blockGrid: BlockGridVisual,
}

const PT = {
  root: { class: 'w-full max-w-6xl h-5/6 overflow-hidden' },
  content: { class: 'p-0 flex-1 min-h-0 flex flex-col overflow-hidden' },
  mask: { class: 'backdrop-blur-sm' },
}

const TILE = hue('purple').solid
const ACCENT = hue('purple').text
const APPLY = hue('slate').solid
const HINT = hue('red').text
const WHY_OPEN = hue('purple').bg
const GATED = 'bg-emphasis text-muted-color cursor-not-allowed'
const NUM = {
  current: hue('purple').solid,
  done: [hue('purple').bg, hue('purple').text].join(' '),
  upcoming: 'bg-surface text-muted-color border border-surface',
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI', null)
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const copilot = useCopilotStore()
const consoleStore = useConsoleStore()
const roleText = useRoleText()

const root = computed(() => consoleStore.rootOf(props.project))

const flow = computed(() => (copilot.active?.root === root.value ? copilot.flow : null))

const words = {
  ...roleText,
  userName: id => consoleStore.userById(id)?.name || String(id),
}

const buildAt = n =>
  flow.value.build(n, { draft: copilot.draft, set: copilot.patch, t, words, launch })

const built = computed(() => (flow.value && copilot.draft ? buildAt(copilot.step) : null))

// Whether each step's gate is shut, by step.
const gates = computed(() =>
  flow.value && copilot.draft
    ? flow.value.steps.map((_, i) => (i + 1 === copilot.step ? built.value : buildAt(i + 1)).gate)
    : [],
)

const rail = computed(() => railSteps(copilot.total, copilot.step, gates.value))

const gateNoteOf = n => buildAt(n).gateNote || t('project.console.copilot.gate')

// A rail step past a shut gate stays put and says what the gate wants.
const goRail = ({ n }) => {
  const s = rail.value[n - 1]
  if (s?.locked) return copilot.setHint(gateNoteOf(s.blockedBy))
  copilot.goStep(n)
}
const last = computed(() => isLastStep(copilot.step, copilot.total))
const why = computed(() => whyText(built.value?.why, copilot.depth))

const handlers = computed(() =>
  built.value?.kind === 'review' ? { edit: copilot.goStep, ...built.value.on } : built.value?.on,
)

const depthOptions = computed(() => [
  { key: 'plain', label: t('project.console.copilot.depth.plain') },
  { key: 'technical', label: t('project.console.copilot.depth.technical') },
])

const sectionName = f => t(`project.console.sections.${f.section}`)
const sectionLabel = computed(() => (flow.value ? sectionName(flow.value) : ''))
const stageLabel = computed(() =>
  flow.value?.labelKey ? t(flow.value.labelKey) : flow.value?.label || sectionLabel.value,
)

const neighbours = computed(() => (flow.value ? neighboursOf(flow.value.key) : null))

// What a flow's seed, apply and afterApply are given. `openRecord` opens a
// record of the section on show, `showPage` a page in the Page builder.
const applyContext = () => ({
  project: props.project,
  consoleStore,
  composeAPI: $ComposeAPI,
  systemAPI: $SystemAPI,
  automationAPI: $AutomationAPI,
  t,
  words,
  openRecord: id => router.push({ query: { ...route.query, record: id } }),
  showPage: id => id && router.push({ query: { ...route.query, page: String(id) } }),
})

// Opens another flow from a step; it comes back here once applied or closed.
async function launch(key, extra = {}) {
  try {
    await copilot.launch(key, root.value, { ...applyContext(), ...extra })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.copilot.openFailed'))(err)
  }
}

const resultMessage = (f, ctx) =>
  typeof f.result === 'function' ? f.result(copilot.draft, ctx) : t(f.result)

const apply = async () => {
  const f = flow.value
  const ctx = applyContext()
  const draft = copilot.draft
  const result = await copilot.apply(ctx, resultMessage(f, ctx))
  if (result?.ok) f.afterApply?.(result, ctx, draft)
  if (!result || result.ok) return
  const applied = result.applied.map(s => s.label)
  const params = {
    failed: result.failed.label,
    reason: (readableError(result.error) || t('project.console.copilot.refused')).replace(
      /[.\s]+$/,
      '',
    ),
  }
  copilot.setHint(
    applied.length
      ? t('project.console.copilot.applyPartial', { ...params, applied: applied.join('; ') })
      : result.rolledBack?.length
        ? t('project.console.copilot.applyUndone', params)
        : t('project.console.copilot.applyNone', params),
  )
}

const next = () => {
  if (copilot.applying) return
  const shut = firstGate(gates.value, copilot.step)
  if (shut) return copilot.setHint(gateNoteOf(shut))
  const move = advance({
    step: copilot.step,
    total: copilot.total,
    built: built.value,
    fallbackGate: t('project.console.copilot.gate'),
  })
  if (move.action === 'gate') copilot.setHint(move.hint)
  else if (move.action === 'next') copilot.goStep(move.step)
  else apply()
}

// Another Setup section's flow: its page, with its co-pilot open.
const goNeighbour = async f => {
  try {
    await router.push({
      name: 'project.stage',
      params: { projectId: props.project.projectID, stage: f.stage, section: f.section },
    })
    await copilot.open(f.key, root.value, applyContext())
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.copilot.openFailed'))(err)
  }
}
</script>
