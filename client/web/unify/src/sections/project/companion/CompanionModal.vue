<template>
  <CDialog
    :visible="!!flow"
    dismissable-mask
    :show-header="false"
    size="xl"
    :pt="PT"
    data-test-id="companion"
    @update:visible="$event || companion.close()"
  >
    <template v-if="flow && built">
      <header class="shrink-0 flex items-center gap-3 px-4 py-3 border-b border-surface">
        <CEntityLabel :icon="flow.icon" :hue="flow.hue || 'purple'" size="sm" class="flex-1">
          <template #title>
            <span data-test-id="companion-heading">
              {{ $t('project.console.companion.heading', { name: stageLabel }) }}
            </span>
          </template>
          <template #subtitle>
            <span
              class="font-bold uppercase tracking-wider"
              :class="ACCENT"
              data-test-id="companion-stage"
            >
              {{ $t('project.console.companion.stage', { n: flow.key }) }}
            </span>
          </template>
        </CEntityLabel>

        <div v-if="neighbours" class="flex items-center gap-2" data-test-id="companion-neighbours">
          <Button
            v-if="neighbours.prev"
            v-tooltip.bottom="sectionName(neighbours.prev)"
            :aria-label="sectionName(neighbours.prev)"
            icon="pi pi-chevron-left"
            size="small"
            severity="secondary"
            variant="outlined"
            data-test-id="companion-prev-section"
            @click="goNeighbour(neighbours.prev)"
          />
          <template v-if="neighbours.next">
            <span class="max-w-48 text-caption">
              {{ sectionName(neighbours.next) }}
            </span>
            <Button
              v-tooltip.bottom="sectionName(neighbours.next)"
              :aria-label="sectionName(neighbours.next)"
              icon="pi pi-chevron-right"
              size="small"
              severity="secondary"
              variant="outlined"
              data-test-id="companion-next-section"
              @click="goNeighbour(neighbours.next)"
            />
          </template>
        </div>

        <CSegmented
          option-value="key"
          :model-value="companion.depth"
          :options="depthOptions"
          :aria-label="$t('project.console.companion.depth.label')"
          test-id="companion-depth"
          @update:model-value="companion.setDepth"
        />
        <Button
          v-tooltip.bottom="$t('project.console.companion.close')"
          :aria-label="$t('project.console.companion.close')"
          icon="pi pi-times"
          severity="secondary"
          variant="text"
          rounded
          data-test-id="companion-close"
          @click="companion.close()"
        />
      </header>

      <div class="flex-1 min-h-0 flex">
        <nav
          class="w-60 shrink-0 flex flex-col gap-1 p-3 border-e border-surface bg-emphasis overflow-auto"
          :aria-label="$t('project.console.companion.steps')"
        >
          <button
            v-for="s in rail"
            :key="s.n"
            type="button"
            class="flex items-start gap-2.5 p-2.5 rounded-lg text-start transition-colors"
            :class="
              s.state === 'current'
                ? 'bg-surface shadow-sm'
                : s.locked
                  ? 'cursor-not-allowed opacity-60'
                  : 'hover:bg-[var(--p-content-background)]'
            "
            :aria-current="s.state === 'current' ? 'step' : undefined"
            :aria-disabled="s.locked || undefined"
            :data-test-id="`companion-step-${s.n}`"
            :data-state="s.state"
            @click="goRail(s)"
          >
            <CStepNumber :n="s.n" :state="STEP_STATE[s.state]" />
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
            data-test-id="companion-rail-note"
          >
            {{ $t('project.console.companion.railNote', { section: sectionLabel }) }}
          </p>
        </nav>

        <main class="flex-1 min-w-0 overflow-auto p-5 flex flex-col gap-4">
          <div class="shrink-0">
            <h2 class="text-lg font-semibold text-color" data-test-id="companion-title">
              {{ built.title }}
            </h2>
            <p class="mt-1 max-w-2xl text-sm text-muted-color" data-test-id="companion-blurb">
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
              class="w-full flex items-center gap-2.5 px-3 py-2.5 text-start"
              :class="companion.whyOpen ? WHY_OPEN : 'bg-surface'"
              :aria-expanded="companion.whyOpen"
              data-test-id="companion-why"
              @click="companion.toggleWhy()"
            >
              <i class="pi pi-graduation-cap" :class="ACCENT" />
              <span class="flex-1 min-w-0 text-sm font-semibold text-color">
                {{ built.why.title }}
              </span>
              <i
                class="pi text-xs text-muted-color"
                :class="companion.whyOpen ? 'pi-chevron-up' : 'pi-chevron-down'"
              />
            </button>
            <div
              v-if="companion.whyOpen"
              class="flex flex-col gap-2 px-3 pb-3"
              :class="WHY_OPEN"
              data-test-id="companion-why-body"
            >
              <p class="text-sm text-color" data-test-id="companion-why-text">{{ why.body }}</p>
              <p
                v-if="why.extra"
                class="text-sm text-muted-color"
                data-test-id="companion-why-extra"
              >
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
          data-test-id="companion-manual"
          @click="companion.close()"
        >
          {{ $t('project.console.companion.manual') }}
        </button>
        <span class="flex-1 min-w-0">
          <span
            v-if="companion.hint"
            class="text-sm font-medium"
            :class="HINT"
            role="alert"
            data-test-id="companion-hint"
          >
            {{ companion.hint }}
          </span>
          <span
            v-else-if="built.gate && built.gateNote"
            class="text-sm text-muted-color"
            data-test-id="companion-gate-note"
          >
            {{ built.gateNote }}
          </span>
        </span>
        <span class="shrink-0 text-xs text-muted-color" data-test-id="companion-step-count">
          {{
            $t('project.console.companion.stepCount', { n: companion.step, total: companion.total })
          }}
        </span>
        <button
          v-if="companion.step > 1"
          type="button"
          class="shrink-0 h-9 px-3 rounded-lg border border-surface bg-surface text-sm font-medium text-color hover:bg-emphasis"
          data-test-id="companion-back"
          @click="companion.goStep(companion.step - 1)"
        >
          {{ $t('project.console.companion.back') }}
        </button>
        <button
          v-if="!last"
          type="button"
          class="shrink-0 inline-flex items-center gap-2 h-9 px-4 rounded-lg text-sm font-semibold"
          :class="built.gate ? GATED : TILE"
          :aria-disabled="built.gate || undefined"
          data-test-id="companion-continue"
          @click="next"
        >
          {{ $t('project.console.companion.continue') }}
          <i class="pi pi-arrow-right text-xs" />
        </button>
        <button
          v-else
          type="button"
          class="shrink-0 inline-flex items-center gap-2 h-9 px-4 rounded-lg text-sm font-semibold"
          :class="built.gate ? GATED : APPLY"
          :aria-disabled="built.gate || companion.applying || undefined"
          data-test-id="companion-apply"
          @click="next"
        >
          <i class="pi text-xs" :class="companion.applying ? 'pi-spin pi-spinner' : 'pi-check'" />
          {{ $t(flow.applyLabel) }}
        </button>
      </footer>
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { components, hue } from '@planetcrust/human-vue'
import { useRoleText } from '../composables/useRoleText'
import { userCan } from '../config/projectRoles'
import { listedName } from '../config/people'
import { useConsoleStore } from '../stores/console'
import { useCompanionStore } from '../stores/companion'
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

const { CEntityLabel, CSegmented, CStepNumber } = components

// The companion: a flow's steps on a rail, the current step's content by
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
  root: { class: 'h-5/6 overflow-hidden' },
  content: { class: 'p-0 flex-1 min-h-0 flex flex-col overflow-hidden' },
  mask: { class: 'backdrop-blur-sm' },
}

const TILE = hue('purple').solid
const ACCENT = hue('purple').text
const APPLY = TILE
const HINT = hue('red').text
const WHY_OPEN = hue('purple').bg
const GATED = 'bg-emphasis text-muted-color cursor-not-allowed'
const STEP_STATE = { current: 'current', done: 'done', upcoming: 'todo' }

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const $toast = inject('$toast', null)
const $ComposeAPI = inject('$ComposeAPI', null)
const $SystemAPI = inject('$SystemAPI', null)
const $AutomationAPI = inject('$AutomationAPI', null)
const companion = useCompanionStore()
const consoleStore = useConsoleStore()
const roleText = useRoleText()

const root = computed(() => consoleStore.rootOf(props.project))

const flow = computed(() => (companion.active?.root === root.value ? companion.flow : null))

const words = {
  ...roleText,
  userName: id => listedName(id, consoleStore.userById, t('project.console.people.hidden')),
}

const buildAt = n =>
  flow.value.build(n, { draft: companion.draft, set: companion.patch, t, words, launch })

const built = computed(() => (flow.value && companion.draft ? buildAt(companion.step) : null))

// Whether each step's gate is shut, by step.
const gates = computed(() =>
  flow.value && companion.draft
    ? flow.value.steps.map((_, i) => (i + 1 === companion.step ? built.value : buildAt(i + 1)).gate)
    : [],
)

const rail = computed(() => railSteps(companion.total, companion.step, gates.value))

const gateNoteOf = n => buildAt(n).gateNote || t('project.console.companion.gate')

// A rail step past a shut gate stays put and says what the gate wants.
const goRail = ({ n }) => {
  const s = rail.value[n - 1]
  if (s?.locked) return companion.setHint(gateNoteOf(s.blockedBy))
  companion.goStep(n)
}
const last = computed(() => isLastStep(companion.step, companion.total))
const why = computed(() => whyText(built.value?.why, companion.depth))

const handlers = computed(() =>
  built.value?.kind === 'review' ? { edit: companion.goStep, ...built.value.on } : built.value?.on,
)

const depthOptions = computed(() => [
  { key: 'plain', label: t('project.console.companion.depth.plain') },
  { key: 'technical', label: t('project.console.companion.depth.technical') },
])

const sectionName = f => t(`project.console.sections.${f.section}`)
const sectionLabel = computed(() => (flow.value ? sectionName(flow.value) : ''))
const stageLabel = computed(() =>
  flow.value?.labelKey ? t(flow.value.labelKey) : flow.value?.label || sectionLabel.value,
)

// A Setup flow the person can apply: one its section's edit right offers.
// Members asks the project's right to manage members, which its flow
// checks itself.
const applicable = f =>
  !!f.available?.({
    project: props.project,
    editable:
      f.section === 'members' ||
      userCan(
        consoleStore.rolesFor(props.project),
        consoleStore.currentUserID,
        `setup.${f.section}`,
        'edit',
        props.project,
      ),
  })

const neighbours = computed(() => (flow.value ? neighboursOf(flow.value.key, applicable) : null))

// What a flow's seed, apply and afterApply are given. `openPanel` opens a
// panel of the section on show, `showPage` a page in the Page builder.
const applyContext = () => ({
  project: props.project,
  consoleStore,
  composeAPI: $ComposeAPI,
  systemAPI: $SystemAPI,
  automationAPI: $AutomationAPI,
  t,
  words,
  openPanel: id => router.push({ query: { ...route.query, panel: id } }),
  showPage: id => id && router.push({ query: { ...route.query, page: String(id) } }),
})

// Opens another flow from a step; it comes back here once applied or closed.
async function launch(key, extra = {}) {
  try {
    await companion.launch(key, root.value, { ...applyContext(), ...extra })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.companion.openFailed'))(err)
  }
}

const resultMessage = (f, ctx) =>
  typeof f.result === 'function' ? f.result(companion.draft, ctx) : t(f.result)

const apply = async () => {
  const f = flow.value
  const ctx = applyContext()
  const draft = companion.draft
  const result = await companion.apply(ctx, resultMessage(f, ctx))
  if (result?.ok) f.afterApply?.(result, ctx, draft)
  if (!result || result.ok) return
  const applied = result.applied.map(s => s.label)
  const params = {
    failed: result.failed.label,
    reason: (readableError(result.error) || t('project.console.companion.refused')).replace(
      /[.\s]+$/,
      '',
    ),
  }
  companion.setHint(
    applied.length
      ? t('project.console.companion.applyPartial', { ...params, applied: applied.join('; ') })
      : result.rolledBack?.length
        ? t('project.console.companion.applyUndone', params)
        : t('project.console.companion.applyNone', params),
  )
}

const next = () => {
  if (companion.applying) return
  const shut = firstGate(gates.value, companion.step)
  if (shut) return companion.setHint(gateNoteOf(shut))
  const move = advance({
    step: companion.step,
    total: companion.total,
    built: built.value,
    fallbackGate: t('project.console.companion.gate'),
  })
  if (move.action === 'gate') companion.setHint(move.hint)
  else if (move.action === 'next') companion.goStep(move.step)
  else apply()
}

// Another Setup section's flow: its page, with its companion open.
const goNeighbour = async f => {
  try {
    await router.push({
      name: 'project.stage',
      params: { projectId: props.project.projectID, stage: f.stage, section: f.section },
    })
    await companion.open(f.key, root.value, applyContext())
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.companion.openFailed'))(err)
  }
}
</script>
